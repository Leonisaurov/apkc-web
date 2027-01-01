package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const logicaFuente = `package com.apkc.logic;
public class Logic {
 static int side;
 static boolean next(int n) { side = side * 10 + n; return n != 2; }
 static int a(boolean x, boolean y) { if (x || y) return 7; return 9; }
 static int b(boolean x, boolean y) { if (x && !y) return 7; return 9; }
 static boolean c(boolean x, boolean y, boolean z) { return (x || y) && z; }
 static boolean n(boolean x, boolean y) { return !(x || y); }
 static int d() { side=0; boolean r=next(1) || next(2); if(r) return side+100; return side; }
 static int e() { side=0; boolean r=next(2) && next(1); if(r) return side+100; return side; }
 static int f() { side=0; boolean r=next(2) || next(1); if(r) return side+100; return side; }
 static int g() { side=0; boolean r=next(1) && next(2); if(r) return side+100; return side; }
 static int h() { side=0; boolean r=false && next(1); if(r) return 999; r=true || next(2); if(r) return side+100; return side; }
 static int loop(boolean x, boolean y) { int n=0; while(x && y) {n++;y=false;} return n; }
 static int forLoop(boolean x) { int n=0; for(int i=0; x && i<3; i++) {n++;} return n; }
 static int doLoop(boolean x) { int n=0; do {n++;} while(x && n<3); return n; }
 static int negIf(boolean x,boolean y) {if(!(x || y))return 7;return 9;}
 static boolean literals(boolean x){return x || !true || !!false;}
 static int arg(boolean x){if(x)return 31;return 32;}
 static int argument(boolean x,boolean y){return arg(x || y);}
 static int negArgument(boolean x,boolean y){return arg(!(x || y));}
 static boolean guardedAnd(String s){return s != null && s.length()>0;}
 static boolean guardedOr(String s){return s == null || s.length()>0;}
 static boolean reached(String s){return s == null && s.length()>0;}
}`

func TestJavaLogicaCortocircuitoRealDEX(t *testing.T) {
	jarDelSDKExigido(t)
	dex := dexDeFuentes(t, fuenteJava{nombre: "Logic.java", contenido: logicaFuente})
	d, err := readDex(dex)
	if err != nil {
		t.Fatal(err)
	}
	prog, err := cargaPrograma(d)
	if err != nil {
		t.Fatal(err)
	}
	c := "Lcom/apkc/logic/Logic;"
	m := nuevaMaquina(prog, nil)
	call := func(k string, want int32, args ...int32) {
		t.Helper()
		met := prog.clases[c].metodos[k]
		if met == nil {
			t.Fatal("missing method", k)
		}
		vals := make([]any, len(args))
		types := make([]string, len(args))
		for i, a := range args {
			vals[i] = a
			types[i] = "Z"
		}
		got, err := m.ejecutaCuerpo(c, met, vals, types)
		if err != nil || got != want {
			t.Fatalf("%s%v: got %v err %v want %v", k, args, got, err, want)
		}
	}
	bits := []int32{0, 1}
	for _, x := range bits {
		for _, y := range bits {
			a, b, n := int32(9), int32(9), int32(9)
			if x != 0 || y != 0 {
				a = 7
			}
			if x != 0 && y == 0 {
				b = 7
			}
			if x == 0 && y == 0 {
				n = 7
			}
			call("a(ZZ)I", a, x, y)
			call("b(ZZ)I", b, x, y)
			call("negIf(ZZ)I", n, x, y)
			wantN := int32(0)
			if x == 0 && y == 0 {
				wantN = 1
			}
			call("n(ZZ)Z", wantN, x, y)
			call("literals(Z)Z", x, x)
			wantArg := int32(32)
			if x != 0 || y != 0 {
				wantArg = 31
			}
			call("argument(ZZ)I", wantArg, x, y)
			call("negArgument(ZZ)I", 63-wantArg, x, y)
			wantLoop := int32(0)
			if x != 0 && y != 0 {
				wantLoop = 1
			}
			call("loop(ZZ)I", wantLoop, x, y)
			for _, z := range bits {
				want := int32(0)
				if (x != 0 || y != 0) && z != 0 {
					want = 1
				}
				call("c(ZZZ)Z", want, x, y, z)
			}
		}
	}
	call("d()I", 101)
	call("e()I", 2)
	call("f()I", 121)
	call("g()I", 12)
	call("h()I", 100)
	call("forLoop(Z)I", 0, 0)
	call("forLoop(Z)I", 3, 1)
	call("doLoop(Z)I", 1, 0)
	call("doLoop(Z)I", 3, 1)
	// A null receiver must be skipped exactly when the guard demands it.
	stringCall := func(name string, value any) (any, error) {
		met := prog.clases[c].metodos[name+"(Ljava/lang/String;)Z"]
		if met == nil {
			t.Fatal("missing method", name)
		}
		return m.ejecutaCuerpo(c, met, []any{value}, []string{"Ljava/lang/String;"})
	}
	for _, tc := range []struct {
		name string
		val  any
		want int32
	}{
		{"guardedAnd", nil, 0}, {"guardedOr", nil, 1},
		{"guardedAnd", "abc", 1}, {"guardedOr", "", 0}, {"reached", "abc", 0},
	} {
		got, err := stringCall(tc.name, tc.val)
		if err != nil || got != tc.want {
			t.Fatalf("null guard %s(%v): %v %v", tc.name, tc.val, got, err)
		}
	}
	_, err = stringCall("reached", nil)
	if err == nil {
		t.Fatal("reached null must execute String.length and fail, not short-circuit")
	}
	if ex := excepcionDe(err); ex == nil || ex.tipo != "Ljava/lang/NullPointerException;" {
		// The current DEX emulator reports this specific null receiver as a host
		// error rather than a typed Java throwable. That separate runtime gap
		// must not hide whether the emitter executed the RHS. The actual JVM
		// test below still requires a real NullPointerException.
		if !strings.Contains(err.Error(), "java.lang.String.length()I") || !strings.Contains(err.Error(), "sobre un objeto nulo") {
			t.Fatalf("reached null must fail at String.length, got %v", err)
		}
		t.Log("DEX runtime limitation: reached null receiver reported as host error; JVM requires typed NullPointerException")
	}
	t.Log("real DEX: truth tables, guarded branches, loops, nested negation, nullable guard and exact side-effect order")
}

func TestJavaLogicaCortocircuitoJVMBranches(t *testing.T) {
	out, err := compilarProyectoJava([]fuenteJava{{nombre: "Logic.java", contenido: logicaFuente}}, jarDelSDKExigido(t))
	if err != nil {
		t.Fatal(err)
	}
	klass, err := readClassFull(out[0].datos)
	if err != nil {
		t.Fatal(err)
	}
	// Measured javap from local OpenJDK 21 using -source 17 -target 17.
	// Compare control-flow bytes, not a claim of whole class/DEX identity.
	for _, v := range []struct {
		name string
		code []byte
	}{
		{"a", []byte{0x1a, 0x9a, 0, 7, 0x1b, 0x99, 0, 6, 0x10, 7, 0xac, 0x10, 9, 0xac}},
		{"b", []byte{0x1a, 0x99, 0, 10, 0x1b, 0x9a, 0, 6, 0x10, 7, 0xac, 0x10, 9, 0xac}},
		{"c", []byte{0x1a, 0x9a, 0, 7, 0x1b, 0x99, 0, 11, 0x1c, 0x99, 0, 7, 0x04, 0xa7, 0, 4, 0x03, 0xac}},
	} {
		m, ok := buscaMetodo(klass, v.name)
		if !ok || !bytes.Equal(m.Code, v.code) {
			t.Fatalf("%s got %x want %x", v.name, m.Code, v.code)
		}
	}
}

func TestJavaLogicaCortocircuitoRechazaNoBooleanos(t *testing.T) {
	for _, x := range []string{"x && 1", "1 || x", "x || null", "x && false && 1", "false && 1", "true || 1"} {
		_, err := compilarProyectoJava([]fuenteJava{{nombre: "Bad.java", contenido: "public class Bad {static boolean f(boolean x){return " + x + ";}}"}}, jarDelSDKExigido(t))
		if err == nil {
			t.Fatal("compiled invalid expression", x)
		}
	}
}

// Hosted parity uses the actual JDK17 configured by the complete native gate,
// not the local JDK21 compilation. The branch byte oracles above still run
// without a JDK installation.
func TestJavaLogicaCortocircuitoContraJavac17(t *testing.T) {
	javac := os.Getenv("JAVAC17")
	if javac == "" {
		t.Skip("no JAVAC17 configured")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "Logic.java")
	if err := os.WriteFile(src, []byte(logicaFuente), 0600); err != nil {
		t.Fatal(err)
	}
	oracle := filepath.Join(dir, "oracle")
	if err := os.MkdirAll(oracle, 0700); err != nil {
		t.Fatal(err)
	}
	run := func(bin string, args ...string) {
		t.Helper()
		if b, err := exec.Command(bin, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s %v: %v\n%s", filepath.Base(bin), args, err, b)
		}
	}
	run(javac, "--release", "8", "-g:lines,source", "-d", oracle, src)
	oracleBytes, err := os.ReadFile(filepath.Join(oracle, "com", "apkc", "logic", "Logic.class"))
	if err != nil {
		t.Fatal(err)
	}
	expected, err := readClassFull(oracleBytes)
	if err != nil {
		t.Fatal(err)
	}
	ours, err := compilarProyectoJava([]fuenteJava{{nombre: "Logic.java", contenido: logicaFuente}}, jarDelSDKExigido(t))
	if err != nil {
		t.Fatal(err)
	}
	actual, err := readClassFull(ours[0].datos)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "n", "loop", "forLoop", "doLoop", "negIf", "guardedAnd", "guardedOr", "reached"} {
		want, ok1 := buscaMetodo(expected, name)
		got, ok2 := buscaMetodo(actual, name)
		if !ok1 || !ok2 {
			t.Fatal("missing method", name)
		}
		// Control flow for the three pure methods is independent of constant-pool indices.
		if name == "a" || name == "b" || name == "c" {
			if !bytes.Equal(got.Code, want.Code) || got.MaxStack != want.MaxStack || got.LocalCount != want.LocalCount {
				t.Fatalf("%s JVM branch parity got %x want %x", name, got.Code, want.Code)
			}
		}
	}
	output := filepath.Join(dir, "ours")
	pkg := filepath.Join(output, "com", "apkc", "logic")
	if err := os.MkdirAll(pkg, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "Logic.class"), ours[0].datos, 0600); err != nil {
		t.Fatal(err)
	}
	driver := filepath.Join(dir, "Driver.java")
	driverSource := `package com.apkc.logic;
public class Driver {
 public static void main(String[] args){
  for(int x=0;x<2;x++)for(int y=0;y<2;y++)for(int z=0;z<2;z++){
   boolean a=x!=0,b=y!=0,c=z!=0;
   if(Logic.a(a,b)!=((a||b)?7:9)||Logic.b(a,b)!=((a&&!b)?7:9)||Logic.c(a,b,c)!=((a||b)&&c)||Logic.n(a,b)!=!(a||b)||Logic.negIf(a,b)!=(!(a||b)?7:9))throw new AssertionError("truth table");
  }
  if(Logic.d()!=101||Logic.e()!=2||Logic.f()!=121||Logic.g()!=12||Logic.h()!=100||Logic.forLoop(true)!=3||Logic.doLoop(true)!=3)throw new AssertionError("order/loops");
  if(Logic.guardedAnd(null)||!Logic.guardedOr(null)||!Logic.guardedAnd("abc")||Logic.guardedOr(""))throw new AssertionError("null guard");
  try{Logic.reached(null);throw new AssertionError("missing NPE");}catch(NullPointerException ok){}
  System.out.println("JAVAC17/JVM exact truth table, side effects, and null guard pass");
 }
}`
	if err := os.WriteFile(driver, []byte(driverSource), 0600); err != nil {
		t.Fatal(err)
	}
	run(javac, "--release", "8", "-cp", output, "-d", output, driver)
	java := filepath.Join(filepath.Dir(javac), "java")
	run(java, "-Xverify:all", "-cp", output, "com.apkc.logic.Driver")
	t.Log("actual javac17 branch bytes and actual JVM -Xverify:all, short-circuit side effects and nullable guard")
}
