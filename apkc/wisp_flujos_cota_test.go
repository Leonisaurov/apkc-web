package main

import (
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

// El tope de bytes no cubre flujos vacíos: cada CONNECT pendiente retiene
// canales, plazos, cola y entrada de mapa aunque nunca reciba DATA.
func TestWISPFlujosActivosAcotados(t *testing.T) {
	relay, transporte := nuevoRelayPrueba(t, 64, true, nil)
	c := NuevoClienteWISP(transporte)
	defer c.Cerrar()
	const limite, intentos = 128, 256
	type resultado struct {
		conn net.Conn
		err  error
	}
	resultados := make(chan resultado, intentos)
	for i := 0; i < intentos; i++ {
		go func() {
			conn, err := c.abrirTCPCrudo("destino.test", 443)
			resultados <- resultado{conn, err}
		}()
	}
	var aceptados []*flujoWISP
	rechazados := 0
	for i := 0; i < intentos; i++ {
		select {
		case r := <-resultados:
			if r.err != nil {
				if !errors.Is(r.err, ErrFlujosWISPAgotados) || r.conn != nil {
					t.Fatalf("rechazo inesperado: conn=%v err=%v", r.conn, r.err)
				}
				rechazados++
			} else {
				aceptados = append(aceptados, r.conn.(*flujoWISP))
			}
		case <-time.After(3 * time.Second):
			t.Fatal("apertura concurrente no terminó")
		}
	}
	c.mu.Lock()
	vivos := len(c.flujos)
	c.mu.Unlock()
	if len(aceptados) != limite || rechazados != intentos-limite || vivos != limite {
		t.Fatalf("aceptados=%d rechazados=%d vivos=%d bytes=%d; máximo=%d", len(aceptados), rechazados, vivos, c.topeGlobal.enUso(), limite)
	}
	// El eco del hermano prueba que todos los CONNECT anteriores llegaron.
	f := aceptados[0]
	_ = f.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := f.Write([]byte("sano")); err != nil {
		t.Fatal(err)
	}
	var eco [4]byte
	if _, err := io.ReadFull(f, eco[:]); err != nil || string(eco[:]) != "sano" {
		t.Fatalf("hermano: %q err=%v", eco, err)
	}
	relay.mu.Lock()
	conectados := len(relay.flujos)
	relay.mu.Unlock()
	if conectados != limite {
		t.Fatalf("CONNECT vistos por relay=%d", conectados)
	}
	if c.topeGlobal.enUso() != 0 || c.Err() != nil {
		t.Fatalf("presupuesto o sesión alterados: %d, %v", c.topeGlobal.enUso(), c.Err())
	}

	// Es un límite simultáneo, no acumulativo: los cierres recuperan huecos.
	if err := aceptados[1].Close(); err != nil {
		t.Fatal(err)
	}
	esperarCierre(t, relay, aceptados[1].id)
	relay.enviar(paqueteClose(aceptados[2].id, motivoCierreVoluntario))
	limiteTiempo := time.Now().Add(2 * time.Second)
	for c.flujo(aceptados[2].id) != nil && time.Now().Before(limiteTiempo) {
		time.Sleep(time.Millisecond)
	}
	for i := 0; i < 2; i++ {
		nuevo, err := c.abrirTCPCrudo("destino.test", 443)
		if err != nil || nuevo == nil {
			t.Fatalf("hueco %d no recuperado: %v", i, err)
		}
	}
	c.mu.Lock()
	vivos = len(c.flujos)
	c.mu.Unlock()
	if vivos != limite {
		t.Fatalf("vivos tras recuperación=%d", vivos)
	}
}
