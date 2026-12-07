package nativearm64

import (
	"strings"
	"testing"
)

func TestGuestRealProfileLibdlOnlyOverridesItsExports(t *testing.T) {
	guest := &Guest{
		loaded:        map[string]*Image{},
		libraryNeeded: map[string][]string{},
		systemProfile: &AndroidGuestSystemProfile{libraries: map[string][]byte{"libdl.so": {1}}},
	}
	current := &pendingGuestLibrary{name: "libconsumer.so", needed: []string{"libdl.so"}}
	pending := map[string]*pendingGuestLibrary{
		"libdl.so": {image: &Image{SONAME: "libdl.so", ExportedSymbols: map[string]uint64{"dlopen": 0x10001000}}},
	}
	if !guest.usesRealProfileLibdl(current, ImportRequirement{Name: "dlopen"}, pending) {
		t.Fatal("profile libdl export dlopen should bypass the generic Go stub fallback")
	}
	if guest.usesRealProfileLibdl(current, ImportRequirement{Name: "memcpy"}, pending) {
		t.Fatal("profile libdl must not suppress Go fallbacks for symbols it does not export")
	}
	if guest.usesRealProfileLibdl(current, ImportRequirement{Name: "dlopen", Library: "libc.so"}, pending) {
		t.Fatal("an import explicitly attributed to libc.so must not bind to profile libdl")
	}
}

func TestResolveJavaNativeMethodPrefersRegisteredThenLongSymbol(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	const class = "org/example/Native"
	const name = "ping"
	const signature = "(I)I"
	const long = "Java_org_example_Native_ping__I"
	const short = "Java_org_example_Native_ping"
	runtime.loaded["libnative.so"] = &Image{ExportedSymbols: map[string]uint64{
		long:  0x10001000,
		short: 0x10002000,
	}}
	runtime.indexNativeSymbols("libnative.so", runtime.loaded["libnative.so"])

	method, ok, err := runtime.ResolveJavaNativeMethod(class, name, signature, []string{long, short})
	if err != nil || !ok || method.Entry != 0x10001000 || method.Symbol != long || method.Library != "libnative.so" {
		t.Fatalf("resolved overloaded JNI method=%+v, ok=%v, err=%v", method, ok, err)
	}
	runtime.loaded["libother.so"] = &Image{ExportedSymbols: map[string]uint64{long: 0x20001000}}
	runtime.indexNativeSymbols("libother.so", runtime.loaded["libother.so"])
	if _, ok, err := runtime.ResolveJavaNativeMethod(class, name, signature, []string{long, short}); err == nil || ok {
		t.Fatalf("loading a second owner did not invalidate the resolved-symbol cache: ok=%v err=%v", ok, err)
	}

	runtime.registered = append(runtime.registered, NativeMethod{
		Class: class, Name: name, Signature: signature, Entry: 0x10003000,
	})
	method, ok, err = runtime.ResolveJavaNativeMethod(class, name, signature, []string{long, short})
	if err != nil || !ok || method.Entry != 0x10003000 || method.Symbol != "" {
		t.Fatalf("registered JNI method did not take precedence: %+v, ok=%v, err=%v", method, ok, err)
	}
}

func TestResolveJavaNativeMethodRejectsCrossDSOAmbiguity(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	const symbol = "Java_org_example_Native_ping"
	runtime.loaded["z.so"] = &Image{ExportedSymbols: map[string]uint64{symbol: 0x10001000}}
	runtime.loaded["a.so"] = &Image{ExportedSymbols: map[string]uint64{symbol: 0x20001000}}
	runtime.indexNativeSymbols("z.so", runtime.loaded["z.so"])
	runtime.indexNativeSymbols("a.so", runtime.loaded["a.so"])
	if _, ok, err := runtime.ResolveJavaNativeMethod("org/example/Native", "ping", "()I", []string{symbol}); err == nil || ok || !strings.Contains(err.Error(), "a.so, z.so") {
		t.Fatalf("ambiguous JNI symbol result: ok=%v err=%v", ok, err)
	}
}

func TestResolveJavaNativeMethodCacheIncludesOverloadCandidates(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	const long = "Java_org_example_Native_ping__I"
	const short = "Java_org_example_Native_ping"
	image := &Image{ExportedSymbols: map[string]uint64{short: 0x10001000}}
	runtime.loaded["libnative.so"] = image
	runtime.indexNativeSymbols("libnative.so", image)
	if _, ok, err := runtime.ResolveJavaNativeMethod("org/example/Native", "ping", "(I)I", []string{long, short}); err != nil || !ok {
		t.Fatalf("single-overload short symbol lookup failed: ok=%v err=%v", ok, err)
	}
	if _, ok, err := runtime.ResolveJavaNativeMethod("org/example/Native", "ping", "(I)I", []string{long}); err != nil || ok {
		t.Fatalf("cached short symbol leaked into the overloaded lookup: ok=%v err=%v", ok, err)
	}
}

func TestEnsureClassRefCreatesStableResolvedClassHandle(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	const class = "org/example/Native"
	if runtime.ClassRef(class) != 0 {
		t.Fatal("class reference unexpectedly existed before lookup")
	}
	ref := runtime.EnsureClassRef(class)
	if ref == 0 || runtime.ClassRef(class) != ref || runtime.EnsureClassRef(class) != ref || runtime.classes[ref] != class {
		t.Fatalf("class reference was not stable: ref=%#x class=%q", ref, runtime.classes[ref])
	}
}

var benchmarkResolvedNativeMethod NativeMethod

func BenchmarkResolveJavaNativeMethodCached(b *testing.B) {
	runtime, err := NewGuest(34)
	if err != nil {
		b.Fatal(err)
	}
	const symbol = "Java_org_example_Native_ping__I"
	image := &Image{ExportedSymbols: map[string]uint64{symbol: 0x10001000}}
	runtime.loaded["libnative.so"] = image
	runtime.indexNativeSymbols("libnative.so", image)
	candidates := []string{symbol, "Java_org_example_Native_ping"}
	if _, ok, err := runtime.ResolveJavaNativeMethod("org/example/Native", "ping", "(I)I", candidates); err != nil || !ok {
		b.Fatalf("warm JNI resolution failed: ok=%v err=%v", ok, err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		method, ok, err := runtime.ResolveJavaNativeMethod("org/example/Native", "ping", "(I)I", candidates)
		if err != nil || !ok {
			b.Fatalf("cached JNI resolution failed: ok=%v err=%v", ok, err)
		}
		benchmarkResolvedNativeMethod = method
	}
}
