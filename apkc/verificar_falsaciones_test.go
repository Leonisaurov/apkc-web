package main

// Falsaciones del verificador de firma contra el oráculo `apksigner`. Cada caso construye
// un paquete que `apksigner` rechaza y comprueba que `apkc verify` (verificarApk, el mismo
// camino que usa el comando) lo rechaza también con un motivo con nombre. Los artefactos
// se pueden materializar en $FALSACION_DIR con TestMaterializarFalsacionesParaOraculo
// para correr los dos binarios sobre los mismos bytes.

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// localizarBloqueFirmas devuelve el inicio del APK Signing Block y el final de su magia.
func localizarBloqueFirmas(datos []byte) (int, int, bool) {
	magia := []byte("APK Sig Block 42")
	pos := -1
	for i := len(datos) - len(magia); i >= 0; i-- {
		if string(datos[i:i+len(magia)]) == string(magia) {
			pos = i
			break
		}
	}
	if pos < 0 || pos < 8 {
		return 0, 0, false
	}
	tam := int(binary.LittleEndian.Uint64(datos[pos-8:]))
	inicio := pos + 16 - tam - 8
	if inicio < 0 || inicio+8 > len(datos) {
		return 0, 0, false
	}
	return inicio, pos + 16, true
}

// rearmarBloque sustituye el tramo [desde:hasta] del bloque por `trozo` y arregla los dos
// campos de tamaño y el desplazamiento del directorio central. El tamaño del bloque se
// mide desde el primer campo hasta el final de la magia; el directorio y el EOCD no cuentan.
func rearmarBloque(datos []byte, inicio, fin, desde, hasta int, trozo []byte) []byte {
	tamViejo := binary.LittleEndian.Uint64(datos[inicio:])
	delta := int64(len(trozo) - (hasta - desde))
	tamNuevo := int64(tamViejo) + delta
	salida := make([]byte, 0, len(datos)+int(delta))
	salida = append(salida, datos[:desde]...)
	salida = append(salida, trozo...)
	salida = append(salida, datos[hasta:len(datos)-22]...)
	eocd := append([]byte{}, datos[len(datos)-22:]...)
	binary.LittleEndian.PutUint32(eocd[16:], binary.LittleEndian.Uint32(eocd[16:])+uint32(delta))
	salida = append(salida, eocd...)
	binary.LittleEndian.PutUint64(salida[inicio:], uint64(tamNuevo))
	binary.LittleEndian.PutUint64(salida[int64(fin-24)+delta:], uint64(tamNuevo))
	return salida
}

// reescribirPar cambia el valor del par `id` del bloque de firmas.
func reescribirPar(t *testing.T, datos []byte, id uint32, valor []byte) []byte {
	t.Helper()
	inicio, fin, ok := localizarBloqueFirmas(datos)
	if !ok {
		t.Fatal("no se localizó el bloque de firmas")
	}
	for o := inicio + 8; o < fin-24; {
		n := int(binary.LittleEndian.Uint64(datos[o:]))
		if o+8+n > fin-24 {
			break
		}
		if binary.LittleEndian.Uint32(datos[o+8:]) == id {
			nuevo := make([]byte, 8)
			binary.LittleEndian.PutUint64(nuevo, uint64(4+len(valor)))
			nuevo = append(nuevo, byte(id), byte(id>>8), byte(id>>16), byte(id>>24))
			return rearmarBloque(datos, inicio, fin, o, o+8+n, append(nuevo, valor...))
		}
		o += 8 + n
	}
	t.Fatalf("no se encontró el par 0x%08x", id)
	return nil
}

// quitarPar elimina el par `id`. El digest v2/v3 sustituye el desplazamiento del EOCD
// por el inicio del bloque, que no cambia, así que el digest sigue cuadrando: es el
// ataque de degradación que denuncia la cabecera X-Android-APK-Signed.
func quitarPar(t *testing.T, datos []byte, id uint32) []byte {
	t.Helper()
	inicio, fin, ok := localizarBloqueFirmas(datos)
	if !ok {
		t.Fatal("no se localizó el bloque de firmas")
	}
	for o := inicio + 8; o < fin-24; {
		n := int(binary.LittleEndian.Uint64(datos[o:]))
		if o+8+n > fin-24 {
			break
		}
		if binary.LittleEndian.Uint32(datos[o+8:]) == id {
			return rearmarBloque(datos, inicio, fin, o, o+8+n, nil)
		}
		o += 8 + n
	}
	t.Fatalf("no se encontró el par 0x%08x", id)
	return nil
}

func escribirEn(t *testing.T, ruta string, datos []byte) {
	t.Helper()
	if err := os.WriteFile(ruta, datos, 0o644); err != nil {
		t.Fatal(err)
	}
}

// firmsDePrueba son las dos claves de los falsificadores: A firma el apk y B el .idsig
// o la JAR que no cuadra con el bloque v2.
func firmsDePrueba(t *testing.T) (*rsa.PrivateKey, *x509.Certificate, *rsa.PrivateKey, *x509.Certificate) {
	t.Helper()
	keyA, certA := signingPair(t)
	keyB, certB := parNuevo(t, "B", 0xB00B)
	return keyA, certA, keyB, certB
}

// materializarV4CertAjeno: apk firmado por A con un .idsig firmado por B sobre el mismo
// digest de árbol y el mismo apkDigest v2. apksigner: "V4 signature and V2/V3 signature
// have mismatched certificates".
func materializarV4CertAjeno(t *testing.T, dir string) string {
	t.Helper()
	keyA, certA, keyB, certB := firmsDePrueba(t)
	fB, err := firmanteDe(keyB, certB)
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dir, "v4-cert-ajeno.apk")
	if _, err := resignWithKey(fixturePackage(t), ruta, keyA, certA); err != nil {
		t.Fatal(err)
	}
	v, err := verificarApk(ruta)
	if err != nil {
		t.Fatal(err)
	}
	apk, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	sal, err := salV4()
	if err != nil {
		t.Fatal(err)
	}
	raiz, arbol, err := arbolVerity(apk, sal)
	if err != nil {
		t.Fatal(err)
	}
	si, err := signingInfoV4(apk, v.digestV2, raiz, sal, fB)
	if err != nil {
		t.Fatal(err)
	}
	escribirEn(t, ruta+".idsig", v4Bytes(hashingInfoV4(raiz, sal), si, arbol))
	return ruta
}

func TestV4RechazaUnCertificadoAjenoAlFirmante(t *testing.T) {
	ruta := materializarV4CertAjeno(t, t.TempDir())
	v, err := verificarApk(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if !v.v4Presente || v.v4 {
		t.Fatalf("la v4 con certificado ajeno se aprobó: %v", v.v4Motivos)
	}
	if !strings.Contains(strings.Join(v.v4Motivos, " · "), "no es el del firmante v2/v3") {
		t.Errorf("el motivo no nombra el certificado ajeno: %v", v.v4Motivos)
	}
}

// materializarV1CertAjeno: la JAR firmada por B y el bloque v2/v3 por A. Se parte del
// apk firmado por B y se reemplazan los pares v2 y v3 por los que A firma sobre el mismo
// digest (el bloque de firmas no entra en el digest, así que este no cambia).
func materializarV1CertAjeno(t *testing.T, dir string) string {
	t.Helper()
	keyA, certA, keyB, certB := firmsDePrueba(t)
	fA, err := firmanteDe(keyA, certA)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(dir, "base-b.apk")
	if _, err := resignWithKey(fixturePackage(t), base, keyB, certB); err != nil {
		t.Fatal(err)
	}
	vB, err := verificarApk(base)
	if err != nil {
		t.Fatal(err)
	}
	datos, err := os.ReadFile(base)
	if err != nil {
		t.Fatal(err)
	}
	b2, err := v2SignerBlock(vB.digestV2, fA)
	if err != nil {
		t.Fatal(err)
	}
	b3, err := v3SignerBlock(vB.digestV2, fA)
	if err != nil {
		t.Fatal(err)
	}
	mutado := reescribirPar(t, datos, idParV2, b2)
	mutado = reescribirPar(t, mutado, idParV3, b3)
	ruta := filepath.Join(dir, "v1-cert-ajeno.apk")
	escribirEn(t, ruta, mutado)
	return ruta
}

func TestV1YV2ConCertificadosDistintosSeRechazan(t *testing.T) {
	ruta := materializarV1CertAjeno(t, t.TempDir())
	v, err := verificarApk(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if v.v1 || v.v2 {
		t.Fatalf("la incoherencia v1/v2 no se detectó: v1=%v (%v) v2=%v (%v)",
			v.v1, v.v1Motivos, v.v2, v.v2Motivos)
	}
	if !strings.Contains(strings.Join(v.v1Motivos, " · "), "no es el del bloque v2") {
		t.Errorf("v1 no nombró el certificado ajeno: %v", v.v1Motivos)
	}
}

// materializarLinajeRaizAjena: v1/v2/v3.0 firmados por A, v3.1 por B, pero el linaje
// arranca en C. La cadena C→B es válida y la hoja es B, así que sin comparar la raíz con
// el firmante v2 el paquete se aprueba; apksigner dice "v3 signer differs from v1/v2
// signer without proper signing certificate lineage".
func materializarLinajeRaizAjena(t *testing.T, dir string) string {
	t.Helper()
	keyA, certA, keyB, certB := firmsDePrueba(t)
	fB, err := firmanteDe(keyB, certB)
	if err != nil {
		t.Fatal(err)
	}
	keyC, certC := parNuevo(t, "C", 0xC00C)
	fC, err := firmanteDe(keyC, certC)
	if err != nil {
		t.Fatal(err)
	}
	blob, err := crearLinaje(certC, certB, fC)
	if err != nil {
		t.Fatal(err)
	}
	inner, err := innerLinaje(blob)
	if err != nil {
		t.Fatal(err)
	}
	anterior := rotacionActiva
	rotacionActiva = &rotacion{nueva: fB, linaje: inner, minSdk: 33}
	defer func() { rotacionActiva = anterior }()
	ruta := filepath.Join(dir, "linaje-raiz-ajena.apk")
	if _, err := resignWithKey(fixturePackage(t), ruta, keyA, certA); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func TestLinajeConRaizAjenaSeRechaza(t *testing.T) {
	ruta := materializarLinajeRaizAjena(t, t.TempDir())
	v, err := verificarApk(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if v.v31 {
		t.Fatalf("la raíz ajena del linaje no se detectó: v3=%v (%v) v3.1=%v (%v)",
			v.v3, v.v3Motivos, v.v31, v.v31Motivos)
	}
	if !strings.Contains(strings.Join(v.v31Motivos, " · "), "raíz del linaje") {
		t.Errorf("el motivo no nombra la raíz ajena: v3.1=%v", v.v31Motivos)
	}
}

// materializarSfSinV3: el .SF anuncia 2 y 3 pero se quita el par v3 del bloque. El .idsig
// se descarta porque ya no cuadraría con el árbol del apk modificado. apksigner dice
// "indicates the APK is signed using APK Signature Scheme v3 but no such signature was found".
func materializarSfSinV3(t *testing.T, dir string) string {
	t.Helper()
	keyA, certA, _, _ := firmsDePrueba(t)
	control := filepath.Join(dir, "control.apk")
	if _, err := resignWithKey(fixturePackage(t), control, keyA, certA); err != nil {
		t.Fatal(err)
	}
	datos, err := os.ReadFile(control)
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dir, "sf-sin-v3.apk")
	escribirEn(t, ruta, quitarPar(t, datos, idParV3))
	return ruta
}

func TestSfQueAnunciaV3SinBloqueV3SeRechaza(t *testing.T) {
	ruta := materializarSfSinV3(t, t.TempDir())
	v, err := verificarApk(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if v.v1 {
		t.Fatalf("la v1 aprobó un .SF que anuncia una v3 ausente: %v", v.v1Motivos)
	}
	if !strings.Contains(strings.Join(v.v1Motivos, " · "), "anuncia la v3") {
		t.Errorf("el motivo no nombra el esquema anunciado: %v", v.v1Motivos)
	}
}

// TestPoliticaFailClosedFrenteApksignerSinMinSdk fija la decisión de política: apkc no tiene
// --min-sdk-version y rechaza estos tres paquetes aunque `apksigner verify --min-sdk-version 24`
// los acepte (desde el SDK 24 la plataforma no usa la v1). Con --min-sdk-version 18 apksigner
// rechaza los dos de v1; el de v4 exige además --v4-signature-file, y entonces coincide con apkc.
// La diferencia es solo de política, no de verdad sobre la firma.
func TestPoliticaFailClosedFrenteApksignerSinMinSdk(t *testing.T) {
	dir := t.TempDir()
	casos := []struct {
		nombre  string
		crear   func(*testing.T, string) string
		esperar func(*verificacion) bool
	}{
		{"v1-cert-ajeno", materializarV1CertAjeno, func(v *verificacion) bool { return !v.v1 && !v.v2 }},
		{"sf-sin-v3", materializarSfSinV3, func(v *verificacion) bool { return !v.v1 }},
		{"v4-cert-ajeno", materializarV4CertAjeno, func(v *verificacion) bool { return !v.v4 }},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			ruta := caso.crear(t, dir)
			v, err := verificarApk(ruta)
			if err != nil {
				t.Fatal(err)
			}
			if !caso.esperar(v) {
				t.Errorf("apkc aprobó %s bajo política fail-closed: v1=%v v2=%v v4=%v",
					caso.nombre, v.v1, v.v2, v.v4)
			}
		})
	}
}

// TestMaterializarFalsacionesParaOraculo deja los cinco artefactos en $FALSACION_DIR para
// poder correr `apkc verify` y `apksigner verify` sobre exactamente los mismos bytes.
func TestMaterializarFalsacionesParaOraculo(t *testing.T) {
	dir := os.Getenv("FALSACION_DIR")
	if dir == "" {
		t.Skip("FALSACION_DIR no está definido")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	keyA, certA, _, _ := firmsDePrueba(t)
	control := filepath.Join(dir, "control.apk")
	if _, err := resignWithKey(fixturePackage(t), control, keyA, certA); err != nil {
		t.Fatal(err)
	}
	materializarV4CertAjeno(t, dir)
	materializarV1CertAjeno(t, dir)
	materializarLinajeRaizAjena(t, dir)
	materializarSfSinV3(t, dir)
	t.Logf("artefactos escritos en %s", dir)
}
