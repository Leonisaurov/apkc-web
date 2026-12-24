package main

import (
	"strings"
	"testing"
)

func TestCortaComentarioRespetaLiterales(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`field public String URL = "http://example.invalid/path//part"; // comment`, `field public String URL = "http://example.invalid/path//part"; `},
		{`field public String S = "escaped \"// still string"; // cut`, `field public String S = "escaped \"// still string"; `},
		{`field public String S = "escaped backslash \\"; // cut`, `field public String S = "escaped backslash \\"; `},
		{`field public char C = '/'; // cut`, `field public char C = '/'; `},
		{`field public String S = "unterminated // keep`, `field public String S = "unterminated // keep`},
		{`method public void plain(); // cut`, `method public void plain(); `},
	} {
		if got := cortaComentario(tc.input); got != tc.want {
			t.Errorf("%q => %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestLimpiarAnotacionesRespetaArgumentosYLiterales(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`method @Check(suggest="#method(String,String)") public int check(String);`, `method public int check(String);`},
		{`method @Outer(text="quote \" and ) //", nested=@Inner(text="x(y)"), list={@Item(n=1), @Item(n=2)}) public int check(@NonNull String);`, `method public int check( String);`},
		{`@Example (value="( )") public @interface Type {`, `public @interface Type {`},
		{`field public String S = "literal @Thing(x) https://example.invalid";`, `field public String S = "literal @Thing(x) https://example.invalid";`},
		{`field public String S = "literal escaped \"@Thing(x)\"";`, `field public String S = "literal escaped \"@Thing(x)\"";`},
		{`method public void check(@A(value='\'') String);`, `method public void check( String);`},
		{`method @Broken(value="unclosed) public int keep();`, `method @Broken(value="unclosed) public int keep();`},
	} {
		// Normalizar espacios fuera del contenido no es necesario para el
		// parser; preservamos aquí los literales y la declaración exacta.
		got := strings.TrimSpace(limpiarAnotaciones(tc.input))
		if strings.Join(strings.Fields(got), " ") != strings.Join(strings.Fields(tc.want), " ") {
			t.Errorf("%q => %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestLeeAPINoPierdeDeclaracionesPorTextoCitados(t *testing.T) {
	// Sintético, no nombres de APIs concretas: comentarios fuera de cadenas,
	// anotaciones con paréntesis y caracteres escapados, argumentos anidados,
	// y la declaración posterior a cada constante se conservan.
	const input = `// Signature format: 2.0
package java.lang {
  public class Object {
    ctor public Object();
  }
  public final class String {
    ctor public String();
  }
}
package demo {
  @Outer(value=@Inner(text="a)b")) public class Sample {
    ctor public Sample();
    field public static final String URL = "https://example.invalid/a//b"; // true comment
    field public static final int AFTER = 7; // hex comment
    field public static final String LITERAL = "@A(x) and escaped \"//\"";
    field public static final String EMPTY = "";
    method @Check(suggest="#other(String,String)") public int check(@Nullable String);
    method @Discouraged(message="call other(\"foo\", \"bar\") instead // text") public String lookup(String, String);
    method @Outer(value=@Inner(text="x(y)"), array={@Nested(a=1), @Nested(a=2)}) public void nested();
    method public void plain();
  }
  @Outer(value="x)") public @interface Marker {
    method public int value();
  }
}`
	a, err := leeAPI(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	c := a.clases["demo.Sample"]
	if c == nil {
		t.Fatal("missing Sample")
	}
	fields := map[string]*apiCampo{}
	for _, f := range c.campos {
		if f.access&1 == 0 {
			t.Errorf("field no longer public: %s", f.nombre)
		}
		fields[f.nombre] = f
	}
	if len(fields) != 4 || fields["AFTER"] == nil || fields["AFTER"].valor.i != 7 {
		t.Fatalf("lost or changed fields: %+v", fields)
	}
	for name, want := range map[string]string{"URL": "https://example.invalid/a//b", "LITERAL": `@A(x) and escaped "//"`, "EMPTY": ""} {
		if f := fields[name]; f == nil || !f.tieneVal || f.desc != "Ljava/lang/String;" || f.valor.texto != want {
			t.Errorf("field %s: %+v, expected constant %q", name, f, want)
		}
	}
	methods := map[string]string{}
	for _, m := range c.metodos {
		if m.access&1 == 0 {
			t.Errorf("method no longer public: %s", m.nombre)
		}
		methods[m.nombre] = m.desc
	}
	for name, want := range map[string]string{"<init>": "()V", "check": "(Ljava/lang/String;)I", "lookup": "(Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;", "nested": "()V", "plain": "()V"} {
		if methods[name] != want {
			t.Errorf("method %s descriptor %q, want %q", name, methods[name], want)
		}
	}
	if len(methods) != 5 {
		t.Fatalf("unexpected methods: %+v", methods)
	}
	if marker := a.clases["demo.Marker"]; marker == nil || !marker.esAnotacion {
		t.Fatal("@interface declaration was lost")
	}
}
