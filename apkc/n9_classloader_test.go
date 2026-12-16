package main

import (
	"github.com/ajinasokan/apkc/nativearm64"
	"testing"
	"unicode/utf16"
)

func TestN9JNIInternalClassNames(t *testing.T) {
	g, err := nativearm64.NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	m := &maquinaDalvik{vistos: map[string]bool{}, prog: &programaDalvik{nativeGuest: g, clases: map[string]*claseDalvik{"Ltest/Foo;": {}, "Ltest/Foo$Inner;": {}}}}
	loader, ok, err := m.InvokeJNIClassLoaderMethod("java/lang/Class", "getClassLoader", "()Ljava/lang/ClassLoader;", nativearm64.GuestClass{Name: "test/Foo"}, nil)
	if !ok || err != nil || loader == nil {
		t.Fatalf("loader: %v %v %v", loader, ok, err)
	}
	for _, c := range []struct{ name, want string }{{"test/Foo", "test/Foo"}, {"test.Foo", "test/Foo"}, {"test/Foo$Inner", "test/Foo$Inner"}, {"test/Missing", ""}, {"test//Foo", ""}, {"/test/Foo", ""}, {"test.Foo/Inner", ""}, {"Ltest/Foo;", ""}} {
		t.Run(c.name, func(t *testing.T) {
			g.ClearPendingException()
			v, handled, err := m.InvokeJNIClassLoaderMethod("java/lang/ClassLoader", "loadClass", "(Ljava/lang/String;)Ljava/lang/Class;", loader, []any{&nativearm64.GuestString{UTF16: utf16.Encode([]rune(c.name))}})
			if err != nil || !handled {
				t.Fatalf("callback %v %v", handled, err)
			}
			cl, _, pending := g.PendingException()
			if c.want == "" {
				if v != nil || !pending || cl != "java/lang/ClassNotFoundException" {
					t.Fatalf("unexpected result %v exception %s %v", v, cl, pending)
				}
			} else if v != (nativearm64.GuestClass{Name: c.want}) || pending {
				t.Fatalf("expected %s got %v exception %s %v", c.want, v, cl, pending)
			}
		})
	}
}
