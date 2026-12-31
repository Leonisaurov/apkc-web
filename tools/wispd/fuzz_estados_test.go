package main

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// Secuencias adversarias acotadas sobre el relay real. La red de destino está
// inyectada y es exclusivamente net.Pipe: el corpus nunca sale del proceso.
func FuzzEstadosRelay(f *testing.F) {
	f.Add([]byte{1, 0x21, 0x31, 0x41})
	f.Add([]byte{1, 1, 0x21, 0x41, 1, 0x21, 0x41})
	f.Add([]byte{0, 0x20, 0x30, 0x40, 0x50})
	f.Add([]byte{1, 2, 0x31, 0x22, 0x21, 0x42, 0x41})
	f.Fuzz(func(t *testing.T, seq []byte) {
		if len(seq) > 32 {
			seq = seq[:32]
		}
		a, _ := nuevaAllowlist(false, nil, nil)
		srv := nuevoServidor(a, 4, 8)
		srv.destinos = politicaPrueba
		srv.resolver = func(context.Context, string) ([]net.IPAddr, error) {
			return []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}, nil
		}
		srv.dialer = func(context.Context, string, string) (net.Conn, error) {
			relay, eco := net.Pipe()
			go func() { defer eco.Close(); _, _ = io.Copy(eco, eco) }()
			return relay, nil
		}
		site := httptest.NewServer(srv)
		defer site.Close()
		ws, _, err := (&websocket.Dialer{HandshakeTimeout: time.Second}).Dial(urlWS(site.URL)+"/wisp/", http.Header{"Origin": {origenProduccion}})
		if err != nil {
			t.Fatal(err)
		}
		defer ws.Close()
		_ = ws.SetReadDeadline(time.Now().Add(2 * time.Second))
		_ = ws.SetWriteDeadline(time.Now().Add(2 * time.Second))
		_, primer, err := ws.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		p, _, err := decodificarPaquete(primer)
		if err != nil || p.tipo != tipoContinue || p.streamID != 0 {
			t.Fatalf("CONTINUE inicial ausente")
		}
		lector := make(chan struct{})
		go func() {
			defer close(lector)
			for {
				if _, _, e := ws.ReadMessage(); e != nil {
					return
				}
			}
		}()
		for _, v := range seq {
			id := uint32(v&0x0f) % 6
			op := v >> 4
			var pkt []byte
			switch op % 7 {
			case 0:
				pkt = codificarPaquete(tipoConnect, id, append([]byte{tipoFlujoTCP, 0xbb, 1}, []byte("127.0.0.1")...))
			case 1:
				pkt = codificarPaquete(tipoConnect, id, []byte{0xff})
			case 2:
				pkt = codificarPaquete(tipoData, id, []byte{v, 0, 1, 2})
			case 3:
				credito := make([]byte, 4)
				binary.LittleEndian.PutUint32(credito, uint32(v&1))
				pkt = codificarPaquete(tipoContinue, id, credito)
			case 4:
				pkt = codificarPaquete(tipoClose, id, []byte{motivoCierreVoluntario})
			case 5:
				pkt = codificarPaquete(0xff, id, nil)
			case 6:
				pkt = codificarPaquete(tipoData, id, nil)
			}
			if err = ws.WriteMessage(websocket.BinaryMessage, pkt); err != nil {
				break
			}
		}
		_ = ws.Close()
		<-lector
		esperarCondicion(t, func() bool {
			m := srv.resumen()
			return m.SesionesActivas == 0 && m.FlujosAdmitidos == m.FlujosTerminados && m.EntradaBytes == 0 && m.SalidaPaquetes == 0
		})
	})
}
