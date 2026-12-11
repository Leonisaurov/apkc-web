package main

import (
	"github.com/ajinasokan/apkc/nativearm64"
	"testing"
)

func TestN8DEXClassLoaderBridge(t *testing.T) {
	g, e := nativearm64.NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	m := &maquinaDalvik{vistos: map[string]bool{}, prog: &programaDalvik{nativeGuest: g, clases: map[string]*claseDalvik{"Ltest/Foo;": {}}}}
	loader, handled, e := m.InvokeJNIClassLoaderMethod("java/lang/Class", "getClassLoader", "()Ljava/lang/ClassLoader;", nativearm64.GuestClass{Name: "test/Foo"}, nil)
	if e != nil || !handled || loader == nil {
		t.Fatalf("loader %v %v %v", loader, handled, e)
	}
	result, handled, e := m.InvokeJNIClassLoaderMethod("java/lang/ClassLoader", "loadClass", "(Ljava/lang/String;)Ljava/lang/Class;", loader, []any{&nativearm64.GuestString{UTF16: []uint16{'t', 'e', 's', 't', '.', 'F', 'o', 'o'}}})
	if e != nil || !handled || result != (nativearm64.GuestClass{Name: "test/Foo"}) {
		t.Fatalf("class %v %v %v", result, handled, e)
	}
	_, handled, e = m.InvokeJNIClassLoaderMethod("java/lang/ClassLoader", "loadClass", "(Ljava/lang/String;)Ljava/lang/Class;", loader, []any{&nativearm64.GuestString{UTF16: []uint16{'n', 'o', 'p', 'e'}}})
	if e != nil || !handled {
		t.Fatalf("unknown class: %v %v", handled, e)
	}
	if class, _, pending := g.PendingException(); !pending || class != "java/lang/ClassNotFoundException" {
		t.Fatalf("missing expected exception %s %v", class, pending)
	}
}
