package main

// Falsaciones de los tres hallazgos de la auditoría R-1 sobre la firma. Cada prueba
// describe el artefacto observado: el paquete re-firmado, el veredicto de apkc verify y
// los ficheros que quedan en disco tras un fallo.

import (
	"bytes"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// oidFirmaSHA384DeApksigner se declara en la prueba, no en el código de producción, para
// que la falsación también compile contra el verificador anterior al arreglo.
var oidFirmaSHA384DeApksigner = asn1.ObjectIdentifier{1, 2, 840, 10045, 4, 3, 3}

// TestRotacionHashDistintoRechaza: una rotación RSA (SHA-256) → P-384 (SHA-512) escribía
// el bloque v3.1 con el digest de 32 bytes de la clave vieja y renombraba el paquete antes
// de que la v4 fallara por longitud. Ahora se rechaza antes de tocar nada: el paquete de
// entrada sigue byte a byte igual y no aparece ni el de salida ni su `.idsig`.
func TestRotacionHashDistintoRechaza(t *testing.T) {
	vieja, certVieja := signingPair(t)
	nueva, certNueva := parEC(t, "P384", elliptic.P384(), 0x5001)
	viejaF, err := firmanteDe(vieja, certVieja)
	if err != nil {
		t.Fatal(err)
	}
	nuevaF, err := firmanteDe(nueva, certNueva)
	if err != nil {
		t.Fatal(err)
	}

	entrada := fixturePackage(t)
	antes, err := os.ReadFile(entrada)
	if err != nil {
		t.Fatal(err)
	}
	directorio := filepath.Dir(entrada)
	salida := filepath.Join(directorio, "rotada.apk")

	anterior := rotacionActiva
	rotacionActiva = &rotacion{nueva: nuevaF, linaje: []byte{1, 2, 3}, minSdk: 33}
	defer func() { rotacionActiva = anterior }()

	_, err = resignWithFirmante(entrada, salida, viejaF)
	if err == nil {
		t.Fatal("se aceptó una rotación RSA → P-384 con digests de distinta longitud")
	}
	if !strings.Contains(err.Error(), "no está medida") {
		t.Errorf("el error no nombra la frontera: %v", err)
	}
	despues, err := os.ReadFile(entrada)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(antes, despues) {
		t.Error("el paquete de entrada se modificó pese al rechazo")
	}
	if _, err := os.Stat(salida); !os.IsNotExist(err) {
		t.Errorf("el paquete de salida se escribió pese al rechazo: %v", err)
	}
	if _, err := os.Stat(salida + ".idsig"); !os.IsNotExist(err) {
		t.Errorf("el .idsig se escribió pese al rechazo: %v", err)
	}
}

// TestVerificarEcdsaSha384: apksigner firma la v1 de una clave P-384 con el OID
// ecdsa-with-SHA384 en un bloque `.EC` y el digest del .SF en SHA-256 (§122). El verificador
// propio descartaba el bloque por la extensión y el OID; ahora aprueba la firma v1 sin
// relajar RSA, SHA-1 ni ECDSA con SHA-256.
func TestVerificarEcdsaSha384(t *testing.T) {
	key, cert := parEC(t, "P384-apksigner", elliptic.P384(), 0x6001)
	f, err := firmanteDe(key, cert)
	if err != nil {
		t.Fatal(err)
	}
	contenido := []byte("entrada cubierta por una v1 de P-384")
	suma := sha256.Sum256(contenido)
	manifest := jarManifest([]v1File{{
		name:   "res/raw/ok.txt",
		digest: base64.StdEncoding.EncodeToString(suma[:]),
	}})
	sf := signatureFile(manifest, nil)
	firma, err := f.firmaV1(sf)
	if err != nil {
		t.Fatal(err)
	}

	// SignedData con digest SHA-256 del .SF y algoritmo de firma ecdsa-with-SHA384,
	// que es lo que escribe apksigner cuando el certificado es P-384 (§122).
	sd, err := asn1.Marshal(pkcs7SignedData{
		Version:          1,
		DigestAlgorithms: []pkix.AlgorithmIdentifier{{Algorithm: oidSHA256, Parameters: asn1.NullRawValue}},
		Content:          pkcs7ContentInfo{ContentType: oidPKCS7Data},
		Certificates:     asn1.RawValue{Class: 2, Tag: 0, IsCompound: true, Bytes: cert.Raw},
		SignerInfos: []pkcs7SignerInfo{{
			Version: 1,
			IssuerAndSerialNumber: pkcs7IssuerAndSerial{
				Issuer:       asn1.RawValue{FullBytes: cert.RawIssuer},
				SerialNumber: cert.SerialNumber,
			},
			DigestAlgorithm:           pkix.AlgorithmIdentifier{Algorithm: oidSHA256, Parameters: asn1.NullRawValue},
			DigestEncryptionAlgorithm: pkix.AlgorithmIdentifier{Algorithm: oidFirmaSHA384DeApksigner},
			EncryptedDigest:           firma,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	bloque, err := asn1.Marshal(pkcs7ContentInfo{
		ContentType: oidPKCS7SignedData,
		Content:     asn1.RawValue{Class: 2, Tag: 0, IsCompound: true, Bytes: sd},
	})
	if err != nil {
		t.Fatal(err)
	}

	apk := filepath.Join(t.TempDir(), "sha384.apk")
	escribeZipCrudo(t, apk, []entradaCruda{
		{nombre: "META-INF/MANIFEST.MF", datos: manifest},
		{nombre: "META-INF/EC384.SF", datos: sf},
		{nombre: "META-INF/EC384.EC", datos: bloque},
		{nombre: "res/raw/ok.txt", datos: contenido},
	})

	v, err := verificarApk(apk)
	if err != nil {
		t.Fatal(err)
	}
	if !v.v1 {
		t.Errorf("la v1 con ecdsa-with-SHA384 no verificó: %v", v.v1Motivos)
	}
}
