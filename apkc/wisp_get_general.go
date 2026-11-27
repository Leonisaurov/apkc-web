package main

// wisp-general-get es el comando de un solo disparo para pedir una URL por el relay
// general. No es un demonio: la petición llega en `go.env` (APKC_WISP_REQ), con
// `nivel: "general"`, y se valida toda antes de tocar la red. La salida es una sola
// línea con la marca de `wisp-get` y un JSON con la forma exacta de
// `respuestaRedWisp` del intérprete, para que el hospedador pueda entregárselo en
// una segunda ejecución mediante APKC_RED_RESPUESTAS.
//
// El cuerpo nunca se inventa: cualquier rechazo de política, de huella o de
// transporte devuelve error y una salida vacía, sin línea de marca.

import (
	"bufio"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// contratoRedGeneral viaja en el User-Agent del GET; no abre ninguna puerta.
const contratoRedGeneral = "apkc-red/1"

const (
	plazoGeneral      = 15 * time.Second // deadline de la respuesta entera
	topeLineaGeneral  = 32 << 10         // cabeceras: 32 KiB en total, nunca más
	topeCuerpoGeneral = 8 << 20          // cuerpo: 8 MiB, rechazado antes de copiar
)

// peticionRedGeneral es el payload que el hospedador pone en APKC_WISP_REQ. El
// campo `nivel` separa esta puerta de la de Maven: solo "general" llega aquí.
type peticionRedGeneral struct {
	Nivel  string `json:"nivel"`
	Relay  string `json:"relay"`
	URL    string `json:"url"`
	PEM    string `json:"pem"`
	Huella string `json:"huella"`
}

// salidaRedGeneral tiene exactamente los campos que el intérprete lee de
// APKC_RED_RESPUESTAS. `estado` es una etiqueta informativa; los otros tres
// campos son los bytes reales que vio el transporte.
type salidaRedGeneral struct {
	URL       string            `json:"url"`
	Estado    string            `json:"estado"`
	Codigo    int               `json:"codigo"`
	Cabeceras map[string]string `json:"cabeceras"`
	Cuerpo    string            `json:"cuerpo"`
}

// respuestaHTTPGeneral es lo que devuelve el transporte, antes de convertirlo
// en la salida del intérprete.
type respuestaHTTPGeneral struct {
	Codigo    int
	Estado    string
	Cabeceras map[string]string
	Cuerpo    []byte
}

// obtenerRedGeneral es la costura de la prueba: el camino real pasa por
// ConectarWISP/AbrirTLSWISP y la falsificación sirve la respuesta por net.Pipe.
type obtenerRedGeneral func(cfg ConfigWISP, pool *x509.CertPool, host string, puerto uint16, ruta string) (respuestaHTTPGeneral, error)

// obtenerGeneralConWISP monta TLS dentro del relay general y devuelve la
// respuesta sin inventar nada. La allowlist y las CAs vienen ya validadas.
func obtenerGeneralConWISP(cfg ConfigWISP, pool *x509.CertPool, host string, puerto uint16, ruta string) (respuestaHTTPGeneral, error) {
	var vacia respuestaHTTPGeneral
	cfg.RootCAs = pool
	cliente, err := ConectarWISP(cfg)
	if err != nil {
		return vacia, err
	}
	defer cliente.Cerrar()
	conn, err := AbrirTLSWISP(cliente, host, puerto, cfg)
	if err != nil {
		return vacia, err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(plazoGeneral)); err != nil {
		return vacia, fmt.Errorf("red general: no se pudo fijar el plazo: %w", err)
	}
	return getHTTPGeneral(conn, host, ruta)
}

// resolverRedGeneral valida la petición, carga las CAs con huella fija y solo
// después llama al transporte. Cualquier fallo devuelve salida vacía y error.
func resolverRedGeneral(peticion peticionRedGeneral, obtener obtenerRedGeneral) (salidaRedGeneral, error) {
	var vacia salidaRedGeneral
	if peticion.Nivel != "general" {
		return vacia, fmt.Errorf("red general: nivel %q no reconocido; se esperaba %q", peticion.Nivel, "general")
	}
	// El relay general no se negocia ni se normaliza: una sola URL exacta.
	if peticion.Relay != relayPropioGeneralWISP {
		return vacia, fmt.Errorf("%w: se esperaba exactamente %q; recibido %q",
			ErrRelayNoAutorizado, relayPropioGeneralWISP, peticion.Relay)
	}

	host, puerto, ruta, err := validarURLRedGeneral(peticion.URL)
	if err != nil {
		return vacia, err
	}

	decodificada, err := hex.DecodeString(peticion.Huella)
	if err != nil || len(decodificada) != sha256.Size {
		return vacia, fmt.Errorf("red general: la huella debe ser sha256 de 64 dígitos hexadecimales; recibida %q",
			peticion.Huella)
	}
	var huella [sha256.Size]byte
	copy(huella[:], decodificada)
	pool, err := CargarCAsPEMFijadas([]byte(peticion.PEM), huella)
	if err != nil {
		return vacia, err
	}

	// El destino general se autoriza por comparación exacta con una entrada
	// construida desde la propia URL. ValidarDestino es la última red: con la
	// allowlist cerrada, ni un puerto ajeno ni una IP pasarían aunque cambiara
	// la validación de forma de arriba.
	cfg := NuevaConfigWISP()
	cfg.Habilitado = true
	cfg.Relay = relayPropioGeneralWISP
	cfg.PermitirDestinosPersonalizados = true
	cfg.DestinosExtra = []string{host + ":443"}
	if err := cfg.Validar(); err != nil {
		return vacia, err
	}
	if err := cfg.ValidarDestino(host, 443); err != nil {
		return vacia, err
	}

	respuesta, err := obtener(cfg, pool, host, puerto, ruta)
	if err != nil {
		return vacia, err
	}
	return salidaRedGeneral{
		URL:       peticion.URL,
		Estado:    "entregada",
		Codigo:    respuesta.Codigo,
		Cabeceras: respuesta.Cabeceras,
		Cuerpo:    string(respuesta.Cuerpo),
	}, nil
}

// validarURLRedGeneral exige https, un nombre DNS con al menos dos etiquetas,
// sin credenciales, sin query ni fragmento y sin otro puerto que 443. Devuelve
// el host normalizado, el puerto y la ruta escapada para el GET.
func validarURLRedGeneral(bruto string) (string, uint16, string, error) {
	if strings.TrimSpace(bruto) == "" {
		return "", 0, "", errors.New("red general: la URL está vacía")
	}
	// `url.Parse` no distingue un «?» o un «#» vacíos de su ausencia, pero el
	// navegador sí. Se rechaza el carácter literal antes de mirar el resto.
	if strings.ContainsAny(bruto, "#?") {
		return "", 0, "", fmt.Errorf("red general: la URL no admite «#» ni «?»; recibida %q", bruto)
	}
	if !strings.HasPrefix(bruto, "https://") {
		return "", 0, "", fmt.Errorf("red general: la URL debe empezar por https://; recibida %q", bruto)
	}
	u, err := url.Parse(bruto)
	if err != nil {
		return "", 0, "", fmt.Errorf("red general: URL inválida: %w", err)
	}
	if u.Scheme != "https" || u.User != nil {
		return "", 0, "", fmt.Errorf("red general: se espera https sin credenciales; recibida %q", bruto)
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", 0, "", errors.New("red general: la URL no admite query ni fragmento")
	}
	if u.Host == "" {
		return "", 0, "", errors.New("red general: la URL no tiene host")
	}

	host := normalizarHost(u.Hostname())
	if net.ParseIP(host) != nil || !hostMavenValido(host) {
		return "", 0, "", fmt.Errorf("red general: se espera un nombre DNS con al menos dos etiquetas; no se admiten IP ni localhost; recibido %q", u.Hostname())
	}

	puertoTexto := u.Port()
	if puertoTexto != "" && puertoTexto != "443" {
		return "", 0, "", fmt.Errorf("red general: solo se abre el puerto 443; recibido %q", puertoTexto)
	}

	ruta := u.EscapedPath()
	if ruta == "" {
		ruta = "/"
	}
	if strings.ContainsAny(ruta, "\r\n") {
		return "", 0, "", errors.New("red general: la ruta contiene un salto de línea")
	}
	return host, 443, ruta, nil
}

// getHTTPGeneral manda un GET con `Connection: close`, lee la respuesta con
// tope de cabeceras y de cuerpo y exige un Content-Length canónico. Una
// respuesta sin longitud o con chunked se rechaza entera: no se lee hasta el
// cierre, para no inventar dónde acaba el cuerpo.
func getHTTPGeneral(conn net.Conn, host, ruta string) (respuestaHTTPGeneral, error) {
	var vacia respuestaHTTPGeneral
	peticion := "GET " + ruta + " HTTP/1.1\r\n" +
		"Host: " + host + "\r\n" +
		"User-Agent: " + contratoRedGeneral + "\r\n" +
		"Accept: */*\r\n" +
		"Connection: close\r\n\r\n"
	if _, err := io.WriteString(conn, peticion); err != nil {
		return vacia, fmt.Errorf("red general: no se pudo mandar el GET %q: %w", ruta, err)
	}

	lector := bufio.NewReader(conn)
	consumido := 0
	leerLinea := func() (string, error) {
		var linea []byte
		for {
			if consumido >= topeLineaGeneral {
				return "", errors.New("red general: cabeceras HTTP demasiado largas")
			}
			b, err := lector.ReadByte()
			if err != nil {
				return "", fmt.Errorf("red general: cabeceras HTTP cortadas: %w", err)
			}
			consumido++
			if b == '\n' {
				return strings.TrimSuffix(string(linea), "\r"), nil
			}
			linea = append(linea, b)
		}
	}

	lineaEstado, err := leerLinea()
	if err != nil {
		return vacia, err
	}
	partes := strings.Fields(lineaEstado)
	if len(partes) < 2 || (partes[0] != "HTTP/1.1" && partes[0] != "HTTP/1.0") {
		return vacia, fmt.Errorf("red general: línea de estado HTTP no válida: %q", lineaEstado)
	}
	codigo, err := strconv.Atoi(partes[1])
	if err != nil || codigo < 100 || codigo > 599 {
		return vacia, fmt.Errorf("red general: código HTTP no válido: %q", partes[1])
	}

	cabeceras := make(map[string]string)
	largo := -1
	for {
		linea, err := leerLinea()
		if err != nil {
			return vacia, err
		}
		if linea == "" {
			break
		}
		clave, valor, ok := strings.Cut(linea, ":")
		if !ok {
			return vacia, fmt.Errorf("red general: cabecera HTTP sin «:»: %q", linea)
		}
		clave = strings.TrimSpace(clave)
		valor = strings.TrimSpace(valor)
		if strings.EqualFold(clave, "Transfer-Encoding") {
			return vacia, errors.New("red general: Transfer-Encoding no está admitido")
		}
		if strings.EqualFold(clave, "Content-Length") {
			if largo != -1 {
				return vacia, errors.New("red general: Content-Length repetido")
			}
			largo, err = strconv.Atoi(valor)
			if err != nil || largo < 0 || largo > topeCuerpoGeneral {
				return vacia, fmt.Errorf("red general: Content-Length %q fuera de 0..%d bytes", valor, topeCuerpoGeneral)
			}
		}
		cabeceras[clave] = valor
	}
	if largo < 0 {
		return vacia, errors.New("red general: la respuesta no trae Content-Length; no se lee hasta el cierre")
	}

	cuerpo, err := io.ReadAll(io.LimitReader(lector, int64(largo)+1))
	if err != nil {
		return vacia, fmt.Errorf("red general: no se pudo leer el cuerpo: %w", err)
	}
	if len(cuerpo) != largo {
		return vacia, fmt.Errorf("red general: cuerpo de %d bytes no coincide con Content-Length %d", len(cuerpo), largo)
	}
	return respuestaHTTPGeneral{
		Codigo:    codigo,
		Estado:    strings.Join(partes[2:], " "),
		Cabeceras: cabeceras,
		Cuerpo:    cuerpo,
	}, nil
}

// redGeneralDesdeEnv lee APKC_WISP_REQ y devuelve la línea completa, con marca
// incluida. Separarla del `os.Exit` permite falsificarla con t.Setenv.
func redGeneralDesdeEnv(obtener obtenerRedGeneral) (string, error) {
	crudo := os.Getenv("APKC_WISP_REQ")
	if crudo == "" {
		return "", fmt.Errorf("red general: falta APKC_WISP_REQ en go.env")
	}
	var peticion peticionRedGeneral
	if err := json.Unmarshal([]byte(crudo), &peticion); err != nil {
		return "", fmt.Errorf("red general: APKC_WISP_REQ no es JSON válido: %w", err)
	}
	salida, err := resolverRedGeneral(peticion, obtener)
	if err != nil {
		return "", err
	}
	linea, err := json.Marshal(salida)
	if err != nil {
		return "", err
	}
	return marcaWispGet + string(linea), nil
}

func comandoWispGeneralGet() {
	linea, err := redGeneralDesdeEnv(obtenerGeneralConWISP)
	if err != nil {
		fmt.Fprintln(os.Stderr, "wisp-general-get:", err)
		os.Exit(1)
	}
	fmt.Println(linea)
}
