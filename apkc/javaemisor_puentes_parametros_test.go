package main

import (
	"bytes"
	"testing"
)

const fuentePuenteParametros = `public class S implements p.Wide<String>,p.Sink<String>,p.ArrayLike<String[]>,p.Bound<p.MyNum>,p.Supply<String>,p.ReadLong<String> {
 public int hits;
 public String f(String a,long b,double c,String d){return d;}
 public void take(String x){hits=hits+1;}
 public int size(String[] a){return a.length;}
 public p.MyNum choose(p.MyNum x){return x;}
 public String value(){return "value";}
 public long read(String x){return 42L;}
}`

type firmaPuenteMedida struct {
	nombre, desc, delegado string
	slots, stack           int
	casts                  int
}

var firmasPuentesParametros = []firmaPuenteMedida{
	{"f", "(Ljava/lang/Object;JDLjava/lang/Object;)Ljava/lang/Object;", "(Ljava/lang/String;JDLjava/lang/String;)Ljava/lang/String;", 7, 7, 2},
	{"take", "(Ljava/lang/Object;)V", "(Ljava/lang/String;)V", 2, 2, 1},
	{"size", "(Ljava/lang/Object;)I", "([Ljava/lang/String;)I", 2, 2, 1},
	{"choose", "(Lp/Num;)Lp/Num;", "(Lp/MyNum;)Lp/MyNum;", 2, 2, 1},
	{"value", "()Ljava/lang/Object;", "()Ljava/lang/String;", 1, 1, 0},
	{"read", "(Ljava/lang/Object;)J", "(Ljava/lang/String;)J", 2, 2, 1},
}

func formaPuente(t *testing.T, c classFull, p firmaPuenteMedida) classMethod {
	t.Helper()
	encontrados := 0
	var puente classMethod
	delegado := false
	for _, m := range c.Methods {
		if m.Name != p.nombre {
			continue
		}
		if m.Desc == p.delegado {
			if m.Access&accBridge != 0 {
				t.Fatal("método delegado marcado bridge")
			}
			delegado = true
		}
		if m.Desc == p.desc {
			encontrados++
			puente = m
		}
	}
	if encontrados != 1 || !delegado {
		t.Fatalf("%s: puentes=%d delegado=%v", p.nombre, encontrados, delegado)
	}
	if puente.Access != accPublic|accBridge|accSynthetic || !puente.HasCode {
		t.Fatalf("%s: flags=%#x code=%v", p.nombre, puente.Access, puente.HasCode)
	}
	if puente.LocalCount != p.slots || puente.MaxStack != p.stack {
		t.Fatalf("%s: locals/stack %d/%d, quiere %d/%d", p.nombre, puente.LocalCount, puente.MaxStack, p.slots, p.stack)
	}
	// Opcode + índice de CP; los casts y la llamada se comprueban además
	// contra javac/JVM. Las cargas anchas deben saltar sus dos huecos.
	ins, err := walkJvmCode(puente.Code)
	if err != nil {
		t.Fatal(err)
	}
	op := []byte{}
	for _, in := range ins {
		op = append(op, in.op)
	}
	if bytes.Count(op, []byte{opCheckcast}) != p.casts || bytes.Count(op, []byte{opInvokevirt}) != 1 {
		t.Fatalf("%s: opcodes %x", p.nombre, op)
	}
	return puente
}

func TestPuentesParametrosSinSDK(t *testing.T) {
	clases, e := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: fuentePuenteParametros}}, []string{jarConstantesAlias(t), jarObligaciones(t)})
	if e != nil {
		t.Fatal(e)
	}
	if len(clases) != 1 {
		t.Fatal("cantidad de clases", len(clases))
	}
	c, e := readClassFull(clases[0].datos)
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range firmasPuentesParametros {
		t.Run(p.nombre, func(t *testing.T) {
			m := formaPuente(t, c, p)
			if p.nombre == "f" && !bytes.Contains(m.Code, []byte{0x19, 0x06, opCheckcast}) {
				t.Fatalf("último argumento no está en slot 6: %x", m.Code)
			}
		})
	}

	if len(dexDeNuestrasClases(t, clases)) == 0 {
		t.Fatal("DEX vacío")
	}
}

func TestPuentesParametrosHerenciaSinSDK(t *testing.T) {
	rutas := []string{jarConstantesAlias(t), jarObligaciones(t)}
	fuente := `class Base implements p.G<String>{public int f(String s){return 1;}} class S extends Base{}`
	clases, e := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: fuente}}, rutas)
	if e != nil {
		t.Fatal(e)
	}
	for _, ent := range clases {
		c, e := readClassFull(ent.datos)
		if e != nil {
			t.Fatal(e)
		}
		n := 0
		for _, m := range c.Methods {
			if m.Name == "f" && m.Access&accBridge != 0 {
				n++
			}
		}
		if ent.interno == "Base" && n != 1 || ent.interno == "S" && n != 0 {
			t.Fatalf("%s: puentes=%d", ent.interno, n)
		}
	}
	fuente = `abstract class Base implements p.G<String>{public int f(String s){return 1;}} class S extends Base{}`
	clases, e = compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: fuente}}, rutas)
	if e != nil {
		t.Fatal(e)
	}
	for _, ent := range clases {
		c, e := readClassFull(ent.datos)
		if e != nil {
			t.Fatal(e)
		}
		n := 0
		for _, m := range c.Methods {
			if m.Name == "f" && m.Access&accBridge != 0 {
				n++
			}
		}
		if ent.interno == "Base" && n != 1 || ent.interno == "S" && n != 0 {
			t.Fatalf("abstracta %s: puentes=%d", ent.interno, n)
		}
	}
	// La obligación nueva puede utilizar un método especializado heredado
	// de una clase que no declaraba todavía la interfaz.
	fuente = `class Base {public int f(String s){return 1;}} class S extends Base implements p.G<String>{}`
	clases, e = compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: fuente}}, rutas)
	if e != nil {
		t.Fatal(e)
	}
	for _, ent := range clases {
		if ent.interno != "S" {
			continue
		}
		c, e := readClassFull(ent.datos)
		if e != nil {
			t.Fatal(e)
		}
		n := 0
		for _, m := range c.Methods {
			if m.Name == "f" && m.Access&accBridge != 0 {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("obligación nueva: puentes=%d", n)
		}
	}
}
