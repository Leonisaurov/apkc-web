package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// Reproduce una entrega ambigua: el transporte acepta CONNECT, el relay
// admite el flujo y puede devolver datos, pero Enviar finalmente falla.
type transporteWISPConnectAmbiguo struct {
	TransporteWISP
	entrado  chan uint32
	resolver chan error
	primero  atomic.Bool
}

func (t *transporteWISPConnectAmbiguo) Enviar(b []byte) error {
	if err := t.TransporteWISP.Enviar(b); err != nil {
		return err
	}
	if len(b) >= cabeceraWISP && b[0] == tipoWISPConnect && t.primero.CompareAndSwap(false, true) {
		t.entrado <- binary.LittleEndian.Uint32(b[1:5])
		return <-t.resolver
	}
	return nil
}

func TestWISPConnectAmbiguoLiberaFlujoYCola(t *testing.T) {
	for _, cierreRemoto := range []bool{false, true} {
		nombre := "relay-vivo"
		if cierreRemoto {
			nombre = "relay-cerrado"
		}
		t.Run(nombre, func(t *testing.T) {
			relay, extremo := nuevoRelayPrueba(t, 8, true, nil)
			tr := &transporteWISPConnectAmbiguo{TransporteWISP: extremo, entrado: make(chan uint32, 1), resolver: make(chan error, 1)}
			cliente := NuevoClienteWISP(tr)
			defer cliente.Cerrar()
			errAmbiguo := errors.New("CONNECT entregado, resultado ambiguo")
			defer func() {
				select {
				case tr.resolver <- errAmbiguo:
				default:
				}
			}()
			fin := make(chan error, 1)
			go func() {
				c, err := cliente.abrirTCPCrudo("primero.test", 80)
				if c != nil {
					_ = c.Close()
				}
				fin <- err
			}()
			var id uint32
			select {
			case id = <-tr.entrado:
			case <-time.After(time.Second):
				t.Fatal("CONNECT no llegó")
			}

			flujo := cliente.flujo(id)
			if flujo == nil {
				t.Fatal("CONNECT sin flujo local")
			}
			carga := bytes.Repeat([]byte{0x5a}, 64<<10)
			relay.enviar(paqueteData(id, carga))
			hasta := time.Now().Add(time.Second)
			for cliente.topeGlobal.enUso() != len(carga) && time.Now().Before(hasta) {
				time.Sleep(time.Millisecond)
			}
			if cliente.topeGlobal.enUso() != len(carga) {
				t.Fatalf("fixture sin datos: %d", cliente.topeGlobal.enUso())
			}
			if cierreRemoto {
				relay.enviar(paqueteClose(id, motivoCierreVoluntario))
				hasta = time.Now().Add(time.Second)
				for cliente.flujo(id) != nil && time.Now().Before(hasta) {
					time.Sleep(time.Millisecond)
				}
				if cliente.flujo(id) != nil {
					t.Fatal("fixture sin cierre remoto")
				}
			}
			tr.resolver <- errAmbiguo
			select {
			case err := <-fin:
				if !errors.Is(err, errAmbiguo) {
					t.Fatalf("error=%v", err)
				}
			case <-time.After(time.Second):
				t.Fatal("apertura no terminó")
			}
			// No queda net.Conn que pueda leer los datos o cerrar explícitamente.
			verificarPresupuestoConnect(t, cliente)
			runtime.KeepAlive(flujo)
			if cliente.flujo(id) != nil {
				t.Error("flujo fallido sigue registrado")
			}
			if !cierreRemoto {
				hasta = time.Now().Add(250 * time.Millisecond)
				for time.Now().Before(hasta) {
					if _, ok := relay.motivoCierre(id); ok {
						break
					}
					time.Sleep(time.Millisecond)
				}
				if motivo, ok := relay.motivoCierre(id); !ok || motivo != motivoCierreGenerico {
					t.Errorf("relay no recibió CLOSE/01: %x %v", motivo, ok)
				}
			}
			// Un envío sano posterior usa la misma sesión, sin repetir CONNECT.
			c, err := cliente.abrirTCPCrudo("segundo.test", 80)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			_ = c.SetDeadline(time.Now().Add(time.Second))
			if _, err = c.Write([]byte("sano")); err != nil {
				t.Fatal(err)
			}
			b := make([]byte, 4)
			if _, err = io.ReadFull(c, b); err != nil || string(b) != "sano" {
				t.Fatalf("eco sano: %q %v", b, err)
			}
		})
	}
}

func verificarPresupuestoConnect(t *testing.T, cliente *ClienteWISP) {
	t.Helper()
	g := cliente.topeGlobal
	g.mu.Lock()
	usado, reservado, trozos := g.usado, g.reservado, g.trozos
	g.mu.Unlock()
	if usado != 0 || reservado != 0 || trozos != 0 {
		t.Errorf("apertura fallida retuvo %d bytes sin propietario, %d reservados, %d trozos", usado, reservado, trozos)
	}
}
