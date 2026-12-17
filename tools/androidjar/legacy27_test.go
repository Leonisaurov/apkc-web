package main

import (
	"strings"
	"testing"
)

func TestLegacy27PublicSourceHeaders(t *testing.T) {
	src := `package android.example;
import android.nfc.Tag;
import java.io.IOException;
public class Base {
    public Base(int ignored) {
    }
    public final Tag tag() {
    }
    public void acquire() throws IOException {
    }
    public <T> T[] find(int start, int end, Class<T> kind) {
    }
    private void privateMethod() {
    }
    public static class Inner {
        public void notDirect() {
        }
    }
}`
	classes := map[string]*apiClase{"java.lang.Class": {}, "java.lang.Object": {}}
	m, err := publicLegacy27Methods(src, classes)
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 3 || m[0].nombre != "tag" || m[0].desc != "()Landroid/nfc/Tag;" || m[0].access != 0x11 {
		t.Fatalf("firma pública incorrecta: %+v", m)
	}
	if len(m[1].exceptions) != 1 || m[1].exceptions[0] != "java/io/IOException" {
		t.Fatalf("excepciones incorrectas: %v", m[1].exceptions)
	}
	if m[2].desc != "(IILjava/lang/Class;)[Ljava/lang/Object;" || m[2].signature != "<T:Ljava/lang/Object;>(IILjava/lang/Class<TT;>;)[TT;" {
		t.Fatalf("genérico no conservado: %+v", m[2])
	}
}

func TestLegacy27RejectsOtherVersions(t *testing.T) {
	if err := loadLegacy27Public(nil, t.TempDir(), 28); err == nil || !strings.Contains(err.Error(), "API 27") {
		t.Fatalf("error de nivel: %v", err)
	}
}
