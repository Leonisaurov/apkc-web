package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestErrorRedNoRegistraDetallesDeDestino(t *testing.T) {
	var b bytes.Buffer
	previo := log.Writer()
	log.SetOutput(&b)
	defer log.SetOutput(previo)
	c, _ := relayDirecto(t)
	r := guion(t, lecturaGuion{err: errors.New("destino-sensible.invalid:443")})
	f := flujoDirecto(t, c, r)
	c.leerRed(f)
	if strings.Contains(b.String(), "destino-sensible") {
		t.Fatal("el error de transporte filtró el destino en los registros")
	}
}

func TestMetricasAgregadasCompartenEndpointsYLiberanRecursos(t *testing.T) {
	host, port := ecoTCP(t)
	allow, _ := nuevaAllowlist(false, nil, []string{"https://general-prueba.invalid"})
	srv := nuevoServidor(allow, 8, 8)
	srv.generalHabilitado = true
	srv.resolver = func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
	}
	srv.dialer = func(ctx context.Context, red, dir string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(int(port))))
	}
	rs := httptest.NewServer(srv)
	defer rs.Close()
	resp, e := intentarHandshake(t, rs.URL, "https://origen-sensible.invalid")
	if e == nil || resp == nil || resp.StatusCode != 403 {
		t.Fatal("se esperaba 403")
	}
	for i, tc := range []struct {
		origen, ruta, host string
		puerto             uint16
	}{
		{origenProduccion, "/wisp/", "repo1.maven.org", 443},
		{"https://general-prueba.invalid", "/wisp-general/", "destino-sensible.invalid", 443},
	} {
		cl := abrirClienteRuta(t, rs.URL, tc.origen, tc.ruta)
		cl.leer()
		id := uint32(i + 1)
		cl.connect(id, tipoFlujoTCP, tc.host, tc.puerto)
		datos := []byte("carga-sensible")
		cl.enviar(tipoData, id, datos)
		p := cl.leer()
		if p.tipo != tipoData || p.streamID != id || !bytes.Equal(p.carga, datos) {
			t.Fatalf("eco inválido: tipo=%x id=%d carga=%x", p.tipo, p.streamID, p.carga)
		}
		cl.enviar(tipoClose, id, []byte{motivoCierreVoluntario})
		if p = cl.leer(); p.tipo != tipoClose {
			t.Fatal("sin cierre")
		}
		_ = cl.ws.Close()
	}
	esperarCondicion(t, func() bool {
		m := srv.resumen()
		return m.FlujosTerminados == 2 && m.SesionesActivas == 0 && m.EntradaBytes == 0 && m.SalidaPaquetes == 0
	})
	m := srv.resumen()
	if m.SesionesAdmitidas != 2 || m.OrigenDenegado != 1 || m.FlujosAdmitidos != 2 || m.CierresVoluntarios != 2 || m.BytesTramasCompletasAred != 28 || m.BytesDATAAwebsocket != 28 || m.PicoEntradaBytes < 14 || m.PicoObservadoSalidaPaquetes < 1 {
		t.Fatalf("resumen incorrecto: %+v", m)
	}
	encoded, _ := json.Marshal(m)
	if strings.Contains(string(encoded), "sensible") {
		t.Fatalf("resumen con datos privados: %s", encoded)
	}
	t.Log(string(encoded))
}

func TestLogHTTPCuentaSinGuardarTexto(t *testing.T) {
	a, _ := nuevaAllowlist(false, nil, nil)
	s := nuevoServidor(a, 64, 8)
	const texto = "TLS: cliente 192.0.2.9, datos sensibles"
	w := erroresHTTPAgregados{m: s.metricas}
	if n, e := w.Write([]byte(texto)); n != len(texto) || e != nil {
		t.Fatalf("write: %d %v", n, e)
	}
	m := s.resumen()
	b, _ := json.Marshal(m)
	if m.ErroresHTTP != 1 || strings.Contains(string(b), "192.0.2.9") {
		t.Fatalf("log HTTP inseguro: %s", b)
	}
}
