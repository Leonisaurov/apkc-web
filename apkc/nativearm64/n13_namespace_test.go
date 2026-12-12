package nativearm64

import "testing"

func TestN13AbsentExportedNamespace(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	// No exported namespace is declared by this profile format. Null/unknown
	// names follow the API26 negative path, rather than returning a token that
	// could accidentally bypass the library access policy.
	p, e := g.allocate(32)
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"sphal", "vndk", "default", ""} {
		if e = g.memory.Write(p, append([]byte(name), 0)); e != nil {
			t.Fatal(e)
		}
		g.dlopenError = "prior error"
		v, e := g.Call(g.stub("__loader_android_get_exported_namespace"), []uint64{p}, nil)
		if e != nil || v != 0 || g.dlopenError != "prior error" {
			t.Fatal(name, v, e, g.dlopenError)
		}
	}
	if v, e := g.Call(g.stub("__loader_android_get_exported_namespace"), []uint64{0}, nil); e != nil || v != 0 {
		t.Fatal(v, e)
	}
	if _, e = g.Call(g.stub("__loader_android_get_exported_namespace"), []uint64{0xffffffffffffffff}, nil); e == nil {
		t.Fatal("unmapped name accepted")
	}
	// Non-null dlextinfo remains unsupported: querying an absent namespace
	// cannot turn an explicit namespace load into a default namespace load.
	if v, e := g.Call(g.stub("__loader_android_dlopen_ext"), []uint64{p, 2, p, 0}, nil); e != nil || v != 0 || g.dlopenError != "android_dlopen_ext extensions are unsupported" {
		t.Fatal(v, e, g.dlopenError)
	}
}
