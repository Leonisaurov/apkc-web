package main

import (
	"strings"
	"testing"
)

const fuenteRetencion = `import java.lang.annotation.Retention;
import java.lang.annotation.RetentionPolicy;
@Retention(RetentionPolicy.SOURCE) @interface Src { int value() default 7; }
@interface Def { int value() default 11; }
@Retention(RetentionPolicy.CLASS) @interface Build { int value() default 13; }
@Retention(RetentionPolicy.RUNTIME) @interface Live { int value() default 17; }
@Src @Def @Build @Live @Deprecated public class S {
 @Src @Def @Build @Live @Deprecated public int field;
 @Src @Def @Build @Live @Deprecated public S(){}
 @Src @Def @Build @Live @Deprecated public int f(){return 1;}
}`

func compruebaRetencion(t *testing.T, vis, inv []anotacion) {
	t.Helper()
	if len(vis) != 2 || len(inv) != 2 {
		t.Fatalf("visibles=%v invisibles=%v", vis, inv)
	}
	activos := map[string]bool{}
	for _, a := range vis {
		if a.visibilidad != visibilidadRuntime {
			t.Fatalf("visibilidad incorrecta: %+v", a)
		}
		activos[a.tipo] = true
	}
	for _, a := range inv {
		if a.visibilidad != visibilidadBuild {
			t.Fatalf("visibilidad incorrecta: %+v", a)
		}
		activos[a.tipo] = true
	}
	if !activos["LLive;"] || !activos["Ljava/lang/Deprecated;"] || !activos["LDef;"] || !activos["LBuild;"] || activos["LSrc;"] {
		t.Fatalf("retenciones incorrectas: %+v", activos)
	}
	for _, a := range vis {
		if a.tipo != "LLive;" && a.tipo != "Ljava/lang/Deprecated;" {
			t.Fatalf("anotación visible inesperada: %s", a.tipo)
		}
	}
	for _, a := range inv {
		if a.tipo != "LDef;" && a.tipo != "LBuild;" {
			t.Fatalf("anotación invisible inesperada: %s", a.tipo)
		}
	}
}

func TestRetencionAnotacionConSDK(t *testing.T) {
	jar := jarDelSDK(t)
	salida, err := compilarProyectoJava([]fuenteJava{{nombre: "S.java", contenido: fuenteRetencion}}, jar)
	if err != nil {
		t.Fatal(err)
	}
	seenS := false
	for _, cl := range salida {
		c, err := readClassFull(cl.datos)
		if err != nil {
			t.Fatal(err)
		}
		if c.Name == "LS;" {
			seenS = true
			compruebaRetencion(t, c.Anotaciones, c.AnotacionesInvisibles)
			for _, f := range c.Fields {
				if f.Name == "field" {
					compruebaRetencion(t, f.Anotaciones, f.AnotacionesInvisibles)
				}
			}
			for _, m := range c.Methods {
				if m.Name == "f" || m.Name == "<init>" {
					compruebaRetencion(t, m.Anotaciones, m.AnotacionesInvisibles)
				}
			}
		}
		if c.Name == "LSrc;" || c.Name == "LDef;" || c.Name == "LBuild;" || c.Name == "LLive;" {
			for _, m := range c.Methods {
				if m.Name == "value" && (m.Default == nil || m.Default.clase != valueInt) {
					t.Fatalf("AnnotationDefault perdido %s", c.Name)
				}
			}
		}
	}
	if !seenS || len(dexDeNuestrasClases(t, salida)) == 0 {
		t.Fatal("sin salida")
	}
	cases := []struct{ nombre, fuente string }{
		{"source_missing", `import java.lang.annotation.*; @Retention(RetentionPolicy.SOURCE) @interface Mark { int value(); } @Mark class S {}`},
		{"source_target", `import java.lang.annotation.*; @Retention(RetentionPolicy.SOURCE) @Target(ElementType.FIELD) @interface Mark {} @Mark class S{}`},
		{"source_wrong", `import java.lang.annotation.*; @Retention(RetentionPolicy.SOURCE) @interface Mark { int value(); } @Mark("x") class S {}`},
		{"retention_bad", `import java.lang.annotation.*; @Retention(ElementType.TYPE) @interface Mark {} @Mark class S {}`},
		{"retention_duplicate", `import java.lang.annotation.*; @Retention(RetentionPolicy.SOURCE) @Retention(RetentionPolicy.RUNTIME) @interface Mark {} class S {}`},
		{"unknown_annotation", `@NotARealAnnotation class S {}`},
		{"parameter_outside_scope", `@interface Mark {} class S { void f(@Mark int x){} }`},
	}
	for _, x := range cases {
		t.Run(x.nombre, func(t *testing.T) {
			s, e := compilarProyectoJava([]fuenteJava{{nombre: "S.java", contenido: x.fuente}}, jar)
			if e == nil || len(s) > 0 {
				t.Fatalf("rechazo no transaccional %v %d", e, len(s))
			}
			if x.nombre == "parameter_outside_scope" && !strings.Contains(e.Error(), "anotaciones de parámetro aún no medidas") {
				t.Fatalf("diagnóstico: %v", e)
			}
		})
	}
}
