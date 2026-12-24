package main

import (
	"strings"
	"testing"
)

func TestHealthFiltraSinCopiarNiModificarBase(t *testing.T) {
	lee := func(s string) *api {
		t.Helper()
		a, err := leeAPI(strings.NewReader(s))
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	base := lee(`package android.health.test {
  public class Existing {
    method public void base();
  }
}`)
	public := lee(`package android.health.test {
  public class Existing {
    method public void addition();
  }
  public class Record {
    method public int exact();
    method public long changed();
    method public int oracleOnly();
    field public static final int DIFFERS = 2;
  }
  public final class Orphan {
  }
  public class Orphan.Child {
  }
}`)
	src := lee(`package android.health.test {
  public class Existing {
    method public void addition();
  }
  public class Record {
    method public int exact();
    method public int changed();
    method public int sourceOnly();
    field public static final int DIFFERS = 1;
  }
  public class Orphan {
  }
  public class Orphan.Child {
  }
  public class SourceOnly {
  }
}`)
	orig := base.clases["android.health.test.Existing"]
	if n := agregaModuloPublicoFijado(base, src, public, "android.health."); n != 1 {
		t.Fatalf("clases nuevas: %d", n)
	}
	c := base.clases["android.health.test.Record"]
	if c == nil || !c.soloConstructoresDeclarados || len(c.campos) != 0 || len(c.metodos) != 1 || c.metodos[0].nombre != "exact" {
		t.Fatalf("filtrado incorrecto: %+v", c)
	}
	if base.clases["android.health.test.Existing"] != orig || len(orig.metodos) != 1 || orig.metodos[0].nombre != "base" {
		t.Fatal("alteró una clase del JAR base")
	}
	if n := agregaModuloPublicoFijado(base, src, public, "android.health."); n != 0 {
		t.Fatalf("una segunda invocación modificó %d clases", n)
	}
}

func TestHealthRechazaNivelAjeno(t *testing.T) {
	if _, err := loadHealthPublic(nil, t.TempDir(), 33); err == nil || !strings.Contains(err.Error(), "34 y 35") {
		t.Fatalf("error de nivel: %v", err)
	}
}

func TestWifi35RechazaNivelAjeno(t *testing.T) {
	if _, err := loadWifi35Public(nil, t.TempDir(), 34); err == nil || !strings.Contains(err.Error(), "API 35") {
		t.Fatalf("error de nivel: %v", err)
	}
}
