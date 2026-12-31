package main

// wisp-general-get es el comando de un solo disparo para pedir una URL por el relay
// general. No es un demonio: la petición llega en `go.env` (APKC_WISP_REQ), con
// `nivel: "general"` y la ruta OPFS del bundle de CAs; el PEM nunca viaja en el
// entorno. Se valida todo antes de tocar la red. La salida es una sola línea con
// la marca de `wisp-get` y un JSON con la forma exacta de `respuestaRedWisp` del
// intérprete, para que el hospedador pueda entregárselo en una segunda ejecución
// mediante APKC_RED_RESPUESTAS.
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

// huellaOficialCASWisp es el sha256 del bundle de 118 CAs que la página escribe
// en OPFS antes de llamar a este comando. Está fijado también en
// studio/cas-wisp.js. Solo se compara: la autoridad es el contenido leído del
// fichero y su comprobación con CargarCAsPEMFijadas, nunca este texto.
const huellaOficialCASWisp = "69d60370b6d680784c6be5dfbf5065e794d9333042a8af5099712536938b350b"

// huellaOficialBytes convierte la huella fija del código a bytes. No decodifica
// datos del wire: si la constante dejara de ser sha256 hexadecimal, esto falla
// en vez de dejar una huella de ceros que pudiera aceptar otro bundle.
func huellaOficialBytes() [sha256.Size]byte {
	decodificada, err := hex.DecodeString(huellaOficialCASWisp)
	if err != nil || len(decodificada) != sha256.Size {
		panic("wisp general: la huella oficial de CAs no es un sha256 hexadecimal")
	}
	var huella [sha256.Size]byte
	copy(huella[:], decodificada)
	return huella
}

const (
	plazoGeneral      = 15 * time.Second // deadline de la respuesta entera
	topeLineaGeneral  = 32 << 10         // cabeceras y marco: 32 KiB en total, nunca más
	topeCuerpoGeneral = 8 << 20          // cuerpo: 8 MiB, rechazado antes de copiar
	topeChunksGeneral = 4096             // número máximo de chunks, incluido el último
	topeChunkGeneral  = 1 << 20          // 1 MiB por chunk, antes de leer sus datos
)

// peticionRedGeneral es el payload que el hospedador pone en APKC_WISP_REQ. El
// campo `nivel` separa esta puerta de la de Maven: solo "general" llega aquí.
// `ruta_cas` señala el bundle que la página acaba de escribir en OPFS; el PEM
// no forma parte del payload.
type peticionRedGeneral struct {
	Nivel   string `json:"nivel"`
	Relay   string `json:"relay"`
	URL     string `json:"url"`
	RutaCAS string `json:"ruta_cas"`
	Huella  string `json:"huella"`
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

	// La huella del wire solo se compara con la fijada en el código: nunca se
	// usa para validar el bundle. Eso lo hace CargarCAsPEMFijadas con la huella
	// oficial, después de leer el PEM desde OPFS.
	if peticion.Huella != huellaOficialCASWisp {
		return vacia, fmt.Errorf("red general: la huella de CAs no es la oficial fijada en el código; recibida %q",
			peticion.Huella)
	}
	if peticion.RutaCAS == "" {
		return vacia, errors.New("red general: falta la ruta del bundle de CAs en OPFS")
	}
	bundle, err := os.ReadFile(peticion.RutaCAS)
	if err != nil {
		return vacia, fmt.Errorf("red general: no se pudo leer el bundle de CAs desde OPFS: %w", err)
	}
	pool, err := CargarCAsPEMFijadas(bundle, huellaOficialBytes())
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

// getHTTPGeneral manda un GET con `Connection: close` y lee la respuesta con
// tope de cabeceras (32 KiB) y de cuerpo (8 MiB). Acepta un `Content-Length`
// canónico o un `Transfer-Encoding: chunked` estricto, nunca los dos a la vez.
// Sin ninguno de los dos se rechaza entera: no se lee hasta el cierre, para no
// inventar dónde acaba el cuerpo. El cuerpo chunked se lee byte a byte de la
// conexión; jamás se compone a partir de la cabecera.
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
				if len(linea) == 0 || linea[len(linea)-1] != '\r' {
					return "", errors.New("red general: cabecera exige CRLF")
				}
				texto := string(linea[:len(linea)-1])
				if !lineaHTTPValida(texto) {
					return "", errors.New("red general: control inválido en cabecera")
				}
				return texto, nil
			}
			linea = append(linea, b)
		}
	}

	lineaEstado, err := leerLinea()
	if err != nil {
		return vacia, err
	}
	partes := strings.SplitN(lineaEstado, " ", 3)
	if len(partes) < 2 || (partes[0] != "HTTP/1.1" && partes[0] != "HTTP/1.0") {
		return vacia, fmt.Errorf("red general: línea de estado HTTP no válida: %q", lineaEstado)
	}
	codigo, err := longitudHTTP(partes[1], 599)
	if err != nil || len(partes[1]) != 3 || codigo < 100 || codigo > 599 {
		return vacia, fmt.Errorf("red general: código HTTP no válido: %q", partes[1])
	}

	cabeceras := make(map[string]string)
	largo := -1
	chunked := false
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
		if !nombreHTTPValido(clave) {
			return vacia, errors.New("red general: nombre de cabecera inválido")
		}
		valor = strings.TrimSpace(valor)
		if strings.EqualFold(clave, "Transfer-Encoding") {
			if chunked || largo >= 0 {
				return vacia, errors.New("red general: Transfer-Encoding repetido o junto a Content-Length")
			}
			// Solo la forma exacta `chunked`: listas, parámetros y
			// codificaciones ajenas se rechazan sin leer el cuerpo.
			if !strings.EqualFold(valor, "chunked") {
				return vacia, fmt.Errorf("red general: Transfer-Encoding %q no admitido; solo «chunked»", valor)
			}
			chunked = true
		}
		if strings.EqualFold(clave, "Content-Length") {
			if largo != -1 || chunked {
				return vacia, errors.New("red general: Content-Length repetido o junto a Transfer-Encoding")
			}
			largo, err = longitudHTTP(valor, topeCuerpoGeneral)
			if err != nil {
				return vacia, fmt.Errorf("red general: Content-Length %q fuera de 0..%d bytes", valor, topeCuerpoGeneral)
			}
		}
		cabeceras[clave] = valor
	}
	if !chunked && largo < 0 {
		return vacia, errors.New("red general: la respuesta no trae Content-Length ni Transfer-Encoding: chunked; no se lee hasta el cierre")
	}

	var cuerpo []byte
	if chunked {
		cuerpo, err = leerCuerpoChunkedGeneral(lector, &consumido)
		if err != nil {
			return vacia, err
		}
	} else {
		cuerpo, err = leerCuerpoLongitudWISP(lector, largo)
		if err != nil {
			return vacia, fmt.Errorf("red general: %w", err)
		}
	}
	return respuestaHTTPGeneral{
		Codigo:    codigo,
		Estado:    strings.Join(partes[2:], " "),
		Cabeceras: cabeceras,
		Cuerpo:    cuerpo,
	}, nil
}

// esHexGeneral reconoce solo los dígitos hexadecimales: ni signos, ni
// espacios, ni extensiones, ni otros caracteres de una línea de tamaño.
func esHexGeneral(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// leerCuerpoChunkedGeneral lee el cuerpo de la conexión con gramática estricta:
// tamaño hexadecimal + CRLF, datos + CRLF, último chunk cero, trailer vacío y
// fin del flujo. `consumido` comparte el presupuesto de 32 KiB de las cabeceras
// con las líneas del marco; los datos del cuerpo no cuentan para ese tope, pero
// sí para el de 8 MiB. Nada del cuerpo se compone: cada byte llega del lector.
func leerCuerpoChunkedGeneral(lector *bufio.Reader, consumido *int) ([]byte, error) {
	return leerCuerpoChunkedWISP(lector, consumido, topeCuerpoGeneral)
}

func leerCuerpoChunkedWISP(lector *bufio.Reader, consumido *int, topeCuerpo int) ([]byte, error) {
	leerLineaCRLF := func() (string, error) {
		var linea []byte
		for {
			if *consumido >= topeLineaGeneral {
				return "", errors.New("red general: marco HTTP demasiado largo")
			}
			b, err := lector.ReadByte()
			if err != nil {
				return "", fmt.Errorf("red general: marco chunked cortado: %w", err)
			}
			*consumido++
			if b == '\n' {
				if len(linea) == 0 || linea[len(linea)-1] != '\r' {
					return "", errors.New("red general: el marco chunked exige CRLF")
				}
				return string(linea[:len(linea)-1]), nil
			}
			linea = append(linea, b)
		}
	}

	var cuerpo []byte
	for numero := 0; numero < topeChunksGeneral; numero++ {
		talla, err := leerLineaCRLF()
		if err != nil {
			return nil, err
		}
		if strings.Contains(talla, ";") {
			return nil, fmt.Errorf("red general: extensiones de chunk no admitidas: %q", talla)
		}
		if !esHexGeneral(talla) {
			return nil, fmt.Errorf("red general: tamaño de chunk no hexadecimal: %q", talla)
		}
		n, err := strconv.ParseUint(talla, 16, 64)
		if err != nil {
			return nil, fmt.Errorf("red general: tamaño de chunk no válido: %q", talla)
		}
		if n > topeChunkGeneral {
			return nil, fmt.Errorf("red general: chunk de %d bytes supera el tope de %d", n, topeChunkGeneral)
		}
		if n > uint64(topeCuerpo-len(cuerpo)) {
			return nil, fmt.Errorf("red general: cuerpo chunked supera el tope de %d bytes", topeCuerpo)
		}
		if n == 0 {
			trailer, err := leerLineaCRLF()
			if err != nil {
				return nil, err
			}
			if trailer != "" {
				return nil, fmt.Errorf("red general: trailer no vacío: %q", trailer)
			}
			var extra [1]byte
			leido, err := lector.Read(extra[:])
			if leido > 0 {
				return nil, fmt.Errorf("red general: hay bytes después del trailer final: leídos %d", leido)
			}
			if err != io.EOF {
				return nil, fmt.Errorf("red general: el cuerpo chunked no terminó con EOF: %v", err)
			}
			return cuerpo, nil
		}
		offset := len(cuerpo)
		cuerpo = append(cuerpo, make([]byte, int(n))...)
		if _, err := io.ReadFull(lector, cuerpo[offset:]); err != nil {
			return nil, fmt.Errorf("red general: no se pudo leer el chunk de %d bytes: %w", n, err)
		}
		var fin [2]byte
		if _, err := io.ReadFull(lector, fin[:]); err != nil {
			return nil, fmt.Errorf("red general: falta el CRLF tras el chunk: %w", err)
		}
		if fin[0] != '\r' || fin[1] != '\n' {
			return nil, errors.New("red general: falta el CRLF tras el chunk")
		}
	}
	return nil, fmt.Errorf("red general: más de %d chunks", topeChunksGeneral)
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
