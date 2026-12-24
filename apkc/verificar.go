package main

// Verificar un apk con lectores propios: el punto 0.2.2 del plan, y lo único que le falta a la
// pestaña para poder decir algo sobre el apk que ella misma acaba de escribir.
//
// Los dos esquemas que esta herramienta escribe (v1 en `v1sign.go`, v2 en `apksig.go`) se comprueban
// aquí volviendo a leer el paquete desde el disco: el manifiesto se re-analiza, el digest de cada
// entrada se recalcula sobre sus bytes descomprimidos, el `.SF` se digiere otra vez sección a
// sección, y el bloque de firmas se busca antes del directorio central como lo describe el formato.
// Con el escritor solo se comparten las constantes y la función de digest; no el estado del build,
// porque un verificador que lee lo que el escritor recuerda no verifica nada.
//
// Lo que no está medido se rechaza con nombre, como en el resto del fork: se sabe leer una firma v1
// con SHA-256, una v2 con RSASSA-PKCS1-v1_5/SHA-256 de un único firmante y el `.idsig` de la v4.
// DSA, SHA-1, varios firmantes o un certificado que no empareja con su clave pública se dicen y
// no se aprueban. v3 y v3.1 se comprueban con el mismo digest de los tres tramos del paquete y la
// firma sobre signedData y los atributos de rotación contra el linaje (cadena nodo a nodo,
// certificado firmante y rotation-min-sdk-version); el SourceStamp se comprueba contra su
// entrada ZIP y los digests de los esquemas v1, v2 y v3.
// Tampoco se valida la cadena de confianza: el certificado de debug es auto-firmado
// y no hay ancla que lo respalde, así que se informa de él (asunto, serie, caducidad) sin afirmar
// que sea digno de confianza; `apksigner` hace exactamente lo mismo y lo llama "not trusted".
//
// POLÍTICA fail-closed: `apkc verify` no tiene --min-sdk-version y SIEMPRE verifica la v1 y exige
// que los certificados cuadren entre esquemas, que la raíz del linaje sea el firmante v2 y que los
// esquemas declarados en X-Android-APK-Signed estén presentes. La única excepción es el bundle: un
// .aab es JAR v1 sin APK Signing Block y no se le piden v2/v3, pero se reconoce **por contenido**
// (BundleConfig.pb sin bloque de firmas), nunca por la extensión del nombre:
// renombrar un apk a .aab no salta ninguna comprobación. Por eso rechaza cuatro paquetes que
// `apksigner verify --min-sdk-version 24` ACEPTA: v1-cert-ajeno, sf-sin-v3, v4-cert-ajeno y
// v31-sin-prueba (un v3.1 firmado por otro certificado sin proof-of-rotation; apksigner dice
// "Verified using v3.1 scheme: true" también con minSdk 18 y 33). Los tres primeros se rechazan
// con `--min-sdk-version 18` —el de v4 solo si se le pasa `--v4-signature-file`— y entonces
// apksigner coincide con apkc; el cuarto es una decisión deliberada de estrictitud, no un falso
// verde: quien quiera la política de la plataforma puede pasarle ese valor a apksigner; apkc no
// ofrece el interruptor.

import (
	"archive/zip"
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	idParV2      = uint32(0x7109871a)
	idParV3      = uint32(0xf05368c0)
	idParV3_1    = uint32(0x1b93ad61)
	idParV4      = uint32(0x42726576)
	idParRelleno = uint32(0x42726577)
	// el par del bloque de firmas que lleva el SourceStamp (§181)
	idParSourceStamp = uint32(0x6dff800d)

	// los ids de esquema que el SourceStamp usa para decir a qué esquema cubre cada firma
	esquemaSelloV1 = uint32(1)
	esquemaSelloV2 = uint32(2)
	esquemaSelloV3 = uint32(3)

	// los ids de algoritmo de digest del contenido tal como los escribe apksig dentro
	// del SourceStamp: 1 es el digest por trozos (v2/v3) y 4 el SHA-256 plano de v1.
	idDigestTroceadoSHA256 = uint32(1)
	idDigestSHA256         = uint32(4)

	// el único par de algoritmo que esta herramienta escribe y sabe verificar
	algRSASSAConSHA256 = uint32(sigAlgRSASSAWithSHA256)

	// el registro final: 22 bytes fijos y el desplazamiento del directorio central en [16:20]
	tamanoRegistroFinal = 22
	sitioDesplazamiento = 16

	// topeMetadatosV1 acota los ficheros de firma (MANIFEST.MF, .SF, bloque PKCS#7 y la
	// huella del certificado de sello). Son pequeños por formato; el tope solo impide que
	// un paquete hostil dicte cuánta memoria reserva esta verificación al leerlos.
	topeMetadatosV1 = 64 << 20
)

// prefijoPaqueteHostil es lo que verificarApk antepone al error que deja un pánico recuperado: un
// error con este prefijo no es un veredicto, es la traza de pila que no llegó a imprimirse. Es la
// única fuente del literal: la consumen el recover de producción, el detector del fuzz y su sonda.
// Es var y no const para que la prueba de cableado pueda alterarlo y comprobar que los tres lo
// siguen en vez de guardar una copia propia.
var prefijoPaqueteHostil = "paquete hostil:"

// topeEntradaV1 es el máximo que se acepta de una entrada del MANIFEST. El digest se calcula
// en flujo sobre el hash, así que el tope no protege la memoria de esta ruta: corta el coste
// de descomprimir un paquete que declare una entrada de varios GiB. Es una variable para que
// la prueba pueda bajarlo sin fabricar gigabytes.
var topeEntradaV1 int64 = 1 << 30

// verificacion es el resultado de mirar un paquete: un veredicto por esquema con sus motivos, el
// número de firmantes y lo que se puede decir del certificado sin prometer confianza.
type verificacion struct {
	entradas        int
	entradasFirmas  int
	v1              bool
	v2              bool
	v3              bool
	v31             bool
	v2Presente      bool
	v3Presente      bool
	v31Presente     bool
	v4              bool
	bundle          bool
	v4Presente      bool
	v1Motivos       []string
	v2Motivos       []string
	v3Motivos       []string
	v31Motivos      []string
	v4Motivos       []string
	notas           []string
	firmantes       int
	firmantesV3     int
	certificado     string
	certV1DER       []byte
	certV2DER       []byte
	certV3DER       []byte
	certV31DER      []byte
	digestV2        []byte
	digestV3        []byte
	sello           bool
	selloMotivos    []string
	rotacionBloques []rotacionBloque
}

// rotacionBloque es lo que un bloque v3/v3.1 dice de la rotación: el rango de SDK que
// cubre, si trae la prueba del linaje y, en su caso, el rotation-min-sdk-version.
type rotacionBloque struct {
	es31            bool
	raizDER         []byte
	minSdk          uint32
	maxSdk          uint32
	tienePrueba     bool
	tieneMinSdkAttr bool
	minSdkAttr      uint32
}

func verificar() {
	set := flag.NewFlagSet("verify", flag.ExitOnError)
	set.Parse(os.Args[2:])

	paquetes := set.Args()
	if len(paquetes) == 0 {
		LogF("verify", "apkc verify necesita el paquete: apkc verify app.apk")
	}
	if len(paquetes) > 1 {
		LogF("verify", "apkc verify mira un paquete; han sobrado nombres después de", paquetes[0], paquetes[1:])
	}

	v, err := verificarApk(paquetes[0])
	if err != nil {
		LogF("verify", err.Error())
	}
	// los dos veredictos se dicen siempre: salir al primer fallo ocultaría el estado del otro
	// esquema, y "este paquete tiene v2 y no tiene v1" es justo la frase que alguien necesita oír.
	// Un .aab solo tiene v1: pedirle v2 sería reprocharle el formato que le corresponde.
	if v.v1 {
		LogI("verify", "v1 (JAR signing): ok —", v.entradasFirmas, "entradas con su digest y la firma PKCS#7 verificada")
	} else {
		LogE("verify", "v1 (JAR signing): mal —", strings.Join(v.v1Motivos, " — "))
	}
	if !v.bundle {
		if v.v2 {
			LogI("verify", "v2 (APK Signature Scheme v2): ok —", v.entradas, "entradas cubiertas por el digest del bloque")
		} else {
			LogE("verify", "v2 (APK Signature Scheme v2): mal —", strings.Join(v.v2Motivos, " — "))
		}
		if v.v3 {
			LogI("verify", "v3 (APK Signature Scheme v3): ok —", v.firmantesV3, "firmante(s), digest y firma sobre los datos firmados verificados")
		} else if len(v.v3Motivos) > 0 {
			LogE("verify", "v3 (APK Signature Scheme v3): mal —", strings.Join(v.v3Motivos, " — "))
		}
		if v.v31 {
			LogI("verify", "v3.1 (APK Signature Scheme v3.1): ok —", v.firmantesV3, "firmante(s), digest y firma verificados")
		} else if len(v.v31Motivos) > 0 {
			LogE("verify", "v3.1 (APK Signature Scheme v3.1): mal —", strings.Join(v.v31Motivos, " — "))
		}
		if v.sello {
			LogI("verify", "SourceStamp: ok — certificado de sello y firmas de los esquemas verificados")
		} else if len(v.selloMotivos) > 0 {
			LogE("verify", "SourceStamp: mal —", strings.Join(v.selloMotivos, " — "))
		}
		if v.v4Presente {
			if v.v4 {
				LogI("verify", "v4 (APK Signature Scheme v4): ok — árbol de verity y firma del .idsig")
			} else {
				LogE("verify", "v4 (APK Signature Scheme v4): mal —", strings.Join(v.v4Motivos, " — "))
			}
		}
	}
	if v.certificado != "" {
		LogI("verify", "certificado", v.certificado, "· firmantes", v.firmantes,
			"· la cadena de confianza no se valida: no hay ancla")
	}
	for _, nota := range v.notas {
		LogW("verify", nota)
	}
	if !v.v1 || (!v.bundle && !v.v2) || (len(v.v3Motivos) > 0 && !v.v3) ||
		(len(v.v31Motivos) > 0 && !v.v31) || (v.v4Presente && !v.v4) ||
		(len(v.selloMotivos) > 0 && !v.sello) {
		os.Exit(1)
	}
}

// verificarApk abre el paquete como lo abriría cualquier lector: archive/zip para listar y leer las
// entradas, y el descriptor del fichero para los tramos crudos que necesita el digest de la v2.
func verificarApk(ruta string) (v *verificacion, err error) {
	// el paquete es entrada de fuera: si un tramo que se cree acotado tumba el proceso, lo que se
	// devuelve es un motivo con nombre y no una traza de pila
	defer func() {
		if r := recover(); r != nil {
			v, err = nil, fmt.Errorf("%s %v", prefijoPaqueteHostil, r)
		}
	}()
	f, err := os.Open(ruta)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	zr, err := zip.NewReader(f, info.Size())
	if err != nil {
		return nil, fmt.Errorf("el paquete no se puede listar: %w", err)
	}

	v = &verificacion{entradas: len(zr.File)}
	// Un bundle es un zip firmado como JAR: no tiene bloque v2/v3, y pedirle uno sería
	// reprocharle el formato que le corresponde. El modo se decide por CONTENIDO, no por
	// la extensión: basta renombrar un apk a .aab para que un verificador que mire el
	// sufijo salte v2/v3, la coherencia de firmantes y X-Android-APK-Signed y dé un falso
	// verde (medido con v1-cert-ajeno y v4-cert-ajeno renombrados). Exigimos la marca de
	// bundle (BundleConfig.pb en la raíz) y la ausencia de APK Signing Block; la extensión
	// no se consulta.
	if esBundlePorContenido(zr, f, info.Size()) {
		v.bundle = true
		v.verificarV1(zr)
		v.notas = append(v.notas,
			"el paquete es un .aab (bundle por contenido: BundleConfig.pb sin bloque de firmas): la firma es JAR v1 y no lleva bloque v2/v3")
		return v, nil
	}
	v.verificarV2(f, info.Size())
	v.verificarV3(f, info.Size())
	v.verificarV1(zr)
	v.verificarCoherenciaFirmantes()
	v.verificarV4(ruta)
	v.verificarSourceStamp(f, zr, info.Size())
	return v, nil
}

// esBundlePorContenido reconoce un .aab por lo que lleva dentro, nunca por el sufijo de su nombre.
// Todo bundle (el de bundletool, el que ensambla `build --aab` y el fixture de `studio/e2e.sh`)
// trae BundleConfig.pb en la raíz y nunca pone un APK Signing Block porque la firma es solo JAR v1.
// No se exige el prefijo `base/`: `python3 -m zipfile -c` lo aplana en el fixture de e2e.sh, así que
// pedirlo rechazaría un .aab válido. Un APK renombrado a .aab no tiene esa marca, así que se
// verifica como APK y v2 echa de menos el bloque. La extensión queda fuera de la política fail-closed.
func esBundlePorContenido(zr *zip.Reader, f *os.File, tamano int64) bool {
	var marca bool
	for _, file := range zr.File {
		if file.Name == "BundleConfig.pb" {
			marca = true
			break
		}
	}
	if !marca {
		return false
	}
	eocd, err := leerRegistroFinal(f, tamano)
	if err != nil {
		return false
	}
	bloque, err := leerBloqueDeFirmas(f, eocd)
	return err == nil && bloque == nil
}

// --- v1: manifiesto, fichero de firma y bloque PKCS#7 ---------------------------------------------

func (v *verificacion) verificarV1(zr *zip.Reader) {
	var mani *zip.File
	var sfs, bloques []*zip.File
	for _, file := range zr.File {
		name := file.Name
		switch {
		case name == v1ManifestEntry:
			mani = file
		case strings.HasPrefix(name, "META-INF/") && strings.HasSuffix(name, ".SF"):
			sfs = append(sfs, file)
		case strings.HasPrefix(name, "META-INF/") && strings.HasSuffix(name, ".RSA"):
			bloques = append(bloques, file)
		case strings.HasPrefix(name, "META-INF/") && strings.HasSuffix(name, ".EC"):
			// apksigner escribe el bloque de una clave EC con esta extensión y el OID
			// ecdsa-with-SHA384 cuando el certificado es P-384 (§122); la firma sigue
			// siendo sobre el SHA-256 del .SF.
			bloques = append(bloques, file)
		case strings.HasPrefix(name, "META-INF/") && strings.HasSuffix(name, ".DSA"):
			v.maloV1(name + " no es un bloque RSA ni EC: aquí no se verifica DSA")
		}
	}
	// dos .SF o dos bloques PKCS#7 son dos firmantes v1, y aquí solo se verifica uno: quedarse con
	// el último aprobaría un paquete cuyo otro firmante no se miró.
	if len(sfs) > 1 || len(bloques) > 1 {
		v.maloV1("varios firmantes v1: no medido")
		return
	}
	if mani == nil || len(sfs) == 0 || len(bloques) == 0 {
		v.maloV1("faltan piezas de la firma v1 dentro del paquete")
		return
	}
	sf, bloque := sfs[0], bloques[0]

	manifesto, err := contenidoDe(mani)
	if err != nil {
		v.maloV1("no se puede leer MANIFEST.MF: " + err.Error())
		return
	}
	bytesSF, err := contenidoDe(sf)
	if err != nil {
		v.maloV1("no se puede leer " + sf.Name + ": " + err.Error())
		return
	}
	bloquePKCS7, err := contenidoDe(bloque)
	if err != nil {
		v.maloV1("no se puede leer " + bloque.Name + ": " + err.Error())
		return
	}

	secciones := seccionesDeManifiesto(manifesto)
	if len(secciones) == 0 {
		v.maloV1("el manifiesto no trae ninguna sección de entrada")
		return
	}

	// la v1 puede ser SHA-256 o SHA-1: el nombre del atributo del .SF lo dice. Sin esto,
	// un paquete de minSdk < 18 se leería con el atributo equivocado.
	digestAttr := attrDigest
	mainAttr := attrDigestMain
	hashV1 := crypto.SHA256
	if atributoDe(primerSeccion(bytesSF), "SHA1-Digest-Manifest") != "" {
		digestAttr = "SHA1-Digest"
		mainAttr = "SHA1-Digest-Manifest"
		hashV1 = crypto.SHA1
	}

	// lo que el manifiesto dice de cada entrada tiene que ser el digest de lo que el paquete guarda
	// bajo ese nombre, y ninguna entrada del paquete puede quedarse fuera del manifiesto
	listadas := map[string]bool{}
	for _, seccion := range secciones {
		nombre := atributoDe(seccion, attrName)
		if nombre == "" {
			v.maloV1("hay una sección del manifiesto sin nombre")
			continue
		}
		listadas[nombre] = true
		dicho := atributoDe(seccion, digestAttr)
		if dicho == "" {
			v.maloV1("la sección de " + nombre + " no trae " + digestAttr)
			continue
		}
		file, err := buscarEntrada(zr, nombre)
		if err != nil {
			v.maloV1(nombre + " está en el manifiesto pero no en el paquete")
			continue
		}
		// el tamaño declarado se mira antes de abrir: un MANIFEST que anuncia una entrada de
		// varios GiB se rechaza sin descomprimirla, y el motivo dice que fue el tope y no un
		// digest que no cuadra
		if file.UncompressedSize64 > uint64(topeEntradaV1) {
			v.maloV1(fmt.Sprintf("%s declara %d bytes, por encima del tope de %d: no se lee",
				nombre, file.UncompressedSize64, topeEntradaV1))
			continue
		}
		obtenido, err := digestoDeEntrada(file, hashV1)
		if err != nil {
			v.maloV1("no se puede digerir " + nombre + ": " + err.Error())
			continue
		}
		if obtenido != dicho {
			v.maloV1("el " + digestAttr + " de " + nombre + " no es el de sus bytes")
			continue
		}
		v.entradasFirmas++
	}
	for _, file := range zr.File {
		nombre := file.Name
		if strings.HasPrefix(nombre, "META-INF/") || strings.HasSuffix(nombre, "/") || listadas[nombre] {
			continue
		}
		v.maloV1(nombre + " viaja en el paquete fuera del manifiesto: no está firmada")
	}

	// el .SF digiere el manifiesto entero y cada una de sus secciones, con los bytes tal como están
	dichoMain := atributoDe(primerSeccion(bytesSF), mainAttr)
	if dichoMain == "" {
		v.maloV1("el .SF no trae " + mainAttr)
	} else if obtenido := base64Con(manifesto, hashV1); obtenido != dichoMain {
		v.maloV1(mainAttr + " del .SF no es el digest del manifiesto")
	}
	for _, seccion := range secciones {
		nombre := atributoDe(seccion, attrName)
		if nombre == "" {
			continue
		}
		seccionSF := seccionDel(nombre, bytesSF)
		if seccionSF == "" {
			v.maloV1("el .SF no tiene sección para " + nombre)
			continue
		}
		if dicho := atributoDe(seccionSF, digestAttr); dicho != base64Con([]byte(seccion), hashV1) {
			v.maloV1("el .SF digiere " + nombre + " distinto de lo que el manifiesto guarda")
		}
	}

	// y la firma del .SF: PKCS#7 detached, con los bytes del .SF como contenido firmado
	cert, firma, err := leerPKCS7(bloquePKCS7)
	if err != nil {
		v.maloV1("el bloque PKCS#7 no se puede leer: " + err.Error())
		return
	}
	hh := hashV1.New()
	hh.Write(bytesSF)
	resumen := hh.Sum(nil)
	switch clave := cert.PublicKey.(type) {
	case *rsa.PublicKey:
		if err := rsa.VerifyPKCS1v15(clave, hashV1, resumen, firma); err != nil {
			v.maloV1("la firma RSA del .SF no verifica con su propio certificado")
			return
		}
	case *ecdsa.PublicKey:
		if !ecdsa.VerifyASN1(clave, resumen, firma) {
			v.maloV1("la firma ECDSA del .SF no verifica con su propio certificado")
			return
		}
	default:
		v.maloV1("el certificado del bloque no lleva una clave RSA o EC medida")
		return
	}

	// El .SF declara en X-Android-APK-Signed qué esquemas cubría la firma. Si alguno
	// ya no está en el bloque, el paquete fue degradado después de firmarse: apksigner
	// lo rechaza con "Signature stripped?" (duda 5). La v1 de un .aab no hace esta
	// promesa porque un bundle no lleva bloque v2/v3.
	if !v.bundle {
		declarados := atributoDe(primerSeccion(bytesSF), attrApkSigned)
		for _, trozo := range strings.Split(declarados, ",") {
			switch esquema := strings.TrimSpace(trozo); esquema {
			case "", "1":
			case "2":
				if !v.v2Presente {
					v.maloV1("el .SF anuncia la v2 pero el paquete ya no trae el bloque v2")
				}
			case "3":
				if !v.v3Presente && !v.v31Presente {
					v.maloV1("el .SF anuncia la v3 pero el paquete ya no trae el bloque v3/v3.1")
				}
			case "3.1":
				if !v.v31Presente {
					v.maloV1("el .SF anuncia la v3.1 pero el paquete ya no trae el bloque v3.1")
				}
			default:
				v.notar("el .SF anuncia el esquema " + esquema + ", que aquí no se mide")
			}
		}
	}

	v.registrarCertificado(cert)
	v.certV1DER = cert.Raw
	v.v1 = len(v.v1Motivos) == 0
}

func (v *verificacion) maloV1(motivo string) {
	v.v1Motivos = append(v.v1Motivos, motivo)
}

func base64Con(content []byte, h crypto.Hash) string {
	hh := h.New()
	hh.Write(content)
	return base64.StdEncoding.EncodeToString(hh.Sum(nil))
}

func buscarEntrada(zr *zip.Reader, nombre string) (*zip.File, error) {
	for _, file := range zr.File {
		if file.Name == nombre {
			return file, nil
		}
	}
	return nil, errors.New("no existe")
}

// contenidoDe materializa un fichero de firma con un tope. El LimitReader pide un byte de más
// para distinguir "cabe justo" de "se pasó": un fichero de metadatos no puede reservar memoria
// sin límite solo porque su cabecera ZIP lo diga.
func contenidoDe(file *zip.File) ([]byte, error) {
	r, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	datos, err := io.ReadAll(io.LimitReader(r, topeMetadatosV1+1))
	if err != nil {
		return nil, err
	}
	if int64(len(datos)) > topeMetadatosV1 {
		return nil, fmt.Errorf("%s pasa del tope de %d bytes", file.Name, topeMetadatosV1)
	}
	return datos, nil
}

// digestoDeEntrada calcula el digest de una entrada sin materializarla: copia al hash en flujo
// y corta en el tope. La comprobación del tamaño declarado ya se hizo antes de abrir; este
// segundo tope cubre una cabecera que mienta y deje al lector producir más bytes de los que
// dijo.
func digestoDeEntrada(file *zip.File, h crypto.Hash) (string, error) {
	r, err := file.Open()
	if err != nil {
		return "", err
	}
	defer r.Close()
	hh := h.New()
	n, err := io.Copy(hh, io.LimitReader(r, topeEntradaV1+1))
	if err != nil {
		return "", err
	}
	if n > topeEntradaV1 {
		return "", fmt.Errorf("%s pasa del tope de %d bytes", file.Name, topeEntradaV1)
	}
	return base64.StdEncoding.EncodeToString(hh.Sum(nil)), nil
}

// atributoDe lee un atributo de una sección que tiene varios. `attrValue` vale para lo que el
// escritor produce (el nombre abre la sección y lo que sigue son continuación de ese mismo valor),
// pero un manifiesto tiene `Name:` en la primera línea y el digest en la segunda, y un `.SF` puede
// traer además `X-Android-APK-Signed` y dos digests distintos: aquí se recorre la sección línea a
// línea y se unen las continuaciones, que empiezan con un espacio.
func atributoDe(seccion, atributo string) string {
	lineas := strings.Split(seccion, "\r\n")
	for i, linea := range lineas {
		prefijo := atributo + ": "
		if !strings.HasPrefix(linea, prefijo) {
			continue
		}
		valor := strings.TrimPrefix(linea, prefijo)
		for _, continuacion := range lineas[i+1:] {
			if !strings.HasPrefix(continuacion, " ") {
				break
			}
			valor += strings.TrimPrefix(continuacion, " ")
		}
		return valor
	}
	return ""
}

// seccionesDeManifiesto parte el manifiesto como lo parte el escritor: el separador "\r\n\r\n" se
// queda al final de cada sección, porque esa sección con su línea en blanco es lo que se digiere.
func seccionesDeManifiesto(manifesto []byte) []string {
	partes := strings.SplitAfter(string(manifesto), "\r\n\r\n")
	salida := []string{}
	for _, s := range partes[1:] {
		if strings.HasPrefix(s, attrName+":") {
			salida = append(salida, s)
		}
	}
	return salida
}

func primerSeccion(b []byte) string {
	partes := strings.SplitAfter(string(b), "\r\n\r\n")
	if len(partes) == 0 {
		return ""
	}
	return partes[0]
}

func seccionDel(nombre string, bytesSF []byte) string {
	for _, s := range seccionesDeManifiesto(bytesSF) {
		if atributoDe(s, attrName) == nombre {
			return s
		}
	}
	return ""
}

// leerPKCS7 saca el primer certificado y la firma del único signerInfo, de la estructura que escribe
// `pkcs7Signature`: ContentInfo/SignedData con los certificados en un [0] IMPLICIT y sin atributos
// autenticados, porque eso es lo que openssl y apksig verifican de una firma JAR.
func leerPKCS7(b []byte) (*x509.Certificate, []byte, error) {
	var envoltura pkcs7ContentInfo
	if _, err := asn1.Unmarshal(b, &envoltura); err != nil {
		return nil, nil, err
	}
	if !envoltura.ContentType.Equal(oidPKCS7SignedData) {
		return nil, nil, fmt.Errorf("el bloque no es pkcs7-signedData sino %s", envoltura.ContentType.String())
	}
	var dentro pkcs7SignedData
	if _, err := asn1.Unmarshal(envoltura.Content.Bytes, &dentro); err != nil {
		return nil, nil, fmt.Errorf("el SignedData no se puede leer: %w", err)
	}
	if len(dentro.SignerInfos) != 1 {
		return nil, nil, fmt.Errorf("el bloque trae %d signerInfo y aquí se verifica con uno", len(dentro.SignerInfos))
	}
	signer := dentro.SignerInfos[0]
	if !signer.DigestAlgorithm.Algorithm.Equal(oidSHA256) &&
		!signer.DigestAlgorithm.Algorithm.Equal(oidSHA1) {
		return nil, nil, fmt.Errorf("el digest firmado es %s, ni SHA-256 ni SHA-1", signer.DigestAlgorithm.Algorithm.String())
	}
	if !signer.DigestEncryptionAlgorithm.Algorithm.Equal(oidRSAEncryption) &&
		!signer.DigestEncryptionAlgorithm.Algorithm.Equal(oidECDSAWithSHA256) &&
		!signer.DigestEncryptionAlgorithm.Algorithm.Equal(oidECDSAWithSHA384) &&
		!signer.DigestEncryptionAlgorithm.Algorithm.Equal(oidECDSAWithSHA512) &&
		!signer.DigestEncryptionAlgorithm.Algorithm.Equal(oidECDSAWithSHA1) {
		return nil, nil, fmt.Errorf("la firma no es RSA ni ECDSA, sino %s", signer.DigestEncryptionAlgorithm.Algorithm.String())
	}
	if len(dentro.Certificates.Bytes) == 0 {
		return nil, nil, errors.New("el bloque no trae certificados")
	}
	var resto asn1.RawValue
	if _, err := asn1.Unmarshal(dentro.Certificates.Bytes, &resto); err != nil {
		return nil, nil, fmt.Errorf("el certificado del bloque no se puede leer: %w", err)
	}
	cert, err := x509.ParseCertificate(resto.FullBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("el DER del certificado no es un certificado: %w", err)
	}
	return cert, signer.EncryptedDigest, nil
}

// --- v2: el bloque antes del directorio central -----------------------------------------------------

type parDeBloque struct {
	id    uint32
	valor []byte
}

func (v *verificacion) verificarV2(f *os.File, tamano int64) {
	eocd, err := leerRegistroFinal(f, tamano)
	if err != nil {
		v.maloV2(err.Error())
		return
	}
	bloque, err := leerBloqueDeFirmas(f, eocd)
	if err != nil {
		v.maloV2(err.Error())
		return
	}
	if bloque == nil {
		v.maloV2("no hay bloque de firmas antes del directorio central: el paquete no tiene v2")
		return
	}

	var blobV2 []byte
	for _, par := range bloque.pares {
		switch par.id {
		case idParV2:
			blobV2 = par.valor
		case idParV3, idParV3_1:
			// se comprueban en verificarV3, con el mismo digest de los tres tramos del paquete
		case idParV4:
			v.notar("el paquete trae también una firma v4: no se verificó aquí")
		case idParSourceStamp:
			// se comprueba en verificarSourceStamp, junto a la entrada ZIP del certificado
		case idParRelleno:
		default:
			v.notar(fmt.Sprintf("par desconocido en el bloque de firmas: 0x%08x", par.id))
		}
	}
	if blobV2 == nil {
		if len(v.v2Motivos) == 0 {
			v.maloV2("el bloque de firmas no trae el par de la v2 (0x7109871a)")
		}
		return
	}
	v.v2Presente = true

	// el valor del par es una secuencia de versiones, cada versión una secuencia de firmantes y cada
	// firmante una secuencia de tres elementos: datos-firmados, firma y clave pública. Son tres
	// envoltorios, no dos: con uno el fichero parsea como firmante del tamaño equivocado y
	// `apksigner` lo descarta como "malformed signature record".
	versiones, err := leerSecuencia(blobV2)
	if err != nil || len(versiones) == 0 {
		v.maloV2("el valor del par v2 no trae ninguna versión firmada")
		return
	}
	signers, err := leerSecuencia(versiones[0])
	if err != nil {
		v.maloV2("la secuencia de firmantes no se puede leer: " + err.Error())
		return
	}
	v.firmantes = len(signers)
	if len(signers) != 1 {
		v.maloV2(fmt.Sprintf("hay %d firmantes y aquí se verifica con uno", len(signers)))
		return
	}
	elementos, err := leerSecuencia(signers[0])
	if err != nil || len(elementos) != 3 {
		v.maloV2("el firmante no trae datos-firmados, firmas y clave pública")
		return
	}
	datosFirmados, firmas, claveDicha := elementos[0], elementos[1], elementos[2]

	// los datos-firmados son cuatro elementos: la secuencia de (algoritmo, digest), la de
	// certificados, los atributos adicionales y la firma v1 embebida, esta última vacía
	centro, err := leerSecuencia(datosFirmados)
	if err != nil || len(centro) != 4 {
		v.maloV2("los datos-firmados no traen los cuatro elementos del formato")
		return
	}
	digests, err := leerPares(centro[0])
	if err != nil {
		v.maloV2("los digests del firmante no se pueden leer: " + err.Error())
		return
	}
	certs, err := leerSecuencia(centro[1])
	if err != nil || len(certs) == 0 {
		v.maloV2("el firmante no trae certificado")
		return
	}
	cert, err := x509.ParseCertificate(certs[0])
	if err != nil {
		v.maloV2("el certificado del firmante no se parsea: " + err.Error())
		return
	}
	alg, h, ok := hashDeClave(cert.PublicKey)
	if !ok {
		v.maloV2("el certificado del firmante no lleva una clave RSA o EC medida")
		return
	}
	if der, err := x509.MarshalPKIXPublicKey(cert.PublicKey); err != nil || !bytes.Equal(der, claveDicha) {
		v.maloV2("la clave pública del firmante no es la del certificado")
		return
	}
	paresFirmas, err := leerPares(firmas)
	if err != nil {
		v.maloV2("las firmas del firmante no se pueden leer: " + err.Error())
		return
	}

	// el digest cubre los tres tramos del paquete, con el campo de desplazamiento del registro final
	// sustituido por el desplazamiento del bloque: sin esa sustitución la firma no podría cubrir el
	// registro que depende de ella
	directorio := make([]byte, eocd.cdTamaño)
	if _, err := f.ReadAt(directorio, eocd.cdOffset); err != nil {
		v.maloV2("el directorio central no se lee: " + err.Error())
		return
	}
	registroFinal := make([]byte, tamano-eocd.pos)
	if _, err := f.ReadAt(registroFinal, eocd.pos); err != nil {
		v.maloV2("el registro final no se lee: " + err.Error())
		return
	}
	binary.LittleEndian.PutUint32(registroFinal[sitioDesplazamiento:], uint32(bloque.inicio))

	obtenido, err := chunkedDigest(h, fileSection(f, bloque.inicio), bytesSection(directorio), bytesSection(registroFinal))
	if err != nil {
		v.maloV2("el digest del contenido no se puede calcular: " + err.Error())
		return
	}
	v.digestV2 = obtenido

	medido := 0
	for _, par := range digests {
		if par.id != alg {
			v.maloV2(fmt.Sprintf("algoritmo de digest 0x%04x no medido aquí", par.id))
			continue
		}
		medido++
		if !bytes.Equal(par.valor, obtenido) {
			v.maloV2("el digest guardado no es el de este contenido: el paquete cambió después de firmarse")
		}
	}
	for _, par := range paresFirmas {
		if par.id != alg {
			v.maloV2(fmt.Sprintf("algoritmo de firma 0x%04x no medido aquí", par.id))
			continue
		}
		medido++
		hh := h.New()
		hh.Write(datosFirmados)
		resumen := hh.Sum(nil)
		switch k := cert.PublicKey.(type) {
		case *rsa.PublicKey:
			if err := rsa.VerifyPKCS1v15(k, h, resumen, par.valor); err != nil {
				v.maloV2("la firma RSA sobre los datos-firmados no verifica")
			}
		case *ecdsa.PublicKey:
			if !ecdsa.VerifyASN1(k, resumen, par.valor) {
				v.maloV2("la firma ECDSA sobre los datos-firmados no verifica")
			}
		}
	}
	if medido == 0 {
		v.maloV2("el firmante no trae ningún par con el algoritmo que esta orden sabe leer")
		return
	}

	v.registrarCertificado(cert)
	v.certV2DER = cert.Raw
	v.v2 = len(v.v2Motivos) == 0
}

func (v *verificacion) maloV2(motivo string) {
	v.v2Motivos = append(v.v2Motivos, motivo)
}

func (v *verificacion) maloV3(motivo string) {
	v.v3Motivos = append(v.v3Motivos, motivo)
}

func (v *verificacion) maloV31(motivo string) {
	v.v31Motivos = append(v.v31Motivos, motivo)
}

// primerElemento saca el primer elemento con prefijo uint32 de una secuencia del bloque de firmas
// y devuelve lo que queda. v3/v3.1 meten minSdk y maxSdk CRUDOS detrás de los dos primeros
// elementos de signedData, así que leerSecuencia no puede recorrerlos y aquí se toman uno a uno.
func primerElemento(b []byte) ([]byte, []byte, error) {
	if len(b) < 4 {
		return nil, nil, errors.New("falta el prefijo de longitud")
	}
	n := int(binary.LittleEndian.Uint32(b))
	if n+4 > len(b) {
		return nil, nil, fmt.Errorf("un elemento pide %d bytes y quedan %d", n, len(b)-4)
	}
	return b[4 : 4+n], b[4+n:], nil
}

// digestDelContenido: los tres tramos que cubren v2 y v3 por igual, con el campo de desplazamiento
// del EOCD sustituido por el inicio del bloque de firmas.
func digestDelContenido(f *os.File, eocd *registroFinal, bloque *bloqueDeFirmas,
	tamano int64, h crypto.Hash) ([]byte, error) {
	directorio := make([]byte, eocd.cdTamaño)
	if _, err := f.ReadAt(directorio, eocd.cdOffset); err != nil {
		return nil, err
	}
	registro := make([]byte, tamano-eocd.pos)
	if _, err := f.ReadAt(registro, eocd.pos); err != nil {
		return nil, err
	}
	binary.LittleEndian.PutUint32(registro[sitioDesplazamiento:], uint32(bloque.inicio))
	return chunkedDigest(h, fileSection(f, bloque.inicio), bytesSection(directorio), bytesSection(registro))
}

// verificarV3 comprueba los pares v3 y v3.1 del mismo bloque que v2. El formato del firmante cambia
// en dos cosas medidas: minSdk/maxSdk van CRUDOS fuera de signedData, y signedData lleva una lista
// de atributos adicionales (proof-of-rotation en la rotación) detrás de los certificados. La firma
// cubre los bytes íntegros de signedData, no solo sus dos primeros elementos.
func (v *verificacion) verificarV3(f *os.File, tamano int64) {
	eocd, err := leerRegistroFinal(f, tamano)
	if err != nil {
		v.maloV3(err.Error())
		v.maloV31(err.Error())
		return
	}
	bloque, err := leerBloqueDeFirmas(f, eocd)
	if err != nil || bloque == nil {
		return // v2 ya dijo que no hay bloque; no repetir el motivo
	}
	for _, par := range bloque.pares {
		switch par.id {
		case idParV3:
			v.v3Presente = true
			v.verificarUnBloqueV3(par.valor, f, eocd, bloque, tamano, false)
		case idParV3_1:
			v.v31Presente = true
			v.verificarUnBloqueV3(par.valor, f, eocd, bloque, tamano, true)
		}
	}
	v.verificarCoherenciaRotacion()
}

// verificarCoherenciaRotacion comprueba, ya con los tres bloques leídos, que el
// rotation-min-sdk-version del v3.0 encaja con el rango del v3.1: el uno termina
// justo donde empieza el otro, y la prueba del linaje solo aparece en un bloque.
func (v *verificacion) verificarCoherenciaRotacion() {
	if len(v.rotacionBloques) == 0 {
		return
	}
	var v3, v31 *rotacionBloque
	for i := range v.rotacionBloques {
		b := &v.rotacionBloques[i]
		if b.es31 {
			v31 = b
		} else {
			v3 = b
		}
		if b.tienePrueba && b.tieneMinSdkAttr {
			if b.es31 {
				v.maloV31("el bloque con la prueba del linaje no debe llevar rotation-min-sdk-version")
				v.v31 = false
			} else {
				v.maloV3("el bloque con la prueba del linaje no debe llevar rotation-min-sdk-version")
				v.v3 = false
			}
		}
	}
	if v3 != nil && v3.tieneMinSdkAttr {
		if v3.minSdkAttr <= 32 {
			v.maloV3("rotation-min-sdk-version <= 32 no necesita un bloque v3.0 con ese atributo")
			v.v3 = false
		}
		if v3.maxSdk+1 != v3.minSdkAttr {
			v.maloV3(fmt.Sprintf("el v3.0 termina en el SDK %d y el rotation-min-sdk-version dice %d",
				v3.maxSdk, v3.minSdkAttr))
			v.v3 = false
		}
		if v31 != nil && v31.minSdk != v3.minSdkAttr {
			v.maloV31(fmt.Sprintf("el v3.1 empieza en el SDK %d y el rotation-min-sdk-version dice %d",
				v31.minSdk, v3.minSdkAttr))
			v.v31 = false
		}
	}
	if v31 != nil && !v31.tienePrueba && v31.tieneMinSdkAttr {
		v.maloV31("el bloque v3.1 no trae la prueba de rotación")
		v.v31 = false
	}
	// La rotación no puede colgar de un certificado ajeno: apksigner exige que la
	// raíz del linaje sea el firmante v1/v2, y que un bloque v3 sin linaje lo sea
	// también (duda 4). Sin esto un APK firmado por A con un linaje que arranca en
	// C se aprueba aquí y se rechaza allí.
	if len(v.certV2DER) > 0 {
		for i := range v.rotacionBloques {
			b := &v.rotacionBloques[i]
			if len(b.raizDER) > 0 {
				if !bytes.Equal(b.raizDER, v.certV2DER) {
					if b.es31 {
						v.maloV31("la raíz del linaje no es el certificado del firmante v2")
						v.v31 = false
					} else {
						v.maloV3("la raíz del linaje no es el certificado del firmante v2")
						v.v3 = false
					}
				}
			} else if b.es31 && len(v.certV31DER) > 0 && !bytes.Equal(v.certV31DER, v.certV2DER) {
				// Un v3.1 sin proof-of-rotation no trae raíz que cuadrar con el v2: sin
				// esta rama simétrica se aprueba un v3.1 firmado por otro certificado.
				v.maloV31("el firmante v3.1 no es el firmante v2 y no hay linaje que lo explique")
				v.v31 = false
			} else if !b.es31 && len(v.certV3DER) > 0 && !bytes.Equal(v.certV3DER, v.certV2DER) {
				v.maloV3("el firmante v3 no es el firmante v2 y no hay linaje que lo explique")
				v.v3 = false
			}
		}
	}
}

// verificarCoherenciaFirmantes exige que v1 y v2 firmen con el mismo certificado. Cada
// esquema se verificaba por separado con su propio certificado, así que un APK con la
// JAR firmada por B y el bloque v2 por A se aprobaba aquí y apksigner lo rechaza con
// "No APK Signature Scheme v2 signature from this signer" (duda 4).
func (v *verificacion) verificarCoherenciaFirmantes() {
	if v.bundle || !v.v1 || !v.v2 || len(v.certV1DER) == 0 || len(v.certV2DER) == 0 {
		return
	}
	if !bytes.Equal(v.certV1DER, v.certV2DER) {
		v.maloV1("el certificado de la firma v1 no es el del bloque v2")
		v.maloV2("el certificado del bloque v2 no es el de la firma v1")
		v.v1, v.v2 = false, false
	}
}

func (v *verificacion) verificarUnBloqueV3(blob []byte, f *os.File, eocd *registroFinal,
	bloque *bloqueDeFirmas, tamano int64, es31 bool) {
	malo := v.maloV3
	if es31 {
		malo = v.maloV31
	}
	ok := true
	falla := func(motivo string) { malo(motivo); ok = false }
	versiones, err := leerSecuencia(blob)
	if err != nil || len(versiones) == 0 {
		falla("el valor del par v3 no trae ninguna versión firmada")
		return
	}
	signers, err := leerSecuencia(versiones[0])
	if err != nil || len(signers) == 0 {
		falla("la secuencia de firmantes v3 no se puede leer")
		return
	}
	if !es31 {
		v.firmantesV3 = len(signers)
	}
	if len(signers) != 1 {
		falla(fmt.Sprintf("hay %d firmantes en v3 y aquí se verifica con uno", len(signers)))
		return
	}
	sd, resto, err := primerElemento(signers[0])
	if err != nil {
		falla("el firmante v3 no trae datos-firmados: " + err.Error())
		return
	}
	if len(resto) < 8 {
		falla("al firmante v3 le faltan minSdk y maxSdk")
		return
	}
	minSdk := binary.LittleEndian.Uint32(resto)
	maxSdk := binary.LittleEndian.Uint32(resto[4:])
	resto = resto[8:]
	datosFirmas, resto, err := primerElemento(resto)
	if err != nil {
		falla("el firmante v3 no trae la lista de firmas: " + err.Error())
		return
	}
	claveDicha, _, err := primerElemento(resto)
	if err != nil {
		falla("el firmante v3 no trae la clave pública: " + err.Error())
		return
	}
	digestsBytes, restoSD, err := primerElemento(sd)
	if err != nil {
		falla("los datos-firmados v3 no traen digests: " + err.Error())
		return
	}
	certsBytes, colaSD, err := primerElemento(restoSD)
	if err != nil {
		falla("los datos-firmados v3 no traen certificados: " + err.Error())
		return
	}
	certs, err := leerSecuencia(certsBytes)
	if err != nil || len(certs) == 0 {
		falla("el firmante v3 no trae certificado")
		return
	}
	cert, err := x509.ParseCertificate(certs[0])
	if err != nil {
		falla("el certificado v3 no se parsea: " + err.Error())
		return
	}
	alg, h, bien := hashDeClave(cert.PublicKey)
	if !bien {
		falla("el certificado v3 no lleva una clave RSA o EC medida")
		return
	}
	if der, err := x509.MarshalPKIXPublicKey(cert.PublicKey); err != nil || !bytes.Equal(der, claveDicha) {
		falla("la clave pública del firmante v3 no es la del certificado")
		return
	}
	digests, err := leerPares(digestsBytes)
	if err != nil {
		falla("los digests v3 no se pueden leer: " + err.Error())
		return
	}
	paresFirmas, err := leerPares(datosFirmas)
	if err != nil {
		falla("las firmas v3 no se pueden leer: " + err.Error())
		return
	}
	obtenido, err := digestDelContenido(f, eocd, bloque, tamano, h)
	if err != nil {
		falla("el digest del contenido para v3 no se puede calcular: " + err.Error())
		return
	}
	medido := 0
	for _, par := range digests {
		if par.id != alg {
			falla(fmt.Sprintf("algoritmo de digest v3 0x%04x no medido aquí", par.id))
			continue
		}
		medido++
		if !bytes.Equal(par.valor, obtenido) {
			falla("el digest v3 guardado no es el de este contenido: el paquete cambió después de firmarse")
		}
	}
	hh := h.New()
	hh.Write(sd)
	resumen := hh.Sum(nil)
	for _, par := range paresFirmas {
		if par.id != alg {
			falla(fmt.Sprintf("algoritmo de firma v3 0x%04x no medido aquí", par.id))
			continue
		}
		medido++
		switch k := cert.PublicKey.(type) {
		case *rsa.PublicKey:
			if err := rsa.VerifyPKCS1v15(k, h, resumen, par.valor); err != nil {
				falla("la firma RSA v3 sobre datos-firmados no verifica")
			}
		case *ecdsa.PublicKey:
			if !ecdsa.VerifyASN1(k, resumen, par.valor) {
				falla("la firma ECDSA v3 sobre datos-firmados no verifica")
			}
		}
	}
	if medido == 0 {
		falla("el firmante v3 no trae ningún par con el algoritmo que esta orden sabe leer")
		return
	}
	// Detrás de los certificados, dentro de signedData, van minSdk, maxSdk y la lista
	// de atributos adicionales. La firma sobre `sd` ya cubre estos bytes; ahora se
	// comprueba lo que dicen: la prueba de rotación y el rotation-min-sdk-version.
	info := rotacionBloque{es31: es31, minSdk: minSdk, maxSdk: maxSdk}
	if len(colaSD) < 8 {
		falla("a los datos-firmados v3 les falta el sitio de los atributos de rotación")
	} else {
		if sdMin, sdMax := binary.LittleEndian.Uint32(colaSD), binary.LittleEndian.Uint32(colaSD[4:]); sdMin != minSdk || sdMax != maxSdk {
			falla("el rango de SDK de los datos-firmados v3 no es el del firmante")
		}
		attrs, errAttrs := leerAtributosV3(colaSD[8:])
		if errAttrs != nil {
			falla("la lista de atributos de rotación no se puede leer: " + errAttrs.Error())
		} else {
			if valor, hay := attrs[proofOfRotationAttr]; hay {
				info.tienePrueba = true
				nodos, errLinaje := leerLinajeV3(valor)
				if errLinaje != nil {
					falla("la prueba de rotación no se puede leer: " + errLinaje.Error())
				} else if errCadena := verificarCadenaLinaje(nodos); errCadena != nil {
					falla("la cadena de firmas del linaje no verifica: " + errCadena.Error())
				} else if !laHojaEsElFirmante(nodos, cert.Raw) {
					falla("el certificado del firmante no es la hoja del linaje")
				} else {
					// la raíz del linaje tiene que ser el firmante v1/v2 del que cuelga
					// la rotación; apksigner lo exige y sin esto un linaje ajeno se aprueba
					info.raizDER = nodos[0].certDER
				}
			}
			if valor, hay := attrs[rotationMinSdkAttr]; hay {
				if len(valor) < 4 {
					falla("el atributo rotation-min-sdk-version no trae su valor")
				} else {
					info.tieneMinSdkAttr = true
					info.minSdkAttr = binary.LittleEndian.Uint32(valor)
				}
			}
		}
	}
	v.rotacionBloques = append(v.rotacionBloques, info)
	if ok {
		if es31 {
			v.v31 = true
		} else {
			v.v3 = true
		}
		v.digestV3 = obtenido
		v.registrarCertificado(cert)
		if es31 {
			v.certV31DER = cert.Raw
		} else {
			v.certV3DER = cert.Raw
		}
	}
}

// leerAtributosV3 lee la lista de atributos adicionales de un signedData v3: una longitud
// delante de la lista y, dentro, pares con su propia longitud, id de 32 bits y valor.
func leerAtributosV3(b []byte) (map[uint32][]byte, error) {
	if len(b) < 4 {
		return nil, errors.New("falta la longitud de la lista de atributos")
	}
	n := int(binary.LittleEndian.Uint32(b))
	if n+4 > len(b) {
		return nil, fmt.Errorf("la lista de atributos pide %d bytes y quedan %d", n, len(b)-4)
	}
	lista := b[4 : 4+n]
	attrs := map[uint32][]byte{}
	for len(lista) > 0 {
		par, resto, err := primerElemento(lista)
		if err != nil {
			return nil, fmt.Errorf("un atributo no se puede leer: %w", err)
		}
		if len(par) < 4 {
			return nil, errors.New("un atributo no trae su id")
		}
		attrs[binary.LittleEndian.Uint32(par)] = par[4:]
		lista = resto
	}
	return attrs, nil
}

// hashDeClave: el id de algoritmo y el hash del contenido que corresponden a la clave
// del certificado. RSA y P-256 usan SHA-256; P-384/P-521 usan SHA-512 (§122).
func hashDeClave(pub crypto.PublicKey) (uint32, crypto.Hash, bool) {
	switch k := pub.(type) {
	case *rsa.PublicKey:
		return algRSASSAWithSHA256, crypto.SHA256, true
	case *ecdsa.PublicKey:
		if k.Curve == elliptic.P256() {
			return algECDSAWithSHA256, crypto.SHA256, true
		}
		return algECDSAWithSHA512, crypto.SHA512, true
	}
	return 0, 0, false
}

// hashDeAlgID es la inversa de hashDeClave para los ids de algoritmo que aparecen en
// los nodos del linaje: el nodo dice con qué algoritmo lo firmó el padre.
func hashDeAlgID(id uint32) (uint32, crypto.Hash, bool) {
	switch id {
	case algRSASSAWithSHA256:
		return algRSASSAWithSHA256, crypto.SHA256, true
	case algECDSAWithSHA256:
		return algECDSAWithSHA256, crypto.SHA256, true
	case algECDSAWithSHA512:
		return algECDSAWithSHA512, crypto.SHA512, true
	}
	return 0, 0, false
}

// notar es lo contrario de un motivo: algo del paquete que esta orden no comprueba pero que quien
// lea el resultado tiene que saber. Un par v3 no invalida la v1 ni la v2, porque el propio formato
// manda ignorar los pares que no se conocen, así que decirlo como fallo sería un falso negativo.
func (v *verificacion) notar(nota string) {
	v.notas = append(v.notas, nota)
}

func (v *verificacion) registrarCertificado(cert *x509.Certificate) {
	if v.certificado != "" {
		return
	}
	v.certificado = fmt.Sprintf("%s, serie %s, válido hasta %s", cert.Subject.CommonName,
		cert.SerialNumber.String(), cert.NotAfter.Format("2006-01-02"))
}

// registroFinal es el EOCD leído del disco, con su posición para poder recalcular el digest.
type registroFinal struct {
	pos      int64
	cdOffset int64
	cdTamaño uint32
	entradas uint32
}

func leerRegistroFinal(f *os.File, tamano int64) (*registroFinal, error) {
	ventana := tamano
	if ventana > 66000 {
		ventana = 66000
	}
	buf := make([]byte, ventana)
	if _, err := f.ReadAt(buf, tamano-ventana); err != nil {
		return nil, err
	}
	firma := []byte{'P', 'K', 0x05, 0x06}
	for i := len(buf) - tamanoRegistroFinal; i >= 0; i-- {
		if !bytes.Equal(buf[i:i+4], firma) {
			continue
		}
		commento := int(binary.LittleEndian.Uint16(buf[i+20:]))
		if i+tamanoRegistroFinal+commento != len(buf) {
			continue
		}
		return &registroFinal{
			pos:      tamano - ventana + int64(i),
			cdOffset: int64(binary.LittleEndian.Uint32(buf[i+16:])),
			cdTamaño: binary.LittleEndian.Uint32(buf[i+12:]),
			entradas: uint32(binary.LittleEndian.Uint16(buf[i+10:])),
		}, nil
	}
	return nil, errors.New("no hay registro final de directorio central: esto no es un zip")
}

type bloqueDeFirmas struct {
	inicio int64
	largo  int64
	pares  []parDeBloque
}

// leerBloqueDeFirmas busca el contenedor por la magia que lo cierra. Un paquete sin bloque no es un
// error: es un paquete sin v2, y hay que poder decirlo.
func leerBloqueDeFirmas(f *os.File, eocd *registroFinal) (*bloqueDeFirmas, error) {
	if eocd.cdOffset < 24 {
		return nil, nil
	}
	trasero := make([]byte, 24)
	if _, err := f.ReadAt(trasero, eocd.cdOffset-24); err != nil {
		return nil, err
	}
	if string(trasero[8:]) != apkSigningBlockMagic {
		return nil, nil
	}
	// cada campo de tamaño dice cuántos bytes hay desde él hasta la magia, sin contarse a sí mismo
	largo := binary.LittleEndian.Uint64(trasero[:8])
	// el tamaño se mira antes de reservar: un bloque que anuncie menos de 24 bytes haría que
	// largo-24 desbordara y `make` muriera con un pánico en vez de con un motivo, y uno mayor
	// que el propio fichero no puede caber por mucho que el registro final lo coloque.
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if largo < 24 || largo > uint64(info.Size()) {
		return nil, errors.New("el bloque de firmas no tiene tamaño válido")
	}
	inicio := eocd.cdOffset - int64(largo) - 8
	if inicio < 0 {
		return nil, errors.New("el bloque de firmas apunta antes del principio del fichero")
	}
	primero := make([]byte, 8)
	if _, err := f.ReadAt(primero, inicio); err != nil {
		return nil, err
	}
	if binary.LittleEndian.Uint64(primero) != largo {
		return nil, errors.New("los dos campos de tamaño del bloque de firmas no coinciden")
	}

	cuerpo := make([]byte, largo-24)
	if _, err := f.ReadAt(cuerpo, inicio+8); err != nil {
		return nil, err
	}
	bloque := &bloqueDeFirmas{inicio: inicio, largo: int64(largo) + 8}
	// cada par del bloque lleva delante un uint64 con el tamaño de lo que viene después de él mismo:
	// el id (4) y su valor. El registro entero mide por tanto 8+t, y leer el prefijo como uint32 es
	// tropezarse con el id del par siguiente.
	for len(cuerpo) >= 12 {
		t := int(binary.LittleEndian.Uint64(cuerpo))
		if t < 4 || 8+t > len(cuerpo) {
			return nil, errors.New("un par del bloque anuncia " + fmt.Sprint(t) + " bytes y no caben")
		}
		id := binary.LittleEndian.Uint32(cuerpo[8:])
		valor := t - 4
		bloque.pares = append(bloque.pares, parDeBloque{id: id, valor: cuerpo[12 : 12+valor]})
		cuerpo = cuerpo[8+t:]
	}
	return bloque, nil
}

// leerSecuencia parte una secuencia de elementos con prefijo uint32, que es cómo `seqOf` escribe.
func leerSecuencia(b []byte) ([][]byte, error) {
	out := [][]byte{}
	for len(b) >= 4 {
		n := int(binary.LittleEndian.Uint32(b))
		if n+4 > len(b) {
			return nil, fmt.Errorf("un elemento pide %d bytes y quedan %d", n, len(b)-4)
		}
		out = append(out, b[4:4+n])
		b = b[4+n:]
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("sobran %d bytes al final de la secuencia", len(b))
	}
	return out, nil
}

// leerPares parte una secuencia de elementos como la que escribe `pairsOf`: prefijo uint32 con el
// tamaño de lo que sigue (id de 4, tamaño del valor de 4 y el valor), o sea 8 + valor.
func leerPares(b []byte) ([]parDeBloque, error) {
	out := []parDeBloque{}
	for len(b) >= 12 {
		t := int(binary.LittleEndian.Uint32(b))
		if t < 8 || t+4 > len(b) {
			return nil, fmt.Errorf("un par pide %d bytes y quedan %d", t, len(b)-4)
		}
		id := binary.LittleEndian.Uint32(b[4:])
		valor := int(binary.LittleEndian.Uint32(b[8:]))
		if valor+8 != t {
			return nil, errors.New("el valor de un par no cabe en su propio tamaño")
		}
		out = append(out, parDeBloque{id: id, valor: b[12 : 12+valor]})
		b = b[t+4:]
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("sobran %d bytes al final de los pares", len(b))
	}
	return out, nil
}

// --- SourceStamp --------------------------------------------------------------------------------

// verificarSourceStamp lee el par 0x6dff800d del bloque de firmas y comprueba dos cosas:
// que el SHA-256 del DER del certificado de sello es la entrada ZIP `stamp-cert-sha256`,
// y que las firmas del sello cubren los digests del contenido de los esquemas que trae
// el paquete. Lo que se firma para cada esquema es la secuencia de pares (id de algoritmo
// de digest, digest) que apksig codifica con `pairsOf`: id 1 para el digest por trozos
// SHA-256 de v2 y v3, id 2 para el de SHA-512, y id 4 para el SHA-256 plano de v1 sobre
// los bytes sin comprimir de META-INF/MANIFEST.MF. Medido con `apksigner sign
// --stamp-signer` y `apksigner verify -v` (§181 y comprobación de este cambio).
func (v *verificacion) verificarSourceStamp(f *os.File, zr *zip.Reader, tamano int64) {
	eocd, err := leerRegistroFinal(f, tamano)
	if err != nil {
		return
	}
	bloque, err := leerBloqueDeFirmas(f, eocd)
	if err != nil || bloque == nil {
		return
	}
	var sello []byte
	for _, par := range bloque.pares {
		if par.id == idParSourceStamp {
			sello = par.valor
		}
	}
	if sello == nil {
		return // un paquete sin SourceStamp no es un paquete malo
	}
	malo := func(motivo string) {
		v.selloMotivos = append(v.selloMotivos, motivo)
	}
	// el valor del par trae un firmante con longitud: certificado, firmas por esquema
	// y, opcionalmente, datos del sello firmados con sus atributos (hora de sello).
	firmante, _, err := primerElemento(sello)
	if err != nil {
		malo("el bloque del SourceStamp no se puede leer: " + err.Error())
		return
	}
	certDER, resto, err := primerElemento(firmante)
	if err != nil {
		malo("el certificado del SourceStamp no se puede leer: " + err.Error())
		return
	}
	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		malo("el certificado del SourceStamp no se parsea: " + err.Error())
		return
	}
	entrada, err := buscarEntrada(zr, "stamp-cert-sha256")
	if err != nil {
		malo("falta la entrada ZIP stamp-cert-sha256")
		return
	}
	huella, err := contenidoDe(entrada)
	if err != nil {
		malo("no se puede leer stamp-cert-sha256: " + err.Error())
		return
	}
	suma := sha256.Sum256(certDER)
	if !bytes.Equal(huella, suma[:]) {
		malo("el SHA-256 del certificado de sello no es el de stamp-cert-sha256")
		return
	}
	firmasBytes, cola, err := primerElemento(resto)
	if err != nil {
		malo("las firmas del SourceStamp no se pueden leer: " + err.Error())
		return
	}
	firmas, err := leerPares(firmasBytes)
	if err != nil {
		malo("las firmas del SourceStamp no se pueden partir: " + err.Error())
		return
	}
	// los digests firmados se construyen con los que ya calculó la verificación de
	// cada esquema; no se vuelve a abrir el paquete para recalcularlos.
	porEsquema := map[uint32][]byte{}
	if len(v.digestV2) == 32 {
		porEsquema[esquemaSelloV2] = pairsOf([][2]interface{}{{idDigestTroceadoSHA256, v.digestV2}})
	}
	if len(v.digestV3) > 0 {
		id := idDigestTroceadoSHA256
		if len(v.digestV3) == 64 {
			id = uint32(2) // CHUNKED_SHA512, el compañero de P-384/P-521
		}
		porEsquema[esquemaSelloV3] = pairsOf([][2]interface{}{{id, v.digestV3}})
	}
	if mf, errMF := buscarEntrada(zr, v1ManifestEntry); errMF == nil {
		if bytesMF, errLeer := contenidoDe(mf); errLeer == nil {
			digestMF := sha256.Sum256(bytesMF)
			porEsquema[esquemaSelloV1] = pairsOf([][2]interface{}{{idDigestSHA256, digestMF[:]}})
		}
	}
	cubiertos := 0
	for _, par := range firmas {
		datos, hay := porEsquema[par.id]
		if !hay {
			malo(fmt.Sprintf("el SourceStamp firma el esquema %d, del que no se tiene digest", par.id))
			continue
		}
		firmasDelEsquema, errPares := leerPares(par.valor)
		if errPares != nil {
			malo("las firmas del esquema " + fmt.Sprint(par.id) + " no se pueden partir: " + errPares.Error())
			continue
		}
		if errFirma := verificarFirmaSello(datos, firmasDelEsquema, cert); errFirma != nil {
			malo(fmt.Sprintf("el SourceStamp del esquema %d no verifica: %v", par.id, errFirma))
			continue
		}
		cubiertos++
	}
	if cubiertos == 0 {
		malo("el SourceStamp no cubre ningún esquema que esta orden sepa verificar")
	}
	for _, motivo := range motivosDeLaColaDelSello(cola, cert) {
		malo(motivo)
	}
	if len(v.selloMotivos) == 0 {
		v.sello = true
	}
}

// motivosDeLaColaDelSello revisa los datos de sello opcionales que siguen a las firmas por
// esquema: un bloque con los datos del sello y su propia firma. La cola vacía es un sello sin
// hora, y no es un motivo. Una cola de 1 a 7 bytes no puede llevar ni un prefijo de longitud
// completo: es un sello truncado, y `apksigner verify` lo dice como "Malformed SourceStamp
// signature" (medido con un apk firmado por apksigner al que se le corta la cola). Ignorarla
// dejaba `v.sello = true` y un verde falso.
func motivosDeLaColaDelSello(cola []byte, cert *x509.Certificate) []string {
	if len(cola) == 0 {
		return nil
	}
	if len(cola) < 8 {
		return []string{fmt.Sprintf(
			"el SourceStamp deja %d bytes sueltos: el bloque de sello está truncado", len(cola))}
	}
	datosSello, restoCola, errDatos := primerElemento(cola)
	firmaSelloBytes, _, errFirma := primerElemento(restoCola)
	if errDatos != nil || errFirma != nil {
		return []string{"los datos firmados del SourceStamp no se pueden leer"}
	}
	firmasSello, errPares := leerPares(firmaSelloBytes)
	if errPares != nil {
		return []string{"la firma de los datos del SourceStamp no se puede partir: " + errPares.Error()}
	}
	if errVer := verificarFirmaSello(datosSello, firmasSello, cert); errVer != nil {
		return []string{"la firma de los datos del SourceStamp no verifica: " + errVer.Error()}
	}
	return nil
}

// verificarFirmaSello comprueba una lista de pares (id de algoritmo, firma) con la clave
// pública del certificado de sello sobre los bytes dados. Los algoritmos que no se miden
// se ignoran, igual que hace apksig; si no queda ninguno, se dice.
func verificarFirmaSello(datos []byte, firmas []parDeBloque, cert *x509.Certificate) error {
	medido := 0
	for _, par := range firmas {
		_, h, bien := hashDeAlgID(par.id)
		if !bien {
			continue
		}
		resumen := h.New()
		resumen.Write(datos)
		switch pub := cert.PublicKey.(type) {
		case *rsa.PublicKey:
			if err := rsa.VerifyPKCS1v15(pub, h, resumen.Sum(nil), par.valor); err != nil {
				return fmt.Errorf("la firma RSA con el algoritmo 0x%04x no verifica", par.id)
			}
		case *ecdsa.PublicKey:
			if !ecdsa.VerifyASN1(pub, resumen.Sum(nil), par.valor) {
				return fmt.Errorf("la firma ECDSA con el algoritmo 0x%04x no verifica", par.id)
			}
		default:
			return errors.New("el certificado de sello no lleva una clave RSA o EC medida")
		}
		medido++
	}
	if medido == 0 {
		return errors.New("el sello no trae ningún algoritmo de firma medido")
	}
	return nil
}
