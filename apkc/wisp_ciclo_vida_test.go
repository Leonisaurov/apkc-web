package main

import (
	"bytes"
	"io"
	"runtime"
	"testing"
	"time"
	"weak"
)

func estadoReservaWISP(g *topeBytes) (int, int, int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.usado, g.reservado, g.trozos
}

func esperarReservaWISPRecogida(t *testing.T, g *topeBytes, p weak.Pointer[colaBytes]) {
	t.Helper()
	plazo := time.Now().Add(2 * time.Second)
	for {
		runtime.GC()
		u, r, n := estadoReservaWISP(g)
		if p.Value() == nil && u == 0 && r == 0 && n == 0 {
			return
		}
		if time.Now().After(plazo) {
			t.Fatalf("cola recogida=%t pero presupuesto pendiente: usados=%d reservados=%d trozos=%d", p.Value() == nil, u, r, n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// La aplicación abandona un flujo ya cerrado por el remoto sin llamar Close.
// La referencia débil demuestra que el array dejó de estar alcanzable,
// independientemente de las cifras del contador.
func abandonarFlujoWISPPrueba(t *testing.T, c *ClienteWISP, r *relayPrueba, datos []byte) weak.Pointer[colaBytes] {
	t.Helper()
	conn, e := c.abrirTCPCrudo("cola.test", 80)
	if e != nil {
		t.Fatal(e)
	}
	f := conn.(*flujoWISP)
	r.enviar(paqueteData(f.id, datos))
	r.enviar(paqueteClose(f.id, motivoCierreVoluntario))
	esperarColaCerrada(t, f.cola)
	// El remoto puede cerrar con bytes válidos pendientes. Conserva el
	// bloque mientras el lector sigue teniendo la referencia.
	n, e := conn.Read(make([]byte, 1))
	if n != 1 || e != nil {
		t.Fatal(n, e)
	}
	runtime.GC()
	usados, reservados, trozos := estadoReservaWISP(c.topeGlobal)
	if usados != len(datos)-1 || reservados != len(datos) || trozos != 1 {
		t.Fatalf("liberación prematura %d/%d/%d", usados, reservados, trozos)
	}
	p := weak.Make(f.cola)
	runtime.KeepAlive(f)
	return p
}

func TestWISPFlujoAbandonadoDevuelvePresupuesto(t *testing.T) {
	relay, extremo := nuevoRelayPrueba(t, 8, false, nil)
	c := NuevoClienteWISP(extremo)
	defer c.Cerrar()
	datos := bytes.Repeat([]byte{0x31}, 64<<10)
	c.topeGlobal = nuevoTopeBytes(len(datos))
	for i := 0; i < 3; i++ {
		p := abandonarFlujoWISPPrueba(t, c, relay, datos)
		esperarReservaWISPRecogida(t, c.topeGlobal, p)
	}
	conn, e := c.abrirTCPCrudo("cola.test", 80)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	f := conn.(*flujoWISP)
	relay.enviar(paqueteData(f.id, datos))
	relay.enviar(paqueteClose(f.id, motivoCierreVoluntario))
	esperarColaCerrada(t, f.cola)
	got, e := io.ReadAll(conn)
	if e != nil || !bytes.Equal(got, datos) {
		t.Fatalf("flujo nuevo: %d %v", len(got), e)
	}
	if u, r, n := estadoReservaWISP(c.topeGlobal); u != 0 || r != 0 || n != 0 {
		t.Fatalf("reserva final %d/%d/%d", u, r, n)
	}
}

// El cleanup recibe capacidad completa, incluida cabecera y bytes consumidos
// parcialmente; una cola alcanzable sigue reteniendo su propia reserva.
func TestWISPReservaAdoptadaAbandonada(t *testing.T) {
	g := nuevoTopeBytes(128)
	p := func() weak.Pointer[colaBytes] {
		q := nuevaColaBytes(128, g)
		b := make([]byte, 65, 128)
		if e := q.ponerConPropiedad(b[cabeceraWISP:], cap(b)); e != nil {
			t.Fatal(e)
		}
		q.cerrar(io.EOF)
		if n, e := q.leer(make([]byte, 59)); n != 59 || e != nil {
			t.Fatal(n, e)
		}
		if u, r, n := estadoReservaWISP(g); u != 1 || r != 128 || n != 1 {
			t.Fatalf("%d/%d/%d", u, r, n)
		}
		return weak.Make(q)
	}()
	esperarReservaWISPRecogida(t, g, p)
}

func TestWISPCleanupNoRestaDosVeces(t *testing.T) {
	for _, drenar := range []bool{false, true} {
		g := nuevoTopeBytes(256)
		p := func() weak.Pointer[colaBytes] {
			q := nuevaColaBytes(128, g)
			if e := q.poner(make([]byte, 128)); e != nil {
				t.Fatal(e)
			}
			q.cerrar(io.EOF)
			if drenar {
				if n, e := q.leer(make([]byte, 128)); n != 128 || e != nil {
					t.Fatal(n, e)
				}
			} else {
				q.soltar()
				q.soltar()
			}
			return weak.Make(q)
		}()
		retenida := nuevaColaBytes(128, g)
		if e := retenida.poner(make([]byte, 128)); e != nil {
			t.Fatal(e)
		}
		for i := 0; i < 5; i++ {
			runtime.GC()
			time.Sleep(10 * time.Millisecond)
		}
		if p.Value() != nil {
			t.Fatal("cola cerrada sigue alcanzable")
		}
		if u, r, n := estadoReservaWISP(g); u != 128 || r != 128 || n != 1 {
			t.Fatalf("doble descuento: %d/%d/%d", u, r, n)
		}
		retenida.soltar()
		if u, r, n := estadoReservaWISP(g); u != 0 || r != 0 || n != 0 {
			t.Fatalf("saldo final %d/%d/%d", u, r, n)
		}
		runtime.KeepAlive(retenida)
	}
}
