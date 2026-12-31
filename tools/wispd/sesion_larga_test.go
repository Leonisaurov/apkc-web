package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// Prueba de tiempo real, no reduce los plazos de producción para pasar verde.
// Dos sesiones simultáneas: una responde ping y conserva el flujo tras más de
// plazoInactividad; la otra ignora ping y debe perder la sesión.
func TestSesionLargaLatidosYExpiracion(t *testing.T) {
	if os.Getenv("APKC_WISP_SESION_LARGA") != "1" {
		t.Skip("opt-in: dura más de dos minutos")
	}
	host, port := ecoTCP(t)
	a, _ := nuevaAllowlist(false, nil, nil)
	srv := nuevoServidor(a, 64, 8)
	srv.destinos = politicaPrueba
	site := httptest.NewServer(srv)
	defer site.Close()
	viva := abrirCliente(t, site.URL, origenProduccion)
	viva.leer()
	viva.connect(1, tipoFlujoTCP, host, port)
	viva.enviar(tipoData, 1, []byte("antes"))
	comprobarDatos(t, viva, []byte("antes"))
	muerta := abrirCliente(t, site.URL, origenProduccion)
	muerta.leer()
	var pings atomic.Uint64
	viva.ws.SetPingHandler(func(s string) error {
		pings.Add(1)
		return viva.ws.WriteControl(websocket.PongMessage, []byte(s), time.Now().Add(plazoPong))
	})
	muerta.ws.SetPingHandler(func(string) error { return nil })
	comienzo := time.Now()
	_ = viva.ws.SetReadDeadline(comienzo.Add(plazoInactividad + plazoPing))
	_ = muerta.ws.SetReadDeadline(comienzo.Add(plazoInactividad + plazoPing))
	type resultado struct {
		msg    []byte
		err    error
		tiempo time.Duration
	}
	leer := func(c *clientePrueba, ch chan<- resultado) {
		_, msg, e := c.ws.ReadMessage()
		ch <- resultado{msg, e, time.Since(comienzo)}
	}
	resultadoViva, resultadoMuerta := make(chan resultado, 1), make(chan resultado, 1)
	go leer(viva, resultadoViva)
	go leer(muerta, resultadoMuerta)
	select {
	case r := <-resultadoMuerta:
		if r.err == nil || r.tiempo < plazoInactividad-3*time.Second || r.tiempo > plazoInactividad+10*time.Second {
			t.Fatalf("expiración inválida: %v %s", r.err, r.tiempo)
		}
		t.Logf("cliente sin pong cerrado tras %s", r.tiempo)
	case <-time.After(plazoInactividad + 10*time.Second):
		t.Fatal("cliente sin pong no expiró")
	}
	// La sesión viva cruza el mismo umbral de 120 s gracias a sus pong.
	if esperar := comienzo.Add(plazoInactividad + 5*time.Second).Sub(time.Now()); esperar > 0 {
		time.Sleep(esperar)
	}
	viva.enviar(tipoData, 1, []byte("despues"))
	select {
	case r := <-resultadoViva:
		if r.err != nil {
			t.Fatalf("sesión viva terminó: %v", r.err)
		}
		p, _, e := decodificarPaquete(r.msg)
		if e != nil || p.tipo != tipoData || p.streamID != 1 || !bytes.Equal(p.carga, []byte("despues")) {
			t.Fatalf("flujo no conservado")
		}
		if pings.Load() < 3 {
			t.Fatalf("faltan pings: %d", pings.Load())
		}
		t.Logf("sesión viva tras %s: %d pings/pongs, mismo flujo", r.tiempo, pings.Load())
	case <-time.After(5 * time.Second):
		t.Fatal("sin eco tras latidos")
	}
	_ = viva.ws.Close()
	esperarCondicion(t, func() bool {
		m := srv.resumen()
		return m.SesionesActivas == 0 && m.FlujosTerminados == 1 && m.EntradaBytes == 0 && m.SalidaPaquetes == 0
	})
}
