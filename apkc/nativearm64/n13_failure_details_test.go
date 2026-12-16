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
	g.cpu.X[0], g.cpu.X[1] = 0xffffffed, 0x10263954
	fp, nextFP := probeStack+0x100, probeStack+0x120
	if err := g.memory.WriteUint(fp, 8, nextFP); err != nil {
		t.Fatal(err)
	}
	if err := g.memory.WriteUint(fp+8, 8, 0x10001800); err != nil {
		t.Fatal(err)
	}
	if err := g.memory.WriteUint(nextFP, 8, 0); err != nil {
		t.Fatal(err)
	}
	if err := g.memory.WriteUint(nextFP+8, 8, 0x10001900); err != nil {
		t.Fatal(err)
	}
	g.cpu.X[29] = fp
	g.guestDiagnostics = []string{`open path="/dev/binder" flags=0x2 result=-ENOENT`}
	g.guestProcessState.FailedSyscall = ProcessSyscallFailure{Number: 56, Errno: 2, Path: "/dev/fixture"}
	g.guestProcessState.Stderr = []byte("missing device\n")
	g.dlopenError = "unavailable namespace"
	for i := 0; i < 20; i++ {
		g.logs = append(g.logs, GuestLog{Priority: 6, Tag: "fixture", Format: strings.Repeat("x", 1024)})
	}
	var b bytes.Buffer
	g.writeJNIFailureDetails(&b)
	s := b.String()
	for _, want := range []string{
		"image=\"libfixture.so+0x1234\"", "image=\"unmapped-image\"",
		"number=56 errno=2 path=\"/dev/fixture\"", "JNI-LAST-DLERROR \"unavailable namespace\"",
		"JNI-GUEST-STDERR \"missing device\\n\"", "JNI-REGISTERS x0=0xffffffed",
		"JNI-FRAME depth=0", "image=\"libfixture.so+0x1800\"", "image=\"libfixture.so+0x1900\"",
		"JNI-GUEST-DIAG \"open path=\\\"/dev/binder\\\" flags=0x2 result=-ENOENT\"",
	} {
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

func TestN13GuestDeviceOpenDiagnostic(t *testing.T) {
	for _, device := range []string{"/dev/hwbinder", "/dev/unsupported"} {
		g, err := NewGuest(26)
		if err != nil {
			t.Fatal(err)
		}
		address := probeHeap + 0x100
		if err := g.memory.Write(address, append([]byte(device), 0)); err != nil {
			t.Fatal(err)
		}
		g.cpu.X[0], g.cpu.X[1] = address, linuxOReadWrite
		if err := g.callImport(g.cpu, "__open_2"); err != nil {
			t.Fatalf("__open_2(%q): %v", device, err)
		}
		if g.cpu.X[0] != 0xffffffff {
			t.Fatalf("__open_2(%q) changed its guest failure result: %#x", device, g.cpu.X[0])
		}
		errno, err := g.memory.ReadUint(g.threadErrno(g.cpu), 4)
		if err != nil || errno != 2 {
			t.Fatalf("__open_2(%q) errno=%d err=%v, want ENOENT", device, errno, err)
		}
		if len(g.guestDiagnostics) != 1 || !strings.Contains(g.guestDiagnostics[0], device) ||
			!strings.Contains(g.guestDiagnostics[0], "result=-ENOENT") {
			t.Fatalf("missing bounded device diagnostic for %q: %#v", device, g.guestDiagnostics)
		}
	}
}
