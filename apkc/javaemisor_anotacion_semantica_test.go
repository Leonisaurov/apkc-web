package main

import (
	"archive/zip"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

// Fixtures compiled with javac17 --release 8 -g:none; sources included for independent oracle.
var anotacionFuentes = map[string]string{
	"Probe":  `package p; import java.lang.annotation.*; @Retention(RetentionPolicy.RUNTIME) @Target(ElementType.METHOD) public @interface Probe { int tolerance() default 1; String required(); }`,
	"Multi":  `package p; import java.lang.annotation.*; @Retention(RetentionPolicy.RUNTIME) @Target({ElementType.TYPE, ElementType.FIELD, ElementType.CONSTRUCTOR}) public @interface Multi { int[] values() default {}; byte small() default 0; char letter() default 'a'; long wide() default 0L; String text() default ""; Choice choice() default Choice.RED; Class<?> type() default String.class; }`,
	"Choice": `package p; public enum Choice { RED, GREEN }`,
}
var anotacionFixtures = map[string]string{
	"Probe":  "yv66vgAAADQAFQcAAgEAB3AvUHJvYmUHAAQBABBqYXZhL2xhbmcvT2JqZWN0BwAGAQAfamF2YS9sYW5nL2Fubm90YXRpb24vQW5ub3RhdGlvbgEACXRvbGVyYW5jZQEAAygpSQEAEUFubm90YXRpb25EZWZhdWx0AwAAAAEBAAhyZXF1aXJlZAEAFCgpTGphdmEvbGFuZy9TdHJpbmc7AQAZUnVudGltZVZpc2libGVBbm5vdGF0aW9ucwEAIExqYXZhL2xhbmcvYW5ub3RhdGlvbi9SZXRlbnRpb247AQAFdmFsdWUBACZMamF2YS9sYW5nL2Fubm90YXRpb24vUmV0ZW50aW9uUG9saWN5OwEAB1JVTlRJTUUBAB1MamF2YS9sYW5nL2Fubm90YXRpb24vVGFyZ2V0OwEAIkxqYXZhL2xhbmcvYW5ub3RhdGlvbi9FbGVtZW50VHlwZTsBAAZNRVRIT0QmAQABAAMAAQAFAAAAAgQBAAcACAABAAkAAAADSQAKBAEACwAMAAAAAQANAAAAGwACAA4AAQAPZQAQABEAEgABAA9bAAFlABMAFA==",
	"Multi":  "yv66vgAAADQAKgcAAgEAB3AvTXVsdGkHAAQBABBqYXZhL2xhbmcvT2JqZWN0BwAGAQAfamF2YS9sYW5nL2Fubm90YXRpb24vQW5ub3RhdGlvbgEABnZhbHVlcwEABCgpW0kBABFBbm5vdGF0aW9uRGVmYXVsdAEABXNtYWxsAQADKClCAwAAAAABAAZsZXR0ZXIBAAMoKUMDAAAAYQEABHdpZGUBAAMoKUoFAAAAAAAAAAABAAR0ZXh0AQAUKClMamF2YS9sYW5nL1N0cmluZzsBAAABAAZjaG9pY2UBAAwoKUxwL0Nob2ljZTsBAApMcC9DaG9pY2U7AQADUkVEAQAEdHlwZQEAEygpTGphdmEvbGFuZy9DbGFzczsBABJMamF2YS9sYW5nL1N0cmluZzsBAAlTaWduYXR1cmUBABYoKUxqYXZhL2xhbmcvQ2xhc3M8Kj47AQAZUnVudGltZVZpc2libGVBbm5vdGF0aW9ucwEAIExqYXZhL2xhbmcvYW5ub3RhdGlvbi9SZXRlbnRpb247AQAFdmFsdWUBACZMamF2YS9sYW5nL2Fubm90YXRpb24vUmV0ZW50aW9uUG9saWN5OwEAB1JVTlRJTUUBAB1MamF2YS9sYW5nL2Fubm90YXRpb24vVGFyZ2V0OwEAIkxqYXZhL2xhbmcvYW5ub3RhdGlvbi9FbGVtZW50VHlwZTsBAARUWVBFAQAFRklFTEQBAAtDT05TVFJVQ1RPUiYBAAEAAwABAAUAAAAHBAEABwAIAAEACQAAAANbAAAEAQAKAAsAAQAJAAAAA0IADAQBAA0ADgABAAkAAAADQwAPBAEAEAARAAEACQAAAANKABIEAQAUABUAAQAJAAAAA3MAFgQBABcAGAABAAkAAAAFZQAZABoEAQAbABwAAgAJAAAAA2MAHQAeAAAAAgAfAAEAIAAAACUAAgAhAAEAImUAIwAkACUAAQAiWwADZQAmACdlACYAKGUAJgAp",
	"Choice": "yv66vgAAADQAKwcAAgEACHAvQ2hvaWNlCQABAAQMAAUABgEAA1JFRAEACkxwL0Nob2ljZTsJAAEACAwACQAGAQAFR1JFRU4JAAEACwwADAANAQAHJFZBTFVFUwEAC1tMcC9DaG9pY2U7CgAPABAHAA0MABEAEgEABWNsb25lAQAUKClMamF2YS9sYW5nL09iamVjdDsKABQAFQcAFgwAFwAYAQAOamF2YS9sYW5nL0VudW0BAAd2YWx1ZU9mAQA1KExqYXZhL2xhbmcvQ2xhc3M7TGphdmEvbGFuZy9TdHJpbmc7KUxqYXZhL2xhbmcvRW51bTsKABQAGgwAGwAcAQAGPGluaXQ+AQAWKExqYXZhL2xhbmcvU3RyaW5nO0kpVggABQoAAQAaCAAJCgABACEMACIAIwEAByR2YWx1ZXMBAA0oKVtMcC9DaG9pY2U7AQAGdmFsdWVzAQAEQ29kZQEAHihMamF2YS9sYW5nL1N0cmluZzspTHAvQ2hvaWNlOwEACVNpZ25hdHVyZQEAAygpVgEACDxjbGluaXQ+AQAcTGphdmEvbGFuZy9FbnVtPExwL0Nob2ljZTs+O0AxAAEAFAAAAANAGQAFAAYAAEAZAAkABgAAEBoADAANAAAABQAJACQAIwABACUAAAAWAAEAAAAAAAqyAAq2AA7AAA+wAAAAAAAJABcAJgABACUAAAAWAAIAAQAAAAoSASq4ABPAAAGwAAAAAAACABsAHAACACUAAAATAAMAAwAAAAcqKxy3ABmxAAAAAAAnAAAAAgAoEAoAIgAjAAEAJQAAAB0ABAAAAAAAEQW9AAFZA7IAA1NZBLIAB1OwAAAAAAAIACkAKAABACUAAAAtAAQAAAAAACG7AAFZEh0DtwAeswADuwABWRIfBLcAHrMAB7gAILMACrEAAAAAAAEAJwAAAAIAKg==",
}

var anotacionCasos = []struct {
	nombre, fuente string
	acepta         bool
}{
	{"default", `class S { @p.Probe(required="ok") void f() {} }`, true},
	{"explicit", `class S { @p.Probe(tolerance=3, required="ok") void f() {} }`, true},
	{"wrong_type", `class S { @p.Probe(tolerance="x", required="ok") void f() {} }`, false},
	{"wrong_target", `class S { @p.Probe(required="ok") int field; }`, false},
	{"wrong_class", `@p.Probe(required="ok") class S {}`, false},
	{"unknown_element", `class S { @p.Probe(other=1, required="ok") void f() {} }`, false},
	{"duplicate_element", `class S { @p.Probe(required="ok", required="no") void f() {} }`, false},
	{"required_missing", `class S { @p.Probe void f() {} }`, false},
	{"array_single", `@p.Multi(values=1) class S {}`, true},
	{"array_many", `@p.Multi(values={1,2,3}) class S {}`, true},
	{"array_wrong", `@p.Multi(values={1,"x"}) class S {}`, false},
	{"scalar_array_wrong", `@p.Multi(text={"x"}) class S {}`, false},
	{"small_char_wide", `@p.Multi(small=127, letter='a', wide=2) class S {}`, true},
	{"byte_range", `@p.Multi(small=128) class S {}`, false},
	{"enum", `@p.Multi(choice=p.Choice.GREEN) class S {}`, true},
	{"enum_invalid", `@p.Multi(choice=p.Choice.MISSING) class S {}`, false},
	{"constructor", `class S { @p.Multi S() {} }`, true},
	{"class_literal", `@p.Multi(type=String.class) class S {}`, true},
	{"class_literal_wrong", `@p.Multi(type="java.lang.String") class S {}`, false},
	{"not_annotation", `@String class S {}`, false},
}

func construirJarAnotaciones(t *testing.T, clases map[string][]byte) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "annot.jar")
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for n, b := range clases {
		w, err := z.Create("p/" + n + ".class")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	return ruta
}
func TestAnotacionSemanticaSinSDK(t *testing.T) {
	cs := map[string][]byte{}
	for n, s := range anotacionFixtures {
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		cs[n] = b
	}
	probarAnotaciones(t, construirJarAnotaciones(t, cs), nil)
}
func probarAnotaciones(t *testing.T, jar string, oracle func(string) bool) {
	t.Helper()
	base := jarConstantesAlias(t)
	for _, c := range anotacionCasos {
		t.Run(c.nombre, func(t *testing.T) {
			if oracle != nil && oracle(c.fuente) != c.acepta {
				t.Fatalf("javac diverge de expectativa")
			}
			clases, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, []string{base, jar})
			if (err == nil) != c.acepta {
				t.Fatalf("acepta=%v err=%v", c.acepta, err)
			}
			if err != nil && len(clases) > 0 {
				t.Fatal("clases emitidas al rechazar")
			}
			if err == nil {
				if len(clases) != 1 {
					t.Fatalf("clases=%d", len(clases))
				}
				cf, err := readClassFull(clases[0].datos)
				if err != nil {
					t.Fatal(err)
				}
				if c.nombre == "array_single" {
					v := cf.Anotaciones[0].elementos[0].valor
					if v.clase != valueArray || len(v.lista) != 1 || v.lista[0].clase != valueInt {
						t.Fatalf("array singleton no normalizado: %+v", v)
					}
				}
				if c.nombre == "small_char_wide" {
					v := cf.Anotaciones[0].elementos
					for i, tipo := range []byte{valueByte, valueChar, valueLong} {
						if v[i].valor.clase != tipo {
							t.Fatalf("tag incorrecto %v", v[i])
						}
					}
				}
			}
		})
	}
}

func TestAnotacionSemanticaDeclaracionFuente(t *testing.T) {
	jar := jarDelSDK(t)
	base := `import java.lang.annotation.Target; import java.lang.annotation.ElementType; @Target(ElementType.FIELD) @interface Mark { int value() default 1; } `
	for _, c := range []struct {
		name, source string
		ok           bool
	}{
		{"field", base + `class S { @Mark int x; }`, true},
		{"method", base + `class S { @Mark void f() {} }`, false},
		{"type", base + `@Mark class S {}`, false},
		{"type_value", base + `class S { @Mark("str") int x; }`, false},
		{"bad_default", `@interface Mark { int value() default "bad"; } class S {}`, false},
		{"array_default", `@interface Mark { int[] value() default 1; } @Mark class S {}`, true},
		{"empty_target", `import java.lang.annotation.Target; @Target({}) @interface Mark {} @Mark class S {}`, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			clases, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.source}}, []string{jar})
			if (err == nil) != c.ok {
				t.Fatalf("acepta=%v err=%v", c.ok, err)
			}
			if err != nil && len(clases) > 0 {
				t.Fatal("clases emitidas tras rechazo")
			}
		})
	}
}
