package nativearm64

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestN8CompiledSIMD(t *testing.T) {
	dir := os.Getenv("APKC_N8_FIXTURES")
	if dir == "" {
		t.Skip("set compiled N8 ARM64 fixture")
	}
	data, e := os.ReadFile(filepath.Join(dir, "libn8consumer.so"))
	if e != nil {
		t.Fatal(e)
	}
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	img, version, e := g.LoadLibrary("libn8consumer.so", data)
	if e != nil || version != 0x10006 {
		t.Fatalf("load version=%#x error=%v", version, e)
	}
	got, e := g.Call(img.ExportedSymbols["Java_apkc_N8_probe"], nil, nil)
	if e != nil || got != 42 {
		t.Fatalf("JNI result=%d error=%v", int32(got), e)
	}
	raw, e := os.ReadFile("testdata/n8-expected.inc")
	if e != nil {
		t.Fatal(e)
	}
	want := []byte{}
	for _, s := range strings.Split(strings.TrimSpace(string(raw)), ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		n, e := strconv.Atoi(s)
		if e != nil || n < 0 || n > 255 {
			t.Fatalf("invalid expected byte %q", s)
		}
		want = append(want, byte(n))
	}
	if len(want) != 512 {
		t.Fatalf("want length=%d", len(want))
	}
	out, e := g.allocate(512)
	if e != nil {
		t.Fatal(e)
	}
	a, e := g.allocate(16)
	if e != nil {
		t.Fatal(e)
	}
	b, e := g.allocate(16)
	if e != nil {
		t.Fatal(e)
	}
	var av, bv Vector
	for i := range av {
		av[i] = byte(i + 128)
		bv[i] = byte(i + 16)
	}
	if e = g.memory.Write(a, av[:]); e != nil {
		t.Fatal(e)
	}
	if e = g.memory.Write(b, bv[:]); e != nil {
		t.Fatal(e)
	}
	if _, e = g.Call(img.ExportedSymbols["n8_vectors"], []uint64{out, a, b}, nil); e != nil {
		t.Fatal(e)
	}
	actual := make([]byte, 512)
	if e = g.memory.Read(out, actual); e != nil {
		t.Fatal(e)
	}
	for i, v := range want {
		if actual[i] != v {
			t.Fatalf("output byte %d = %d want %d", i, actual[i], v)
		}
	}
	if p := os.Getenv("APKC_N8_QEMU_ORACLE"); p != "" {
		oracle, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if string(oracle) != string(actual) {
			t.Fatal("QEMU output differs")
		}
	}
	t.Logf("JNI=42; 32 SIMD blocks, 512 verified bytes, %d instructions in assembly probe", g.InstructionCount())
}

// A zero-byte libc operation must never touch source or destination, including
// std::vector's first copy from an empty backing store in original Godot.
func TestN8ZeroLengthLibc(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"memcpy", "memmove", "memset", "memcmp", "strncmp"} {
		t.Run(name, func(t *testing.T) {
			for _, a := range [][2]uint64{{0, 0}, {0xabcdef, 0}, {0, 0xabcdef}, {0xabcdef, 0xfedcba}} {
				v, e := g.Call(g.stub(name), []uint64{a[0], a[1], 0}, nil)
				want := a[0]
				if name == "memcmp" || name == "strncmp" {
					want = 0
				}
				if e != nil || v != want {
					t.Fatalf("%s %#x %#x returned %#x want %#x: %v", name, a[0], a[1], v, want, e)
				}
			}
			if _, e := g.Call(g.stub(name), []uint64{0, 0, 1}, nil); e == nil {
				t.Fatal("nonzero invalid access accepted")
			}
		})
	}
}

func TestN8JNIVMIdentity(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	dest, e := g.allocate(8)
	if e != nil {
		t.Fatal(e)
	}
	callSlot := func(table uint64, slot int, receiver uint64, args ...uint64) uint64 {
		t.Helper()
		entry, e := g.memory.ReadUint(table+uint64(slot*8), 8)
		if e != nil || entry == 0 {
			t.Fatalf("slot %d entry %#x %v", slot, entry, e)
		}
		v, e := g.Call(entry, append([]uint64{receiver}, args...), nil)
		if e != nil {
			t.Fatalf("slot %d: %v", slot, e)
		}
		return v
	}
	check := func(want uint64) {
		t.Helper()
		v, e := g.memory.ReadUint(dest, 8)
		if e != nil || v != want {
			t.Fatalf("handle %#x want %#x: %v", v, want, e)
		}
	}
	if v := callSlot(probeJNITable, 219, probeJNIEnv, dest); v != 0 {
		t.Fatal(v)
	}
	check(probeVM)
	for _, slot := range []int{4, 6, 7} {
		if v := callSlot(probeVMTable, slot, probeVM, dest, 0x10006); v != 0 {
			t.Fatal(v)
		}
		check(probeJNIEnv)
	}
	if v := callSlot(probeVMTable, 5, probeVM); int32(v) != -1 {
		t.Fatalf("detach=%d", v)
	}
	if v := callSlot(probeVMTable, 6, probeVM, dest, 0x10006); v != 0 {
		t.Fatal(v)
	}
	check(probeJNIEnv)
	if _, e = g.Call(g.stub("JNIEnv.GetJavaVM"), []uint64{probeJNIEnv, 0}, nil); e == nil {
		t.Fatal("invalid output pointer accepted")
	}
	if _, e = g.Call(g.stub("JNIEnv.GetJavaVM"), []uint64{0, dest}, nil); e == nil {
		t.Fatal("invalid JNIEnv accepted")
	}
}

// Returned Class handles are valid local jclass aliases, including after deletion.
func TestN8ClassIdentity(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	class := g.EnsureClassRef("apkc/Example")
	var called bool
	g.SetInstanceMethodInvoker(func(owner, name, sig string, receiver any, args []any) (any, error) {
		if receiver != (GuestClass{Name: "apkc/Example"}) || name != "getClassLoader" {
			t.Fatalf("unexpected receiver %v %s", receiver, name)
		}
		called = true
		return nil, nil
	})
	method := uint64(0x2a100000)
	g.jniMethodIDs[method] = jniMethodID{class: "java/lang/Class", name: "getClassLoader", signature: "()Ljava/lang/ClassLoader;"}
	if _, e = g.Call(g.stub("JNIEnv.CallObjectMethodA"), []uint64{probeJNIEnv, class, method, 0}, nil); e != nil || !called {
		t.Fatalf("class callback: %v", e)
	}
	ref, e := g.newInstanceMethodObjectRef(GuestClass{Name: "apkc/Example"})
	if e != nil || ref == class || !g.IsSameObject(ref, class) {
		t.Fatalf("alias %#x %v", ref, e)
	}
	if e = g.validateJNIObjectMethodReturn("JNIEnv.CallObjectMethodA", "()Ljava/lang/Class;", ref); e != nil {
		t.Fatal(e)
	}
	g.DeleteLocalRef(ref)
	if g.IsSameObject(ref, class) {
		t.Fatal("deleted local class alias remained live")
	}
	if _, e = g.GetObjectClass(class); e != nil {
		t.Fatal(e)
	}
}
