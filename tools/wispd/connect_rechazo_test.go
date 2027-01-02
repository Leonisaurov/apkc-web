package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"net"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"unicode/utf8"
)

func cargaConnectPrueba(tipo byte, host []byte) []byte {
	return append([]byte{tipo, 0xbb, 1}, host...)
}

func TestConnectInvalidoSinAsignacion(t *testing.T) {
	for _, tc := range []struct {
		nombre string
		carga  []byte
		err    error
	}{
		{"exceso-1MiB", cargaConnectPrueba(tipoFlujoTCP, bytes.Repeat([]byte("a"), tamMaxMensaje-cabeceraPaquete-3)), errHostVacio},
		{"exceso-254", cargaConnectPrueba(tipoFlujoTCP, bytes.Repeat([]byte("a"), tamMaxHost+1)), errHostVacio},
		{"tipo-desconocido", cargaConnectPrueba(0xff, bytes.Repeat([]byte("a"), tamMaxHost)), errFlujoDesconocido},
		{"utf8", cargaConnectPrueba(tipoFlujoTCP, []byte{0xff}), errHostVacio},
		{"nul", cargaConnectPrueba(tipoFlujoTCP, []byte("repo\x00.maven.org")), errHostVacio},
		{"salto", cargaConnectPrueba(tipoFlujoTCP, []byte("repo\r\n.maven.org")), errHostVacio},
		{"vacio", cargaConnectPrueba(tipoFlujoTCP, nil), errHostVacio},
		{"corto", []byte{tipoFlujoTCP, 0xbb}, errConnectCorto},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			var sol solicitudConnect
			var err error
			n := testing.AllocsPerRun(20, func() { sol, err = decodificarConnect(tc.carga) })
			if !errors.Is(err, tc.err) || sol != (solicitudConnect{}) {
				t.Fatalf("resultado=%+v error=%v, se esperaba %v", sol, err, tc.err)
			}
			t.Logf("asignaciones/rechazo: %.0f", n)
			if n != 0 {
				t.Fatalf("el rechazo no necesita reservar memoria: %.0f asignaciones", n)
			}
		})
	}
}

func TestConnectValidoConPropiedad(t *testing.T) {
	for _, tipo := range []byte{tipoFlujoTCP, tipoFlujoUDP} {
		host := bytes.Repeat([]byte("a"), tamMaxHost)
		carga := cargaConnectPrueba(tipo, host)
		sol, err := decodificarConnect(carga)
		if err != nil || sol.tipoFlujo != tipo || sol.puerto != 443 || sol.host != string(host) {
			t.Fatalf("límite válido: %+v %v", sol, err)
		}
		carga[3] = 'z'
		if sol.host != string(host) {
			t.Fatal("el resultado retiene el búfer WS reutilizable")
		}
	}
}

func TestConnectExcesivoNoConsumeCupo(t *testing.T) {
	a, _ := nuevaAllowlist(false, nil, nil)
	srv := nuevoServidor(a, 64, 1)
	srv.destinos = politicaPrueba
	var resoluciones atomic.Int64
	srv.resolver = func(_ context.Context, host string) ([]net.IPAddr, error) {
		resoluciones.Add(1)
		if host == "127.0.0.1" {
			return []net.IPAddr{{IP: net.ParseIP(host)}}, nil
		}
		return nil, errors.New("DNS no esperado")
	}
	h, puerto := ecoTCP(t)
	site := httptest.NewServer(srv)
	defer site.Close()
	cl := abrirCliente(t, site.URL, origenProduccion)
	if p := cl.leer(); p.tipo != tipoContinue || p.streamID != 0 {
		t.Fatalf("CONTINUE inicial: %+v", p)
	}
	host := string(bytes.Repeat([]byte("a"), tamMaxMensaje-cabeceraPaquete-3))
	for id := uint32(1); id <= 16; id++ {
		cl.connect(id, tipoFlujoTCP, host, 443)
		p := cl.leer()
		if p.tipo != tipoClose || p.streamID != id || motivoDe(p) != motivoInfoInvalida {
			t.Fatalf("rechazo %d: %+v", id, p)
		}
	}
	if m := srv.resumen(); m.FlujosAdmitidos != 0 || resoluciones.Load() != 0 {
		t.Fatalf("rechazo consumió DNS/cupo: %+v DNS=%d", m, resoluciones.Load())
	}
	cl.connect(17, tipoFlujoTCP, h, puerto)
	cl.enviar(tipoData, 17, []byte("eco tras 16 CONNECT excesivos"))
	p := cl.leer()
	if p.tipo != tipoData || p.streamID != 17 || string(p.carga) != "eco tras 16 CONNECT excesivos" {
		t.Fatalf("eco sano: %+v", p)
	}
	if resoluciones.Load() != 1 {
		t.Fatalf("resoluciones=%d, esperaba 1", resoluciones.Load())
	}
	cl.ws.Close()
	esperarCondicion(t, func() bool {
		m := srv.resumen()
		return m.SesionesActivas == 0 && m.FlujosTerminados == 1 && len(srv.tokens) == 0 && srv.bytesEntrada.Load() == 0
	})
	t.Logf("16 rechazos CLOSE/41 de %d bytes; eco íntegro en el mismo WS", tamMaxMensaje)
}

func BenchmarkConnectInvalido1MiB(b *testing.B) {
	carga := cargaConnectPrueba(tipoFlujoTCP, bytes.Repeat([]byte("a"), tamMaxMensaje-cabeceraPaquete-3))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := decodificarConnect(carga); !errors.Is(err, errHostVacio) {
			b.Fatal(err)
		}
	}
}

// Este oráculo conserva la semántica anterior, incluyendo prioridad de
// errores y la propiedad de la cadena en una solicitud válida.
func FuzzConnectParidad(f *testing.F) {
	for _, carga := range [][]byte{nil, {tipoFlujoTCP, 0xbb}, cargaConnectPrueba(tipoFlujoTCP, nil), cargaConnectPrueba(tipoFlujoTCP, []byte("repo.maven.org")), cargaConnectPrueba(tipoFlujoUDP, []byte("ñ")), cargaConnectPrueba(0xff, []byte("x")), cargaConnectPrueba(tipoFlujoTCP, []byte{0xff}), cargaConnectPrueba(tipoFlujoTCP, []byte("a\x00b")), cargaConnectPrueba(tipoFlujoTCP, bytes.Repeat([]byte("a"), tamMaxHost)), cargaConnectPrueba(tipoFlujoTCP, bytes.Repeat([]byte("a"), tamMaxHost+1))} {
		f.Add(carga)
	}
	f.Fuzz(func(t *testing.T, carga []byte) {
		var quiere solicitudConnect
		var errorQuiere error
		switch {
		case len(carga) < 3:
			errorQuiere = errConnectCorto
		case carga[0] != tipoFlujoTCP && carga[0] != tipoFlujoUDP:
			errorQuiere = errFlujoDesconocido
		default:
			host := string(carga[3:])
			if host == "" || len(host) > tamMaxHost || !utf8.ValidString(host) ||
				strings.ContainsRune(host, 0) || strings.ContainsAny(host, "\r\n") {
				errorQuiere = errHostVacio
			} else {
				quiere = solicitudConnect{tipoFlujo: carga[0], puerto: binary.LittleEndian.Uint16(carga[1:3]), host: host}
			}
		}
		sol, err := decodificarConnect(carga)
		if sol != quiere || err != errorQuiere {
			t.Fatalf("paridad: sol=%+v err=%v, esperaba %+v %v", sol, err, quiere, errorQuiere)
		}
	})
}

func BenchmarkConnectValido(b *testing.B) {
	carga := cargaConnectPrueba(tipoFlujoTCP, []byte("repo.maven.apache.org"))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sol, err := decodificarConnect(carga)
		if err != nil || sol.host != "repo.maven.apache.org" || sol.puerto != 443 {
			b.Fatal(sol, err)
		}
	}
}
