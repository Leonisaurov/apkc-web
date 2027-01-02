package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/websocket"
)

// Mide el viaje completo WS → TCP local → WS, no solo la codificación.
func BenchmarkRelayEcoTCP(b *testing.B) {
	for _, tam := range []int{64, 16 << 10} {
		b.Run(stringNombreTam(tam), func(b *testing.B) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				b.Fatal(err)
			}
			defer ln.Close()
			go func() {
				c, e := ln.Accept()
				if e == nil {
					defer c.Close()
					_, _ = io.Copy(c, c)
				}
			}()
			a, _ := nuevaAllowlist(false, nil, nil)
			srv := nuevoServidor(a, 64, 8)
			srv.destinos = politicaPrueba
			s := httptest.NewServer(srv)
			defer s.Close()
			header := http.Header{"Origin": []string{origenProduccion}}
			ws, _, err := websocket.DefaultDialer.Dial(urlWS(s.URL)+"/wisp/", header)
			if err != nil {
				b.Fatal(err)
			}
			defer ws.Close()
			_, inicial, err := ws.ReadMessage()
			if err != nil {
				b.Fatal(err)
			}
			control, _, err := decodificarPaquete(inicial)
			if err != nil || control.tipo != tipoContinue || control.streamID != 0 {
				b.Fatal("sin CONTINUE inicial")
			}
			credito := creditoDe(control)
			if credito == 0 {
				b.Fatal("crédito inicial cero")
			}
			p := make([]byte, 3+len("127.0.0.1"))
			p[0] = tipoFlujoTCP
			binary.LittleEndian.PutUint16(p[1:3], uint16(ln.Addr().(*net.TCPAddr).Port))
			copy(p[3:], "127.0.0.1")
			if err = ws.WriteMessage(websocket.BinaryMessage, codificarPaquete(tipoConnect, 1, p)); err != nil {
				b.Fatal(err)
			}
			datos := bytes.Repeat([]byte("x"), tam)
			trama := codificarPaquete(tipoData, 1, datos)
			b.SetBytes(int64(tam) * 2)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for credito == 0 {
					_, msg, e := ws.ReadMessage()
					if e != nil {
						b.Fatal(e)
					}
					q, _, e := decodificarPaquete(msg)
					if e != nil || q.tipo != tipoContinue || q.streamID != 1 {
						b.Fatalf("sin renovación válida: tipo=%x id=%d err=%v", q.tipo, q.streamID, e)
					}
					credito = creditoDe(q)
				}
				credito--
				if err := ws.WriteMessage(websocket.BinaryMessage, trama); err != nil {
					b.Fatal(err)
				}
				recibidos := 0
				for recibidos < tam {
					_, msg, err := ws.ReadMessage()
					if err != nil {
						b.Fatal(err)
					}
					q, _, err := decodificarPaquete(msg)
					if err != nil {
						b.Fatal(err)
					}
					if q.tipo == tipoContinue {
						if q.streamID != 1 {
							b.Fatal("CONTINUE para otro flujo")
						}
						credito = creditoDe(q)
						continue
					}
					if q.tipo != tipoData || q.streamID != 1 || recibidos+len(q.carga) > tam || !bytes.Equal(q.carga, datos[recibidos:recibidos+len(q.carga)]) {
						b.Fatalf("eco incorrecto: tipo=%x id=%d bytes=%d anteriores=%d", q.tipo, q.streamID, len(q.carga), recibidos)
					}
					recibidos += len(q.carga)
				}
			}
		})
	}
}
func stringNombreTam(n int) string {
	if n == 64 {
		return "64B"
	}
	return "16KiB"
}

func FuzzDecodificarTramaWISP(f *testing.F) {
	for _, p := range [][]byte{nil, {0x03, 0, 0, 0, 0}, {0x04, 1, 0, 0, 0, 2}, {0x01, 1, 0, 0, 0, 1, 0xbb, 1, 'a'}, {0x02, 1, 0, 0, 0, 'x'}} {
		f.Add(p)
	}
	f.Fuzz(func(t *testing.T, m []byte) {
		// Comparar el nuevo preflight acotado contra el parser original
		// (sin efectos ni una reserva por paquete).
		_, resto, err := decodificarPaquete(m)
		var preflight error
		if err == nil {
			preflight = validarRestoPaquetes(resto)
		}
		n := 0
		for len(m) > 0 {
			p, r, e := decodificarPaquete(m)
			if e != nil {
				if n > 0 && preflight == nil {
					t.Fatal("preflight aceptó resto malformado")
				}
				return
			}
			n++
			if len(r) >= len(m) {
				t.Fatal("sin progreso")
			}
			if p.tipo == tipoConnect {
				_, _ = decodificarConnect(p.carga)
			}
			m = r
		}
		if n > 0 && (preflight == nil) != (n <= topePaquetesMensaje) {
			t.Fatalf("preflight n=%d err=%v", n, preflight)
		}
	})
}

// Corpus numérico pequeño: explorar el límite real sin que semillas de
// 24 KiB ralenticen la minimización del fuzz general de tramas.
func FuzzCotaCoalescidosRelay(f *testing.F) {
	f.Add(uint16(0), false)
	f.Add(uint16(topePaquetesMensaje-1), false)
	f.Add(uint16(topePaquetesMensaje), false)
	f.Add(uint16(topePaquetesMensaje-1), true)
	f.Fuzz(func(t *testing.T, cantidad uint16, malformado bool) {
		n := int(cantidad)%(topePaquetesMensaje+129) + 1
		msg := bytes.Repeat(codificarPaquete(tipoClose, 1, []byte{motivoCierreVoluntario}), n)
		if malformado {
			msg = append(msg, 0xff)
		}
		_, resto, err := decodificarPaquete(msg)
		if err != nil {
			t.Fatal(err)
		}
		err = validarRestoPaquetes(resto)
		if (err == nil) != (n <= topePaquetesMensaje && !malformado) {
			t.Fatalf("preflight n=%d resto malformado=%v err=%v", n, malformado, err)
		}
	})
}
