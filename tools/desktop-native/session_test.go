package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestInstalledRegistryRejectsUntrustedPath(t *testing.T) {
	r := registry{root: t.TempDir()}
	if err := r.validate(appRecord{Paquete: "../host", Nombre: "x", SHA256: strings.Repeat("a", 64), Bytes: 1}); err == nil {
		t.Fatal("ruta aceptada")
	}
}
func TestNativeAPK(t *testing.T) {
	bin, apk := os.Getenv("APKC_NATIVE_GATE_BINARY"), os.Getenv("APKC_NATIVE_GATE_APK")
	if bin == "" || apk == "" {
		t.Skip("faltan binario y APK autorizada")
	}
	r, err := newRegistry(t.TempDir(), bin)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	first, err := r.install(apk)
	if err != nil {
		t.Fatal(err)
	}
	second, err := r.install(apk)
	if err != nil || first.SHA256 != second.SHA256 {
		t.Fatalf("reinstalación: %v", err)
	}
	apps, err := r.list()
	if err != nil || len(apps) != 1 {
		t.Fatalf("registro: %d, %v", len(apps), err)
	}
	t.Log("PASS registro real, deduplicación, bytes verificados")
	s, m, err := r.open(first.Paquete)
	if err != nil {
		t.Fatal(err)
	}
	if m.Paquete != first.Paquete || m.Ejecucion == nil || m.Ejecucion.Error != "" {
		s.close()
		t.Fatal("inicio guest inválido")
	}
	if row := os.Getenv("APKC_NATIVE_GATE_ROW"); row != "" {
		m, err = s.event([]string{"--pulsar", row})
		if err != nil || m.Dialogo == nil {
			s.close()
			t.Fatalf("fila sin diálogo guest: %v", err)
		}
		if m.Dialogo.CancelarFuera == "" {
			s.close()
			t.Fatal("diálogo no cancelable")
		}
		m, err = s.event([]string{"--pulsar", m.Dialogo.CancelarFuera})
		if err != nil || m.Dialogo != nil {
			s.close()
			t.Fatalf("cancelación: %v", err)
		}
		m, err = s.event([]string{"--pulsar", row})
		if err != nil || m.Dialogo == nil {
			s.close()
			t.Fatalf("reapertura: %v", err)
		}
		t.Log("PASS fila guest, cancelar y reabrir diálogo en la misma sesión")
		if action := os.Getenv("APKC_NATIVE_GATE_SHARE"); action != "" {
			m, err = s.event([]string{"--pulsar", action})
			if err != nil || m.Ejecucion == nil || m.Ejecucion.ArchivoCompartido == nil {
				s.close()
				t.Fatalf("sin oferta verificada: %v", err)
			}
			withdrawn := m.Ejecucion.ArchivoCompartido
			if err = s.withdraw(withdrawn.ID); err != nil {
				s.close()
				t.Fatal(err)
			}
			if _, err = s.share(withdrawn); err == nil {
				s.close()
				t.Fatal("oferta retirada todavía legible")
			}
			m, err = s.event([]string{"--pulsar", row})
			if err != nil || m.Dialogo == nil {
				s.close()
				t.Fatalf("reapertura tras retirar: %v", err)
			}
			m, err = s.event([]string{"--pulsar", action})
			if err != nil || m.Ejecucion == nil || m.Ejecucion.ArchivoCompartido == nil {
				s.close()
				t.Fatalf("sin nueva oferta: %v", err)
			}
			t.Log("PASS retirar oferta impide leerla; nueva oferta disponible")
			b, err := s.share(m.Ejecucion.ArchivoCompartido)
			if err != nil {
				s.close()
				t.Fatal(err)
			}
			original, err := os.ReadFile(apk)
			if err != nil || !bytes.Equal(original, b) {
				s.close()
				t.Fatal("bytes diferentes")
			}
			t.Log("PASS puente de archivo: comparación byte a byte")
		}
	}
	s.close()
	s, m, err = r.open(first.Paquete)
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	if m.Paquete != first.Paquete {
		t.Fatal("paquete distinto al reabrir")
	}
	t.Log("PASS cierre y reapertura del mismo APK instalado")
}
