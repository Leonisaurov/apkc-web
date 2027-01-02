package main

// Relay WISP v1 sobre un único WebSocket binario. Cada flujo se multiplexa por
// streamID y se atiende con dos goroutines: una lee del socket y encola DATA,
// otra saca los paquetes y los escribe en el WebSocket con un mutex compartido.
// Las cotas están pensadas para un VM con 956 MiB: la cola de cada flujo son 64
// paquetes de 16 KiB (1 MiB) y el global, 1024 paquetes (16 MiB).

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

const (
	maxConexiones      = 16
	maxRechazosUpgrade = 2
	cupoPorFlujo       = 64
	cupoGlobal         = (16 << 20) / tamMaxDatos
	cupoPrivadoSesion  = 8 // 128 KiB reservados para cada sesión admitida
	cupoCompartido     = cupoGlobal - maxConexiones*cupoPrivadoSesion
	topeEntradaGlobal  = 16 << 20
	topeEntradaPrivada = cupoPrivadoSesion * tamMaxDatos
	topeEntradaComun   = topeEntradaGlobal - maxConexiones*topeEntradaPrivada
	topeFlujosConexion = 128
	tamMaxMensaje      = (1 << 20) + 5
	tamMaxDatagrama    = 8 << 10

	plazoHandshake   = 5 * time.Second
	plazoRechazo     = time.Second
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
	tokens            chan struct{}
	compartidos       chan struct{}
	conexiones        chan struct{}
	rechazos          chan struct{}
	bytesEntrada      *atomic.Int64
	bytesEntradaComun *atomic.Int64
	metricas          *metricasRelay
}

func (s *servidor) lookupIP(ctx context.Context, host string) ([]net.IPAddr, error) {
	if s.resolver != nil {
		return s.resolver(ctx, host)
	}
	// DNS absoluto: no expandir el nombre autorizado por un sufijo local.
	if net.ParseIP(host) == nil {
		host = strings.TrimSuffix(host, ".") + "."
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
	credito = min(credito, cupoPorFlujo)
	maxFlujos = min(maxFlujos, topeFlujosConexion)
	return &servidor{
		allow:             a,
		destinos:          politicaProduccion,
		credito:           credito,
		maxFlujos:         maxFlujos,
		generalHabilitado: false,
		tokens:            make(chan struct{}, cupoGlobal),
		compartidos:       make(chan struct{}, cupoCompartido),
		conexiones:        make(chan struct{}, maxConexiones),
		rechazos:          make(chan struct{}, maxRechazosUpgrade),
		bytesEntrada:      &atomic.Int64{},
		bytesEntradaComun: &atomic.Int64{},
		metricas:          &metricasRelay{},
	}
}

func (s *servidor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Los dos endpoints son paths exactos: cualquier otra ruta, incluida una
	// variante sin la barra final, no existe. El general ni se registra cuando
	// el operador no lo activó.
	general := false
	if r.URL.RawQuery != "" || r.URL.ForceQuery {
		s.metricas.rutaDenegada.Add(1)
		http.NotFound(w, r)
		return
	}
	switch r.URL.EscapedPath() {
	case "/wisp/":
	case "/wisp-general/":
		if !s.generalHabilitado {
			s.metricas.rutaDenegada.Add(1)
			http.NotFound(w, r)
			return
		}
		general = true
	default:
		s.metricas.rutaDenegada.Add(1)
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
		s.metricas.origenDenegado.Add(1)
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
	// Reservar antes de Upgrade: el handshake también consume memoria y un
	// socket. Conservar CLOSE/49 para una pequeña vía de rechazo acotada;
	// si está ocupada, no crear otro WebSocket solo para denegarlo.
	rechazo := false
	select {
	case s.conexiones <- struct{}{}:
		defer func() { <-s.conexiones }()
	default:
		s.metricas.cupoSesionesDenegado.Add(1)
		select {
		case s.rechazos <- struct{}{}:
			rechazo = true
			defer func() { <-s.rechazos }()
		default:
			w.Header().Set("Retry-After", "1")
			http.Error(w, "relay ocupado", http.StatusServiceUnavailable)
			return
		}
	}
	up := websocket.Upgrader{
		HandshakeTimeout: plazoHandshake,
		ReadBufferSize:   tamMaxDatos,
		WriteBufferSize:  tamMaxDatos,
		CheckOrigin: func(req *http.Request) bool {
			return valido(req.Header.Get("Origin"))
		},
	}
	ws, err := up.Upgrade(w, r, nil)
	if err != nil {
		s.metricas.upgradeFallido.Add(1)
		return
	}
	if rechazo {
		defer ws.Close()
		limite := time.Now().Add(plazoRechazo)
		_ = ws.SetWriteDeadline(limite)
		if err := ws.WriteMessage(websocket.BinaryMessage,
			codificarPaquete(tipoClose, 0, []byte{motivoLimitado})); err != nil {
			return
		}
		// Un cierre TCP abrupto puede descartar el CLOSE WISP antes de que
		// el navegador despache open/message (observado en Firefox).
		// Completar el handshake RFC 6455, sin ampliar el presupuesto
		// temporal ni aceptar DATA/CONNECT de una sesión rechazada.
		if err := ws.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseTryAgainLater, "relay ocupado"), limite); err != nil {
			return
		}
		ws.SetReadLimit(128)
		_ = ws.SetReadDeadline(limite)
		_, _, _ = ws.NextReader()
		return
	}
	s.metricas.sesionesAdmitidas.Add(1)

	c := &conexion{
		srv:      srv,
		ws:       ws,
		done:     make(chan struct{}),
		flujos:   make(map[uint32]*flujo),
		privados: make(chan struct{}, cupoPrivadoSesion),
	}
	c.atender()
}

type conexion struct {
	srv            *servidor
	ws             *websocket.Conn
	done           chan struct{}
	privados       chan struct{} // parte del cupo global exclusiva de esta sesión
	entradaPrivada atomic.Int64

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
	id         uint32
	tipo       byte
	conn       net.Conn
	salida     chan paqueteSalida
	entrada    chan paqueteEntrada
	redLista   chan struct{}
	cancelDial context.CancelFunc
	metricas   *metricasRelay
	done       chan struct{}

	// Credito en los dos sentidos, en paquetes. `creditoEntrada` lo anuncia este
	// relay al cliente; `creditoSalida` lo anuncia el cliente al relay. Hasta que
	// el cliente envie su primer CONTINUE de flujo se mantiene sin tope: los
	// clientes Wisp v1 de este repo no lo envian.
	mu                sync.Mutex
	cond              *sync.Cond
	creditoEntrada    uint32 // paquetes que el cliente aún puede enviar
	pendientesEntrada uint32 // incluidos los que se están escribiendo
	creditoSalida     int64  // ventana absoluta que aún permite entregar DATA
	pendientesSalida  int64  // reservas FIFO: productor, cola y escritor
	cerrado           bool   // aborto o cierre final; done se cierra una sola vez
	finLectura        bool   // EOF TCP: no se admite más DATA del cliente
	motivoCierre      byte
	avisarCierre      bool
}

func nuevoFlujo(id uint32, tipo byte) *flujo {
	f := &flujo{
		id:            id,
		tipo:          tipo,
		salida:        make(chan paqueteSalida, cupoPorFlujo),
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
	cancel := f.cancelDial
	close(f.done)
	f.cond.Broadcast()
	f.mu.Unlock()
	if cancel != nil {
		cancel()
	}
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

// recargarSalida aplica el valor absoluto de un CONTINUE del cliente. Cero
// pausa la salida hasta una renovación o un cierre.
func (f *flujo) recargarSalida(restantes uint32) {
	if f.tipo == tipoFlujoUDP {
		return
	}
	f.mu.Lock()
	f.creditoSalida = int64(restantes)
	f.mu.Unlock()
	f.cond.Broadcast()
}

// tomarSalida reserva un paquete pendiente, sin gastar la ventana
// hasta entregar DATA. No reservar tokens globales adicionales si
// los pendientes ya cubren el crédito actual.
func (f *flujo) tomarSalida() bool {
	if f.tipo == tipoFlujoUDP {
		return true
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for f.creditoSalida <= f.pendientesSalida && !f.cerrado {
		f.cond.Wait()
	}
	if f.cerrado {
		return false
	}
	f.pendientesSalida++
	return true
}

// Un CONTINUE absoluto también afecta a los DATA ya encolados que
// todavía no han llegado al WebSocket. El consumidor FIFO espera
// sin retener el mutex global de escritura.
func (f *flujo) esperarSalida() bool {
	if f.tipo == tipoFlujoUDP {
		return true
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for f.creditoSalida <= 0 && !f.cerrado {
		f.cond.Wait()
	}
	return !f.cerrado
}

// Revalidar y gastar el crédito del elemento FIFO justo antes de
// entregar DATA. El productor no puede adelantarse al escritor
// al renovar una ventana mientras queden reservas pendientes.
func (f *flujo) consumirReservaSalida() bool {
	if f.tipo == tipoFlujoUDP {
		return true
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cerrado || f.creditoSalida <= 0 {
		return false
	}
	f.creditoSalida--
	f.pendientesSalida--
	return true
}

// Una reserva abortada que no se entregó se descuenta de pendientes,
// sin gastar crédito ni devolver un crédito de otra ventana.
func (f *flujo) soltarReservaSalida() {
	if f.tipo == tipoFlujoUDP {
		return
	}
	f.mu.Lock()
	f.pendientesSalida--
	f.mu.Unlock()
	f.cond.Broadcast()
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
	// Reutilizar el búfer de la lectura WS; la cola de cada flujo copia su
	// carga antes de volver aquí. ReadMessage asignaba un buffer por trama.
	var buffer bytes.Buffer
	buffer.Grow(tamMaxDatos + cabeceraPaquete)
	for {
		tipoMensaje, lector, err := c.ws.NextReader()
		if err != nil {
			return
		}
		if tipoMensaje != websocket.BinaryMessage {
			c.srv.metricas.mensajesInvalidos.Add(1)
			return
		}
		buffer.Reset()
		if _, err := buffer.ReadFrom(lector); err != nil {
			if errors.Is(err, websocket.ErrReadLimit) {
				c.srv.metricas.mensajesInvalidos.Add(1)
			}
			return
		}
		if buffer.Len() == 0 {
			c.srv.metricas.mensajesInvalidos.Add(1)
			return
		}
		p, resto, err := decodificarPaquete(buffer.Bytes())
		if err != nil || validarRestoPaquetes(resto) != nil {
			c.srv.metricas.mensajesInvalidos.Add(1)
			return
		}
		c.actualizarPlazo()
		c.procesar(p)
		for len(resto) > 0 {
			// El mensaje es inmutable durante esta iteración y el resto
			// ya está validado; no se retiene al aplicar los paquetes.
			p, siguiente, _ := decodificarPaquete(resto)
			resto = siguiente
			c.procesar(p)
		}
		// Una trama grande no debe fijar la capacidad para toda la sesión.
		if buffer.Cap() > 4*tamMaxDatos {
			buffer = bytes.Buffer{}
			buffer.Grow(tamMaxDatos + cabeceraPaquete)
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
	select {
	case <-c.done:
		c.escribe.Unlock()
		return errors.New("wispd: conexion cerrada")
	default:
	}
	err := c.escribirMensaje(codificarPaquete(tipo, id, carga))
	c.escribe.Unlock()
	// El WebSocket no se puede reutilizar tras fallar una escritura. También
	// las respuestas de control generadas por el lector deben cancelar flujos.
	if err != nil {
		c.terminar()
	}
	return err
}

// escribirMensaje solo se llama con escribe tomado. Un cliente que deja de
// leer no puede retener indefinidamente el mutex ni los tokens de toda la sesión.
func (c *conexion) escribirMensaje(pkt []byte) error {
	if err := c.ws.SetWriteDeadline(time.Now().Add(plazoEscritura)); err != nil {
		c.srv.metricas.erroresEscrituraWS.Add(1)
		return err
	}
	if err := c.ws.WriteMessage(websocket.BinaryMessage, pkt); err != nil {
		c.srv.metricas.erroresEscrituraWS.Add(1)
		return err
	}
	if len(pkt) >= cabeceraPaquete && pkt[0] == tipoData {
		c.srv.metricas.bytesAwebsocket.Add(uint64(len(pkt) - cabeceraPaquete))
	}
	return nil
}

// recibirContinuo aplica el credito que el cliente concede al relay para enviar
// DATA en ese flujo. En UDP no hay contabilidad de buffers (spec v1.2).
func (c *conexion) recibirContinuo(id uint32, restantes uint32) {
	if id == 0 {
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
	c.mu.Lock()
	existente := c.flujos[id]
	c.mu.Unlock()
	if existente != nil {
		existente.cerrarRed(motivoCierreGenerico, true)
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
	if existente := c.flujos[id]; existente != nil {
		c.mu.Unlock()
		existente.cerrarRed(motivoCierreGenerico, true)
		return
	}
	c.conectos++
	f := nuevoFlujo(id, sol.tipoFlujo)
	f.creditoEntrada = c.srv.credito
	f.entrada = make(chan paqueteEntrada, c.srv.credito)
	f.redLista = make(chan struct{})
	ctx, cancel := context.WithTimeout(context.Background(), plazoDial)
	f.cancelDial = cancel
	f.metricas = c.srv.metricas
	c.flujos[id] = f
	c.srv.metricas.flujosAdmitidos.Add(1)
	c.mu.Unlock()

	// Reservar el flujo antes de iniciar DNS: DATA puede llegar enseguida.
	// Los tres trabajadores están contabilizados antes de volver a leer WS.
	c.escritores.Add(3)
	go func() {
		defer c.escritores.Done()
		c.escribirRed(f)
	}()
	go func() {
		defer c.escritores.Done()
		c.escribirColaEntrada(f)
	}()
	go func() {
		defer c.escritores.Done()
		c.conectarYLeer(f, ctx, cancel, sol)
	}()
}

func (c *conexion) conectarYLeer(f *flujo, ctx context.Context, cancel context.CancelFunc, sol solicitudConnect) {
	defer cancel()
	productor := false
	defer func() {
		if !productor {
			close(f.salida)
		}
	}()
	dirs, motivo := c.srv.resolverDestino(ctx, sol.host, sol.puerto, sol.tipoFlujo)
	if motivo != 0 {
		f.cerrarRed(motivo, true)
		return
	}
	red := "tcp"
	if sol.tipoFlujo == tipoFlujoUDP {
		red = "udp"
	}
	conn, err := c.srv.dialValidado(ctx, red, dirs)
	if err != nil || conn == nil {
		if err == nil {
			err = net.ErrClosed
		}
		f.cerrarRed(motivoDial(err), true)
		return
	}
	if !f.asignarRed(conn) {
		_ = conn.Close()
		return
	}
	close(f.redLista)
	cancel()
	productor = true
	c.leerRed(f)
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

// reservarEntrada acota la memoria de todos los DATA recibidos pendientes de
// escribir por TCP. Nunca espera en el lector multiplexado del WebSocket.
func (s *servidor) reservarEntrada(n int) bool {
	for {
		actual := s.bytesEntrada.Load()
		if int64(n) > topeEntradaGlobal-actual {
			return false
		}
		if s.bytesEntrada.CompareAndSwap(actual, actual+int64(n)) {
			maxObservado(&s.metricas.picoEntradaBytes, uint64(actual+int64(n)))
			return true
		}
	}
}

// Ambas cuotas son partes del mismo presupuesto global. Cada DATA puede
// ocupar la parte privada libre y el resto común; se retiene la división
// exacta hasta que el socket escribe o se descarta el paquete.
type paqueteEntrada struct {
	datos []byte
	comun int64
}

func (c *conexion) reservarEntrada(n int) (int64, bool) {
	var privada int64
	for {
		actual := c.entradaPrivada.Load()
		privada = min(int64(n), topeEntradaPrivada-actual)
		if c.entradaPrivada.CompareAndSwap(actual, actual+privada) {
			break
		}
	}
	comun := int64(n) - privada
	for {
		actual := c.srv.bytesEntradaComun.Load()
		if comun > topeEntradaComun-actual {
			c.entradaPrivada.Add(-privada)
			return 0, false
		}
		if c.srv.bytesEntradaComun.CompareAndSwap(actual, actual+comun) {
			break
		}
	}
	if !c.srv.reservarEntrada(n) {
		c.srv.bytesEntradaComun.Add(-comun)
		c.entradaPrivada.Add(-privada)
		return 0, false
	}
	return comun, true
}
func (c *conexion) liberarEntrada(p paqueteEntrada) {
	n := int64(len(p.datos))
	c.srv.bytesEntrada.Add(-n)
	c.srv.bytesEntradaComun.Add(-p.comun)
	c.entradaPrivada.Add(-(n - p.comun))
}

func (c *conexion) datosAlSocket(id uint32, datos []byte) {
	c.mu.Lock()
	f := c.flujos[id]
	c.mu.Unlock()
	if f == nil {
		_ = c.escribirPaquete(tipoClose, id, []byte{motivoCierreGenerico})
		return
	}
	f.mu.Lock()
	if f.cerrado || f.finLectura {
		f.mu.Unlock()
		return
	}
	if f.tipo == tipoFlujoUDP && len(datos) > tamMaxDatagrama {
		f.mu.Unlock()
		f.cerrarRed(motivoInfoInvalida, true)
		return
	}
	if (f.tipo == tipoFlujoTCP && f.creditoEntrada == 0) || len(f.entrada) == cap(f.entrada) {
		f.mu.Unlock()
		f.cerrarRed(motivoLimitado, true)
		return
	}
	comun, ok := c.reservarEntrada(len(datos))
	if !ok {
		f.mu.Unlock()
		f.cerrarRed(motivoLimitado, true)
		return
	}
	if f.tipo == tipoFlujoTCP {
		f.creditoEntrada--
	}
	f.pendientesEntrada++
	// Copiar solo la carga: no retener el mensaje WS con otros paquetes.
	f.entrada <- paqueteEntrada{datos: append([]byte(nil), datos...), comun: comun}
	f.mu.Unlock()
}

// Cada flujo tiene su propio escritor FIFO, incluso antes de terminar DNS.
// En cierre, ya no se admiten productores y se libera cada reserva pendiente.
func (c *conexion) escribirColaEntrada(f *flujo) {
	defer func() {
		for {
			select {
			case datos := <-f.entrada:
				c.liberarEntrada(datos)
			default:
				return
			}
		}
	}()
	select {
	case <-f.redLista:
	case <-f.done:
		return
	}
	for {
		select {
		case <-f.done:
			return
		case datos := <-f.entrada:
			c.escribirEntrada(f, datos.datos)
			c.liberarEntrada(datos)
			f.mu.Lock()
			f.pendientesEntrada--
			f.mu.Unlock()
			c.renovarSiDrenado(f)
		}
	}
}

func (c *conexion) escribirEntrada(f *flujo, datos []byte) {
	if !f.admiteEntrada() {
		return
	}
	if err := escribirSocket(f.conn, f.tipo, datos); err != nil {
		motivo := motivoErrorRed
		if e, ok := err.(net.Error); ok && e.Timeout() {
			motivo = motivoTransferenciaAgotada
		}
		f.cerrarRed(motivo, true)
		return
	}
	c.srv.metricas.bytesAred.Add(uint64(len(datos)))
}

// No renovar una ventana mientras queden DATA concedidos pero aún no
// recibidos: un CONTINUE absoluto podría sobrecontar los que estaban en vuelo.
// Cuando se recibe y drena la ventana completa se concede una nueva.
func (c *conexion) renovarSiDrenado(f *flujo) {
	if f.tipo != tipoFlujoTCP {
		return
	}
	f.mu.Lock()
	candidato := !f.cerrado && !f.finLectura && f.creditoEntrada == 0 && f.pendientesEntrada == 0
	f.mu.Unlock()
	if !candidato {
		return
	}
	c.escribe.Lock()
	f.mu.Lock()
	renovar := !f.cerrado && !f.finLectura && f.creditoEntrada == 0 && f.pendientesEntrada == 0
	if renovar {
		f.creditoEntrada = c.srv.credito
	}
	f.mu.Unlock()
	var err error
	if renovar {
		credito := make([]byte, 4)
		binary.LittleEndian.PutUint32(credito, c.srv.credito)
		select {
		case <-c.done:
		default:
			err = c.escribirMensaje(codificarPaquete(tipoContinue, f.id, credito))
		}
	}
	c.escribe.Unlock()
	if err != nil {
		c.terminar()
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
		// Un byte de guarda distingue un datagrama de exactamente la cota
		// de otro que Read truncaría silenciosamente al llenar el buffer.
		tam = tamMaxDatagrama + 1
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
			f.cerrarRed(motivoErrorRed, true)
			return
		}
		if f.tipo == tipoFlujoUDP && n > tamMaxDatagrama {
			// Misma política que al recibir DATA excesivo del cliente:
			// cerrar únicamente este flujo, sin entregar contenido parcial.
			f.cerrarRed(motivoInfoInvalida, true)
			return
		}
		if (n > 0 || f.tipo == tipoFlujoUDP && err == nil) && !c.colaDatos(f, buf[:n]) {
			return
		}
		if eof {
			return
		}
	}
}

func (c *conexion) colaDatos(f *flujo, datos []byte) bool {
	// Un datagrama UDP de longitud cero sigue siendo un mensaje DATA.
	// leerRed ya descartó los que exceden tamMaxDatagrama (<= tamMaxDatos).
	for len(datos) > 0 || f.tipo == tipoFlujoUDP {
		n := min(len(datos), tamMaxDatos)
		// Esperar crédito antes de reservar un paquete global. Un flujo
		// sin crédito no debe monopolizar memoria de los demás.
		if !f.tomarSalida() {
			return false
		}
		reserva, ok := c.tomar(f.done)
		if !ok {
			f.soltarReservaSalida()
			return false
		}
		pkt := paqueteSalida{datos: codificarPaquete(tipoData, f.id, datos[:n]), reserva: reserva}
		select {
		case f.salida <- pkt:
		case <-f.done:
			f.soltarReservaSalida()
			c.liberar(pkt.reserva)
			return false
		case <-c.done:
			f.soltarReservaSalida()
			c.liberar(pkt.reserva)
			return false
		}
		if f.tipo == tipoFlujoUDP {
			return true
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
		var err error
		consumida := false
		for f.esperarSalida() {
			// No esperar crédito con escribe tomado. Revalidar después
			// de adquirirlo: un CONTINUE pudo cambiar la ventana.
			c.escribe.Lock()
			listo := false
			select {
			case <-f.done:
				listo = true
			case <-c.done:
				listo = true
			default:
				if f.consumirReservaSalida() {
					consumida, listo = true, true
					err = c.escribirMensaje(pkt.datos)
				}
			}
			c.escribe.Unlock()
			if listo {
				break
			}
		}
		if !consumida {
			f.soltarReservaSalida()
		}
		c.liberar(pkt.reserva)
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
		if f.metricas != nil {
			f.metricas.cierre(motivo)
		}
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

// La reserva viaja con el paquete para liberar exactamente el cupo que
// adquirió. Cada sesión puede usar su parte privada o la bolsa compartida;
// la suma de todas las partes privadas y compartida no excede tokens.
type paqueteSalida struct {
	datos   []byte
	reserva chan struct{}
}

func (c *conexion) tomar(done <-chan struct{}) (chan struct{}, bool) {
	var reserva chan struct{}
	// Preferir el cupo privado para dejar la bolsa común a otros flujos.
	select {
	case c.privados <- struct{}{}:
		reserva = c.privados
	default:
		select {
		case c.privados <- struct{}{}:
			reserva = c.privados
		case c.srv.compartidos <- struct{}{}:
			reserva = c.srv.compartidos
		case <-done:
			return nil, false
		case <-c.done:
			return nil, false
		}
	}
	select {
	case c.srv.tokens <- struct{}{}:
		maxObservado(&c.srv.metricas.picoSalidaPaquetes, uint64(len(c.srv.tokens)))
		return reserva, true
	case <-done:
	case <-c.done:
	}
	<-reserva
	return nil, false
}

func (c *conexion) liberar(reserva chan struct{}) {
	// Liberar el contador global antes de devolver el cupo privado/común.
	<-c.srv.tokens
	<-reserva
}
