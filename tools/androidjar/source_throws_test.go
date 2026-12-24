package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const throwsFixture = `// Signature format: 2.0
package java.lang {
  public class Object {
    ctor public Object();
  }
  public class Throwable extends java.lang.Object {
  }
  public class Exception extends java.lang.Throwable {
  }
}
package p {
  public class IO extends java.lang.Exception {
  }
  public interface Supplier<T> {
  }
  public class Example {
    ctor public Example() throws p.IO;
    method public void ordinary() throws p.IO, java.lang.Exception;
    method public <E extends java.lang.Throwable> Object generic(p.Supplier<E>) throws E;
  }
}
`

func throwsInput(t *testing.T, text string) (*api, []*apiClase, string) {
	t.Helper()
	a, err := leeAPI(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	var selected []*apiClase
	for _, c := range a.clases {
		selected = append(selected, c)
	}
	path := filepath.Join(t.TempDir(), "current.txt")
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	return a, selected, path
}

func TestSourceThrowsPrivateProjection(t *testing.T) {
	a, selected, path := throwsInput(t, throwsFixture)
	c := a.clases["p.Example"]
	// Generic prerequisite intentionally absent: don't emit erased Throwable
	// until Supplier<T> is source-proven in this generator profile.
	count, withheld, err := preparaSourceThrows(path, selected, a.clases)
	if err != nil || count != 2 || withheld != 1 {
		t.Fatalf("%d %d %v", count, withheld, err)
	}
	if !slices.Equal(c.metodos[0].exceptions, []string{"p/IO"}) || !slices.Equal(c.metodos[1].exceptions, []string{"p/IO", "java/lang/Exception"}) || len(c.metodos[2].exceptions) != 0 {
		t.Fatal("unexpected projection")
	}
	a.clases["p.Supplier"].classSignature = "<T:Ljava/lang/Object;>Ljava/lang/Object;"
	count, withheld, err = preparaSourceThrows(path, selected, a.clases)
	if err != nil || count != 3 || withheld != 0 {
		t.Fatalf("%d %d %v", count, withheld, err)
	}
	m := c.metodos[2]
	if !slices.Equal(m.exceptions, []string{"java/lang/Throwable"}) || m.signature != "<E:Ljava/lang/Throwable;>(Lp/Supplier<TE;>;)Ljava/lang/Object;^TE;" {
		t.Fatalf("generic metadata: %v %s", m.exceptions, m.signature)
	}
	b, err := claseDeStub(c, a.clases)
	if err != nil || !bytes.Contains(b, []byte("Exceptions")) || !bytes.Contains(b, []byte("^TE;")) {
		t.Fatalf("stub metadata absent: %v", err)
	}
}

func TestSourceThrowsInvalidAtomic(t *testing.T) {
	for _, bad := range []string{"int", "p.IO[]", "p.Unknown", "p.Supplier", "p.IO, p.IO"} {
		t.Run(bad, func(t *testing.T) {
			text := strings.Replace(throwsFixture, "p.IO, java.lang.Exception", bad, 1)
			a, selected, path := throwsInput(t, text)
			if _, _, err := preparaSourceThrows(path, selected, a.clases); err == nil {
				t.Fatal("invalid throws accepted")
			}
			for _, m := range a.clases["p.Example"].metodos {
				if m.sourceThrowsApplied || len(m.exceptions) > 0 {
					t.Fatal("partial edits on failure")
				}
			}
		})
	}
}
