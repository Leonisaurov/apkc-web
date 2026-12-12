package nativearm64

import (
	"bytes"
	"strings"
	"testing"
)

func TestN13JNIFailureDetails(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	g.loaded["libfixture.so"] = &Image{Base: 0x10000000, MinVAddr: 0x1000, MaxVAddr: 0x3000}
	g.cpu.PC = 0x20000000
	g.cpu.X[30] = 0x10001234
	g.guestProcessState.FailedSyscall = ProcessSyscallFailure{Number: 56, Errno: 2, Path: "/dev/fixture"}
	g.guestProcessState.Stderr = []byte("missing device\n")
	g.dlopenError = "unavailable namespace"
	for i := 0; i < 20; i++ {
		g.logs = append(g.logs, GuestLog{Priority: 6, Tag: "fixture", Format: strings.Repeat("x", 1024)})
	}
	var b bytes.Buffer
	g.writeJNIFailureDetails(&b)
	s := b.String()
	for _, want := range []string{`image="libfixture.so+0x1234"`, `image="unmapped-image"`, `number=56 errno=2 path="/dev/fixture"`, `JNI-LAST-DLERROR "unavailable namespace"`, `JNI-GUEST-STDERR "missing device\n"`} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in details", want)
		}
	}
	if strings.Count(s, "JNI-GUEST-LOG") != 16 || strings.Contains(s, strings.Repeat("x", 513)) {
		t.Fatal("unbounded log details")
	}
	if g.jniFailureLocation(0x10000000) != "unmapped-image" || g.jniFailureLocation(0x10003000) != "unmapped-image" {
		t.Fatal("incorrect image boundary")
	}
	// Diagnostics must not turn a real abort into success.
	if _, e := g.Call(g.stub("abort"), nil, nil); e == nil || !strings.Contains(e.Error(), `"abort"`) {
		t.Fatalf("abort must still trap: %v", e)
	}
}
