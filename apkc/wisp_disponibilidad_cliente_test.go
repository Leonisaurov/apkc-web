package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"runtime"
	"testing"
	"time"
)

// Una sola ventana absoluta puede conceder crédito a más de un escritor
// bloqueado. No debe hacer falta otro CONTINUE para consumir ese crédito.
func TestWISPCreditoDespiertaEscritoresConcurrentes(t *testing.T) {
	relay, extremo := nuevoRelayPrueba(t, 0, true, nil)
	c := NuevoClienteWISP(extremo)
	defer c.Cerrar()
	conn, err := c.abrirTCPCrudo("credito.test", 80)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	f := conn.(*flujoWISP)
	_ = conn.SetWriteDeadline(time.Now().Add(time.Second))
	iniciados := make(chan struct{}, 2)
	fines := make(chan error, 2)
	for _, b := range []byte{'a', 'b'} {
		go func(b byte) {
			iniciados <- struct{}{}
			n, e := conn.Write([]byte{b})
			if e == nil && n != 1 {
				e = errors.New("escritura incompleta")
			}
			fines <- e
		}(b)
	}
	<-iniciados
	<-iniciados
	time.Sleep(50 * time.Millisecond)
	relay.enviar(paqueteContinue(f.id, 2))
	for i := 0; i < 2; i++ {
		select {
		case e := <-fines:
			if e != nil {
				t.Fatalf("escritor %d no consumió el crédito: %v", i, e)
			}
		case <-time.After(500 * time.Millisecond):
			t.Fatal("quedó un escritor bloqueado pese a disponer de crédito")
		}
	}
	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	var datos [2]byte
	for i := range datos {
		n, e := conn.Read(datos[i : i+1])
		if n != 1 || e != nil {
			t.Fatalf("eco %d: %d %v", i, n, e)
		}
	}
	if !(datos == [2]byte{'a', 'b'} || datos == [2]byte{'b', 'a'}) {
		t.Fatalf("bytes de eco: %q", datos)
	}
}

func TestWISPCloseDeSesionAntesDeCONTINUE(t *testing.T) {
	cliente, relay := nuevoParMemoria()
	c := NuevoClienteWISP(cliente)
	defer c.Cerrar()
	defer relay.Cerrar()
	if err := relay.Enviar(paqueteClose(0, 0x49)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-c.cerrado:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("CLOSE/49 del stream 0 no cerró la sesión")
	}
	_, err := c.abrirTCPCrudo("rechazado.test", 80)
	var cierre *errorCierreWISP
	if !errors.As(err, &cierre) || cierre.flujo != 0 || cierre.motivo != 0x49 {
		t.Fatalf("se perdió el motivo de rechazo: %v", err)
	}
}

func TestWISPDecodificacionAcotaMetadatosCoalescidos(t *testing.T) {
	mensaje := bytes.Repeat(paqueteClose(3, motivoCierreVoluntario), 4096)
	ps, e := decodificarPaquetes(mensaje)
	if e != nil || len(ps) != 4096 {
		t.Fatalf("límite válido: %d %v", len(ps), e)
	}
	mensaje = append(mensaje, paqueteContinue(7, 2)...)
	ps, e = decodificarPaquetes(mensaje)
	if !errors.Is(e, ErrColaDesbordada) || len(ps) != 0 {
		t.Fatalf("mensaje excede límite de metadatos pero produjo %d paquetes, err=%v", len(ps), e)
	}
}

func TestWISPDecodificacionRechazaVacio(t *testing.T) {
	if _, err := decodificarPaquetes(nil); err == nil {
		t.Fatal("mensaje WebSocket vacío fue aceptado")
	}
}

func TestWISPCierreDeSesionPropagaMotivoATodos(t *testing.T) {
	relay, extremo := nuevoRelayPrueba(t, 2, false, nil)
	c := NuevoClienteWISP(extremo)
	defer c.Cerrar()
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
	relay.enviar(paqueteClose(0, 0x49))
	for _, conn := range []net.Conn{a, b} {
		_ = conn.SetReadDeadline(time.Now().Add(time.Second))
		_, e := conn.Read(make([]byte, 1))
		var cierre *errorCierreWISP
		if !errors.As(e, &cierre) || cierre.flujo != 0 || cierre.motivo != 0x49 {
			t.Fatalf("flujo no recibió motivo de sesión: %v", e)
		}
	}
}

func TestWISPTramaGrandeNoAdivinaID(t *testing.T) {
	for _, prefijo := range [][]byte{
		{0x7f, 1, 0, 0, 0},
		{tipoWISPContinue, 1, 0, 0, 0},
		{tipoWISPClose, 1, 0, 0, 0},
		paqueteData(0, nil),
		paqueteConnect(1, "example.com", 443),
	} {
		if id, ok := flujoDeTramaGrandeWISP(prefijo); ok {
			t.Fatalf("prefijo ambiguo %x se atribuyó al flujo %d", prefijo, id)
		}
	}
}

// El límite debe evitar también la amplificación de heap, no solo devolver
// un error después de construir todas las estructuras del mensaje.
func TestWISPDecodificacionRechazoNoAmplificaHeap(t *testing.T) {
	mensaje := bytes.Repeat(paqueteClose(3, motivoCierreVoluntario), 1<<18)
	var antes, despues runtime.MemStats
	runtime.ReadMemStats(&antes)
	ps, e := decodificarPaquetes(mensaje)
	runtime.ReadMemStats(&despues)
	if !errors.Is(e, ErrColaDesbordada) || len(ps) != 0 {
		t.Fatalf("rechazo: %d paquetes, %v", len(ps), e)
	}
	if dif := despues.TotalAlloc - antes.TotalAlloc; dif > 2<<20 {
		t.Fatalf("rechazar control coalescido asignó %d B", dif)
	} else {
		t.Logf("rechazar %d B de control asignó %d B", len(mensaje), dif)
	}
}

func FuzzDecodificarClienteWISP(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{tipoWISPContinue, 0, 0, 0, 0, 1})
	f.Add(paqueteClose(0, 0x49))
	f.Add(append(paqueteContinue(7, 42), paqueteData(9, []byte("datos"))...))
	f.Add(bytes.Repeat(paqueteClose(3, motivoCierreVoluntario), 8))
	// El caso que supera 1024 B entra al fuzz. Los bordes de
	// 4095/4096 controles tienen pruebas deterministas: mutar
	// semillas de 36 KiB reduce drásticamente el ritmo del fuzz.
	f.Add(append(bytes.Repeat(paqueteContinue(7, 42), 115), paqueteData(9, nil)...))
	f.Fuzz(func(t *testing.T, mensaje []byte) {
		if len(mensaje) > 1<<16 {
			return
		}
		ps, err := decodificarPaquetes(mensaje)
		if err != nil {
			if len(ps) != 0 {
				t.Fatal("se expusieron paquetes de un mensaje inválido")
			}
		} else {
			if len(ps) == 0 || len(ps) > topePaquetesMensajeWISP {
				t.Fatalf("cantidad de paquetes %d", len(ps))
			}
			var reconstruido []byte
			for i, p := range ps {
				switch p.tipo {
				case tipoWISPData, tipoWISPConnect:
					if i != len(ps)-1 {
						t.Fatal("carga sin longitud no terminó el mensaje")
					}
				case tipoWISPContinue:
					if len(p.carga) != 4 {
						t.Fatal("longitud CONTINUE incorrecta")
					}
				case tipoWISPClose:
					if len(p.carga) != 1 {
						t.Fatal("longitud CLOSE incorrecta")
					}
				default:
					t.Fatal("tipo inesperado")
				}
				reconstruido = append(reconstruido, codificarPaquete(p.tipo, p.flujo, p.carga)...)
			}
			if !bytes.Equal(mensaje, reconstruido) {
				t.Fatal("framing no reversible")
			}
		}
		// La clasificación de un prefijo como DATA aislable exige una
		// cabecera real después de control completo y no inventa un ID.
		prefix := mensaje[:min(len(mensaje), topePrefijoTramaGrandeWISP)]
		id, n, ok := prefijoTramaGrandeWISP(prefix)
		if ok {
			if id == 0 || n+cabeceraWISP > len(prefix) || prefix[n] != tipoWISPData || binary.LittleEndian.Uint32(prefix[n+1:n+cabeceraWISP]) != id {
				t.Fatal("clasificación de DATA ambigua")
			}
			if n > 0 {
				control, e := decodificarPaquetes(prefix[:n])
				if e != nil {
					t.Fatal(e)
				}
				if len(control) >= topePaquetesMensajeWISP {
					t.Fatal("prefijo más DATA supera cota de paquetes")
				}
				for _, p := range control {
					if p.tipo != tipoWISPContinue && p.tipo != tipoWISPClose {
						t.Fatal("prefijo no era control")
					}
				}
			}
		}
	})
}
