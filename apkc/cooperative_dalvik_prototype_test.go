package main

// Research-only integration test. The actual Dalvik interpreter runs real DEX
// instructions and the existing Bluetooth InputStream stub. The fake broker
// parks the stack at its request boundary; this is NOT production scheduling.
import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/ajinasokan/apkc/internal/turnos"
	"github.com/ajinasokan/apkc/nativearm64"
	"testing"
)

type contextoTurnoPrueba struct {
	marcos                                    []marcoTrazaDalvik
	metodo, origen, sitio                     string
	profundidad, pasos, base, presupuesto, pc int
	ui                                        [][]*objetoDalvik
	enWorker, enArranque                      bool
}

func TestPrototipoTurnoDalvikLecturasAnidadas(t *testing.T) {
	dex := dexDeFuentes(t, fuenteJava{nombre: "Radio.java", contenido: `package com.apkc.turnos;
 import java.io.InputStream;
 public class Radio {
   private static int pulsos;
   public static int click() { return ++pulsos; }
   private static int nested(InputStream in,int base) throws java.io.IOException {
       int a=in.read();
       int b=in.read();
       return base+a*1000+b;
   }
   public static int run(InputStream in,int base) throws java.io.IOException {
       return nested(in,base)+pulsos;
   }
 }`})
	d, err := readDex(dex)
	if err != nil {
		t.Fatal(err)
	}
	prog, err := cargaPrograma(d)
	if err != nil {
		t.Fatal(err)
	}
	m := nuevaMaquina(prog, nil)
	const perm = "android.permission.BLUETOOTH_CONNECT"
	m.rom = &romDalvik{targetSdk: 34, declarados: map[string]bool{perm: true}, concedidos: map[string]bool{perm: true}}
	sock := objetoRadioVirtual("Landroid/bluetooth/BluetoothSocket;", map[string]any{"radio.enlace": "fixture"})
	stream := objetoRadioVirtual("Ljava/io/InputStream;", map[string]any{"radio.socket": sock})
	// These fields are swapped only when the scheduler owns the execution
	// token. The heap and static fields of prog stay shared.
	intercambia := func(n contextoTurnoPrueba) contextoTurnoPrueba {
		comp := m.composicionDe()
		if comp.activa || m.dibujo != nil {
			panic("unsupported safe point")
		}
		viejo := contextoTurnoPrueba{marcos: m.marcosTraza, metodo: m.metodoActual, origen: m.origenAPIActual,
			sitio: comp.sitioIdentidad, pc: comp.pcActual, profundidad: m.profundidad, pasos: m.pasos, base: m.pasosBase,
			presupuesto: m.presupuestoPasos, ui: m.uiDiferidos, enWorker: m.enWorkerJava, enArranque: m.enArranque}
		m.marcosTraza = n.marcos
		m.metodoActual = n.metodo
		m.origenAPIActual = n.origen
		comp.sitioIdentidad = n.sitio
		comp.pcActual = n.pc
		m.profundidad = n.profundidad
		m.pasos = n.pasos
		m.pasosBase = n.base
		m.presupuestoPasos = n.presupuesto
		m.uiDiferidos = n.ui
		m.enWorkerJava = n.enWorker
		m.enArranque = n.enArranque
		return viejo
	}
	p := turnos.Nuevo(2, intercambia)
	defer p.Cerrar()
	old, oldDisponible := radioVirtualInvocar, radioVirtualDisponible
	defer func() { radioVirtualInvocar = old; radioVirtualDisponible = oldDisponible }()
	radioVirtualDisponible = func() bool { return true }
	var turno *turnos.Turno
	var cola []int
	var lecturas int
	radioVirtualInvocar = func(op string, args map[string]any) (json.RawMessage, error) {
		if op != "leer" || args["enlace"] != "fixture" {
			return nil, fmt.Errorf("unexpected RPC %s %v", op, args)
		}
		if m.profundidad < 2 || len(m.marcosTraza) < 2 || !m.enWorkerJava {
			return nil, errors.New("worker frames missing")
		}
		for len(cola) == 0 {
			if err := turno.Ceder(); err != nil {
				return nil, err
			}
		}
		b := cola[0]
		cola = cola[1:]
		lecturas++
		return json.Marshal(radioVirtualResultado{Estado: "datos", Datos: []int{b}})
	}
	const clase = "Lcom/apkc/turnos/Radio;"
	run := prog.clases[clase].metodos["run(Ljava/io/InputStream;I)I"]
	click := prog.clases[clase].metodos["click()I"]
	if run == nil || click == nil {
		t.Fatal("missing fixture methods")
	}
	var resultado any
	e, err := p.Iniciar(contextoTurnoPrueba{enWorker: true, presupuesto: pasosMaximosWorker}, func(t *turnos.Turno) error {
		turno = t
		var err error
		resultado, err = m.ejecutaCuerpo(clase, run, []any{stream, int32(7)}, []string{"Ljava/io/InputStream;", "I"})
		return err
	})
	if err != nil || !e.Suspendida || m.profundidad != 0 || len(m.marcosTraza) != 0 || m.enWorkerJava {
		t.Fatal(e, err, m.profundidad)
	}
	id := e.ID
	for i, b := range []int{65, 255} {
		res, err := m.ejecutaCuerpo(clase, click, nil, nil)
		if err != nil || res != int32(i+1) {
			t.Fatalf("UI click %v %v", res, err)
		}
		if m.profundidad != 0 || len(m.marcosTraza) != 0 {
			t.Fatal("UI local frames leaked")
		}
		cola = append(cola, b)
		e, err = p.Reanudar(id)
		if err != nil || e.Err != nil || e.Suspendida != (i == 0) {
			t.Fatalf("step %d: %+v %v", i, e, err)
		}
	}
	if resultado != int32(65264) || lecturas != 2 || p.Pendientes() != 0 || m.profundidad != 0 || len(m.marcosTraza) != 0 {
		t.Fatal(resultado, lecturas, p.Pendientes())
	}
	// Separate actual DEX call remains blocked, and cancellation unwinds the
	// nested frames with an IOException, not zero or EOF.
	e, err = p.Iniciar(contextoTurnoPrueba{enWorker: true, presupuesto: pasosMaximosWorker}, func(t *turnos.Turno) error {
		turno = t
		_, err := m.ejecutaCuerpo(clase, run, []any{stream, int32(7)}, []string{"Ljava/io/InputStream;", "I"})
		return err
	})
	if err != nil || !e.Suspendida {
		t.Fatal(e, err)
	}
	e, err = p.Cancelar(e.ID)
	if err != nil || e.Suspendida || e.Err == nil || p.Pendientes() != 0 || m.profundidad != 0 || len(m.marcosTraza) != 0 {
		t.Fatal(e, err)
	}
	if errors.Is(e.Err, context.Canceled) {
		t.Fatal("expected Java IOException conversion, not host error")
	}
	t.Logf("real DEX nested reads 65,255; shared UI counter=2; result=%v; cancellation=%v", resultado, e.Err)
}

// Exercises real Thread.start -> queue -> real Dalvik InputStream.read ->
// "espera" result -> cooperative yield. Only the broker is simulated; mode
// remains opt-in through the native test, not wired into the browser yet.
func TestPrototipoThreadRealSuspendeEsperaRadio(t *testing.T) {
	dex := dexDeFuentes(t, fuenteJava{nombre: "Radio.java", contenido: `package com.apkc.threadradio;
 import java.io.InputStream;
 import java.io.IOException;
 public class Radio {
   static int pulsos; static int suma; static int lecturas; static int fin; static int cancelado;
   static class Worker extends Thread {
     InputStream in;
     Worker(InputStream in) { this.in=in; }
     public void run(){
       try {
         while (true) {
           int v=in.read();
           if(v<0) { fin=1; return; }
           suma=suma+v; lecturas=lecturas+1;
         }
       } catch(IOException e) { cancelado=cancelado+1; }
     }
   }
   public static void launch(InputStream in) { new Worker(in).start(); }
   public static int click(){return ++pulsos;}
   public static int snapshot(){return pulsos*1000000+lecturas*10000+suma*10+fin;}
   public static int cancelled(){return cancelado;}
 }`})
	d, err := readDex(dex)
	if err != nil {
		t.Fatal(err)
	}
	prog, err := cargaPrograma(d)
	if err != nil {
		t.Fatal(err)
	}
	m := nuevaMaquina(prog, nil)
	const perm = "android.permission.BLUETOOTH_CONNECT"
	m.rom = &romDalvik{targetSdk: 34, declarados: map[string]bool{perm: true}, concedidos: map[string]bool{perm: true}}
	sock := objetoRadioVirtual("Landroid/bluetooth/BluetoothSocket;", map[string]any{"radio.enlace": "fixture-thread"})
	stream := objetoRadioVirtual("Ljava/io/InputStream;", map[string]any{"radio.socket": sock})
	m.habilitaTurnosRadioPrueba()
	defer m.turnosRadio.Cerrar()
	old, oldDisponible := radioVirtualInvocar, radioVirtualDisponible
	defer func() { radioVirtualInvocar = old; radioVirtualDisponible = oldDisponible }()
	radioVirtualDisponible = func() bool { return true }
	var cola []int
	espera, terminales, cierres := 0, 0, 0
	peerFin := false
	radioVirtualInvocar = func(op string, args map[string]any) (json.RawMessage, error) {
		if op == "cerrar" && args["enlace"] == "fixture-thread" {
			cierres++
			return json.Marshal(radioVirtualResultado{})
		}
		if op != "leer" || args["enlace"] != "fixture-thread" {
			return nil, fmt.Errorf("unexpected RPC %s", op)
		}
		if m.profundidad < 1 || !m.enWorkerJava || m.turnoRadio == nil {
			return nil, errors.New("worker token missing")
		}
		if peerFin && len(cola) == 0 {
			terminales++
			return json.Marshal(radioVirtualResultado{Estado: "fin"})
		}
		if len(cola) == 0 {
			espera++
			return json.Marshal(radioVirtualResultado{Estado: "espera"})
		}
		b := cola[0]
		cola = cola[1:]
		return json.Marshal(radioVirtualResultado{Estado: "datos", Datos: []int{b}})
	}
	const clase = "Lcom/apkc/threadradio/Radio;"
	call := func(sig string, args []any, tipos []string) any {
		t.Helper()
		met := prog.clases[clase].metodos[sig]
		if met == nil {
			t.Fatalf("missing %s", sig)
		}
		r, e := m.ejecutaCuerpo(clase, met, args, tipos)
		if e != nil {
			t.Fatalf("%s: %v", sig, e)
		}
		if m.profundidad != 0 || len(m.marcosTraza) != 0 || m.turnoRadio != nil {
			t.Fatal("worker/UI frame leaked")
		}
		return r
	}
	call("launch(Ljava/io/InputStream;)V", []any{stream}, []string{"Ljava/io/InputStream;"})
	if !m.vence(m.ahora()) || m.turnosRadio.Pendientes() != 1 || espera != 1 {
		t.Fatal("Thread.start did not park", m.turnosRadio.Pendientes(), espera)
	}
	for i, b := range []int{65, 0, 255} {
		if call("click()I", nil, nil) != int32(i+1) {
			t.Fatalf("click %d", i)
		}
		// Idle poll has no data: remain suspended, no fabricated -1 or 0.
		e, err := m.turnosRadio.Reanudar(1)
		if err != nil || e.Err != nil || !e.Suspendida {
			t.Fatal(e, err)
		}
		cola = append(cola, b)
		e, err = m.turnosRadio.Reanudar(1)
		if err != nil || e.Err != nil || !e.Suspendida {
			t.Fatal(e, err)
		}
	}
	if got := call("snapshot()I", nil, nil); got != int32(3033200) {
		t.Fatalf("snapshot %v", got)
	}
	e, err := m.turnosRadio.Cancelar(1)
	if err != nil || e.Err != nil || e.Suspendida || m.turnosRadio.Pendientes() != 0 {
		t.Fatal(e, err)
	}
	if got := call("cancelled()I", nil, nil); got != int32(1) {
		t.Fatalf("cancelled %v", got)
	}
	if espera != 7 || m.pasosRadio <= 0 {
		t.Fatal(espera, m.pasosRadio)
	}
	t.Logf("actual Thread.start parked after seven broker wait replies; UI clicks=3; bytes=65,0,255; worker steps=%d; IOException caught on cancel; zero parked tasks", m.pasosRadio)

	nuevoFlujo := func() (*objetoDalvik, *objetoDalvik) {
		s := objetoRadioVirtual("Landroid/bluetooth/BluetoothSocket;", map[string]any{"radio.enlace": "fixture-thread"})
		f := objetoRadioVirtual("Ljava/io/InputStream;", map[string]any{"radio.socket": s})
		call("launch(Ljava/io/InputStream;)V", []any{f}, []string{"Ljava/io/InputStream;"})
		if !m.vence(m.ahora()) || m.turnosRadio.Pendientes() != 1 {
			t.Fatal("reopened task did not park")
		}
		return s, f
	}
	// The owner's style of looping until IOException must not spin on EOF.
	_, peerStream := nuevoFlujo()
	peerFin = true
	e, err = m.turnosRadio.Reanudar(2)
	if err != nil || e.Err != nil || e.Suspendida || m.turnosRadio.Pendientes() != 0 || terminales != 1 {
		t.Fatal(e, err, terminales)
	}
	if got := call("cancelled()I", nil, nil); got != int32(2) {
		t.Fatal(got)
	}
	if got := call("snapshot()I", nil, nil); got != int32(3033200) {
		t.Fatal("peer EOF fabricated data", got)
	}
	if _, ok, err := m.intentaRadioVirtual([]string{"Ljava/io/InputStream;"}, "read", "()I", nil, peerStream); !ok || err == nil || terminales != 1 {
		t.Fatalf("repeated terminal read: %v %v %d", ok, err, terminales)
	}
	// Local close independently aborts the pending reader without another RPC read.
	peerFin = false
	localSock, _ := nuevoFlujo()
	antes := espera
	if _, ok, err := m.intentaRadioVirtual([]string{"Landroid/bluetooth/BluetoothSocket;"}, "close", "()V", nil, localSock); !ok || err != nil || cierres != 1 {
		t.Fatal(ok, err, cierres)
	}
	e, err = m.turnosRadio.Reanudar(3)
	if err != nil || e.Err != nil || e.Suspendida || m.turnosRadio.Pendientes() != 0 || espera != antes {
		t.Fatal(e, err, espera, antes)
	}
	if got := call("cancelled()I", nil, nil); got != int32(3) {
		t.Fatal(got)
	}
	// Permission revocation is distinct from peer EOF/local close. Preserve SecurityException.
	_, _ = nuevoFlujo()
	antes = espera
	m.rom.concedidos[perm] = false
	e, err = m.turnosRadio.Reanudar(4)
	if err != nil || e.Err == nil || e.Suspendida || m.turnosRadio.Pendientes() != 0 || espera != antes {
		t.Fatal(e, err, espera, antes)
	}
	m.rom.concedidos[perm] = true
	t.Logf("peer terminal once, local close aborts without extra RPC, permission revocation rejects resumed read; pending=%d", m.turnosRadio.Pendientes())

	// Legacy radio profile still publishes its existing generic EOF -1.
	legacy := nuevaMaquina(prog, nil)
	legacy.rom = &romDalvik{targetSdk: 34, declarados: map[string]bool{perm: true}, concedidos: map[string]bool{perm: true}}
	legacySock := objetoRadioVirtual("Landroid/bluetooth/BluetoothSocket;", map[string]any{"radio.enlace": "legacy"})
	legacyStream := objetoRadioVirtual("Ljava/io/InputStream;", map[string]any{"radio.socket": legacySock})
	radioVirtualInvocar = func(op string, args map[string]any) (json.RawMessage, error) {
		if op != "leer" || args["enlace"] != "legacy" {
			return nil, fmt.Errorf("unexpected %s", op)
		}
		return json.Marshal(radioVirtualResultado{Estado: "fin"})
	}
	got, ok, err := legacy.intentaRadioVirtual([]string{"Ljava/io/InputStream;"}, "read", "()I", nil, legacyStream)
	if !ok || err != nil || got != int32(-1) {
		t.Fatal(got, ok, err)
	}
	t.Log("legacy EOF -1 preserved")
}

func TestPrototipoRadioSesionPumpYRetirada(t *testing.T) {
	s := sesionDelContador(t)
	// Non-opt-in sessions do not expose the control plane.
	if _, code := entrega(t, s, "off", []string{"--radio-cooperativo-paso"}); code != 2 {
		t.Fatal("legacy accepted pump")
	}
	s.habilitaRadioCooperativa()
	var trace []int
	for i := 1; i <= 2; i++ {
		n := i
		e, err := s.m.turnosRadio.Iniciar(contextoRadioCooperativo{enWorker: true, presupuesto: pasosMaximosWorker}, func(turno *turnos.Turno) error {
			s.m.turnoRadio = turno
			trace = append(trace, n)
			if err := turno.Ceder(); err != nil {
				return err
			}
			trace = append(trace, 10+n)
			if err := turno.Ceder(); err != nil {
				return err
			}
			trace = append(trace, 20+n)
			return nil
		})
		if err != nil || !e.Suspendida {
			t.Fatal(e, err)
		}
	}
	if err := s.aplicaEvento(eventoUsuario{Tipo: ordenIntercambiarTipo}); err == nil || !s.radioConPendientes() {
		t.Fatal("unsafe HotSwap", err)
	}
	line, code := entrega(t, s, "pump", []string{"--radio-cooperativo-paso"})
	if code != 0 || !containsFixtureJSON(line, 2) {
		t.Fatal(code, line)
	}
	if fmt.Sprint(trace) != "[1 2 11 12]" {
		t.Fatal(trace)
	}
	line, code = entrega(t, s, "close", []string{"--radio-cooperativo-cerrar"})
	if code != 0 || !containsFixtureJSON(line, 0) || s.radioConPendientes() || !s.radioCerrada {
		t.Fatal(code, line)
	}
	if fmt.Sprint(trace) != "[1 2 11 12]" {
		t.Fatal("cancel ran post-read body", trace)
	}
	if _, code := entrega(t, s, "closed", []string{"--radio-cooperativo-paso"}); code != 2 {
		t.Fatal("closed session accepted pump")
	}
	t.Log("explicit session pump makes one turn per task, rejects parked HotSwap, publishes zero on retirement, rejects after close")
}
func containsFixtureJSON(line string, n int) bool {
	var model struct {
		Ejecucion *struct {
			Pendientes *int `json:"radioTurnosPendientes"`
		} `json:"ejecucion"`
	}
	return json.Unmarshal([]byte(line), &model) == nil && model.Ejecucion != nil && model.Ejecucion.Pendientes != nil && *model.Ejecucion.Pendientes == n
}

// The dedicated scheduler does not emulate monitor contention. Verify the
// actual compiled DEX body refuses to park when its loaded metadata marks an
// unsupported boundary. APKC cannot currently parse synchronized methods;
// inject the DEX access flags, not a claim of Java compiler support.
func TestPrototipoRadioNoSuspendeMonitor(t *testing.T) {
	jarDelSDKExigido(t)
	dex := dexDeFuentes(t, fuenteJava{nombre: "Guard.java", contenido: `package com.apkc.guard;
 import java.io.InputStream;
 public class Guard {
  public static int read(InputStream in) throws java.io.IOException {return in.read();}
 }`})
	d, err := readDex(dex)
	if err != nil {
		t.Fatal(err)
	}
	prog, err := cargaPrograma(d)
	if err != nil {
		t.Fatal(err)
	}
	m := nuevaMaquina(prog, nil)
	const perm = "android.permission.BLUETOOTH_CONNECT"
	m.rom = &romDalvik{targetSdk: 34, declarados: map[string]bool{perm: true}, concedidos: map[string]bool{perm: true}}
	sock := objetoRadioVirtual("Landroid/bluetooth/BluetoothSocket;", map[string]any{"radio.enlace": "guard"})
	stream := objetoRadioVirtual("Ljava/io/InputStream;", map[string]any{"radio.socket": sock})
	m.habilitaTurnosRadioPrueba()
	defer m.turnosRadio.Cerrar()
	old, oldDisponible := radioVirtualInvocar, radioVirtualDisponible
	defer func() { radioVirtualInvocar = old; radioVirtualDisponible = oldDisponible }()
	radioVirtualDisponible = func() bool { return true }
	rpc := 0
	radioVirtualInvocar = func(op string, args map[string]any) (json.RawMessage, error) {
		rpc++
		return json.Marshal(radioVirtualResultado{Estado: "espera"})
	}
	const clase = "Lcom/apkc/guard/Guard;"
	met := prog.clases[clase].metodos["read(Ljava/io/InputStream;)I"]
	if met == nil {
		t.Fatal("missing method")
	}
	original := *met
	cases := []struct {
		nombre  string
		flag    uint32
		clinit  bool
		jni     bool
		prefijo []byte
	}{
		{"ACC_SYNCHRONIZED", 0x20, false, false, nil},
		{"ACC_DECLARED_SYNCHRONIZED", 0x20000, false, false, nil},
		{"initializer frame", 0, true, false, nil},
		{"native guest", 0, false, true, nil},
		{"monitor-enter", 0, false, false, []byte{0x1d}},
		{"unmatched exit cannot consume implicit monitor", 0x20, false, false, []byte{0x1e}},
		{"balanced nested monitor preserves implicit monitor", 0x20000, false, false, []byte{0x1d, 0x1e}},
	}
	for _, c := range cases {
		t.Run(c.nombre, func(t *testing.T) {
			fixture := original
			fixture.acceso |= c.flag
			// Test actual 11x monitor opcodes using a synthetic code prefix.
			// The ordinary compiled body has one reference argument, no
			// exception ranges or branches; prepend only monitor instructions.
			if len(c.prefijo) != 0 {
				it := *fixture.item
				if it.insSize != 1 || it.registersSize > 256 || it.triesSize != 0 {
					t.Fatal("unexpected monitor fixture layout", it)
				}
				reg := uint16(it.registersSize - it.insSize)
				ins := make([]uint16, 0, len(c.prefijo)+len(it.insns))
				for _, op := range c.prefijo {
					ins = append(ins, reg<<8|uint16(op))
				}
				it.insns = append(ins, it.insns...)
				it.insnsSize = uint32(len(it.insns))
				fixture.item = &it
			}
			if c.clinit {
				fixture.nombre = "<clinit>"
			}
			if c.jni {
				prog.nativeGuest = new(nativearm64.Guest)
			}
			defer func() { prog.nativeGuest = nil }()
			antes := rpc
			e, err := m.turnosRadio.Iniciar(contextoRadioCooperativo{enWorker: true, presupuesto: pasosMaximosWorker}, func(t *turnos.Turno) error {
				m.turnoRadio = t
				_, err := m.ejecutaCuerpo(clase, &fixture, []any{stream}, []string{"Ljava/io/InputStream;"})
				return err
			})
			ex := excepcionDe(e.Err)
			if err != nil || e.Suspendida || ex == nil || ex.tipo != "Ljava/io/IOException;" ||
				ex.objeto.mensajeExcepcion != "Lectura RFCOMM en frontera no suspendible" ||
				rpc != antes+1 || m.monitorRadio != 0 || m.turnosRadio.Pendientes() != 0 {
				t.Fatal(e, err, rpc, m.monitorRadio)
			}
			t.Log("compiled DEX body with isolated runtime boundary metadata: IOException without parking")
		})
	}
}
