package main

// Falsaciones de la auditoría: destinos, memoria y tabla de motivos de cierre.

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Política inyectada solo desde los tests: permite el loopback de los servidores
// eco. No hay ninguna bandera que pueda activarla en producción.
var politicaPrueba = politicaDestinos{
	host: func(host string, puerto uint16, tipo byte) byte {
		if host == "127.0.0.1" || host == "::1" {
			return 0
		}
		return motivoDestinoBloqueado
	},
	ip: func(ip net.IP, puerto uint16, tipo byte) byte {
		if ip != nil && ip.IsLoopback() {
			return 0
		}
		return motivoDestinoBloqueado
	},
}

// cierreDeDestino conecta con un Origin válido y devuelve el primer paquete,
// que debe ser un CLOSE del destino denegado.
func cierreDeDestino(t *testing.T, url string, id uint32, tipo byte, host string, puerto uint16) paquete {
	t.Helper()
	return cierreDeDestinoEn(t, url, "/wisp/", origenProduccion, id, tipo, host, puerto)
}

func cierreDeDestinoEn(t *testing.T, url, ruta, origen string, id uint32, tipo byte, host string, puerto uint16) paquete {
	t.Helper()
	cl := abrirClienteRuta(t, url, origen, ruta)
	cl.leer() // CONTINUE inicial
	cl.connect(id, tipo, host, puerto)
	p := cl.leer()
	if p.tipo != tipoClose || p.streamID != id {
		t.Fatalf("destino %s:%d: tipo=0x%02x stream=%d, quería CLOSE en %d",
			host, puerto, p.tipo, p.streamID, id)
	}
	return p
}

func TestDestinoLoopbackDenegado(t *testing.T) {
	_, url := servidorPruebaProduccion(t)
	p := cierreDeDestino(t, url, 1, tipoFlujoTCP, "127.0.0.1", 443)
	if p.carga[0] != motivoInfoInvalida {
		t.Fatalf("127.0.0.1: motivo=0x%02x, quería 0x41", p.carga[0])
	}
}

func TestDestinoPrivadoDenegado(t *testing.T) {
	_, url := servidorPruebaProduccion(t)
	for i, host := range []string{"10.1.2.3", "172.16.5.4", "192.168.1.1", "169.254.1.1", "::1", "fd00::1"} {
		p := cierreDeDestino(t, url, uint32(i+1), tipoFlujoTCP, host, 443)
		if p.carga[0] != motivoInfoInvalida {
			t.Fatalf("%s: motivo=0x%02x, quería 0x41", host, p.carga[0])
		}
	}
}

func TestDestinoAjenoDenegado(t *testing.T) {
	_, url := servidorPruebaProduccion(t)
	p := cierreDeDestino(t, url, 1, tipoFlujoTCP, "mal.example", 443)
	if p.carga[0] != motivoDestinoBloqueado {
		t.Fatalf("destino ajeno: motivo=0x%02x, quería 0x48", p.carga[0])
	}
}

func TestPuertoDistintoDe443Denegado(t *testing.T) {
	_, url := servidorPruebaProduccion(t)
	p := cierreDeDestino(t, url, 1, tipoFlujoTCP, "repo1.maven.org", 80)
	if p.carga[0] != motivoInfoInvalida {
		t.Fatalf("puerto 80: motivo=0x%02x, quería 0x41", p.carga[0])
	}
}

func TestUDPSinDestinoAutorizado(t *testing.T) {
	_, url := servidorPruebaProduccion(t)
	p := cierreDeDestino(t, url, 1, tipoFlujoUDP, "repo1.maven.org", 443)
	if p.carga[0] != motivoDestinoBloqueado {
		t.Fatalf("UDP a 443: motivo=0x%02x, quería 0x48", p.carga[0])
	}
}

// servidorPruebaInyectado sustituye DNS y dial por falsificaciones: no consulta
// la red real, pero mantiene la política de producción del destino.
func servidorPruebaInyectado(t *testing.T,
	resolver func(context.Context, string) ([]net.IPAddr, error),
	dialer func(context.Context, string, string) (net.Conn, error),
) (*httptest.Server, string) {
	t.Helper()
	allow, err := nuevaAllowlist(false, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := nuevoServidor(allow, 64, 8)
	srv.resolver = resolver
	srv.dialer = dialer
	s := httptest.NewServer(srv)
	t.Cleanup(s.Close)
	return s, s.URL
}

// TestDestinoAutorizadoPermitido falsifica el caso que la auditoría encontró
// roto: los dos hosts autorizados resuelven a una IP pública y el CONNECT debe
// llegar a Dial, sin CLOSE, y hacer eco en el socket local del test.
func TestDestinoAutorizadoPermitido(t *testing.T) {
	hostLocal, puertoLocal := ecoTCP(t)
	local := net.JoinHostPort(hostLocal, strconv.Itoa(int(puertoLocal)))
	const ipPublica = "93.184.216.34"

	type llamada struct{ red, dir string }
	llamadas := make(chan llamada, 4)
	resolver := func(ctx context.Context, host string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP(ipPublica)}}, nil
	}
	dialer := func(ctx context.Context, red, dir string) (net.Conn, error) {
		llamadas <- llamada{red: red, dir: dir}
		return net.DialTimeout("tcp", local, 2*time.Second)
	}

	_, url := servidorPruebaInyectado(t, resolver, dialer)
	cl := abrirCliente(t, url, origenProduccion)
	ch := lectorFondo(cl.ws)
	if p := esperarPaquete(t, ch); p.tipo != tipoContinue || p.streamID != 0 {
		t.Fatalf("CONTINUE inicial: tipo=0x%02x stream=%d", p.tipo, p.streamID)
	}

	for i, host := range []string{"repo1.maven.org", "repo.maven.apache.org"} {
		id := uint32(i + 1)
		cl.connect(id, tipoFlujoTCP, host, puertoDestino)
		cl.enviar(tipoData, id, []byte("hola"))

		p := esperarPaquete(t, ch)
		if p.tipo == tipoClose {
			motivo := byte(0)
			if len(p.carga) > 0 {
				motivo = p.carga[0]
			}
			t.Fatalf("%s: CLOSE inesperado con motivo 0x%02x", host, motivo)
		}
		if p.tipo != tipoData || p.streamID != id || string(p.carga) != "hola" {
			t.Fatalf("%s: paquete tipo=0x%02x stream=%d carga=%q", host, p.tipo, p.streamID, p.carga)
		}

		select {
		case ll := <-llamadas:
			if ll.red != "tcp" || ll.dir != ipPublica+":443" {
				t.Fatalf("%s: Dial(%s, %s), quería tcp y %s:443", host, ll.red, ll.dir, ipPublica)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("%s: no se llegó a Dial", host)
		}

		select {
		case lleg := <-ch:
			if lleg.err == nil && lleg.p.tipo == tipoClose && lleg.p.streamID == id {
				t.Fatalf("%s: CLOSE posterior al eco", host)
			}
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func TestSoloDosDestinosEnProduccion(t *testing.T) {
	if len(destinosProduccion) != 2 ||
		destinosProduccion["repo1.maven.org"] != puertoDestino ||
		destinosProduccion["repo.maven.apache.org"] != puertoDestino {
		t.Fatalf("destinos de producción: %v", destinosProduccion)
	}
}

func TestLimiteMemoriaActivo(t *testing.T) {
	anterior := debug.SetMemoryLimit(limiteMemoria)
	t.Cleanup(func() { debug.SetMemoryLimit(anterior) })

	fijarLimiteMemoria()
	if actual := debug.SetMemoryLimit(limiteMemoria); actual != limiteMemoria {
		t.Fatalf("límite de memoria activo=%d, quería %d", actual, limiteMemoria)
	}
}

// La tabla la publica la spec v1.2 en
// https://github.com/MercuryWorkshop/wisp-protocol/blob/v1/protocol.md
func TestMotivosCierreSegunSpec(t *testing.T) {
	tabla := map[string]struct {
		valor    byte
		esperado byte
	}{
		"sin especificar":   {motivoCierreGenerico, 0x01},
		"voluntario":        {motivoCierreVoluntario, 0x02},
		"error de red":      {motivoErrorRed, 0x03},
		"info inválida":     {motivoInfoInvalida, 0x41},
		"host inalcanzable": {motivoHostInalcanzable, 0x42},
		"tiempo agotado":    {motivoTiempoAgotado, 0x43},
		"rechazado":         {motivoConexionRechazada, 0x44},
		"transferencia":     {motivoTransferenciaAgotada, 0x47},
		"bloqueado":         {motivoDestinoBloqueado, 0x48},
		"limitado":          {motivoLimitado, 0x49},
	}
	for nombre, entrada := range tabla {
		if entrada.valor != entrada.esperado {
			t.Errorf("%s: 0x%02x, la spec dice 0x%02x", nombre, entrada.valor, entrada.esperado)
		}
	}
}

// Guarda del origen del panel local: cerrado por defecto, solo se abre si el
// operador lo añade con -origenes (o con -dev en desarrollo).
func TestOrigenPanelLocalSoloSiSeAnade(t *testing.T) {
	cerrado, err := nuevaAllowlist(false, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cerrado.permite("http://127.0.0.1:8801") {
		t.Fatal("el origen de desarrollo quedó abierto sin -origenes/-dev")
	}
	abierto, err := nuevaAllowlist(false, []string{"http://127.0.0.1:8801"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !abierto.permite("http://127.0.0.1:8801") {
		t.Fatal("-origenes no añadió el origen del panel")
	}
}

// ---------- segundo nivel de acceso: /wisp-general/ ----------

const (
	origenGeneralPrueba = "https://general.example"
	ipPublicaPrueba     = "93.184.216.34"
)

type llamadaDial struct {
	red string
	dir string
}

// servidorGeneralInyectado levanta el endpoint general con DNS y dial
// falsificados: las pruebas no consultan la red real. conOrien representa
// -origenes-generales; cuando es falso la allowlist general queda vacía.
func servidorGeneralInyectado(t *testing.T, conOrigen bool,
	resolver func(context.Context, string) ([]net.IPAddr, error),
	dialer func(context.Context, string, string) (net.Conn, error),
) (*httptest.Server, string) {
	t.Helper()
	var generales []string
	if conOrigen {
		generales = []string{origenGeneralPrueba}
	}
	allow, err := nuevaAllowlist(false, nil, generales)
	if err != nil {
		t.Fatal(err)
	}
	srv := nuevoServidor(allow, 64, 8)
	srv.generalHabilitado = true
	srv.resolver = resolver
	srv.dialer = dialer
	s := httptest.NewServer(srv)
	t.Cleanup(s.Close)
	return s, s.URL
}

func resolverFijo(direcciones ...string) func(context.Context, string) ([]net.IPAddr, error) {
	ips := make([]net.IPAddr, 0, len(direcciones))
	for _, direccion := range direcciones {
		ips = append(ips, net.IPAddr{IP: net.ParseIP(direccion)})
	}
	return func(context.Context, string) ([]net.IPAddr, error) { return ips, nil }
}

func dialEco(destino string, llamadas chan<- llamadaDial) func(context.Context, string, string) (net.Conn, error) {
	return func(_ context.Context, red, dir string) (net.Conn, error) {
		llamadas <- llamadaDial{red: red, dir: dir}
		return net.DialTimeout("tcp", destino, 2*time.Second)
	}
}

func dialSinRed(context.Context, string, string) (net.Conn, error) {
	return nil, net.ErrClosed
}

// example.com, su forma totalmente cualificada y un host de 251 caracteres
// (host:puerto pasaría de 253) llegan a Dial por TCP contra la IP resuelta.
func TestDestinoGeneralAutorizadoConEco(t *testing.T) {
	hostLocal, puertoLocal := ecoTCP(t)
	local := net.JoinHostPort(hostLocal, strconv.Itoa(int(puertoLocal)))
	llamadas := make(chan llamadaDial, 8)
	_, url := servidorGeneralInyectado(t, true, resolverFijo(ipPublicaPrueba), dialEco(local, llamadas))

	cl := abrirClienteRuta(t, url, origenGeneralPrueba, "/wisp-general/")
	ch := lectorFondo(cl.ws)
	if p := esperarPaquete(t, ch); p.tipo != tipoContinue || p.streamID != 0 {
		t.Fatalf("CONTINUE inicial: tipo=0x%02x stream=%d", p.tipo, p.streamID)
	}

	etiqueta := strings.Repeat("a", 62)
	hostLargo := strings.Join([]string{etiqueta, etiqueta, etiqueta, etiqueta}, ".")
	if len(hostLargo) != 251 {
		t.Fatalf("host largo: longitud=%d, quería 251", len(hostLargo))
	}
	for i, host := range []string{"example.com", "example.com.", hostLargo} {
		id := uint32(i + 1)
		cl.connect(id, tipoFlujoTCP, host, puertoDestino)
		cl.enviar(tipoData, id, []byte("hola"))

		p := esperarPaquete(t, ch)
		if p.tipo == tipoClose {
			motivo := byte(0)
			if len(p.carga) > 0 {
				motivo = p.carga[0]
			}
			t.Fatalf("%s: CLOSE inesperado 0x%02x", host, motivo)
		}
		if p.tipo != tipoData || p.streamID != id || string(p.carga) != "hola" {
			t.Fatalf("%s: tipo=0x%02x stream=%d carga=%q", host, p.tipo, p.streamID, p.carga)
		}
		select {
		case ll := <-llamadas:
			quiero := ipPublicaPrueba + ":443"
			if ll.red != "tcp" || ll.dir != quiero {
				t.Fatalf("%s: Dial(%s, %s), quería tcp y %s", host, ll.red, ll.dir, quiero)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("%s: no se llegó a Dial", host)
		}
	}
}

func TestDestinoGeneralRechazado(t *testing.T) {
	_, url := servidorGeneralInyectado(t, true, resolverFijo(ipPublicaPrueba), dialSinRed)
	casos := []struct {
		nombre string
		tipo   byte
		host   string
		puerto uint16
		motivo byte
	}{
		{"literal IPv4", tipoFlujoTCP, "127.0.0.1", puertoDestino, motivoInfoInvalida},
		{"privada", tipoFlujoTCP, "10.1.2.3", puertoDestino, motivoInfoInvalida},
		{"literal IPv6", tipoFlujoTCP, "::1", puertoDestino, motivoInfoInvalida},
		{"CGNAT literal", tipoFlujoTCP, "100.64.1.1", puertoDestino, motivoInfoInvalida},
		{"documentacion literal", tipoFlujoTCP, "192.0.2.1", puertoDestino, motivoInfoInvalida},
		{"trescientos catorce caracteres", tipoFlujoTCP,
			strings.Join([]string{
				strings.Repeat("a", 62), strings.Repeat("b", 62), strings.Repeat("c", 62),
				strings.Repeat("d", 62), strings.Repeat("e", 62),
			}, "."), puertoDestino, motivoInfoInvalida},
		{"xn--", tipoFlujoTCP, "xn--", puertoDestino, motivoInfoInvalida},
		{"punto punto", tipoFlujoTCP, "../", puertoDestino, motivoInfoInvalida},
		{"espacio interior", tipoFlujoTCP, "ejemplo .com", puertoDestino, motivoInfoInvalida},
		{"localhost", tipoFlujoTCP, "localhost", puertoDestino, motivoInfoInvalida},
		{"localhost con punto", tipoFlujoTCP, "localhost.", puertoDestino, motivoInfoInvalida},
		{"puerto 80", tipoFlujoTCP, "example.com", 80, motivoInfoInvalida},
		{"UDP", tipoFlujoUDP, "example.com", puertoDestino, motivoDestinoBloqueado},
	}
	for i, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			p := cierreDeDestinoEn(t, url, "/wisp-general/", origenGeneralPrueba,
				uint32(i+1), caso.tipo, caso.host, caso.puerto)
			if len(p.carga) == 0 || p.carga[0] != caso.motivo {
				t.Fatalf("%s:%d: motivo=0x%02x, quería 0x%02x",
					caso.host, caso.puerto, p.carga[0], caso.motivo)
			}
		})
	}
}

// La comprobación de IP se aplica a todas las respuestas de DNS, no solo a la
// primera que se dialea: un rebinding parcial también se cierra.
func TestDestinoGeneralIpResueltaNoEnrutable(t *testing.T) {
	casos := []struct {
		nombre      string
		direcciones []string
	}{
		{"CGNAT", []string{"100.64.1.1"}},
		{"documentacion", []string{"192.0.2.1"}},
		{"benchmarking", []string{"198.18.0.1"}},
		{"documentacion IPv6", []string{"2001:db8::1"}},
		{"publica y reservada", []string{ipPublicaPrueba, "192.0.2.1"}},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			_, url := servidorGeneralInyectado(t, true, resolverFijo(caso.direcciones...), dialSinRed)
			p := cierreDeDestinoEn(t, url, "/wisp-general/", origenGeneralPrueba,
				1, tipoFlujoTCP, "example.com", puertoDestino)
			if len(p.carga) == 0 || p.carga[0] != motivoInfoInvalida {
				t.Fatalf("%v: motivo=0x%02x, quería 0x41", caso.direcciones, p.carga[0])
			}
		})
	}
}

func TestExampleComBloqueadoConDestinosMaven(t *testing.T) {
	_, url := servidorPruebaProduccion(t)
	p := cierreDeDestino(t, url, 1, tipoFlujoTCP, "example.com", puertoDestino)
	if len(p.carga) == 0 || p.carga[0] != motivoDestinoBloqueado {
		t.Fatalf("example.com por /wisp/: motivo=0x%02x, quería 0x48", p.carga[0])
	}
}

func TestEndpointGeneralNoExisteSinBandera(t *testing.T) {
	s, url := servidorPrueba(t)
	defer s.Close()
	for _, ruta := range []string{"/wisp-general/", "/wisp-general", "/otro/", "/"} {
		resp, err := intentarHandshakeRuta(t, url, origenProduccion, ruta)
		if err == nil {
			t.Fatalf("%s: handshake aceptado sin -destinos general: resp=%v", ruta, resp)
		}
		if resp == nil || resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s: resp=%v err=%v, quería 404", ruta, resp, err)
		}
	}
}

func TestEndpointGeneralExigeOrigenesPropios(t *testing.T) {
	allow, err := nuevaAllowlist(false, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := nuevoServidor(allow, 64, 8)
	srv.generalHabilitado = true
	s := httptest.NewServer(srv)
	defer s.Close()

	resp, err := intentarHandshakeRuta(t, s.URL, origenProduccion, "/wisp/")
	if err != nil || resp == nil || resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("/wisp/ sin -origenes-generales: resp=%v err=%v, quería 101", resp, err)
	}
	resp, err = intentarHandshakeRuta(t, s.URL, origenProduccion, "/wisp-general/")
	if err == nil {
		t.Fatalf("general abierto sin -origenes-generales: resp=%v", resp)
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("general sin origenes propios: resp=%v err=%v, quería 403", resp, err)
	}
}

// Las dos allowlists son independientes en los dos sentidos: el origen de
// producción no abre el general y el origen general no abre el Maven.
func TestSeparacionDeOrigenesEntrePaths(t *testing.T) {
	_, url := servidorGeneralInyectado(t, true, resolverFijo(ipPublicaPrueba), dialSinRed)
	for _, ruta := range []string{"/wisp/", "/wisp-general/"} {
		resp, err := intentarHandshakeRuta(t, url, "https://mal.example", ruta)
		if err == nil {
			t.Fatalf("%s: origen ajeno aceptado: resp=%v", ruta, resp)
		}
		if resp == nil || resp.StatusCode != http.StatusForbidden {
			t.Fatalf("%s con origen ajeno: resp=%v err=%v, quería 403", ruta, resp, err)
		}
	}
	for _, caso := range []struct {
		origen string
		ruta   string
	}{
		{origenProduccion, "/wisp-general/"},
		{origenGeneralPrueba, "/wisp/"},
	} {
		resp, err := intentarHandshakeRuta(t, url, caso.origen, caso.ruta)
		if err == nil {
			t.Fatalf("%s con %s: handshake aceptado: resp=%v", caso.ruta, caso.origen, resp)
		}
		if resp == nil || resp.StatusCode != http.StatusForbidden {
			t.Fatalf("%s con %s: resp=%v err=%v, quería 403", caso.ruta, caso.origen, resp, err)
		}
	}
}

func TestAllowlistGeneralNormalizaYEsIndependiente(t *testing.T) {
	a, err := nuevaAllowlist(true, nil, []string{"HTTPS://General.Example/"})
	if err != nil {
		t.Fatal(err)
	}
	if !a.permiteGeneral("https://GENERAL.example") {
		t.Fatal("la normalización en minúsculas rechazó el origen general")
	}
	if a.permiteGeneral(origenProduccion) {
		t.Fatal("el origen de producción se heredó en la allowlist general")
	}
	if a.permiteGeneral("http://127.0.0.1:8801") {
		t.Fatal("-dev se heredó en la allowlist general")
	}
	if a.permite(origenGeneralPrueba) {
		t.Fatal("el origen general se añadió a la allowlist Maven")
	}
}
