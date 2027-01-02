//go:build js && wasm

package main

import (
	"errors"
	"net"
	"os"
	"syscall/js"
	"testing"
	"time"
)

// El constructor retorna antes de que AbrirWebSocketWISP instale los
// manejadores. No simular open hasta que el contrato del mock esté listo.
func abrirMockWISPUnaVezInstalado(ws js.Value) {
	hasta := time.Now().Add(time.Second)
	for time.Now().Before(hasta) {
		abrir := ws.Get("onopen")
		if abrir.Type() == js.TypeFunction && ws.Get("onerror").Type() == js.TypeFunction {
			abrir.Invoke()
			return
		}
		time.Sleep(time.Millisecond)
	}
}

func TestWISPTransporteConservaOrdenDeFallos(t *testing.T) {
	tr := &transporteWebSocket{cerrada: make(chan struct{}), aviso: make(chan struct{}, 1)}
	fallo := &errorFlujoWISP{flujo: 1, err: ErrColaDesbordada}
	tr.encolar([]byte("antes"))
	tr.entregarFallo(fallo)
	tr.encolar([]byte("despues"))
	b, e := tr.Recibir()
	if string(b) != "antes" || e != nil {
		t.Fatalf("primer mensaje=%q, %v", b, e)
	}
	b, e = tr.Recibir()
	if b != nil || !errors.Is(e, ErrColaDesbordada) {
		t.Fatalf("se alteró el orden del fallo: %q, %v", b, e)
	}
	b, e = tr.Recibir()
	if string(b) != "despues" || e != nil {
		t.Fatalf("último mensaje=%q, %v", b, e)
	}
}

func TestWISPTransporteAcotaColaPendiente(t *testing.T) {
	tr := &transporteWebSocket{cerrada: make(chan struct{}), aviso: make(chan struct{}, 1)}
	bloque := make([]byte, 16<<20)
	for i := 0; i < 5; i++ {
		tr.encolar(bloque)
	}
	select {
	case <-tr.cerrada:
		if !errors.Is(tr.error(), ErrColaDesbordada) {
			t.Fatalf("cierre inesperado: %v", tr.error())
		}
	default:
		t.Fatal("la cola general del transporte admite 80 MiB sin contrapresión")
	}
}

func TestWISPTransporteRetiraEventosAlCerrar(t *testing.T) {
	global := js.Global()
	original := global.Get("WebSocket")
	ws := global.Get("Object").New()
	cerrar := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	defer cerrar.Release()
	ws.Set("close", cerrar)
	fabrica := js.FuncOf(func(js.Value, []js.Value) any {
		go abrirMockWISPUnaVezInstalado(ws)
		return ws
	})
	global.Set("WebSocket", fabrica)
	defer func() { global.Set("WebSocket", original); fabrica.Release() }()
	cfg := NuevaConfigWISP()
	cfg.Habilitado = true
	cfg.Relay = RelaysWISP()[0]
	tr, e := AbrirWebSocketWISP(cfg)
	if e != nil {
		t.Fatal(e)
	}
	if e = tr.Cerrar(); e != nil {
		t.Fatal(e)
	}
	for _, nombre := range []string{"onopen", "onmessage", "onclose", "onerror"} {
		if !ws.Get(nombre).IsNull() {
			t.Fatalf("evento todavía conectado: %s", nombre)
		}
	}
}

func TestWISPTransporteDeadlineDinamicoDuranteDrenaje(t *testing.T) {
	for _, caso := range []string{"acortar", "extender", "cerrar"} {
		t.Run(caso, func(t *testing.T) {
			ws := js.Global().Get("Object").New()
			ws.Set("readyState", 1)
			pendiente := 0
			entro := make(chan struct{}, 1)
			getter := js.FuncOf(func(js.Value, []js.Value) any {
				if pendiente > 0 {
					select {
					case entro <- struct{}{}:
					default:
					}
				}
				return pendiente
			})
			datos := 0
			envio := js.FuncOf(func(_ js.Value, args []js.Value) any {
				if args[0].Index(0).Int() == int(tipoWISPData) {
					datos++
				}
				return nil
			})
			cierre := js.FuncOf(func(js.Value, []js.Value) any { return nil })
			defer getter.Release()
			defer envio.Release()
			defer cierre.Release()
			js.Global().Get("Object").Call("defineProperty", ws, "bufferedAmount", map[string]any{"get": getter})
			ws.Set("send", envio)
			ws.Set("close", cierre)
			tr := &transporteWebSocket{ws: ws, cerrada: make(chan struct{}), aviso: make(chan struct{}, 1)}
			c := NuevoClienteWISP(tr)
			defer c.Cerrar()
			tr.encolar(paqueteContinue(0, 1))
			f, e := c.abrirTCPCrudo("fixture.test", 80)
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			pendiente = umbralBufferWISP + 1
			if caso == "extender" {
				f.SetWriteDeadline(time.Now().Add(100 * time.Millisecond))
			}
			type resultado struct {
				n   int
				err error
			}
			fin := make(chan resultado, 1)
			go func() { n, e := f.Write([]byte("x")); fin <- resultado{n, e} }()
			select {
			case <-entro:
			case <-time.After(time.Second):
				t.Fatal("Write no entró al drenaje")
			}
			switch caso {
			case "acortar":
				f.SetWriteDeadline(time.Now().Add(30 * time.Millisecond))
			case "extender":
				f.SetWriteDeadline(time.Now().Add(time.Second))
				time.Sleep(150 * time.Millisecond)
				pendiente = 0
			case "cerrar":
				f.Close()
			}
			select {
			case r := <-fin:
				switch caso {
				case "acortar":
					if r.n != 0 || !errors.Is(r.err, os.ErrDeadlineExceeded) {
						t.Fatalf("plazo acortado: %+v", r)
					}
				case "extender":
					if r.n != 1 || r.err != nil || datos != 1 {
						t.Fatalf("plazo extendido: %+v, DATA=%d", r, datos)
					}
				case "cerrar":
					if r.n != 0 || !errors.Is(r.err, net.ErrClosed) || datos != 0 {
						t.Fatalf("cierre: %+v, DATA=%d", r, datos)
					}
				}
			case <-time.After(500 * time.Millisecond):
				pendiente = 0
				<-fin
				t.Fatal("Write ignoró el cambio durante bufferedAmount")
			}
			if caso == "acortar" {
				if datos != 0 {
					t.Fatal("se emitió DATA vencido")
				}
				pendiente = 0
				f.SetWriteDeadline(time.Time{})
				if n, e := f.Write([]byte("y")); n != 1 || e != nil || datos != 1 {
					t.Fatalf("crédito no recuperado: %d,%v, DATA=%d", n, e, datos)
				}
			}
		})
	}
}

func TestWISPTransporteClosePropioLiberaEventosPendientes(t *testing.T) {
	tr := &transporteWebSocket{cerrada: make(chan struct{}), aviso: make(chan struct{}, 1)}
	tr.encolar(make([]byte, 1<<20))
	tr.entregarFallo(&errorFlujoWISP{flujo: 1, err: ErrColaDesbordada})
	if err := tr.Cerrar(); err != nil {
		t.Fatal(err)
	}
	if tr.bytesCola != 0 || len(tr.cola) != 0 {
		t.Fatalf("Close propio retuvo %d B / %d eventos", tr.bytesCola, len(tr.cola))
	}
	if b, e := tr.Recibir(); b != nil || !errors.Is(e, net.ErrClosed) {
		t.Fatalf("tras Close: %d B, %v", len(b), e)
	}
}

// El mismo evento WebSocket puede traer control legítimo de otro flujo antes
// de DATA demasiado grande. El descarte de DATA no debe perder ese control.
func TestWISPTransporteGrandePreservaControlAnterior(t *testing.T) {
	global := js.Global()
	original := global.Get("WebSocket")
	ws := global.Get("Object").New()
	cerrar := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	defer cerrar.Release()
	ws.Set("close", cerrar)
	fabrica := js.FuncOf(func(js.Value, []js.Value) any {
		go abrirMockWISPUnaVezInstalado(ws)
		return ws
	})
	global.Set("WebSocket", fabrica)
	defer func() { global.Set("WebSocket", original); fabrica.Release() }()
	cfg := NuevaConfigWISP()
	cfg.Habilitado = true
	cfg.Relay = RelaysWISP()[0]
	tp, err := AbrirWebSocketWISP(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer tp.Cerrar()
	prefijo := append(paqueteContinue(7, 4), paqueteData(9, nil)...)
	arr := global.Get("Uint8Array").New(topeMensajeWISP + 1)
	js.CopyBytesToJS(arr, prefijo)
	evento := global.Get("Object").New()
	evento.Set("data", arr.Get("buffer"))
	ws.Get("onmessage").Invoke(evento)
	b, e := tp.Recibir()
	if e != nil || string(b) != string(paqueteContinue(7, 4)) {
		t.Fatalf("el CONTINUE anterior se perdió: %x, %v", b, e)
	}
	b, e = tp.Recibir()
	var fallo *errorFlujoWISP
	if b != nil || !errors.As(e, &fallo) || fallo.flujo != 9 || !errors.Is(e, ErrColaDesbordada) {
		t.Fatalf("DATA grande no aislado: %d B, %v", len(b), e)
	}
	// Un cierre remoto sí debe preservar eventos pendientes para su consumo.
	tr := tp.(*transporteWebSocket)
	tr.encolar(paqueteData(7, []byte("final")))
	tr.cerrarCon(net.ErrClosed)
	b, e = tp.Recibir()
	if e != nil || string(b) != string(paqueteData(7, []byte("final"))) {
		t.Fatalf("cierre remoto perdió DATA: %x %v", b, e)
	}
}

// El umbral se aplica a la suma pendiente + trama, no solo al valor
// anterior a send. Un rechazo antes de send no consume crédito.
func TestWISPTransporteCotaProspectiva(t *testing.T) {
	ws := js.Global().Get("Object").New()
	ws.Set("readyState", 1)
	enviados := 0
	envio := js.FuncOf(func(_ js.Value, args []js.Value) any {
		enviados++
		ws.Set("bufferedAmount", ws.Get("bufferedAmount").Int()+args[0].Get("byteLength").Int())
		return nil
	})
	defer envio.Release()
	ws.Set("send", envio)
	tr := &transporteWebSocket{ws: ws, cerrada: make(chan struct{}), aviso: make(chan struct{}, 1)}
	trama := make([]byte, tamMaxDatosWISP+cabeceraWISP)
	ws.Set("bufferedAmount", umbralBufferWISP-len(trama))
	if previo, e := tr.enviarComprobado(trama, func() error { return nil }); previo || e != nil || enviados != 1 || ws.Get("bufferedAmount").Int() != umbralBufferWISP {
		t.Fatalf("frontera exacta: %t %v, envíos=%d", previo, e, enviados)
	}
	ws.Set("bufferedAmount", umbralBufferWISP-len(trama)+1)
	plazo := time.Now().Add(20 * time.Millisecond)
	comprobar := func() error {
		if !time.Now().Before(plazo) {
			return os.ErrDeadlineExceeded
		}
		return nil
	}
	if previo, e := tr.enviarComprobado(trama, comprobar); !previo || !errors.Is(e, os.ErrDeadlineExceeded) || enviados != 1 {
		t.Fatalf("exceso de un byte: %t %v, envíos=%d", previo, e, enviados)
	}
	ws.Set("bufferedAmount", 0)
	if previo, e := tr.enviarComprobado(make([]byte, umbralBufferWISP+1), func() error { return nil }); !previo || !errors.Is(e, ErrColaDesbordada) || enviados != 1 {
		t.Fatalf("trama intrínsecamente excesiva: %t %v envíos=%d", previo, e, enviados)
	}
	if e := tr.Enviar(trama); e != nil || enviados != 2 {
		t.Fatalf("recuperación: %v envíos=%d", e, enviados)
	}
}

// CONTINUE puede llegar mientras el WebSocket todavía no admite send.
// Una reserva vieja no autoriza DATA, pero tampoco debe bloquear hermanos.
func TestWISPTransporteCreditoRenovadoDuranteDrenaje(t *testing.T) {
	ws := js.Global().Get("Object").New()
	ws.Set("readyState", 1)
	pendiente := 0
	entro := make(chan struct{}, 1)
	getter := js.FuncOf(func(js.Value, []js.Value) any {
		if pendiente > 0 {
			select {
			case entro <- struct{}{}:
			default:
			}
		}
		return pendiente
	})
	var datos []byte
	envio := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if args[0].Index(0).Int() == int(tipoWISPData) {
			datos = append(datos, byte(args[0].Index(cabeceraWISP).Int()))
		}
		return nil
	})
	cierre := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	defer getter.Release()
	defer envio.Release()
	defer cierre.Release()
	js.Global().Get("Object").Call("defineProperty", ws, "bufferedAmount", map[string]any{"get": getter})
	ws.Set("send", envio)
	ws.Set("close", cierre)
	tr := &transporteWebSocket{ws: ws, cerrada: make(chan struct{}), aviso: make(chan struct{}, 1)}
	c := NuevoClienteWISP(tr)
	defer c.Cerrar()
	tr.encolar(paqueteContinue(0, 1))
	a, e := c.abrirTCPCrudo("a.test", 80)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	b, e := c.abrirTCPCrudo("b.test", 80)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	f := a.(*flujoWISP)
	f.mu.Lock()
	gen := f.generacionCredito
	f.mu.Unlock()
	pendiente = umbralBufferWISP + 1
	a.SetWriteDeadline(time.Now().Add(2 * time.Second))
	type resultado struct {
		n int
		e error
	}
	fin := make(chan resultado, 1)
	go func() { n, e := a.Write([]byte("x")); fin <- resultado{n, e} }()
	select {
	case <-entro:
	case <-time.After(time.Second):
		t.Fatal("Write no entró a drenaje")
	}
	tr.encolar(paqueteContinue(f.id, 0))
	esperarCreditoPruebaWISP(t, f, 0, gen+1)
	pendiente = 0
	b.SetWriteDeadline(time.Now().Add(time.Second))
	if n, e := b.Write([]byte("s")); n != 1 || e != nil {
		t.Fatalf("hermano bloqueado: %d %v", n, e)
	}
	if string(datos) != "s" {
		t.Fatalf("DATA sin crédito actual: %q", datos)
	}
	select {
	case r := <-fin:
		t.Fatalf("Write terminó sin renovación: %+v", r)
	default:
	}
	tr.encolar(paqueteContinue(f.id, 1))
	select {
	case r := <-fin:
		if r.n != 1 || r.e != nil || string(datos) != "sx" {
			t.Fatalf("recuperación: %+v DATA=%q", r, datos)
		}
	case <-time.After(time.Second):
		t.Fatal("Write no se recuperó tras nueva ventana")
	}
	a.SetWriteDeadline(time.Now().Add(80 * time.Millisecond))
	if n, e := a.Write([]byte("z")); n != 0 || !errors.Is(e, os.ErrDeadlineExceeded) || string(datos) != "sx" {
		t.Fatalf("crédito duplicado: %d %v DATA=%q", n, e, datos)
	}
}
