package nativearm64

import (
	"errors"
	"strings"
	"testing"
)

type n11HostString struct {
	units []uint16
	err   error
}

func (s *n11HostString) JNIStringUTF16() ([]uint16, error) { return s.units, s.err }

func TestN11HostStringIdentity(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	original := &n11HostString{units: []uint16{'A', 0, 0xd800, 0x00e9}}
	ref, err := g.NewObjectRef(original, "java/lang/String")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := g.NewLocalRef(ref)
	if err != nil || !g.IsSameObject(ref, alias) {
		t.Fatal("identity alias", err)
	}
	call := func(name string, args ...uint64) uint64 {
		t.Helper()
		v, e := g.Call(g.stub("JNIEnv."+name), append([]uint64{g.JNIEnvHandle()}, args...), nil)
		if e != nil {
			t.Fatal(name, e)
		}
		return v
	}
	if n := call("GetStringLength", ref); n != 4 {
		t.Fatal(n)
	}
	want := []byte{'A', 0xc0, 0x80, 0xed, 0xa0, 0x80, 0xc3, 0xa9, 0}
	if n := call("GetStringUTFLength", alias); n != uint64(len(want)-1) {
		t.Fatal(n)
	}
	p := call("GetStringUTFChars", ref, 0)
	got := make([]byte, len(want))
	if err = g.memory.Read(p, got); err != nil || string(got) != string(want) {
		t.Fatalf("modified UTF-8 got %x want %x err=%v", got, want, err)
	}
	call("ReleaseStringUTFChars", alias, p)
	if _, ok := g.stringBuffers[p]; ok {
		t.Fatal("pinned buffer leaked")
	}
	p = call("GetStringChars", alias, 0)
	got = make([]byte, 8)
	if err = g.memory.Read(p, got); err != nil || string(got) != "A\x00\x00\x00\x00\xd8\xe9\x00" {
		t.Fatalf("UTF16 got %x err=%v", got, err)
	}
	call("ReleaseStringChars", ref, p)
	if value, ok := g.ObjectRef(ref); !ok || value != original || !g.IsSameObject(ref, alias) {
		t.Fatal("JNI changed host object identity")
	}
	for _, tc := range []struct {
		identity       any
		class, message string
	}{
		{original, "fixture/Other", "expected java/lang/String"},
		{&struct{}{}, "java/lang/String", "no UTF-16 adapter"},
		{&n11HostString{err: errors.New("adapter failure")}, "java/lang/String", "adapter failure"},
	} {
		r, e := g.NewObjectRef(tc.identity, tc.class)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = g.Call(g.stub("JNIEnv.GetStringLength"), []uint64{g.JNIEnvHandle(), r}, nil); e == nil || !strings.Contains(e.Error(), tc.message) {
			t.Fatalf("class %s: err=%v", tc.class, e)
		}
	}
}
