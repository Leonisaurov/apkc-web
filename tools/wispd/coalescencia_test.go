package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestCotaPaquetesCoalescidosRelay(t *testing.T) {
	for _, tc := range []struct {
		n       int
		aceptar bool
	}{{4096, true}, {4097, false}} {
		nombre := "limite"
		if !tc.aceptar {
			nombre = "exceso"
		}
		t.Run(nombre, func(t *testing.T) {
			host, port := ecoTCP(t)
			a, _ := nuevaAllowlist(false, nil, nil)
			srv := nuevoServidor(a, 64, 8)
			srv.destinos = politicaPrueba
			site := httptest.NewServer(srv)
			defer site.Close()
			ws, _, err := websocket.DefaultDialer.Dial(urlWS(site.URL)+"/wisp/", http.Header{"Origin": {origenProduccion}})
			if err != nil {
				t.Fatal(err)
			}
			defer ws.Close()
			_ = ws.SetReadDeadline(time.Now().Add(2 * time.Second))
			if _, _, err := ws.ReadMessage(); err != nil {
				t.Fatal(err)
			}
			// Controles válidos de flujos no existentes, CONNECT al final:
			// el exceso debe rechazarse antes de reservar DNS/TCP o flujos.
			msg := bytes.Repeat(codificarPaquete(tipoClose, 99, []byte{motivoCierreVoluntario}), tc.n-1)
			msg = append(msg, codificarPaquete(tipoConnect, 1, append([]byte{tipoFlujoTCP, byte(port), byte(port >> 8)}, []byte(host)...))...)
			if err := ws.WriteMessage(websocket.BinaryMessage, msg); err != nil {
				t.Fatal(err)
			}
			if tc.aceptar {
				if err := ws.WriteMessage(websocket.BinaryMessage, codificarPaquete(tipoData, 1, []byte("eco"))); err != nil {
					t.Fatal(err)
				}
				_, buf, err := ws.ReadMessage()
				if err != nil {
					t.Fatal(err)
				}
				p, _, err := decodificarPaquete(buf)
				if err != nil || p.tipo != tipoData || p.streamID != 1 || !bytes.Equal(p.carga, []byte("eco")) {
					t.Fatalf("eco válido rechazado: %+v %v", p, err)
				}
			} else {
				_, _, err := ws.ReadMessage()
				m := srv.resumen()
				if err == nil || m.MensajesInvalidos != 1 || m.FlujosAdmitidos != 0 {
					t.Fatalf("exceso procesado: lectura=%v métricas=%+v", err, m)
				}
			}
		})
	}
}

// Un CLOSE válido seguido de un tipo desconocido no debe aplicarse
// parcialmente: se termina la sesión por el mensaje inválido.
func TestRestoMalformadoNoAplicaCierreVoluntario(t *testing.T) {
	host, port := ecoTCP(t)
	a, _ := nuevaAllowlist(false, nil, nil)
	srv := nuevoServidor(a, 64, 8)
	srv.destinos = politicaPrueba
	site := httptest.NewServer(srv)
	defer site.Close()
	ws, _, err := websocket.DefaultDialer.Dial(urlWS(site.URL)+"/wisp/", http.Header{"Origin": {origenProduccion}})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	_ = ws.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, _, err := ws.ReadMessage(); err != nil {
		t.Fatal(err)
	}
	if err := ws.WriteMessage(websocket.BinaryMessage, codificarPaquete(tipoConnect, 1, append([]byte{tipoFlujoTCP, byte(port), byte(port >> 8)}, []byte(host)...))); err != nil {
		t.Fatal(err)
	}
	if err := ws.WriteMessage(websocket.BinaryMessage, codificarPaquete(tipoData, 1, []byte("eco"))); err != nil {
		t.Fatal(err)
	}
	_, buf, err := ws.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	p, _, err := decodificarPaquete(buf)
	if err != nil || p.tipo != tipoData || p.streamID != 1 || !bytes.Equal(p.carga, []byte("eco")) {
		t.Fatalf("eco inválido: %+v %v", p, err)
	}
	msg := append(codificarPaquete(tipoClose, 1, []byte{motivoCierreVoluntario}), []byte{0xff, 0, 0, 0, 0}...)
	if err := ws.WriteMessage(websocket.BinaryMessage, msg); err != nil {
		t.Fatal(err)
	}
	// El servidor puede enviar respuestas de cierre dependiendo de su
	// estado, pero no debe registrar el CLOSE inválido como voluntario.
	for {
		if _, _, err := ws.ReadMessage(); err != nil {
			break
		}
	}
	esperarCondicion(t, func() bool { m := srv.resumen(); return m.SesionesActivas == 0 && m.FlujosTerminados == 1 })
	m := srv.resumen()
	if m.MensajesInvalidos != 1 || m.CierresVoluntarios != 0 || m.CierresRed != 1 {
		t.Fatalf("aplicación parcial: %+v", m)
	}
}
