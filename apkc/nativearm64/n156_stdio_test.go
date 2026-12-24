package nativearm64

import (
	"bytes"
	"testing"
)

func TestN156StandardStdio(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	c := g.cpu
	p, e := g.allocate(128)
	if e != nil {
		t.Fatal(e)
	}
	if e = g.memory.Write(p, []byte{'a', 0, 'b', 'c', 0}); e != nil {
		t.Fatal(e)
	}
	stdout, stderr := probePlatformFileBase+0x100, probePlatformFileBase+0x200
	call := func(name string, want uint64, args ...uint64) {
		t.Helper()
		v, e := g.Call(g.stub(name), args, nil)
		if e != nil || v != want {
			t.Fatalf("%s=%#x want %#x error=%v", name, v, want, e)
		}
	}
	errno := func(want uint64) {
		t.Helper()
		v, e := g.memory.ReadUint(g.threadErrno(c), 4)
		if e != nil || v != want {
			t.Fatalf("errno=%d want=%d err=%v", v, want, e)
		}
	}
	call("fwrite", 2, p, 2, 2, stderr)
	call("fputs", 0, p+2, stdout)
	call("fputc", 255, 0x1ff, stdout)
	call("write", 4, 2, p, 4)
	if !bytes.Equal(g.guestProcessState.Stdout, []byte{'b', 'c', 255}) || !bytes.Equal(g.guestProcessState.Stderr, []byte{'a', 0, 'b', 'c', 'a', 0, 'b', 'c'}) {
		t.Fatal("raw stream bytes differ")
	}
	call("fileno", 2, stderr)
	call("fflush", 0, 0)
	call("fflush", 0, stderr)
	call("fwrite", 0, 0, 0, 100, 0)
	call("fwrite", 0, 0, 1, 0, 0)
	call("ferror", 0, stderr)
	call("fwrite", 0, 0, 1, 1, stderr)
	errno(14)
	call("ferror", 1, stderr)
	call("clearerr", 0, stderr)
	call("ferror", 0, stderr)
	call("fwrite", 0, p, ^uint64(0), 2, stderr)
	errno(22)
	call("fwrite", 0, p, 1, 1, stderr+1)
	errno(9)
	call("fwrite", 0, p, 1, 1, probePlatformFileBase)
	errno(9)
	g.guestProcessState.Stderr = make([]byte, processMaxOutputBytes-3)
	call("fwrite", 1, p, 2, 2, stderr)
	errno(28)
	call("ferror", 1, stderr)
	if len(g.guestProcessState.Stderr) != processMaxOutputBytes || !bytes.Equal(g.guestProcessState.Stderr[processMaxOutputBytes-3:], []byte{'a', 0, 'b'}) {
		t.Fatal("partial write not stored exactly")
	}
	call("fputc", 0xffffffff, 'x', stderr)
	errno(28)
	call("close", 0, 1)
	call("fputs", 0xffffffff, p, stdout)
	errno(9)
	call("write", 0xffffffff, 1, p, 1)
	errno(9)
}

func TestN156StdioDiagnostic(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	g.guestProcessState.Stderr = bytes.Repeat([]byte{'x'}, 2048)
	var out bytes.Buffer
	g.observeGuestStdio(&out)
	if !bytes.Contains(out.Bytes(), []byte("fd=2 total=2048 new=2048 omitted=1024")) || out.Len() > 1200 {
		t.Fatal(out.Len(), out.String())
	}
	out.Reset()
	g.observeGuestStdio(&out)
	if out.Len() != 0 {
		t.Fatal("repeated output")
	}
	g.guestProcessState.Stderr = append(g.guestProcessState.Stderr, 0, '\n')
	g.observeGuestStdio(&out)
	if !bytes.Contains(out.Bytes(), []byte(`new=2 omitted=0 bytes="\x00\n"`)) {
		t.Fatal(out.String())
	}
}
