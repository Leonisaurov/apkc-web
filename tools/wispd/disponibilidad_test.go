package main

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type respuestaHijackPrueba struct {
	*httptest.ResponseRecorder
	hijack func()
}

func (r *respuestaHijackPrueba) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	r.hijack()
	return nil, nil, errors.New("fallo de handshake de prueba")
}

func solicitudUpgradePrueba() *http.Request {
	r := httptest.NewRequest("GET", "http://relay.invalid/wisp/", nil)
	r.Header.Set("Origin", origenProduccion)
	r.Header.Set("Connection", "Upgrade")
	r.Header.Set("Upgrade", "websocket")
	r.Header.Set("Sec-WebSocket-Version", "13")
	r.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	return r
}

func TestCupoReservadoAntesDeUpgrade(t *testing.T) {
	allow, _ := nuevaAllowlist(false, nil, nil)
	s := nuevoServidor(allow, 64, 8)
	r := &respuestaHijackPrueba{ResponseRecorder: httptest.NewRecorder(), hijack: func() {
		if got := len(s.conexiones); got != 1 {
			t.Errorf("cupo antes del Upgrade = %d; se esperaba 1", got)
		}
	}}
	s.ServeHTTP(r, solicitudUpgradePrueba())
	if len(s.conexiones) != 0 || s.resumen().UpgradeFallido != 1 || s.resumen().SesionesAdmitidas != 0 {
		t.Fatalf("reserva no liberada tras fallo: %+v", s.resumen())
	}
}

func TestSobrecupoLimitaUpgradesDeRechazo(t *testing.T) {
	allow, _ := nuevaAllowlist(false, nil, nil)
	s := nuevoServidor(allow, 64, 8)
	for i := 0; i < maxConexiones; i++ {
		s.conexiones <- struct{}{}
	}
	entraron := make(chan struct{}, 2)
	liberar := make(chan struct{})
	var wg sync.WaitGroup
	var liberarUnaVez sync.Once
	terminar := func() { liberarUnaVez.Do(func() { close(liberar) }); wg.Wait() }
	defer terminar()
	// Dos rechazos WISP tradicionales pueden estar completando el handshake.
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := &respuestaHijackPrueba{ResponseRecorder: httptest.NewRecorder(), hijack: func() {
				entraron <- struct{}{}
				<-liberar
			}}
			s.ServeHTTP(r, solicitudUpgradePrueba())
		}()
	}
	esperarFin(t, entraron)
	esperarFin(t, entraron)
	hijack := false
	r := &respuestaHijackPrueba{ResponseRecorder: httptest.NewRecorder(), hijack: func() { hijack = true }}
	s.ServeHTTP(r, solicitudUpgradePrueba())
	if hijack || r.Code != http.StatusServiceUnavailable {
		t.Fatalf("tercer rechazo: hijack=%v HTTP=%d, se esperaba 503 sin Upgrade", hijack, r.Code)
	}
	if s.resumen().CupoSesionesDenegado != 3 {
		t.Fatalf("denegaciones: %+v", s.resumen())
	}
	terminar()
	// Los dos fallos de handshake deben devolver sus reservas de rechazo.
	hijack = false
	r = &respuestaHijackPrueba{ResponseRecorder: httptest.NewRecorder(), hijack: func() { hijack = true }}
	s.ServeHTTP(r, solicitudUpgradePrueba())
	if !hijack || len(s.conexiones) != maxConexiones || s.resumen().CupoSesionesDenegado != 4 {
		t.Fatalf("vía de rechazo no recuperada: hijack=%v métricas=%+v", hijack, s.resumen())
	}
	// Al liberarse un hueco normal se restaura inmediatamente el servicio.
	<-s.conexiones
	r = &respuestaHijackPrueba{ResponseRecorder: httptest.NewRecorder(), hijack: func() {
		if len(s.conexiones) != maxConexiones {
			t.Error("no reservó el cupo recuperado")
		}
	}}
	s.ServeHTTP(r, solicitudUpgradePrueba())
	if len(s.conexiones) != maxConexiones-1 || s.resumen().CupoSesionesDenegado != 4 {
		t.Fatalf("cupo normal no recuperado: %+v", s.resumen())
	}
}

func TestCierreRechazoAcotadoSinRespuesta(t *testing.T) {
	allow, _ := nuevaAllowlist(false, nil, nil)
	s := nuevoServidor(allow, 64, 8)
	for i := 0; i < maxConexiones; i++ {
		s.conexiones <- struct{}{}
	}
	h := httptest.NewServer(s)
	defer h.Close()
	cabeceras := http.Header{"Origin": []string{origenProduccion}}
	dialer := &websocket.Dialer{HandshakeTimeout: 2 * time.Second}
	dial := func() (*websocket.Conn, *http.Response, error) {
		return dialer.Dial(urlWS(h.URL)+"/wisp/", cabeceras)
	}
	for i := 0; i < maxRechazosUpgrade; i++ {
		ws, _, err := dial()
		if err != nil {
			t.Fatal(err)
		}
		defer ws.Close()
		_ = ws.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, raw, err := ws.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		p, _, err := decodificarPaquete(raw)
		if err != nil || p.tipo != tipoClose || p.streamID != 0 || len(p.carga) != 1 || p.carga[0] != motivoLimitado {
			t.Fatalf("rechazo inválido: %+v, %v", p, err)
		}
		// No leer el cierre WebSocket: simular pares que no contestan.
	}
	ws, resp, err := dial()
	if ws != nil {
		ws.Close()
	}
	if resp != nil {
		defer resp.Body.Close()
	}
	if err == nil || resp == nil || resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("rechazos pendientes excedieron el cupo: %v, %v", resp, err)
	}
	limite := time.Now().Add(plazoRechazo + time.Second)
	for len(s.rechazos) != 0 && time.Now().Before(limite) {
		time.Sleep(10 * time.Millisecond)
	}
	if len(s.rechazos) != 0 || s.resumen().FlujosAdmitidos != 0 {
		t.Fatalf("rechazo sin respuesta retuvo recursos: %d, %+v", len(s.rechazos), s.resumen())
	}
}

func TestControlFallidoCierraSesion(t *testing.T) {
	c, _ := relayDirecto(t)
	local, remoto := net.Pipe()
	defer remoto.Close()
	f := flujoDirecto(t, c, local)
	_ = c.ws.Close()
	if err := c.escribirPaquete(tipoClose, 99, []byte{motivoCierreGenerico}); err == nil {
		t.Fatal("escritura sobre WebSocket cerrado sin error")
	}
	select {
	case <-c.done:
	default:
		t.Fatal("fallo de escritura de control dejó la sesión viva")
	}
	esperarFin(t, f.done)
	_ = remoto.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	if _, err := remoto.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("socket del flujo no liberado: %v", err)
	}
}

func TestFallbackIPv4TrasIPv6Bloqueada(t *testing.T) {
	allow, _ := nuevaAllowlist(false, nil, nil)
	s := nuevoServidor(allow, 64, 8)
	s.resolver = func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("2606:4700:4700::1111")}, {IP: net.ParseIP("93.184.216.34")}}, nil
	}
	primera, cancelada := make(chan struct{}), make(chan struct{})
	s.dialer = func(ctx context.Context, red, dir string) (net.Conn, error) {
		switch dir {
		case "[2606:4700:4700::1111]:443":
			close(primera)
			<-ctx.Done()
			close(cancelada)
			return nil, ctx.Err()
		case "93.184.216.34:443":
			a, b := net.Pipe()
			go func() {
				defer b.Close()
				buf := make([]byte, 16)
				n, err := b.Read(buf)
				if err == nil {
					_, _ = b.Write(buf[:n])
				}
			}()
			return a, nil
		default:
			return nil, errors.New("dirección no validada")
		}
	}
	site := httptest.NewServer(s)
	defer site.Close()
	cl := abrirCliente(t, site.URL, origenProduccion)
	cl.leer()
	cl.connect(1, tipoFlujoTCP, "repo1.maven.org", 443)
	esperarFin(t, primera)
	cl.enviar(tipoData, 1, []byte("eco"))
	_ = cl.ws.SetReadDeadline(time.Now().Add(1500 * time.Millisecond))
	_, mensaje, err := cl.ws.ReadMessage()
	if err != nil {
		t.Fatalf("IPv6 bloqueada impidió llegar a IPv4: %v", err)
	}
	p, _, err := decodificarPaquete(mensaje)
	if err != nil || p.tipo != tipoData || p.streamID != 1 || string(p.carga) != "eco" {
		t.Fatalf("eco de respaldo: %+v %v", p, err)
	}
	esperarFin(t, cancelada)
}

// Los dos diales pueden conectar casi al mismo tiempo. El elegido debe
// seguir abierto y el otro debe quedar cerrado cuando retorna dialValidado.
func TestDialFamiliasSimultaneasCierraPerdedor(t *testing.T) {
	s := nuevoServidor(nil, 64, 8)
	dirs := []string{"[2606:4700:4700::1111]:443", "93.184.216.34:443"}
	primera, remota1 := net.Pipe()
	segunda, remota2 := net.Pipe()
	defer primera.Close()
	defer segunda.Close()
	defer remota1.Close()
	defer remota2.Close()
	ambas := make(chan struct{})
	var llegadas sync.WaitGroup
	llegadas.Add(2)
	go func() { llegadas.Wait(); close(ambas) }()
	s.dialer = func(ctx context.Context, _, dir string) (net.Conn, error) {
		llegadas.Done()
		select {
		case <-ambas:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		if dir == dirs[0] {
			return primera, nil
		}
		if dir == dirs[1] {
			return segunda, nil
		}
		return nil, errors.New("dirección no comprobada")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	conn, err := s.dialValidado(ctx, "tcp", dirs)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	remotaGanadora, remotaPerdedora := remota1, remota2
	if conn == segunda {
		remotaGanadora, remotaPerdedora = remota2, remota1
	} else if conn != primera {
		t.Fatal("ganador desconocido")
	}
	_ = remotaPerdedora.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	if _, err := remotaPerdedora.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("socket perdedor sin cierre: %v", err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	go func() { _, _ = remotaGanadora.Write([]byte{42}) }()
	b := make([]byte, 1)
	if _, err := io.ReadFull(conn, b); err != nil || b[0] != 42 {
		t.Fatalf("socket ganador no operativo: %v", err)
	}
}

func TestDialCancelacionRecogeAmbasFamilias(t *testing.T) {
	s := nuevoServidor(nil, 64, 8)
	dirs := []string{"[2606:4700:4700::1111]:443", "93.184.216.34:443"}
	entraron := make(chan struct{}, 2)
	salieron := make(chan struct{}, 2)
	s.dialer = func(ctx context.Context, _, _ string) (net.Conn, error) {
		entraron <- struct{}{}
		<-ctx.Done()
		salieron <- struct{}{}
		return nil, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	resultado := make(chan error, 1)
	go func() {
		conn, err := s.dialValidado(ctx, "tcp", dirs)
		if conn != nil {
			_ = conn.Close()
		}
		resultado <- err
	}()
	esperarFin(t, entraron)
	esperarFin(t, entraron)
	cancel()
	select {
	case err := <-resultado:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancelación no recogió diales")
	}
	if len(salieron) != 2 {
		t.Fatalf("diales aún activos: %d", 2-len(salieron))
	}
}

func TestDialMismaFamiliaRepartePlazo(t *testing.T) {
	s := nuevoServidor(nil, 64, 8)
	dirs := []string{"93.184.216.34:443", "93.184.216.35:443"}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	primera, segunda := time.Duration(0), time.Duration(0)
	s.dialer = func(ctx context.Context, _, dir string) (net.Conn, error) {
		fin, ok := ctx.Deadline()
		if !ok {
			return nil, errors.New("sin límite")
		}
		if dir == dirs[0] {
			primera = time.Until(fin)
			return nil, context.DeadlineExceeded
		}
		segunda = time.Until(fin)
		a, b := net.Pipe()
		_ = b.Close()
		return a, nil
	}
	conn, err := s.dialValidado(ctx, "tcp", dirs)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	if primera < 2*time.Second || primera > 3*time.Second || segunda < 4*time.Second || segunda > 5*time.Second {
		t.Fatalf("plazos de la serie: primero=%s segundo=%s", primera, segunda)
	}
}
