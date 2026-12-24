package main

import (
	"strings"
	"testing"
)

func TestAppPublicResuelveTiposSinUsarOraculoComoFuente(t *testing.T) {
	base, err := leeAPI(strings.NewReader(`package java.lang {
  public final class String {
  }
}
`))
	if err != nil {
		t.Fatal(err)
	}
	src, err := leeAPI(strings.NewReader(`package android.app.role {
  public final class RoleManager {
    field public static final String ROLE_HOME = "android.app.role.HOME";
    field public static final String FLAG_SOURCE_ONLY = "solo";
    method public boolean isRoleHeld(String);
  }
}
`))
	if err != nil {
		t.Fatal(err)
	}
	public, err := leeAPI(strings.NewReader(`package android.app.role {
  public final class RoleManager {
    field public static final java.lang.String ROLE_HOME = "android.app.role.HOME";
    field public static final java.lang.String FLAG_ORACLE_ONLY = "ajeno";
    method public boolean isRoleHeld(java.lang.String);
  }
}
`))
	if err != nil {
		t.Fatal(err)
	}
	resuelveDescriptoresModulo(src, base)
	if n := agregaModuloPublicoFijado(base, src, public, "android.app.role."); n != 1 {
		t.Fatalf("clases nuevas: %d", n)
	}
	c := base.clases["android.app.role.RoleManager"]
	if c == nil || len(c.campos) != 1 || c.campos[0].nombre != "ROLE_HOME" || c.campos[0].desc != "Ljava/lang/String;" || len(c.metodos) != 1 || c.metodos[0].desc != "(Ljava/lang/String;)Z" {
		t.Fatalf("declara solo elementos concordantes: %#v", c)
	}
}

func TestAppPublicRechazaNivelAjeno(t *testing.T) {
	if _, err := loadAppPublic(nil, t.TempDir(), 33); err == nil {
		t.Fatal("API no fijada")
	}
}

func TestAdServicesPublicRechazaNivelAjeno(t *testing.T) {
	if _, err := loadAdServicesPublic(nil, t.TempDir(), 33); err == nil {
		t.Fatal("API no fijada")
	}
}

func TestODPPublicRechazaNivelAjeno(t *testing.T) {
	if _, err := loadODPPublic(nil, t.TempDir(), 34); err == nil {
		t.Fatal("API no fijada")
	}
}

func TestNFCActualPublicRechazaNivelAjeno(t *testing.T) {
	if _, err := loadNFCActualPublic(nil, t.TempDir(), 33); err == nil {
		t.Fatal("API no fijada")
	}
}

func TestMediaActualPublicRechazaNivelAjeno(t *testing.T) {
	if _, err := loadMediaActualPublic(nil, t.TempDir(), 33); err == nil {
		t.Fatal("API no fijada")
	}
}

func TestPDFPublicRechazaNivelAjeno(t *testing.T) {
	if _, err := loadPDFPublic(nil, t.TempDir(), 34); err == nil {
		t.Fatal("API no fijada")
	}
}

func TestPlatformActualPublicRechazaNivelAjeno(t *testing.T) {
	if _, err := loadPlatformActualPublic(nil, t.TempDir(), 33); err == nil {
		t.Fatal("API no fijada")
	}
}

func TestRemainingTypesPublicRechazaNivelAjeno(t *testing.T) {
	if _, err := loadRemainingTypesPublic(nil, t.TempDir(), 33); err == nil {
		t.Fatal("API no fijada")
	}
}

func TestExtraAPITypesPublicRechazaNivelAjeno(t *testing.T) {
	if _, err := loadExtraAPITypesPublic(nil, t.TempDir(), 33); err == nil {
		t.Fatal("API no fijada")
	}
}
