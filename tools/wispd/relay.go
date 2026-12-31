package main

// Relay WISP v1 sobre un único WebSocket binario. Cada flujo se multiplexa por
// streamID y se atiende con dos goroutines: una lee del socket y encola DATA,
// otra saca los paquetes y los escribe en el WebSocket con un mutex compartido.
// Las cotas están pensadas para un VM con 956 MiB: la cola de cada flujo son 64
// paquetes de 16 KiB (1 MiB) y el global, 1024 paquetes (16 MiB).

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

const (
	maxConexiones   = 16
	cupoPorFlujo    = 64
	cupoGlobal      = (16 << 20) / tamMaxDatos
	tamMaxMensaje   = (1 << 20) + 5
	tamMaxDatagrama = 8 << 10

	plazoInactividad = 120 * time.Second
	plazoPing        = 30 * time.Second
	plazoPong        = 5 * time.Second
	plazoDial        = 5 * time.Second
	plazoEscritura   = 15 * time.Second
)

type servidor struct {
	allow     *allowlist
	destinos  politicaDestinos
	credito   uint32
	maxFlujos int

	// El segundo endpoint no existe salvo que el operador lo active con
	// -destinos general. No comparte la allowlist ni la política del primero.
	generalHabilitado bool

	// Inyeccion de tests: nil en producción. No hay bandera que las active.
	resolver func(context.Context, string) ([]net.IPAddr, error)
	dialer   func(context.Context, string, string) (net.Conn, error)

	// Semaforos: se envia para tomar hueco y se recibe para liberarlo.
	tokens     chan struct{}
	conexiones chan struct{}
}

func (s *servidor) lookupIP(ctx context.Context, host string) ([]net.IPAddr, error) {
	if s.resolver != nil {
		return s.resolver(ctx, host)
	}
	return net.DefaultResolver.LookupIPAddr(ctx, host)
}

func (s *servidor) dial(ctx context.Context, red, dir string) (net.Conn, error) {
	if s.dialer != nil {
		return s.dialer(ctx, red, dir)
	}
	return (&net.Dialer{Timeout: plazoDial}).DialContext(ctx, red, dir)
}

func nuevoServidor(a *allowlist, credito uint32, maxFlujos int) *servidor {
	if credito == 0 {
		credito = 64
	}
	if maxFlujos < 1 {
		maxFlujos = 8
	}
	return &servidor{
		allow:             a,
		destinos:          politicaProduccion,
		credito:           credito,
		maxFlujos:         maxFlujos,
		generalHabilitado: false,
		tokens:            make(chan struct{}, cupoGlobal),
		conexiones:        make(chan struct{}, maxConexiones),
	}
}

func (s *servidor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Los dos endpoints son paths exactos: cualquier otra ruta, incluida una
	// variante sin la barra final, no existe. El general ni se registra cuando
	// el operador no lo activó.
	general := false
	switch r.URL.Path {
	case "/wisp/":
	case "/wisp-general/":
		if !s.generalHabilitado {
			http.NotFound(w, r)
			return
		}
		general = true
	default:
		http.NotFound(w, r)
		return
	}

	// Un Origin válido para Maven no autoriza el endpoint general. La misma
	// función se usa en el 403 previo y en CheckOrigin, para que un handshake
	// con cabeceras distintas no pueda colarse.
	valido := s.allow.permite
	if general {
		valido = s.allow.permiteGeneral
	}
	origenes := r.Header.Values("Origin")
	if len(origenes) != 1 || !valido(origenes[0]) {
		http.Error(w, "origen no autorizado", http.StatusForbidden)
		return
	}

	// Copia superficial: comparte semáforos y contadores, pero cambia la
	// política que resolverDestino consulta en esta conexión. Así el código
	// de resolución y dial queda intacto para los dos endpoints.
	srv := s
	if general {
		copia := *s
		copia.destinos = politicaGeneral
		srv = &copia
	}
	up := websocket.Upgrader{
		ReadBufferSize:  tamMaxDatos,
		WriteBufferSize: tamMaxDatos,
		CheckOrigin: func(req *http.Request) bool {
			return valido(req.Header.Get("Origin"))
		},
	}
	ws, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	select {
	case s.conexiones <- struct{}{}:
	default:
		_ = ws.SetWriteDeadline(time.Now().Add(plazoEscritura))
		_ = ws.WriteMessage(websocket.BinaryMessage,
			codificarPaquete(tipoClose, 0, []byte{motivoLimitado}))
		_ = ws.Close()
		return
	}
	defer func() { <-s.conexiones }()

	c := &conexion{
		srv:    srv,
		ws:     ws,
		done:   make(chan struct{}),
		flujos: make(map[uint32]*flujo),
	}
	c.atender()
}

type conexion struct {
	srv  *servidor
	ws   *websocket.Conn
	done chan struct{}

	mu         sync.Mutex
	flujos     map[uint32]*flujo
	escribe    sync.Mutex
	unaVez     sync.Once
	escritores sync.WaitGroup

	// conectos cuenta los CONNECT admitidos en toda la vida de la conexión. El
	// hueco de `flujos` se libera al cerrar cada flujo, pero la resolución DNS
	// ya se pagó: sin este tope, un cliente podría encadenar CONNECTs que fallan
	// al dialear y forzar una resolución por cada uno con maxFlujos=8.
	conectos uint32
}

type flujo struct {
	id     uint32
	tipo   byte
	conn   net.Conn
	salida chan []byte
	done   chan struct{}

	// Credito en los dos sentidos, en paquetes. `creditoEntrada` lo anuncia este
	// relay al cliente; `creditoSalida` lo anuncia el cliente al relay. Hasta que
	// el cliente envie su primer CONTINUE de flujo se mantiene sin tope: los
	// clientes Wisp v1 de este repo no lo envian.
	mu             sync.Mutex
	cond           *sync.Cond
	creditoEntrada uint32 // paquetes que el cliente aún puede enviar
	creditoSalida  int64  // paquetes que el relay aún puede enviar al cliente
	cerrado        bool   // aborto o cierre final; done se cierra una sola vez
	finLectura     bool   // EOF TCP: no se admite más DATA del cliente
	motivoCierre   byte
	avisarCierre   bool
}

func nuevoFlujo(id uint32, tipo byte) *flujo {
	f := &flujo{
		id:            id,
		tipo:          tipo,
		salida:        make(chan []byte, cupoPorFlujo),
		done:          make(chan struct{}),
		creditoSalida: math.MaxInt64,
	}
	f.cond = sync.NewCond(&f.mu)
	return f
}

// cerrarRed es la vía de aborto; el escritor también la usa al finalizar
// un EOF ya drenado. La primera causa gana. No consume la cola: el productor
// puede estar en mitad de un envío y es el único que puede cerrar salida.
func (f *flujo) cerrarRed(motivo byte, avisar bool) {
	f.mu.Lock()
	if f.cerrado {
		f.mu.Unlock()
		return
	}
	f.cerrado = true
	f.motivoCierre, f.avisarCierre = motivo, avisar
	conn := f.conn
	close(f.done)
	f.cond.Broadcast()
	f.mu.Unlock()
	if conn != nil {
		_ = conn.Close()
	}
}

// El dial puede terminar mientras otro flujo ya cierra el WebSocket.
func (f *flujo) asignarRed(conn net.Conn) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cerrado {
		return false
	}
	f.conn = conn
	return true
}

func (f *flujo) admiteEntrada() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.cerrado && !f.finLectura
}

func (f *flujo) marcarEOF() {
	f.mu.Lock()
	f.finLectura = true
	f.mu.Unlock()
}

// recargarSalida aplica el valor absoluto de un CONTINUE del cliente. Un valor
// 0 se descarta: conceder cero dejaría al relay esperando para siempre.
func (f *flujo) recargarSalida(restantes uint32) {
	if restantes == 0 || f.tipo == tipoFlujoUDP {
		return
	}
	f.mu.Lock()
	f.creditoSalida = int64(restantes)
	f.mu.Unlock()
	f.cond.Broadcast()
}

// tomarSalida reserva un paquete del credito que el cliente concedió. Si se
// agota, espera a un CONTINUE nuevo o al cierre del flujo.
func (f *flujo) tomarSalida() bool {
	if f.tipo == tipoFlujoUDP {
		return true
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for f.creditoSalida <= 0 && !f.cerrado {
		f.cond.Wait()
	}
	if f.cerrado || f.creditoSalida <= 0 {
		return false
	}
	f.creditoSalida--
	return true
}

// contabilizarEntrada descuenta un paquete recibido del cliente y avisa cuándo
// conviene renovar el credito. Nunca se anuncia 0: apkc/wisp.go:894-916 bloquea
// el Write del cliente si el credito llega a cero.
func (f *flujo) contabilizarEntrada(ventana uint32) bool {
	if f.tipo == tipoFlujoUDP {
		return false
	}
	f.mu.Lock()
	if f.creditoEntrada > 0 {
		f.creditoEntrada--
	}
	umbral := ventana / 4
	if umbral < 1 {
		umbral = 1
	}
	renovar := f.creditoEntrada <= umbral
	f.mu.Unlock()
	return renovar
}

func (f *flujo) renovarEntrada(ventana uint32) {
	if ventana == 0 {
		return
	}
	f.mu.Lock()
	f.creditoEntrada = ventana
	f.mu.Unlock()
}

func (c *conexion) atender() {
	defer func() {
		c.terminar()
		c.escritores.Wait()
	}()

	c.ws.SetReadLimit(tamMaxMensaje)
	c.actualizarPlazo()
	c.ws.SetPongHandler(func(string) error {
		c.actualizarPlazo()
		return nil
	})

	// CONTINUE inicial, antes de cualquier otra trama y con streamID=0.
	credito := make([]byte, 4)
	binary.LittleEndian.PutUint32(credito, c.srv.credito)
	if err := c.escribirPaquete(tipoContinue, 0, credito); err != nil {
		return
	}

	go c.latidos()
	for {
		tipoMensaje, mensaje, err := c.ws.ReadMessage()
		if err != nil || tipoMensaje != websocket.BinaryMessage || len(mensaje) == 0 {
			return
		}
		c.actualizarPlazo()
		for len(mensaje) > 0 {
			p, resto, err := decodificarPaquete(mensaje)
			if err != nil {
				return
			}
			mensaje = resto
			c.procesar(p)
		}
	}
}

func (c *conexion) actualizarPlazo() {
	_ = c.ws.SetReadDeadline(time.Now().Add(plazoInactividad))
}

// latidos envia ping cada 30 s; el pong del cliente renueva el plazo de lectura
// de 120 s. Sin trafico ni pong, ReadMessage expira y se cierra la conexion.
func (c *conexion) latidos() {
	ticker := time.NewTicker(plazoPing)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if err := c.ws.WriteControl(websocket.PingMessage, []byte("wispd"),
				time.Now().Add(plazoPong)); err != nil {
				c.terminar()
				return
			}
		case <-c.done:
			return
		}
	}
}

func (c *conexion) escribirPaquete(tipo byte, id uint32, carga []byte) error {
	select {
	case <-c.done:
		return errors.New("wispd: conexion cerrada")
	default:
	}
	c.escribe.Lock()
	defer c.escribe.Unlock()
	select {
	case <-c.done:
		return errors.New("wispd: conexion cerrada")
	default:
	}
	return c.escribirMensaje(codificarPaquete(tipo, id, carga))
}

// escribirMensaje solo se llama con escribe tomado. Un cliente que deja de
// leer no puede retener indefinidamente el mutex ni los tokens de toda la sesión.
func (c *conexion) escribirMensaje(pkt []byte) error {
	if err := c.ws.SetWriteDeadline(time.Now().Add(plazoEscritura)); err != nil {
		return err
	}
	return c.ws.WriteMessage(websocket.BinaryMessage, pkt)
}

// recibirContinuo aplica el credito que el cliente concede al relay para enviar
// DATA en ese flujo. En UDP no hay contabilidad de buffers (spec v1.2).
func (c *conexion) recibirContinuo(id uint32, restantes uint32) {
	if id == 0 || restantes == 0 {
		return
	}
	c.mu.Lock()
	f := c.flujos[id]
	c.mu.Unlock()
	if f == nil || f.tipo == tipoFlujoUDP {
		return
	}
	f.recargarSalida(restantes)
}

func (c *conexion) procesar(p paquete) {
	switch p.tipo {
	case tipoConnect:
		c.abrirFlujo(p.streamID, p.carga)
	case tipoData:
		c.datosAlSocket(p.streamID, p.carga)
	case tipoContinue:
		// El CONTINUE del cliente fija su credito de recepcion. El de streamID=0
		// no llegue: el inicial lo manda este relay.
		c.recibirContinuo(p.streamID, creditoDe(p))
	case tipoClose:
		motivo := motivoDe(p)
		if motivo >= 0x41 && motivo <= 0x49 {
			motivo = motivoCierreVoluntario
		}
		c.cerrarFlujo(p.streamID, motivo, true)
	}
}

func (c *conexion) abrirFlujo(id uint32, carga []byte) {
	if id == 0 {
		_ = c.escribirPaquete(tipoClose, id, []byte{motivoCierreGenerico})
		return
	}
	sol, err := decodificarConnect(carga)
	if err != nil {
		_ = c.escribirPaquete(tipoClose, id, []byte{motivoInfoInvalida})
		return
	}

	// Reserva el hueco ANTES de resolver. Cada resolución cuesta hasta plazoDial
	// (5 s) y un solo WebSocket podía provocar una por CONNECT aunque solo
	// cupieran 8 flujos. El contador de CONNECTs complementa al de flujos: un
	// flujo que se cierra enseguida (dial fallido) libera su hueco, pero no debe
	// devolver presupuesto para resolver de nuevo.
	c.mu.Lock()
	select {
	case <-c.done:
		c.mu.Unlock()
		return
	default:
	}
	if len(c.flujos) >= c.srv.maxFlujos || c.conectos >= uint32(c.srv.maxFlujos) {
		c.mu.Unlock()
		_ = c.escribirPaquete(tipoClose, id, []byte{motivoLimitado})
		return
	}
	if _, existe := c.flujos[id]; existe {
		c.mu.Unlock()
		_ = c.escribirPaquete(tipoClose, id, []byte{motivoCierreGenerico})
		return
	}
	c.conectos++
	f := nuevoFlujo(id, sol.tipoFlujo)
	f.creditoEntrada = c.srv.credito
	c.flujos[id] = f
	c.mu.Unlock()

	// Cada flujo admitido tiene exactamente un consumidor. Mientras no se
	// transfiera la producción a leerRed, abrirFlujo es dueño del cierre de
	// salida (incluidos errores de DNS/dial y cancelación concurrente).
	c.escritores.Add(1)
	go func() {
		defer c.escritores.Done()
		c.escribirRed(f)
	}()
	productor := false
	defer func() {
		if !productor {
			close(f.salida)
		}
	}()

	// La allowlist de destinos se aplica antes de resolver y antes de dialear.
	ctx, cancel := context.WithTimeout(context.Background(), plazoDial)
	defer cancel()
	dir, motivo := c.srv.resolverDestino(ctx, sol.host, sol.puerto, sol.tipoFlujo)
	if motivo != 0 {
		f.cerrarRed(motivo, true)
		return
	}

	red := "tcp"
	if sol.tipoFlujo == tipoFlujoUDP {
		red = "udp"
	}
	conn, errDial := c.srv.dial(ctx, red, dir)
	if errDial != nil {
		f.cerrarRed(motivoDial(errDial), true)
		return
	}
	if !f.asignarRed(conn) {
		_ = conn.Close()
		return
	}
	productor = true
	go c.leerRed(f)
}

// motivoDial traduce el fallo del socket a la tabla de motivos de Wisp v1.2.
func motivoDial(err error) byte {
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return motivoHostInalcanzable
	}
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		return motivoTiempoAgotado
	}
	if errors.Is(err, syscall.ECONNREFUSED) {
		return motivoConexionRechazada
	}
	return motivoErrorRed
}

func (c *conexion) datosAlSocket(id uint32, datos []byte) {
	c.mu.Lock()
	f := c.flujos[id]
	c.mu.Unlock()
	if f == nil {
		_ = c.escribirPaquete(tipoClose, id, []byte{motivoCierreGenerico})
		return
	}
	if !f.admiteEntrada() {
		return
	}
	if f.tipo == tipoFlujoUDP && len(datos) > tamMaxDatagrama {
		f.cerrarRed(motivoInfoInvalida, true)
		return
	}
	select {
	case <-f.done:
		return
	default:
	}
	select {
	case <-c.done:
		return
	default:
	}
	if err := escribirSocket(f.conn, f.tipo, datos); err != nil {
		motivo := motivoErrorRed
		if e, ok := err.(net.Error); ok && e.Timeout() {
			motivo = motivoTransferenciaAgotada
		}
		f.cerrarRed(motivo, true)
		return
	}
	// El cliente solo puede enviar lo que este CONTINUE le concedió. Antes de
	// agotarse se renueva el crédito, para que su Write nunca se bloquee en 0.
	if f.contabilizarEntrada(c.srv.credito) {
		f.renovarEntrada(c.srv.credito)
		credito := make([]byte, 4)
		binary.LittleEndian.PutUint32(credito, c.srv.credito)
		// No publicar CONTINUE después del CLOSE de este flujo.
		c.escribe.Lock()
		var err error
		if f.admiteEntrada() {
			select {
			case <-c.done:
			default:
				err = c.escribirMensaje(codificarPaquete(tipoContinue, id, credito))
			}
		}
		c.escribe.Unlock()
		if err != nil {
			c.terminar()
		}
	}
}

// escribirSocket comparte un plazo para toda la trama. TCP conserva los bytes
// de una escritura corta; UDP mantiene el límite del datagrama y no lo divide.
func escribirSocket(conn net.Conn, tipo byte, datos []byte) error {
	if err := conn.SetWriteDeadline(time.Now().Add(plazoEscritura)); err != nil {
		return err
	}
	if tipo == tipoFlujoUDP {
		n, err := conn.Write(datos)
		if err == nil && n != len(datos) {
			return io.ErrShortWrite
		}
		return err
	}
	for len(datos) > 0 {
		n, err := conn.Write(datos)
		if err != nil {
			return err
		}
		if n <= 0 || n > len(datos) {
			return io.ErrShortWrite
		}
		datos = datos[n:]
	}
	return nil
}

// leerRed bloquea la lectura del socket cuando la cola esta llena: es la
// contrapresion que mantiene las cotas de memoria sin descartar datos.
func (c *conexion) leerRed(f *flujo) {
	// Único productor tras el dial. El cierre de la cola significa que no
	// habrá más envíos, no que deban descartarse los DATA ya encolados.
	defer close(f.salida)
	tam := tamMaxDatos
	if f.tipo == tipoFlujoUDP {
		tam = tamMaxDatagrama
	}
	buf := make([]byte, tam)
	for {
		n, err := f.conn.Read(buf)
		eof := errors.Is(err, io.EOF) && f.tipo == tipoFlujoTCP
		if eof {
			// Incluso Read(n>0, EOF) deja los últimos bytes bajo control
			// del productor. No cerrar done: queda crédito/drenaje pendiente.
			f.marcarEOF()
		} else if err != nil {
			if !errors.Is(err, net.ErrClosed) {
				log.Printf("wispd: flujo %d: %v", f.id, err)
			}
			f.cerrarRed(motivoErrorRed, true)
			return
		}
		if n > 0 && !c.colaDatos(f, buf[:n]) {
			return
		}
		if eof {
			return
		}
	}
}

func (c *conexion) colaDatos(f *flujo, datos []byte) bool {
	for len(datos) > 0 {
		n := min(len(datos), tamMaxDatos)
		// Esperar crédito antes de reservar un paquete global. Un flujo
		// sin crédito no debe monopolizar memoria de los demás.
		if !f.tomarSalida() || !c.tomar(f.done) {
			return false
		}
		pkt := codificarPaquete(tipoData, f.id, datos[:n])
		select {
		case f.salida <- pkt:
		case <-f.done:
			c.liberar()
			return false
		case <-c.done:
			c.liberar()
			return false
		}
		datos = datos[n:]
	}
	return true
}

// El consumidor es el único dueño de cada token después de encolar. En
// aborto sigue leyendo hasta el final del productor, pero sin enviar DATA;
// por ello no queda ningún token huérfano aunque un envío compita con done.
func (c *conexion) escribirRed(f *flujo) {
	for pkt := range f.salida {
		// Si ya se abortó, no ocupar el mutex de otro flujo para descartar.
		select {
		case <-f.done:
			c.liberar()
			continue
		case <-c.done:
			c.liberar()
			continue
		default:
		}
		c.escribe.Lock()
		var err error
		select {
		case <-f.done:
		case <-c.done:
		default:
			err = c.escribirMensaje(pkt)
		}
		c.escribe.Unlock()
		c.liberar()
		if err != nil {
			c.terminar()
		}
	}

	// La cola está cerrada y vacía. Si no hubo aborto, es un EOF normal.
	// Serializar CLOSE con todos los DATA/CONTINUE, antes de liberar el ID.
	c.escribe.Lock()
	f.cerrarRed(motivoCierreVoluntario, true)
	f.mu.Lock()
	motivo, avisar := f.motivoCierre, f.avisarCierre
	f.mu.Unlock()
	var err error
	if avisar {
		select {
		case <-c.done:
		default:
			err = c.escribirMensaje(codificarPaquete(tipoClose, f.id, []byte{motivo}))
		}
	}
	c.mu.Lock()
	if c.flujos[f.id] == f {
		delete(c.flujos, f.id)
	}
	c.mu.Unlock()
	c.escribe.Unlock()
	if err != nil {
		c.terminar()
	}
}

func (c *conexion) cerrarFlujo(id uint32, motivo byte, avisar bool) {
	c.mu.Lock()
	f := c.flujos[id]
	c.mu.Unlock()
	if f != nil {
		f.cerrarRed(motivo, avisar)
	}
}

func (c *conexion) terminar() {
	c.unaVez.Do(func() {
		close(c.done)
		_ = c.ws.Close()
		c.mu.Lock()
		flujos := make([]*flujo, 0, len(c.flujos))
		for _, f := range c.flujos {
			flujos = append(flujos, f)
		}
		c.mu.Unlock()
		for _, f := range flujos {
			f.cerrarRed(motivoErrorRed, false)
		}
	})
}

func (c *conexion) tomar(done <-chan struct{}) bool {
	select {
	case c.srv.tokens <- struct{}{}:
		return true
	case <-done:
	case <-c.done:
	}
	return false
}

func (c *conexion) liberar() {
	// La reserva se adquiere una sola vez: antes de entregar a salida
	// pertenece al productor; después, al consumidor.
	<-c.srv.tokens
}
