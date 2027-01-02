package main

// Cliente del protocolo WISP v1.2, escrito aquí y sin dependencias de terceros.
//
// WISP es un proxy de sockets TCP sobre un único WebSocket binario: cada conexión
// es un flujo multiplexado por un `streamID` de 32 bits. El protocolo lo define
// MercuryWorkshop y su especificación es CC-BY-4.0; esta implementación es propia
// y solo reutiliza el formato:
//
//	WISP v1.2, Copyright (c) ading2210, CC-BY-4.0
//	https://github.com/MercuryWorkshop/wisp-protocol
//
// El paquete es `[tipo u8][streamID u32 LE][carga...]`, todo little-endian y las
// cadenas UTF-8 sin terminador NUL. Los tipos que usa el cliente son:
//
//	0x01 CONNECT  carga `[streamType u8][dstPort u16 LE][hostname UTF-8]`
//	0x02 DATA     bytes crudos del socket
//	0x03 CONTINUE carga `[bufferRemaining u32 LE]`, en paquetes, no en bytes
//	0x04 CLOSE    carga `[reason u8]`
//
// El relay manda un CONTINUE inicial con `streamID=0` que fija el crédito de los
// flujos nuevos; hay que esperarlo antes de mandar CONNECT. El valor de
// `bufferRemaining` cambia de un relay a otro (128 en unos, 2147483647 en otros),
// así que no se asume ninguno.
//
// Un mensaje del WebSocket puede llevar varios paquetes seguidos. DATA no tiene
// longitud en la cabecera: se come el resto del mensaje, de modo que DATA solo
// puede ir al final de un mensaje. El decodificador acepta esa coalescencia y
// rechaza un tipo desconocido, porque sin longitud no se puede seguir leyendo.

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"runtime"
	"sync"
	"time"
)

const (
	tipoWISPConnect  byte = 0x01
	tipoWISPData     byte = 0x02
	tipoWISPContinue byte = 0x03
	tipoWISPClose    byte = 0x04
)

const (
	// tipoFlujoTCP es el único tipo de flujo que entiende la v1 del protocolo.
	tipoFlujoTCP byte = 0x01

	// Motivos de cierre genéricos del protocolo. Los motivos 0x41-0x49 los
	// reserva el servidor; se aceptan sin interpretarlos.
	motivoCierreGenerico   byte = 0x01
	motivoCierreVoluntario byte = 0x02
)

// cabeceraWISP son el tipo y el streamID que preceden a cualquier carga.
const cabeceraWISP = 5

// Una trama puede contener muchos CONTINUE/CLOSE cortos. La cota de bytes
// sola no acota sus metadatos: un mensaje de unos pocos MiB podría producir
// millones de estructuras y bloquear el lector multiplexado.
const topePaquetesMensajeWISP = 4096

// El prefijo máximo válido contiene hasta N-1 CONTINUE (9 B cada
// uno) más la cabecera DATA. No hace falta copiar la carga grande.
const topePrefijoTramaGrandeWISP = (topePaquetesMensajeWISP-1)*(cabeceraWISP+4) + cabeceraWISP

// tamMaxDatosWISP parte un Write grande en varios paquetes DATA. El límite es
// conservador: el crédito se cuenta en paquetes y un mensaje demasiado grande
// puede incomodar a relays con buffers pequeños.
const tamMaxDatosWISP = 16 << 10

// plazoInicialWISP acota la espera del CONTINUE inicial para que un relay mudo
// no deje colgada una descarga.
const plazoInicialWISP = 10 * time.Second

// Topes de memoria del cliente. Los flujos acumulan en una cola los bytes que
// llegan del relay hasta que el lector los pide; sin tope, un relay hostil (o
// un lector atascado) puede llenar el heap de la pestaña, que en wasm es el del
// proceso entero. Las cifras salen de lo medido: el artefacto mayor que se
// descarga es `android.jar`, de ~26 MB, y el lector de TLS lo consume en
// trozos, así que la cola solo guarda lo que aún no se ha leído (unas decenas
// de KB en régimen normal).
const (
	// topeBytesFlujoWISP: 16 MiB por flujo (1024 paquetes de 16 KiB). Da más de
	// mil veces la ventana que ocupa un lector normal, y deja al flujo por
	// debajo del jar de 26 MB: un flujo atascado no puede esconder un artefacto
	// entero en memoria.
	topeBytesFlujoWISP = 16 << 20

	// topeBytesGlobalWISP: 64 MiB entre todos los flujos (cuatro flujos a tope).
	// El heap inicial de un wasm de Go son 256 MiB y el compilador necesita el
	// resto; con este tope, la cola no puede ser la causa de un OOM de la
	// pestaña. Y como el transporte rechaza una trama mayor que
	// `topeMensajeWISP` antes de convertirla, una sola trama del relay tampoco
	// puede saltarse estos números.
	topeBytesGlobalWISP = 64 << 20

	// creditoMaximoWISP acota el crédito de envío que se acepta de un CONTINUE,
	// que viene en paquetes. Un relay puede anunciar 0xFFFFFFFF (4.294.967.295
	// paquetes), y con el tamaño máximo de DATA serían 64 GiB de credibilidad
	// para inundar el socket: el tope son 1024 paquetes, los mismos 16 MiB que
	// la cola de un flujo.
	creditoMaximoWISP = 1024
	// También se acotan las cabeceras de slices y asignaciones pequeñas.
	topeTrozosFlujoWISP  = 4096
	topeTrozosGlobalWISP = 16384
	// Incluso sin DATA, cada flujo vivo reserva canales, plazos y metadatos.
	// La cota coincide con el máximo de flujos por sesión del relay propio.
	topeFlujosActivosWISP = 128
)

// ErrColaDesbordada marca el cierre de un flujo porque su cola superó el tope de
// bytes. El flujo se cierra con un CLOSE y el lector recibe este error en vez de
// esperar a que la memoria crezca.
var ErrColaDesbordada = errors.New("wisp: la cola del flujo superó su tope de bytes sin lector")

// ErrFlujosWISPAgotados indica que esta sesión no admite otro flujo vivo.
// No cierra el cliente ni afecta al crédito de los flujos existentes.
var ErrFlujosWISPAgotados = errors.New("wisp: cupo de flujos activos agotado")

// ErrIDsWISPAgotados indica que no quedan IDs sin usar en esta sesión.
var ErrIDsWISPAgotados = errors.New("wisp: espacio de stream IDs agotado")

// topeMensajeWISP es el mayor mensaje del WebSocket que puede ser legítimo: un
// DATA del tamaño máximo de una cola, su cabecera y un margen para los
// CONTINUE/CLOSE que el relay pueda coalescer delante. El transporte del
// navegador lo comprueba sobre `byteLength` antes de convertir el ArrayBuffer,
// así que una sola trama de N bytes no cuesta N bytes de heap para rechazarla.
// DATA no lleva longitud y ocupa el mensaje entero, de modo que una sola trama
// basta para intentarlo.
const topeMensajeWISP = topeBytesFlujoWISP + cabeceraWISP + 64

// plazoDrenajeWISP es el máximo que se espera a que el WebSocket vacíe
// `bufferedAmount` cuando el flujo no ha fijado un plazo de escritura. Con
// plazo, manda el del flujo.
const plazoDrenajeWISP = 10 * time.Second

// errorFlujoWISP envuelve un fallo que afecta a un solo flujo, como una trama
// demasiado grande descartada en el transporte: el bucle de lectura cierra ese
// flujo y sigue con los demás en vez de tumbar la conexión.
type errorFlujoWISP struct {
	flujo uint32
	err   error
}

func (e *errorFlujoWISP) Error() string { return e.err.Error() }
func (e *errorFlujoWISP) Unwrap() error { return e.err }

// TransporteWISP es el WebSocket visto desde el cliente: mensajes binarios
// completos, en los dos sentidos, y un cierre. En `js/wasm` lo implementa el
// WebSocket del navegador (`wispws_js.go`); en los tests nativos, un par en
// memoria (`wispmemoria.go`).
type TransporteWISP interface {
	Enviar([]byte) error
	Recibir() ([]byte, error)
	Cerrar() error
}

// paqueteWISP es un paquete ya separado del mensaje que lo traía.
type paqueteWISP struct {
	tipo  byte
	flujo uint32
	carga []byte
}

// codificarPaquete arma un paquete completo con su cabecera.
func codificarPaquete(tipo byte, flujo uint32, carga []byte) []byte {
	b := make([]byte, cabeceraWISP+len(carga))
	b[0] = tipo
	binary.LittleEndian.PutUint32(b[1:cabeceraWISP], flujo)
	copy(b[cabeceraWISP:], carga)
	return b
}

// paqueteConnect arma un CONNECT TCP para un hostname y un puerto.
func paqueteConnect(flujo uint32, host string, puerto uint16) []byte {
	carga := make([]byte, 3+len(host))
	carga[0] = tipoFlujoTCP
	binary.LittleEndian.PutUint16(carga[1:3], puerto)
	copy(carga[3:], host)
	return codificarPaquete(tipoWISPConnect, flujo, carga)
}

// paqueteContinue arma un CONTINUE con el crédito en paquetes.
func paqueteContinue(flujo, restantes uint32) []byte {
	carga := make([]byte, 4)
	binary.LittleEndian.PutUint32(carga, restantes)
	return codificarPaquete(tipoWISPContinue, flujo, carga)
}

// paqueteData arma un DATA con bytes crudos.
func paqueteData(flujo uint32, datos []byte) []byte {
	return codificarPaquete(tipoWISPData, flujo, datos)
}

// paqueteClose arma un CLOSE con su motivo.
func paqueteClose(flujo uint32, motivo byte) []byte {
	return codificarPaquete(tipoWISPClose, flujo, []byte{motivo})
}

// decodificarPaqueteWISP separa un paquete sin asignar estructuras.
// DATA y CONNECT ocupan todo el resto; los controles tienen longitud fija.
func decodificarPaqueteWISP(mensaje []byte) (paqueteWISP, []byte, error) {
	if len(mensaje) < cabeceraWISP {
		return paqueteWISP{}, nil, fmt.Errorf("wisp: mensaje truncado: %d bytes sin cabecera", len(mensaje))
	}
	p := paqueteWISP{tipo: mensaje[0], flujo: binary.LittleEndian.Uint32(mensaje[1:cabeceraWISP])}
	carga := mensaje[cabeceraWISP:]
	switch p.tipo {
	case tipoWISPData:
		p.carga = carga
		return p, nil, nil
	case tipoWISPConnect:
		if len(carga) < 3 {
			return paqueteWISP{}, nil, fmt.Errorf("wisp: CONNECT truncado: %d bytes", len(carga))
		}
		p.carga = carga
		return p, nil, nil
	case tipoWISPContinue:
		if len(carga) < 4 {
			return paqueteWISP{}, nil, fmt.Errorf("wisp: CONTINUE truncado: %d bytes", len(carga))
		}
		p.carga = carga[:4]
		return p, carga[4:], nil
	case tipoWISPClose:
		if len(carga) < 1 {
			return paqueteWISP{}, nil, fmt.Errorf("wisp: CLOSE sin motivo")
		}
		p.carga = carga[:1]
		return p, carga[1:], nil
	default:
		return paqueteWISP{}, nil, fmt.Errorf("wisp: tipo de paquete 0x%02x desconocido", p.tipo)
	}
}

func errorTopePaquetesWISP() error {
	return fmt.Errorf("%w: más de %d paquetes coalescidos", ErrColaDesbordada, topePaquetesMensajeWISP)
}

// Validar antes de entregar el primer control. Solo los mensajes coalescidos
// requieren una segunda pasada, que no asigna un vector de metadatos.
func validarMensajeWISP(mensaje []byte) (paqueteWISP, []byte, error) {
	if len(mensaje) == 0 {
		return paqueteWISP{}, nil, errors.New("wisp: mensaje WebSocket vacío")
	}
	primero, resto, err := decodificarPaqueteWISP(mensaje)
	if err != nil {
		return paqueteWISP{}, nil, err
	}
	for n, pendiente := 1, resto; len(pendiente) > 0; n++ {
		if n >= topePaquetesMensajeWISP {
			return paqueteWISP{}, nil, errorTopePaquetesWISP()
		}
		_, siguiente, err := decodificarPaqueteWISP(pendiente)
		if err != nil {
			return paqueteWISP{}, nil, err
		}
		pendiente = siguiente
	}
	return primero, resto, nil
}

// decodificarPaquetes es la variante que materializa los paquetes para
// inspección y pruebas. El lector de producción usa validarMensajeWISP.
func decodificarPaquetes(mensaje []byte) ([]paqueteWISP, error) {
	p, resto, err := validarMensajeWISP(mensaje)
	if err != nil {
		return nil, err
	}
	paquetes := []paqueteWISP{p}
	for len(resto) > 0 {
		p, siguiente, _ := decodificarPaqueteWISP(resto)
		paquetes = append(paquetes, p)
		resto = siguiente
	}
	return paquetes, nil
}

// comprobarMensajeWISP decide si un mensaje del WebSocket puede convertirse a
// []byte. Se llama con el tamaño anunciado por el navegador (`byteLength`), antes
// de reservar nada: rechazar N bytes no puede costar N bytes.
func comprobarMensajeWISP(largo int) error {
	if largo > topeMensajeWISP {
		return fmt.Errorf("%w: trama de %d bytes con tope de mensaje %d",
			ErrColaDesbordada, largo, topeMensajeWISP)
	}
	return nil
}

// prefijoTramaGrandeWISP identifica el DATA y el control completo que lo
// precede, sin convertir su carga. Si no se demuestra una cabecera DATA no
// nula tras control válido, se debe cerrar la sesión en vez de adivinar el ID.
func prefijoTramaGrandeWISP(prefix []byte) (flujo uint32, control int, ok bool) {
	// DATA también cuenta como paquete. No aplicar controles
	// de un mensaje que excede el contrato del decodificador.
	for nPaquetes := 0; nPaquetes < topePaquetesMensajeWISP && len(prefix) >= cabeceraWISP; nPaquetes++ {
		tipo := prefix[0]
		id := binary.LittleEndian.Uint32(prefix[1:cabeceraWISP])
		var n int
		switch tipo {
		case tipoWISPData:
			if id == 0 {
				return 0, 0, false
			}
			return id, control, true
		case tipoWISPContinue:
			n = cabeceraWISP + 4
		case tipoWISPClose:
			n = cabeceraWISP + 1
		default:
			return 0, 0, false
		}
		if len(prefix) < n {
			return 0, 0, false
		}
		control += n
		prefix = prefix[n:]
	}
	return 0, 0, false
}

func flujoDeTramaGrandeWISP(prefix []byte) (uint32, bool) {
	flujo, _, ok := prefijoTramaGrandeWISP(prefix)
	return flujo, ok
}

// errorCierreWISP describe un cierre ordenado por el relay.
type errorCierreWISP struct {
	flujo  uint32
	motivo byte
}

func (e *errorCierreWISP) Error() string {
	return fmt.Sprintf("wisp: el relay cerró el flujo %d con el motivo 0x%02x", e.flujo, e.motivo)
}

// direccionWISP es la dirección que devuelve un flujo WISP. No hay IP local ni
// remota reales: la conexión sale por el relay.
type direccionWISP string

func (d direccionWISP) Network() string { return "wisp" }
func (d direccionWISP) String() string  { return string(d) }

// ClienteWISP multiplexa flujos sobre un TransporteWISP. Se puede compartir entre
// gorutinas: el envío se serializa y el reparto de paquetes ocurre en un único
// bucle de lectura.
type ClienteWISP struct {
	transporte TransporteWISP

	envioPuerta chan struct{}

	mu           sync.Mutex
	flujos       map[uint32]*flujoWISP
	siguienteID  uint32
	idsAsignados uint64
	buffer       uint32
	inicialListo bool
	err          error

	// topeFlujo es la cota de bytes de la cola de cada flujo y topeGlobal la del
	// conjunto. Se copian del valor por defecto al construir el cliente y las
	// pruebas pueden reducirlos antes de abrir el primer flujo.
	topeFlujo  int
	topeGlobal *topeBytes

	// avisos son los mensajes de control (CLOSE de desborde) que manda una
	// gorutina aparte para que el bucle de lectura no espere al transporte.
	avisos chan []byte

	inicial chan struct{}
	cerrado chan struct{}
	unaVez  sync.Once
}

// NuevoClienteWISP arranca el bucle que reparte los paquetes del transporte.
func NuevoClienteWISP(transporte TransporteWISP) *ClienteWISP {
	c := &ClienteWISP{
		transporte:  transporte,
		envioPuerta: make(chan struct{}, 1),
		flujos:      map[uint32]*flujoWISP{},
		siguienteID: 1,
		topeFlujo:   topeBytesFlujoWISP,
		topeGlobal:  nuevoTopeBytes(topeBytesGlobalWISP),
		// Al menos un CLOSE pendiente por cada flujo vivo permitido.
		avisos:  make(chan []byte, topeFlujosActivosWISP),
		inicial: make(chan struct{}),
		cerrado: make(chan struct{}),
	}
	go c.bucleLectura()
	go c.bombeoAvisos()
	return c
}

// Cerrar cierra el transporte y todos los flujos.
func (c *ClienteWISP) Cerrar() error {
	c.fallar(net.ErrClosed)
	return nil
}

// Err devuelve el motivo por el que se cerró el cliente, si se cerró.
func (c *ClienteWISP) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

// Solo un transporte que entrega arrays nuevos y no los reutiliza puede
// transferir su propiedad a una cola. Los demás conservan la copia defensiva.
type transporteMensajesPropiosWISP interface {
	mensajesPropiosWISP()
}

func (c *ClienteWISP) bucleLectura() {
	_, propios := c.transporte.(transporteMensajesPropiosWISP)
	for {
		mensaje, err := c.transporte.Recibir()
		if err != nil {
			// Un fallo de flujo (una trama descartada por tamaño) cierra solo ese
			// flujo; cualquier otro error tumba el cliente.
			var fallo *errorFlujoWISP
			if errors.As(err, &fallo) {
				if f := c.flujo(fallo.flujo); f != nil && f.cerrarCon(fallo.err) {
					c.avisarSinBloquear(paqueteClose(fallo.flujo, motivoCierreGenerico))
				}
				continue
			}
			c.fallar(err)
			return
		}
		// DATA sin controles delante consume el resto del mensaje por
		// definición. En la ruta común del navegador no hace falta ni
		// asignar el slice de paquetes ni copiar de nuevo su carga.
		if propios && len(mensaje) >= cabeceraWISP && mensaje[0] == tipoWISPData {
			c.despacharData(binary.LittleEndian.Uint32(mensaje[1:cabeceraWISP]),
				mensaje[cabeceraWISP:], cap(mensaje))
			continue
		}
		p, resto, err := validarMensajeWISP(mensaje)
		if err != nil {
			c.fallar(err)
			return
		}
		// Recorrer la vista inmutable del mensaje ya validado. Al
		// terminar Recibir puede reutilizar el array, por lo que DATA
		// mantiene aquí su copia defensiva y no retiene los controles.
		for {
			if !c.despachar(p) {
				return
			}
			if len(resto) == 0 {
				break
			}
			p, resto, _ = decodificarPaqueteWISP(resto)
		}
	}
}

// despachar aplica un paquete. Devuelve false cuando el cliente ya se cerró.
func (c *ClienteWISP) despachar(p paqueteWISP) bool {
	switch p.tipo {
	case tipoWISPContinue:
		restantes := binary.LittleEndian.Uint32(p.carga)
		if p.flujo == 0 {
			c.mu.Lock()
			if !c.inicialListo {
				c.buffer = restantes
				c.inicialListo = true
				close(c.inicial)
			}
			c.mu.Unlock()
			return true
		}
		if f := c.flujo(p.flujo); f != nil {
			f.fijarCredito(int64(restantes))
		}
	case tipoWISPData:
		c.despacharData(p.flujo, p.carga, 0)
	case tipoWISPClose:
		// El stream 0 es la sesión: el relay puede rechazarla antes
		// de enviar CONTINUE inicial. Conservar el motivo en vez de
		// esperar el timeout o perderlo al recibir el cierre WebSocket.
		if p.flujo == 0 {
			c.fallar(&errorCierreWISP{flujo: 0, motivo: p.carga[0]})
			return false
		}
		if f := c.flujo(p.flujo); f != nil {
			var err error
			if motivo := p.carga[0]; motivo == motivoCierreVoluntario {
				err = io.EOF
			} else {
				err = &errorCierreWISP{flujo: p.flujo, motivo: motivo}
			}
			f.cerrarCon(err)
		}
	case tipoWISPConnect:
		// El servidor no manda CONNECT; se ignora para no tumbar un flujo que
		// quizá solo está probando la implementación.
	}
	return true
}

// despacharData nunca bloquea al lector multiplexado esperando el transporte.
func (c *ClienteWISP) despacharData(id uint32, carga []byte, asignados int) {
	if f := c.flujo(id); f != nil {
		// Close/Write pueden haber ganado el cierre mientras DATA
		// esperaba el presupuesto. Sólo el ganador envía un aviso.
		if err := f.cola.ponerConPropiedad(carga, asignados); err != nil && f.cerrarCon(err) {
			c.avisarSinBloquear(paqueteClose(id, motivoCierreGenerico))
		}
	}
}

// abrirTCPCrudo abre un flujo WISP hacia `host:puerto`. Espera el CONTINUE
// inicial, elige el streamID (el cliente es quien lo elige) y manda CONNECT. El
// flujo devuelto implementa net.Conn.
//
// Es la primitiva del protocolo y no aplica la allowlist: los tests de framing
// abren destinos arbitrarios contra un relay en memoria. La única entrada
// pública es `AbrirTCPAutorizado` (o `AbrirTLSWISP`, que la usa), que comprueba
// el destino antes de mandar el CONNECT.
func (c *ClienteWISP) abrirTCPCrudo(host string, puerto uint16) (net.Conn, error) {
	if host == "" {
		return nil, errors.New("wisp: hostname vacío")
	}
	if puerto == 0 {
		return nil, errors.New("wisp: puerto 0 no es válido")
	}
	for i := 0; i < len(host); i++ {
		if host[i] == 0 {
			return nil, errors.New("wisp: el hostname lleva un NUL")
		}
	}
	select {
	case <-c.inicial:
	case <-c.cerrado:
		return nil, c.Err()
	case <-time.After(plazoInicialWISP):
		return nil, errors.New("wisp: el relay no mandó el CONTINUE inicial")
	}

	c.mu.Lock()
	if c.err != nil {
		err := c.err
		c.mu.Unlock()
		return nil, err
	}
	// Reservar el hueco bajo el mismo mutex que el mapa antes de elegir el
	// ID o crear canales/colas. Un relay que nunca manda CLOSE no puede
	// provocar crecimiento de metadatos aun cuando el presupuesto de bytes
	// permanezca en cero. Cerrar un flujo devuelve su hueco en olvidar.
	if len(c.flujos) >= topeFlujosActivosWISP {
		c.mu.Unlock()
		return nil, ErrFlujosWISPAgotados
	}
	id := c.elegirID()
	if id == 0 {
		c.mu.Unlock()
		return nil, ErrIDsWISPAgotados
	}
	f := nuevoFlujoWISP(c, id, host, puerto, c.buffer)
	c.flujos[id] = f
	c.mu.Unlock()

	if err := c.enviar(paqueteConnect(id, host, puerto)); err != nil {
		// Un error de envío no demuestra que el CONNECT no llegó al relay.
		// Igual que con DATA de entrega ambigua, cancelar el flujo remoto
		// si sigue abierto, sin bloquear a los demás flujos.
		primero := f.cerrarCon(err)
		// No se devuelve net.Conn: nadie podrá drenar ni llamar a Close.
		// Cerrar la cola incluso si el cierre remoto ganó y devolver el
		// presupuesto ahora, sin depender de la recolección de basura.
		f.cola.cerrar(err)
		f.cola.soltar()
		if primero {
			c.avisarSinBloquear(paqueteClose(id, motivoCierreGenerico))
		}
		return nil, err
	}
	return f, nil
}

// AbrirTCPAutorizado es la entrada del camino seguro: comprueba la pareja
// host/puerto contra la allowlist de la configuración antes de mandar el CONNECT.
// Un destino que no esté autorizado se rechaza sin tocar el relay.
func (c *ClienteWISP) AbrirTCPAutorizado(cfg ConfigWISP, host string, puerto uint16) (net.Conn, error) {
	if err := cfg.Validar(); err != nil {
		return nil, err
	}
	if err := cfg.ValidarDestino(host, puerto); err != nil {
		return nil, err
	}
	return c.abrirTCPCrudo(host, puerto)
}

// adquirirEnvio serializa los mensajes sin encadenar el plazo de un flujo
// a la espera del anterior. El cambio de SetWriteDeadline y el cierre propio
// despiertan incluso una escritura que todavía no ha entrado al transporte.
func (c *ClienteWISP) adquirirEnvio(f *flujoWISP) error {
	if f == nil {
		select {
		case <-c.cerrado:
			return c.Err()
		case c.envioPuerta <- struct{}{}:
			return nil
		}
	}
	for {
		if err := f.comprobarAbierta(); err != nil {
			return err
		}
		hasta, cambio := f.plazos.instantanea(false)
		var reloj <-chan time.Time
		var temporizador *time.Timer
		if !hasta.IsZero() {
			restante := time.Until(hasta)
			if restante <= 0 {
				return os.ErrDeadlineExceeded
			}
			temporizador = time.NewTimer(restante)
			reloj = temporizador.C
		}
		var adquirido bool
		var err error
		select {
		case <-c.cerrado:
			err = c.Err()
		case <-f.cerrada:
			err = f.comprobarAbierta()
		case c.envioPuerta <- struct{}{}:
			adquirido = true
		case <-cambio:
		case <-reloj:
			err = os.ErrDeadlineExceeded
		}
		if temporizador != nil {
			temporizador.Stop()
		}
		if adquirido {
			return nil
		}
		if err != nil {
			return err
		}
	}
}
func (c *ClienteWISP) liberarEnvio() { <-c.envioPuerta }

func (c *ClienteWISP) enviar(b []byte) error {
	if err := c.adquirirEnvio(nil); err != nil {
		return err
	}
	defer c.liberarEnvio()
	select {
	case <-c.cerrado:
		return c.Err()
	default:
	}
	return c.transporte.Enviar(b)
}

// transporteConEstadoWISP vuelve a comprobar el estado del flujo mientras
// espera drenaje y justo antes de send. El booleano distingue un error previo
// a send de una entrega potencialmente ambigua.
type transporteConEstadoWISP interface {
	enviarComprobado(b []byte, comprobar func() error) (sinEnviar bool, err error)
}

// El transporte del navegador puede retrasar también la construcción de DATA
// hasta que su bufferedAmount permita enviarlo. La carga pertenece al Write
// hasta que éste retorna; no se almacena en ninguna cola del transporte.
type transporteDataDiferidaWISP interface {
	enviarDataComprobado(id uint32, carga []byte, comprobar func() error) (sinEnviar bool, err error)
}

// errCreditoWISPRenovado indica que una reserva todavía no enviada perdió
// validez ante un CONTINUE absoluto. El Write debe adquirir crédito nuevo.
var errCreditoWISPRenovado = errors.New("wisp: reserva de crédito renovada antes de enviar")

// enviarConPlazo retorna además si es seguro devolver el crédito (la trama
// no llegó al transporte). Otros errores pueden tener entrega ambigua.
func (c *ClienteWISP) enviarConPlazo(f *flujoWISP, carga []byte, generacion uint64) (sinEnviar bool, err error) {
	if err := c.adquirirEnvio(f); err != nil {
		return true, err
	}
	defer c.liberarEnvio()
	select {
	case <-c.cerrado:
		return true, c.Err()
	default:
	}
	comprobar := func() error {
		if err := f.comprobarReservaCredito(generacion); err != nil {
			return err
		}
		hasta, _ := f.plazos.instantanea(false)
		if !hasta.IsZero() && !time.Now().Before(hasta) {
			return os.ErrDeadlineExceeded
		}
		return nil
	}
	if err := comprobar(); err != nil {
		return true, err
	}
	// No copiar la carga al esperar la puerta global ni con crédito o
	// plazo vencido. El navegador pospone además hasta drenar su búfer.
	if tp, ok := c.transporte.(transporteDataDiferidaWISP); ok {
		return tp.enviarDataComprobado(f.id, carga, comprobar)
	}
	b := paqueteData(f.id, carga)
	if tp, ok := c.transporte.(transporteConEstadoWISP); ok {
		return tp.enviarComprobado(b, comprobar)
	}
	// El crédito o el deadline pueden cambiar mientras se copia.
	if err := comprobar(); err != nil {
		return true, err
	}
	return false, c.transporte.Enviar(b)
}

// avisarSinBloquear encola CLOSE sin bloquear el lector ni otro flujo.
// Si se llena esa cola, se termina la sesión: dejar un CLOSE perdido podría
// retener sockets del otro lado indefinidamente.
func (c *ClienteWISP) avisarSinBloquear(b []byte) {
	select {
	case <-c.cerrado:
	case c.avisos <- b:
	default:
		c.fallar(errors.New("wisp: cola de control agotada; sesión cerrada"))
	}
}

// bombeoAvisos transmite los cierres de control, sin retener el bucle de
// lectura. Un aviso cuya entrega falló obliga a cerrar la sesión.
func (c *ClienteWISP) bombeoAvisos() {
	for {
		select {
		case <-c.cerrado:
			return
		case b := <-c.avisos:
			if err := c.enviar(b); err != nil {
				c.fallar(err)
				return
			}
		}
	}
}

// esperarDrenajeWISP espera a que `pendiente` baje del umbral. `hasta` es el
// plazo del Write y manda sobre `plazoDrenajeWISP`: sin esto, un Write con
// deadline corto podía esperar 10 s por cada paquete. `reloj` y `dormir` se
// inyectan para probarlo sin navegador.
func esperarDrenajeWISP(pendiente func() (int, bool), umbral int, hasta time.Time, reloj func() time.Time, dormir func(time.Duration)) error {
	return esperarDrenajeComprobadoWISP(pendiente, umbral, func() error {
		if !hasta.IsZero() && !reloj().Before(hasta) {
			return os.ErrDeadlineExceeded
		}
		return nil
	}, reloj, dormir)
}

// El límite del transporte es fijo, pero la decisión del flujo no: un
// SetWriteDeadline puede acortar, extender o retirar el deadline en curso.
func esperarDrenajeComprobadoWISP(pendiente func() (int, bool), umbral int, comprobar func() error, reloj func() time.Time, dormir func(time.Duration)) error {
	limite := reloj().Add(plazoDrenajeWISP)
	for {
		if err := comprobar(); err != nil {
			return err
		}
		enCola, ok := pendiente()
		if !ok || enCola <= umbral {
			return nil
		}
		if !reloj().Before(limite) {
			return fmt.Errorf("%w: el WebSocket lleva %d bytes sin drenar (umbral %d)",
				os.ErrDeadlineExceeded, enCola, umbral)
		}
		dormir(5 * time.Millisecond)
	}
}

// elegirID escoge cada ID no nulo una sola vez por sesión. Se llama bajo
// c.mu. El inicio aleatorio separa sesiones; el contador no retiene un
// historial creciente. Los paquetes CLOSE/DATA tardíos no pueden referir
// a una conexión nueva que haya reutilizado el ID anterior.
func (c *ClienteWISP) elegirID() uint32 {
	const maxIDs = uint64(^uint32(0))
	if c.idsAsignados >= maxIDs {
		return 0
	}
	if c.idsAsignados == 0 {
		var buf [4]byte
		if _, err := rand.Read(buf[:]); err == nil {
			c.siguienteID = binary.LittleEndian.Uint32(buf[:])
		}
		if c.siguienteID == 0 {
			c.siguienteID = 1
		}
	} else {
		c.siguienteID++
		if c.siguienteID == 0 {
			c.siguienteID = 1
		}
	}
	c.idsAsignados++
	return c.siguienteID
}

func (c *ClienteWISP) flujo(id uint32) *flujoWISP {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.flujos[id]
}

func (c *ClienteWISP) olvidar(id uint32) {
	c.mu.Lock()
	delete(c.flujos, id)
	c.mu.Unlock()
}

// fallar cierra el cliente una sola vez y propaga el motivo a cada flujo.
func (c *ClienteWISP) fallar(err error) {
	c.unaVez.Do(func() {
		c.mu.Lock()
		c.err = err
		flujos := make([]*flujoWISP, 0, len(c.flujos))
		for _, f := range c.flujos {
			flujos = append(flujos, f)
		}
		c.flujos = map[uint32]*flujoWISP{}
		c.mu.Unlock()

		close(c.cerrado)
		_ = c.transporte.Cerrar()
		for _, f := range flujos {
			f.cerrarCon(err)
		}
	})
}

// topeBytes es un contador de bytes con límite. Se comparte entre las colas para
// acotar el total que el cliente retiene en memoria.
type topeBytes struct {
	mu        sync.Mutex
	usado     int // bytes pendientes de lectura
	reservado int // capacidad de los arrays todavía vivos
	trozos    int
	limite    int
}

func nuevoTopeBytes(limite int) *topeBytes {
	return &topeBytes{limite: limite}
}

// reservar suma si el bloque cabe; si no cabe no toca el contador.
func (t *topeBytes) reservar(n, asignados int) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if asignados > t.limite-t.reservado || t.trozos >= topeTrozosGlobalWISP {
		return false
	}
	t.usado += n
	t.reservado += asignados
	t.trozos++
	return true
}

func (t *topeBytes) liberar(leidos, asignados, trozos int) {
	t.mu.Lock()
	t.usado -= leidos
	t.reservado -= asignados
	t.trozos -= trozos
	t.mu.Unlock()
}

func (t *topeBytes) enUso() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.usado
}

func (t *topeBytes) capacidad() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.limite
}

// colaBytes es una cola con cota de bytes y aviso de un solo hueco. El bucle de
// lectura del cliente nunca se bloquea al entregar datos a un flujo, aunque su
// lector vaya lento: si se bloqueara, tampoco podría repartir los CONTINUE de los
// otros flujos y todo el multiplexado se detendría. A cambio, la cola está
// acotada por flujo y en conjunto, y cuando el tope se agota el flujo se cierra
// con un CLOSE en vez de crecer.
type trozoColaWISP struct {
	datos     []byte
	asignados int
}

// La cola cerrada y abandonada puede desaparecer sin un Close local. Su
// cleanup debe conservar solo la contabilidad, nunca el array ni la cola.
// Las operaciones explícitas siguen siendo deterministas y el GC es una
// red de seguridad (no se promete que el cleanup corra inmediatamente).
type reservaColaCerrada struct {
	mu                       sync.Mutex
	cleanup                  runtime.Cleanup
	global                   *topeBytes
	usado, reservado, trozos int
}

func (r *reservaColaCerrada) fijar(usado, reservado, trozos int) {
	r.mu.Lock()
	r.usado, r.reservado, r.trozos = usado, reservado, trozos
	r.mu.Unlock()
}
func (r *reservaColaCerrada) liberar() {
	r.mu.Lock()
	r.global.liberar(r.usado, r.reservado, r.trozos)
	r.usado, r.reservado, r.trozos = 0, 0, 0
	r.mu.Unlock()
}

type colaBytes struct {
	mu     sync.Mutex
	trozos []trozoColaWISP
	// Capacidad del array de descriptores cuando nació. cap(trozos)
	// disminuye al avanzar la cabeza, pero el backing sigue vivo.
	capTrozos int
	usado     int
	reservado int

	topeFlujo      int
	topeGlobal     *topeBytes
	reservaCerrada *reservaColaCerrada

	errCierre error
	cerrada   chan struct{}
	aviso     chan struct{}
}

func nuevaColaBytes(topeFlujo int, topeGlobal *topeBytes) *colaBytes {
	return &colaBytes{
		topeFlujo:  topeFlujo,
		topeGlobal: topeGlobal,
		cerrada:    make(chan struct{}),
		aviso:      make(chan struct{}, 1),
	}
}

// poner encola una copia del bloque. Comprueba el tamaño antes de copiar, de
// modo que rechazar N bytes no cuesta N bytes de heap. Devuelve
// ErrColaDesbordada sin crecer la cola si no cabe; sobre una cola ya cerrada
// descarta el bloque en silencio, como hacía la versión sin tope.
func (q *colaBytes) poner(b []byte) error {
	return q.ponerConPropiedad(b, 0)
}

// asignados > 0 indica que el transporte cede el array entero, incluyendo
// cabecera y capacidad no visible en b. Si no cabe, probar la copia exacta
// conserva el límite de bytes; nunca se cuenta solo una subslice.
func (q *colaBytes) ponerConPropiedad(b []byte, asignados int) error {
	n := len(b)
	if n == 0 {
		return nil
	}

	q.mu.Lock()
	select {
	case <-q.cerrada:
		q.mu.Unlock()
		return nil
	default:
	}
	if n > q.topeFlujo-q.reservado || len(q.trozos) >= topeTrozosFlujoWISP {
		desborde := q.reservado + n
		enCola := q.reservado
		tope := q.topeFlujo
		q.mu.Unlock()
		return fmt.Errorf("%w: %d bytes pedidos con %d ya en cola y %d de tope",
			ErrColaDesbordada, desborde, enCola, tope)
	}
	propio := asignados >= n && asignados <= q.topeFlujo-q.reservado
	if !propio {
		asignados = n
	}
	reservado := q.topeGlobal == nil || q.topeGlobal.reservar(n, asignados)
	if !reservado && propio && asignados > n {
		// El array original no cabe en la cota global, pero puede caber
		// la carga sola. No se conserva la cabecera en ese caso.
		propio, asignados = false, n
		reservado = q.topeGlobal.reservar(n, asignados)
	}
	if !reservado {
		usado := q.topeGlobal.enUso()
		capacidad := q.topeGlobal.capacidad()
		q.mu.Unlock()
		return fmt.Errorf("%w: %d bytes pedidos con %d en todos los flujos y %d de tope global",
			ErrColaDesbordada, usado+n, usado, capacidad)
	}
	// Solo aquí, con el hueco ya reservado, se admite o copia. Se hace bajo `q.mu`
	// para que nadie vea bytes contados que aún no están en la cola; el máximo
	// que puede copiarse de una vez es el tope del flujo.
	q.usado += n
	q.reservado += asignados
	if !propio {
		copia := make([]byte, n)
		copy(copia, b)
		b = copia
	}
	crece := len(q.trozos) == cap(q.trozos)
	q.trozos = append(q.trozos, trozoColaWISP{datos: b, asignados: asignados})
	if crece {
		q.capTrozos = cap(q.trozos)
	}
	q.mu.Unlock()
	q.despertar()
	return nil
}

func (q *colaBytes) despertar() {
	select {
	case q.aviso <- struct{}{}:
	default:
	}
}

// leer copia lo que haya en la cabeza de la cola. Devuelve (0, nil) si está
// vacía y abierta, y el motivo del cierre si está vacía y cerrada. Si `b` es
// menor que el trozo, el resto se queda en la cola sin copiarse: un Read de un
// byte sobre un DATA grande no duplica la memoria, y la contabilidad baja solo
// por lo entregado.
func (q *colaBytes) leer(b []byte) (int, error) {
	q.mu.Lock()
	defer func() {
		q.mu.Unlock()
		runtime.KeepAlive(q)
	}()
	if len(q.trozos) == 0 {
		select {
		case <-q.cerrada:
			return 0, q.errorCierreEnCaja()
		default:
			return 0, nil
		}
	}
	trozo := &q.trozos[0]
	n := copy(b, trozo.datos)
	q.usado -= n
	asignados, trozos := 0, 0
	if n == len(trozo.datos) {
		// La memoria solo se libera cuando sale el array entero.
		asignados, trozos = trozo.asignados, 1
		q.reservado -= asignados
		q.trozos[0] = trozoColaWISP{}
		q.trozos = q.trozos[1:]
		q.compactarMetadatos()
	} else {
		trozo.datos = trozo.datos[n:]
	}
	if q.topeGlobal != nil {
		q.topeGlobal.liberar(n, asignados, trozos)
	}
	q.actualizarReservaCerrada()
	return n, nil
}

// compactarMetadatos se llama con q.mu tomado después de retirar un
// descriptor. Una cola casi vacía no debe retener el array de miles de
// trozos de una ráfaga anterior. No copiar la carga ni modificar reservas.
// Compactar solo al caer a un cuarto de capacidad y dejar holgura evita
// reasignar repetidamente las colas pequeñas o las descargas continuas.
func (q *colaBytes) compactarMetadatos() {
	n := len(q.trozos)
	if n == 0 {
		q.trozos = nil
		q.capTrozos = 0
	} else if q.capTrozos >= 128 && n <= q.capTrozos/4 {
		trozos := make([]trozoColaWISP, n, n*2)
		copy(trozos, q.trozos)
		q.trozos = trozos
		q.capTrozos = cap(trozos)
	}
}

// errorCierreEnCaja lee el motivo con la cola ya bloqueada.
func (q *colaBytes) errorCierreEnCaja() error {
	if q.errCierre != nil {
		return q.errCierre
	}
	return net.ErrClosed
}

func (q *colaBytes) cerrar(err error) {
	q.mu.Lock()
	select {
	case <-q.cerrada:
		q.mu.Unlock()
		return
	default:
	}
	q.errCierre = err
	close(q.cerrada)
	// Los bytes pendientes siguen vivos en memoria hasta que el lector los
	// consuma o los suelte: siguen contando en el tope global. Devolverlos aquí
	// declararía libre memoria que aún está retenida (sonda del auditor: 278.528
	// B vivos con el global a 0). La liberación real la hacen leer y soltar.
	// Si el propietario desaparece sin Close, el cleanup libera únicamente
	// lo que quedó contabilizado cuando la cola deja de ser alcanzable.
	if q.topeGlobal != nil && q.reservado > 0 {
		r := &reservaColaCerrada{global: q.topeGlobal, usado: q.usado, reservado: q.reservado, trozos: len(q.trozos)}
		q.reservaCerrada = r
		r.cleanup = runtime.AddCleanup(q, (*reservaColaCerrada).liberar, r)
	}
	q.mu.Unlock()
	q.despertar()
	runtime.KeepAlive(q)
}

// Solo bajo q.mu. Después de cerrar no pueden añadirse más trozos; el token
// refleja lo que queda sin devolver, evitando un doble descuento al recoger.
func (q *colaBytes) actualizarReservaCerrada() {
	if r := q.reservaCerrada; r != nil {
		r.fijar(q.usado, q.reservado, len(q.trozos))
		// El lector normal no necesita conservar ni invocar el cleanup
		// tras drenar o cerrar explícitamente. La cola aún es alcanzable.
		if q.reservado == 0 {
			r.cleanup.Stop()
			q.reservaCerrada = nil
		}
	}
}

// soltar descarta los trozos pendientes y devuelve su hueco al tope global. Se
// usa cuando el flujo se abandona sin drenar (por ejemplo, un Close propio).
func (q *colaBytes) soltar() {
	q.mu.Lock()
	if q.topeGlobal != nil {
		q.topeGlobal.liberar(q.usado, q.reservado, len(q.trozos))
	}
	q.trozos = nil
	q.capTrozos = 0
	q.usado = 0
	q.reservado = 0
	q.actualizarReservaCerrada()
	q.mu.Unlock()
	runtime.KeepAlive(q)
}

// flujoWISP es un stream concreto y cumple net.Conn.
type flujoWISP struct {
	cliente *ClienteWISP
	id      uint32
	host    string
	puerto  uint16

	cola      *colaBytes
	lecturaMu sync.Mutex
	plazos    *plazosWISP

	mu                sync.Mutex
	credito           int64
	generacionCredito uint64
	avisoCredito      chan struct{}
	cerradoFlag       bool
	errCierre         error

	cerrada chan struct{}
}

func nuevoFlujoWISP(c *ClienteWISP, id uint32, host string, puerto uint16, credito uint32) *flujoWISP {
	creditoInicial := int64(credito)
	if creditoInicial > creditoMaximoWISP {
		creditoInicial = creditoMaximoWISP
	}
	return &flujoWISP{
		cliente:      c,
		id:           id,
		host:         host,
		puerto:       puerto,
		cola:         nuevaColaBytes(c.topeFlujo, c.topeGlobal),
		credito:      creditoInicial,
		avisoCredito: make(chan struct{}),
		plazos:       nuevoPlazosWISP(),
		cerrada:      make(chan struct{}),
	}
}

// Read entrega los bytes que manda el relay por este flujo.
func (f *flujoWISP) Read(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	f.lecturaMu.Lock()
	defer f.lecturaMu.Unlock()
	for {
		hasta, _ := f.plazos.instantanea(true)
		if !hasta.IsZero() && !time.Now().Before(hasta) {
			return 0, os.ErrDeadlineExceeded
		}
		n, err := f.cola.leer(b)
		if n > 0 || err != nil {
			return n, err
		}
		if err := f.esperarBloqueo(true, f.cola.aviso, f.cola.cerrada); err != nil {
			return 0, err
		}
	}
}

// Write manda los bytes como paquetes DATA, respetando el crédito que anuncia el
// relay. Cada paquete consume una unidad de `bufferRemaining`.
func (f *flujoWISP) Write(b []byte) (int, error) {
	if err := f.comprobarAbierta(); err != nil {
		return 0, err
	}
	total := 0
	for len(b) > 0 {
		n := len(b)
		if n > tamMaxDatosWISP {
			n = tamMaxDatosWISP
		}
		generacion, err := f.tomarCredito()
		if err != nil {
			return total, err
		}
		sinEnviar, err := f.cliente.enviarConPlazo(f, b[:n], generacion)
		if err != nil {
			if sinEnviar && errors.Is(err, errCreditoWISPRenovado) {
				// CONTINUE sustituyó la ventana. No devolver el crédito
				// viejo ni retener la puerta global mientras se espera
				// una reserva de la generación nueva.
				continue
			}
			if sinEnviar {
				f.devolverCredito(generacion)
			} else {
				// Una entrega ambigua no permite recuperar crédito ni
				// reintentar datos en el mismo TCP virtual.
				if f.cerrarCon(err) {
					f.cliente.avisarSinBloquear(paqueteClose(f.id, motivoCierreGenerico))
				}
			}
			return total, err
		}
		total += n
		b = b[n:]
	}
	return total, nil
}

// tomarCredito espera a que el relay anuncie capacidad y consume una unidad.
func (f *flujoWISP) tomarCredito() (uint64, error) {
	for {
		hasta, _ := f.plazos.instantanea(false)
		if !hasta.IsZero() && !time.Now().Before(hasta) {
			return 0, os.ErrDeadlineExceeded
		}
		f.mu.Lock()
		if f.cerradoFlag {
			err := f.errCierre
			f.mu.Unlock()
			if err != nil {
				return 0, err
			}
			return 0, net.ErrClosed
		}
		if f.credito > 0 {
			f.credito--
			generacion := f.generacionCredito
			f.mu.Unlock()
			return generacion, nil
		}
		// Capturar la generación del aviso bajo el mismo mutex que el
		// crédito: cerrar el canal despierta a todos, sin perder señales.
		aviso := f.avisoCredito
		f.mu.Unlock()
		if err := f.esperarBloqueo(false, aviso, f.cerrada); err != nil {
			return 0, err
		}
	}
}

// comprobarReservaCredito verifica la generación justo antes de
// entregar DATA, también durante el drenaje del WebSocket. Una trama
// ya entregada al transporte no es reversible.
func (f *flujoWISP) comprobarReservaCredito(generacion uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cerradoFlag {
		if f.errCierre != nil {
			return f.errCierre
		}
		return net.ErrClosed
	}
	if f.generacionCredito != generacion {
		return errCreditoWISPRenovado
	}
	return nil
}

// Devolver solo si la ventana absoluta sigue siendo la misma. Un CONTINUE
// intermedio ya cuenta capacidad del servidor y no debe sobreconcederse.
func (f *flujoWISP) devolverCredito(generacion uint64) {
	f.mu.Lock()
	if !f.cerradoFlag && f.generacionCredito == generacion && f.credito < creditoMaximoWISP {
		f.credito++
		f.despertarCredito()
	}
	f.mu.Unlock()
}

// despertarCredito se llama con mu tomado. La renovación absoluta o una
// devolución puede habilitar varias escrituras; un canal de un solo hueco
// dejaba a las demás dormidas pese a que aún quedaba crédito.
func (f *flujoWISP) despertarCredito() {
	close(f.avisoCredito)
	f.avisoCredito = make(chan struct{})
}

// esperarBloqueo suelta la gorutina hasta que haya algo que revisar: un aviso de
// la cola o del crédito, el cierre o un cambio de plazo. Sin el canal de plazo,
// un SetReadDeadline sobre una lectura ya bloqueada no la despertaría, que es
// justo lo que exige net.Conn. La espera que cubre es la del crédito (y la de
// la cola); el navegador vuelve a comprobar el cierre y plazo durante el
// drenaje. Una llamada que ya entregó bytes a send no es reversible.
func (f *flujoWISP) esperarBloqueo(lectura bool, aviso, cierre <-chan struct{}) error {
	hasta, cambioPlazo := f.plazos.instantanea(lectura)
	if !hasta.IsZero() {
		restante := time.Until(hasta)
		if restante <= 0 {
			return os.ErrDeadlineExceeded
		}
		temporizador := time.NewTimer(restante)
		defer temporizador.Stop()
		select {
		case <-aviso:
			return nil
		case <-cierre:
			return nil
		case <-cambioPlazo:
			return nil
		case <-temporizador.C:
			return os.ErrDeadlineExceeded
		}
	}
	select {
	case <-aviso:
		return nil
	case <-cierre:
		return nil
	case <-cambioPlazo:
		return nil
	}
}

// fijarCredito aplica el `bufferRemaining` absoluto que anuncia un CONTINUE,
// acotado a creditoMaximoWISP: un relay que anuncia 0xFFFFFFFF no puede
// autorizar 64 GiB de envío.
func (f *flujoWISP) fijarCredito(restantes int64) {
	if restantes < 0 {
		restantes = 0
	}
	if restantes > creditoMaximoWISP {
		restantes = creditoMaximoWISP
	}
	f.mu.Lock()
	if !f.cerradoFlag {
		f.generacionCredito++
		f.credito = restantes
		f.despertarCredito()
	}
	f.mu.Unlock()
}

func (f *flujoWISP) cerrarCon(err error) bool {
	f.mu.Lock()
	if f.cerradoFlag {
		f.mu.Unlock()
		return false
	}
	f.cerradoFlag = true
	f.errCierre = err
	close(f.cerrada)
	f.mu.Unlock()

	f.cola.cerrar(err)
	f.cliente.olvidar(f.id)
	return true
}

// comprobarAbierta devuelve el motivo del cierre sin esperar crédito. Así un
// Write vacío sobre un flujo cerrado también falla, como en un net.Conn normal.
func (f *flujoWISP) comprobarAbierta() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cerradoFlag {
		if f.errCierre != nil {
			return f.errCierre
		}
		return net.ErrClosed
	}
	return nil
}

// Close manda el CLOSE voluntario (0x02) y da por terminado el flujo.
func (f *flujoWISP) Close() error {
	primero := f.cerrarCon(net.ErrClosed)
	// Siempre abandonar lo pendiente, incluso si el relay ya cerró. Cerrar
	// la cola antes de soltarla impide reponerla si se competía con DATA.
	f.cola.cerrar(net.ErrClosed)
	f.cola.soltar()
	if primero {
		f.cliente.avisarSinBloquear(paqueteClose(f.id, motivoCierreVoluntario))
	}
	return nil
}

func (f *flujoWISP) LocalAddr() net.Addr {
	return direccionWISP("wisp:cliente")
}

func (f *flujoWISP) RemoteAddr() net.Addr {
	return direccionWISP(net.JoinHostPort(f.host, fmt.Sprintf("%d", f.puerto)))
}

func (f *flujoWISP) SetDeadline(t time.Time) error {
	f.plazos.fijarTodo(t)
	return nil
}

func (f *flujoWISP) SetReadDeadline(t time.Time) error {
	f.plazos.fijarLectura(t)
	return nil
}

func (f *flujoWISP) SetWriteDeadline(t time.Time) error {
	f.plazos.fijarEscritura(t)
	return nil
}

// plazosWISP guarda los plazos de lectura y escritura de un flujo. Cada uno
// tiene un canal que se cierra y se reemplaza al fijar el plazo: el cierre
// despierta a quien estuviera esperando con el valor viejo y el nuevo canal deja
// al siguiente esperador con el valor fresco. Es lo que hace que un
// `SetReadDeadline` interrumpa la lectura pendiente, como en un net.Conn.
type plazosWISP struct {
	mu             sync.Mutex
	lectura        time.Time
	escritura      time.Time
	avisoLectura   chan struct{}
	avisoEscritura chan struct{}
}

func nuevoPlazosWISP() *plazosWISP {
	return &plazosWISP{
		avisoLectura:   make(chan struct{}),
		avisoEscritura: make(chan struct{}),
	}
}

// instantanea devuelve el plazo y el canal que avisa de su próximo cambio.
func (p *plazosWISP) instantanea(lectura bool) (time.Time, <-chan struct{}) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if lectura {
		return p.lectura, p.avisoLectura
	}
	return p.escritura, p.avisoEscritura
}

func (p *plazosWISP) fijarTodo(t time.Time) {
	p.mu.Lock()
	p.lectura = t
	p.escritura = t
	close(p.avisoLectura)
	p.avisoLectura = make(chan struct{})
	close(p.avisoEscritura)
	p.avisoEscritura = make(chan struct{})
	p.mu.Unlock()
}

func (p *plazosWISP) fijarLectura(t time.Time) {
	p.mu.Lock()
	p.lectura = t
	close(p.avisoLectura)
	p.avisoLectura = make(chan struct{})
	p.mu.Unlock()
}

func (p *plazosWISP) fijarEscritura(t time.Time) {
	p.mu.Lock()
	p.escritura = t
	close(p.avisoEscritura)
	p.avisoEscritura = make(chan struct{})
	p.mu.Unlock()
}
