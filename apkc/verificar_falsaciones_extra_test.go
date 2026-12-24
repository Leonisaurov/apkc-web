package main

// Falsaciones añadidas a la auditoría final de firma. Cada artefacto se materializa con
// las mismas funciones de firma del fork y se contrasta con `apksigner` cuando se define
// FALSACION_DIR (TestMaterializarFalsacionesExtraParaOraculo). Las pruebas unitarias usan
// verificarApk, el mismo camino que el comando `apkc verify`.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// materializarRenombradoAab copia un apk inválido a un nombre .aab, sin cambiar ni un
// byte de su contenido. Es el ataque del falso verde por extensión.
func materializarRenombradoAab(t *testing.T, dir string, crear func(*testing.T, string) string,
	nombre string) string {
	t.Helper()
	apk := crear(t, dir)
	datos, err := os.ReadFile(apk)
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dir, nombre+".aab")
	escribirEn(t, ruta, datos)
	if idsig, err := os.ReadFile(apk + ".idsig"); err == nil {
		escribirEn(t, ruta+".idsig", idsig)
	}
	return ruta
}

// TestRenombrarApkInvalidoAAabNoDaFalsoVerde: la extensión .aab no puede saltarse la
// política fail-closed. Los mismos bytes con nombre .apk ya se rechazaban; aquí se exige
// que el renombrado tampoco se reconozca como bundle.
func TestRenombrarApkInvalidoAAabNoDaFalsoVerde(t *testing.T) {
	dir := t.TempDir()
	casos := []struct {
		nombre string
		crear  func(*testing.T, string) string
	}{
		{"v1-cert-ajeno", materializarV1CertAjeno},
		{"v4-cert-ajeno", materializarV4CertAjeno},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			ruta := materializarRenombradoAab(t, dir, caso.crear, caso.nombre+"-como-aab")
			v, err := verificarApk(ruta)
			if err != nil {
				t.Fatal(err)
			}
			if v.bundle {
				t.Fatalf("el apk renombrado se reconoció como bundle: %v", v.notas)
			}
			if caso.nombre == "v1-cert-ajeno" {
				if v.v1 || v.v2 {
					t.Errorf("el falso bundle aprobó la incoherencia v1/v2: v1=%v v2=%v", v.v1, v.v2)
				}
				if !strings.Contains(strings.Join(v.v2Motivos, " · "), "certificado") {
					t.Errorf("el apk renombrado no dijo por qué falla v2: %v", v.v2Motivos)
				}
			}
			if caso.nombre == "v4-cert-ajeno" {
				if v.v4 {
					t.Errorf("el falso bundle aprobó un .idsig de certificado ajeno: %v", v.v4Motivos)
				}
				if !strings.Contains(strings.Join(v.v4Motivos, " · "), "no es el del firmante") {
					t.Errorf("el apk renombrado no nombró el certificado ajeno: %v", v.v4Motivos)
				}
			}
		})
	}
}

// materializarV4IdsigRecortado firma un apk con rotación v3.1 válida (su .idsig lleva
// dos SigningInfo) y recorta el .idsig al principal. El apk sigue siendo el mismo; solo
// se le quita el SigningInfoBlock de la clave nueva.
func materializarV4IdsigRecortado(t *testing.T, dir string) string {
	t.Helper()
	vieja, certVieja := parNuevo(t, "Vieja", 0x3001)
	nueva, certNueva := parNuevo(t, "Nueva", 0x3002)
	viejaF, err := firmanteDe(vieja, certVieja)
	if err != nil {
		t.Fatal(err)
	}
	nuevaF, err := firmanteDe(nueva, certNueva)
	if err != nil {
		t.Fatal(err)
	}
	blob, err := crearLinaje(certVieja, certNueva, viejaF)
	if err != nil {
		t.Fatal(err)
	}
	inner, err := innerLinaje(blob)
	if err != nil {
		t.Fatal(err)
	}
	anterior := rotacionActiva
	rotacionActiva = &rotacion{nueva: nuevaF, linaje: inner, minSdk: 33}
	defer func() { rotacionActiva = anterior }()

	ruta := filepath.Join(dir, "v4-idsig-recortado.apk")
	if _, err := resignWithKey(fixturePackage(t), ruta, vieja, certVieja); err != nil {
		t.Fatal(err)
	}
	// control: la rotación completa sí se aprueba antes de recortar el .idsig
	control, err := verificarApk(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if !control.v31 || !control.v4 {
		t.Fatalf("el control rotado no era válido: v3.1=%v (%v) v4=%v (%v)",
			control.v31, control.v31Motivos, control.v4, control.v4Motivos)
	}

	idsig, err := os.ReadFile(ruta + ".idsig")
	if err != nil {
		t.Fatal(err)
	}
	c := &lectorV4{b: idsig}
	if _, err := c.u32(); err != nil { // versión
		t.Fatal(err)
	}
	hashing, err := c.bytes()
	if err != nil {
		t.Fatal(err)
	}
	signing, err := c.bytes()
	if err != nil {
		t.Fatal(err)
	}
	arbol, err := c.bytes()
	if err != nil {
		t.Fatal(err)
	}
	s := &lectorV4{b: signing}
	if _, err := leerSignerV4(s); err != nil { // el principal, sin el bloque v3.1
		t.Fatal(err)
	}
	if s.o >= len(signing) {
		t.Fatal("el .idsig de control no traía el segundo SigningInfo")
	}
	escribirEn(t, ruta+".idsig", v4Bytes(hashing, signing[:s.o], arbol))
	return ruta
}

func TestV4ExigeLosDosSigningInfoConRotacionV31(t *testing.T) {
	ruta := materializarV4IdsigRecortado(t, t.TempDir())
	v, err := verificarApk(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if v.v4 {
		t.Fatalf("la v4 aprobó un .idsig recortado al principal: %v", v.v4Motivos)
	}
	if !strings.Contains(strings.Join(v.v4Motivos, " · "), "SigningInfo") {
		t.Errorf("el motivo no nombra el número de SigningInfo: %v", v.v4Motivos)
	}
}

// materializarV31SinPrueba firma v1/v2/v3 por A con rotación a minSdk 33, y reescribe
// el bloque v3.1 firmado por B pero sin proof-of-rotation. El .idsig se descarta porque
// ya no cuadraría con el árbol del apk modificado.
func materializarV31SinPrueba(t *testing.T, dir string) string {
	t.Helper()
	keyA, certA, keyB, certB := firmsDePrueba(t)
	fA, err := firmanteDe(keyA, certA)
	if err != nil {
		t.Fatal(err)
	}
	fB, err := firmanteDe(keyB, certB)
	if err != nil {
		t.Fatal(err)
	}
	blob, err := crearLinaje(certA, certB, fA)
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

	ruta := filepath.Join(dir, "v31-sin-prueba.apk")
	if _, err := resignWithKey(fixturePackage(t), ruta, keyA, certA); err != nil {
		t.Fatal(err)
	}
	// el .idsig de la rotación válida ya no cuadra con el bloque reescrito
	if err := os.Remove(ruta + ".idsig"); err != nil {
		t.Fatal(err)
	}
	v, err := verificarApk(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if !v.v31 {
		t.Fatalf("el control v3.1 con prueba no era válido: %v", v.v31Motivos)
	}
	// mismo firmante B, mismo rango, pero lista de atributos vacía: sin linaje
	sinPrueba, err := v3SignerBlockCon(v.digestV2, fB, 33, 0x7fffffff, nil)
	if err != nil {
		t.Fatal(err)
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	escribirEn(t, ruta, reescribirPar(t, datos, idParV3_1, sinPrueba))
	return ruta
}

func TestV31SinPruebaConCertAjenoSeRechaza(t *testing.T) {
	ruta := materializarV31SinPrueba(t, t.TempDir())
	v, err := verificarApk(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if v.v31 {
		t.Fatalf("el v3.1 sin prueba firmado por otro se aprobó: %v", v.v31Motivos)
	}
	if !strings.Contains(strings.Join(v.v31Motivos, " · "), "no hay linaje") {
		t.Errorf("el motivo no nombra la falta de linaje: %v", v.v31Motivos)
	}
}

// TestMaterializarFalsacionesExtraParaOraculo deja los artefactos en $FALSACION_DIR para
// correr `apkc verify` y `apksigner verify` sobre exactamente los mismos bytes.
func TestMaterializarFalsacionesExtraParaOraculo(t *testing.T) {
	dir := os.Getenv("FALSACION_DIR")
	if dir == "" {
		t.Skip("FALSACION_DIR no está definido")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	materializarRenombradoAab(t, dir, materializarV1CertAjeno, "v1-cert-ajeno-como-aab")
	materializarRenombradoAab(t, dir, materializarV4CertAjeno, "v4-cert-ajeno-como-aab")
	materializarV4IdsigRecortado(t, dir)
	materializarV31SinPrueba(t, dir)
	t.Logf("artefactos escritos en %s", dir)
}
