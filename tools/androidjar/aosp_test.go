package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAOSPRechazaOtroNivelYEntradasAlteradas(t *testing.T) {
	d := t.TempDir()
	for _, p := range []struct {
		api      int
		etiqueta string
	}{
		{27, "android-14.0.0_r75"}, {37, "android-15.0.0_r1"}, {34, "android-15.0.0_r1"}, {35, "android-14.0.0_r75"},
	} {
		if err := verificaAOSP(d, p.api, p.etiqueta); err == nil || !strings.Contains(err.Error(), "no verificada") {
			t.Fatalf("etiqueta/API no bloqueada: %v", err)
		}
	}
	contenido := []byte("firma de prueba")
	man := fmt.Sprintf("%x  modulo.txt\n", sha256.Sum256(contenido))
	nombre := filepath.Join(d, "modulo.txt")
	if err := verificaFuentes(d, man); err == nil {
		t.Fatal("acepta fuente ausente")
	}
	if err := os.WriteFile(nombre, contenido, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := verificaFuentes(d, man); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(nombre, append(contenido, '.'), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := verificaFuentes(d, man); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("acepta fuente alterada: %v", err)
	}
}

func TestEnumMetalavaConCampoOrdinarioDelMismoTipo(t *testing.T) {
	a, err := leeAPI(strings.NewReader(`package caja {
  public enum Dibujo.Estilo {
    enum_constant public static final caja.Dibujo.Estilo CONTORNO;
    field public static final caja.Dibujo.Estilo AUXILIAR;
  }
}
`))
	if err != nil {
		t.Fatal(err)
	}
	f := a.clases["caja.Dibujo.Estilo"].campos
	if len(f) != 2 || f[0].access != 0x4019 || f[0].nombre != "CONTORNO" ||
		f[1].access != 0x0019 || f[1].nombre != "AUXILIAR" {
		t.Fatalf("constantes y campos de enum indistinguibles: %#v", f)
	}
}

func TestLectorMiembrosConstanteYDescriptor(t *testing.T) {
	a, err := leeAPI(strings.NewReader(`package caja {
  public enum Estilo {
    enum_constant public static final caja.Estilo CONTORNO;
    method public int escala(int);
    method private int interno();
  }
}
`))
	if err != nil {
		t.Fatal(err)
	}
	b, err := claseDeStub(a.clases["caja.Estilo"], a.clases)
	if err != nil {
		t.Fatal(err)
	}
	m, err := miembrosClase(b)
	if err != nil {
		t.Fatal(err)
	}
	if !m["f CONTORNO Lcaja/Estilo;"] || !m["m escala (I)I"] || m["m interno ()I"] ||
		m["m escala ()I"] {
		t.Fatalf("inventario incorrecto: %v", m)
	}
	if _, err := miembrosClase(b[:len(b)/2]); err == nil {
		t.Fatal("clase truncada aceptada")
	}
}

func TestDoclavaReconoceSoloElPadreDirectoJavaLangEnum(t *testing.T) {
	a, err := leeAPI(strings.NewReader(`package caja {
  public static final class Dibujo.Estilo extends java.lang.Enum {
    enum_constant public static final caja.Dibujo.Estilo CONTORNO;
  }
  public class Otro extends caja.Enum {
    field public static final caja.Otro COMUN;
  }
}
`))
	if err != nil {
		t.Fatal(err)
	}
	viejo := a.clases["caja.Dibujo.Estilo"]
	if !viejo.esEnum || viejo.access&0x4000 == 0 || viejo.innerAccess&0x4008 != 0x4008 ||
		len(viejo.campos) != 1 || viejo.campos[0].access != 0x4019 {
		t.Fatalf("enum Doclava no equivale al enum de Metalava: %+v", viejo)
	}
	otro := a.clases["caja.Otro"]
	if otro.esEnum || otro.access&0x4000 != 0 || otro.campos[0].access&0x4000 != 0 {
		t.Fatalf("se añadió ACC_ENUM a una clase ordinaria: %+v", otro)
	}
}

func TestNivelFuenteNoAceptaVecinoNiDuplicado(t *testing.T) {
	if err := verificaNivelDeclarado("# comentario\n  PLATFORM_SDK_VERSION := 31\n", 31); err != nil {
		t.Fatal(err)
	}
	for _, mk := range []string{
		"PLATFORM_SDK_VERSION := 32",
		"# PLATFORM_SDK_VERSION := 31",
		"PLATFORM_SDK_VERSION := 31\nPLATFORM_SDK_VERSION := 31",
		"PLATFORM_SDK_VERSION := $(VARIABLE)",
	} {
		if err := verificaNivelDeclarado(mk, 31); err == nil {
			t.Fatalf("declaración ambigua o ajena aceptada: %q", mk)
		}
	}
}

func TestDoclavaDeprecatedNoPierdeClasesNiDescriptores(t *testing.T) {
	a, err := leeAPI(strings.NewReader(`package caja {
  public class Barra {
  }
  public static deprecated class Barra.Pestana {
    ctor protected deprecated Barra.Pestana();
    method public deprecated java.lang.String nombre();
    field public static final deprecated int ESTILO = 1;
  }
}
`))
	if err != nil {
		t.Fatal(err)
	}
	p := a.clases["caja.Barra.Pestana"]
	if p == nil || p.interno != "caja/Barra$Pestana" || len(p.metodos) != 2 || len(p.campos) != 1 {
		t.Fatalf("se perdió una declaración obsoleta: %+v", p)
	}
	if p.metodos[0].desc != "()V" || p.metodos[0].access != 4 ||
		p.metodos[1].desc != "()Ljava/lang/String;" || p.campos[0].desc != "I" {
		t.Fatalf("la marca deprecated alteró la firma JVM: %+v", p)
	}
}

func TestStubExactoConservaSoloConstructoresDeclarados(t *testing.T) {
	a, err := leeAPI(strings.NewReader(`package caja {
  public final class SinConstructor {
  }
  public final class ConstructorConArgumento {
    ctor public ConstructorConArgumento(int);
  }
}
`))
	if err != nil {
		t.Fatal(err)
	}
	for nombre, c := range a.clases {
		t.Run(nombre, func(t *testing.T) {
			check := func(exacto bool) map[string]bool {
				c.soloConstructoresDeclarados = exacto
				b, err := claseDeStub(c, a.clases)
				if err != nil {
					t.Fatal(err)
				}
				m, err := miembrosClase(b)
				if err != nil {
					t.Fatal(err)
				}
				return m
			}
			if !check(false)["m <init> ()V"] {
				t.Fatal("el perfil anterior perdió el constructor auxiliar")
			}
			m := check(true)
			if m["m <init> ()V"] || m["m <init> (I)V"] != strings.HasSuffix(nombre, ".ConstructorConArgumento") {
				t.Fatalf("constructores distintos a la declaración: %v", m)
			}
		})
	}
}
