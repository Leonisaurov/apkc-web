package nativearm64

import (
	"bytes"
	"io/fs"
	"math"
	"strings"
	"testing"
)

func TestN9ExceptionDescribe(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	table, err := g.memory.ReadUint(g.JNIEnvHandle(), 8)
	if err != nil {
		t.Fatal(err)
	}
	fn, err := g.memory.ReadUint(table+16*8, 8)
	if err != nil || fn == 0 {
		t.Fatalf("slot16=%#x %v", fn, err)
	}
	g.SetPendingException("java/lang/ClassNotFoundException", "fixture/Missing")
	if err := g.callImport(g.cpu, "JNIEnv.ExceptionDescribe"); err != nil {
		t.Fatal(err)
	}
	if _, _, pending := g.PendingException(); pending {
		t.Fatal("describe did not clear")
	}
	logs := g.Logs()
	if len(logs) != 1 || logs[0].Tag != "JNI.ExceptionDescribe" || logs[0].Format != "java/lang/ClassNotFoundException: fixture/Missing" {
		t.Fatalf("logs=%+v", logs)
	}
	if err := g.callImport(g.cpu, "JNIEnv.ExceptionDescribe"); err != nil || len(g.Logs()) != 1 {
		t.Fatalf("empty describe %v", err)
	}
}

type n9AssetHost struct {
	identity *int
	data     []byte
	reads    int
	budget   uint64
}

func (h *n9AssetHost) GetJNIStaticField(owner, name, sig string) (any, bool, error) {
	return nil, false, nil
}
func (h *n9AssetHost) SetJNIStaticField(owner, name, sig string, v any) error { return nil }
func (h *n9AssetHost) ReadJNIAsset(manager any, name string, limit uint64) ([]byte, error) {
	h.reads++
	if manager != h.identity || name != "fixture.bin" {
		return nil, fs.ErrNotExist
	}
	if uint64(len(h.data)) > limit {
		return nil, fs.ErrInvalid
	}
	return append([]byte(nil), h.data...), nil
}
func (h *n9AssetHost) JNIInstructionBudget() uint64 { return h.budget }
func TestN9AssetOperations(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	host := &n9AssetHost{identity: new(int), data: []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}}
	g.SetStaticFieldAccess(host)
	ref, e := g.NewObjectRef(host.identity, "android/content/res/AssetManager")
	if e != nil {
		t.Fatal(e)
	}
	call := func(name string, args ...uint64) uint64 {
		t.Helper()
		v, e := g.Call(g.stub(name), args, nil)
		if e != nil {
			t.Fatalf("%s: %v", name, e)
		}
		return v
	}
	manager := call("AAssetManager_fromJava", g.JNIEnvHandle(), ref)
	if manager == 0 || call("AAssetManager_fromJava", g.JNIEnvHandle(), ref) != manager {
		t.Fatal("manager identity unstable")
	}
	name, err := g.allocate(128)
	if err != nil {
		t.Fatal(err)
	}
	dst, err := g.allocate(128)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"../fixture.bin", "/fixture.bin", "a/../fixture.bin", "a\\fixture.bin"} {
		if err = g.memory.Write(name, append([]byte(p), 0)); err != nil {
			t.Fatal(err)
		}
		if v := call("AAssetManager_open", manager, name, 0); v != 0 {
			t.Fatalf("unsafe path %s: %#x", p, v)
		}
	}
	if host.reads != 0 {
		t.Fatal("unsafe paths reached provider")
	}
	if e = g.memory.Write(name, []byte("fixture.bin\x00")); e != nil {
		t.Fatal(e)
	}
	a := call("AAssetManager_open", manager, name, 3)
	b := call("AAssetManager_open", manager, name, 1)
	if a == 0 || b == 0 || a == b {
		t.Fatal("open handles")
	}
	if call("AAsset_getLength64", a) != 10 || call("AAsset_read", a, dst, 4) != 4 || call("AAsset_getRemainingLength", a) != 6 || call("AAsset_getRemainingLength", b) != 10 {
		t.Fatal("read or cursor")
	}
	got := make([]byte, 4)
	if e = g.memory.Read(dst, got); e != nil || !bytes.Equal(got, host.data[:4]) {
		t.Fatalf("read %v %v", got, e)
	}
	if call("AAsset_seek64", a, ^uint64(1), 2) != 8 || call("AAsset_read", a, dst, 8) != 2 || call("AAsset_read", a, 0, 1) != 0 {
		t.Fatal("seek/EOF")
	}
	if call("AAsset_seek", a, ^uint64(10), 0) != math.MaxUint64 || call("AAsset_getRemainingLength", a) != 0 {
		t.Fatal("invalid seek corrupted cursor")
	}
	ptr := call("AAsset_getBuffer", a)
	all := make([]byte, 10)
	if ptr == 0 || g.memory.Read(ptr, all) != nil || !bytes.Equal(all, host.data) || call("AAsset_getBuffer", a) != ptr {
		t.Fatal("asset buffer")
	}
	call("AAsset_close", a)
	call("AAsset_close", b)
	if g.assets.bytes != 0 || len(g.assets.open) != 0 || g.heapAllocs[ptr] != 0 {
		t.Fatal("asset leak")
	}
	if a := &g.assets; a.opened != 2 || a.closed != 2 || a.openedBytes != 20 || a.readCalls != 3 || a.readBytes != 6 || a.bufferCopies != 1 || a.bufferBytes != 10 || a.lastOpened != "fixture.bin" || a.lastAccess != "fixture.bin" || a.lastPos != 0 || a.lastLength != 10 {
		t.Fatalf("asset diagnostics mismatch: %+v", a)
	}
	var diag bytes.Buffer
	g.writeAssetDiagnostics(&diag)
	if !strings.Contains(diag.String(), "opens=2 closes=2 active=0 active_bytes=0 opened_bytes=20 reads=3 read_bytes=6 buffer_copies=1 buffer_bytes=10") {
		t.Fatal(diag.String())
	}

	if _, e := g.Call(g.stub("AAsset_read"), []uint64{a, dst, 1}, nil); e == nil {
		t.Fatal("stale handle accepted")
	}
	t.Logf("asset operations: exact %d bytes, independent cursors, seek/EOF, path confinement, buffer ownership and close", len(host.data))
}
func TestN9InstructionBudget(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	host := &n9AssetHost{budget: 5}
	g.SetStaticFieldAccess(host)
	// An unconditional branch to itself exercises the explicit bounded policy.
	addr := uint64(0x16000000)
	if e = g.memory.Map(addr, []byte{0, 0, 0, 0x14}); e != nil {
		t.Fatal(e)
	}
	old := g.cpu.MaxSteps
	if _, _, e = g.CallWithFP(addr, nil, nil); e == nil || !strings.Contains(e.Error(), "instruction limit 5") {
		t.Fatalf("budget error %v", e)
	}
	if g.cpu.MaxSteps != old {
		t.Fatal("budget not restored")
	}
	if old != 2_000_000 {
		t.Fatalf("default JNI budget changed: %d", old)
	}
	host.budget = 400_000_000
	if limit, e := g.jniCallBudget(); e != nil || limit != host.budget {
		t.Fatal("opt-in diagnostic budget", limit, e)
	}
	host.budget = 800_000_000
	if limit, e := g.jniCallBudget(); e != nil || limit != host.budget {
		t.Fatal("bounded startup diagnostic", limit, e)
	}
	host.budget = maxJNIInstructionBudget + 1
	if _, _, e = g.CallWithFP(addr, nil, nil); e == nil || !strings.Contains(e.Error(), "exceeds limit") {
		t.Fatalf("oversized budget %v", e)
	}
	host.budget = 3
	trap := g.stub("n9-test-loop")
	g.cpu.Imports[trap] = func(c *CPU) error { c.X[30] = trap; return nil }
	if _, _, e = g.CallWithFP(trap, nil, nil); e == nil || !strings.Contains(e.Error(), "import limit 3") {
		t.Fatalf("import loop %v", e)
	}
}

type n9ObserverHost struct {
	n9AssetHost
	status string
	steps  uint64
	value  *bool
	method NativeMethod
}

func (h *n9ObserverHost) JNIExecutionDiagnosticsEnabled() bool { return true }
func (h *n9ObserverHost) ObserveJNIExecution(m NativeMethod, steps uint64, status string, v *bool) {
	h.method = m
	h.steps = steps
	h.status = status
	h.value = v
}
func TestN9NativeReturnObservation(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	h := &n9ObserverHost{}
	g.SetStaticFieldAccess(h)
	entry := uint64(0x16100000)
	if e = g.memory.Map(entry, []byte{0x20, 0x00, 0x80, 0xd2, 0xc0, 0x03, 0x5f, 0xd6}); e != nil {
		t.Fatal(e)
	}
	m := NativeMethod{Class: "fixture/Probe", Name: "ready", Signature: "()Z", Entry: entry, Library: "fixture.so"}
	g.nativeMethodCache[nativeMethodKey{Class: m.Class, Name: m.Name, Signature: m.Signature}] = m
	result, _, e := g.CallWithFP(entry, nil, nil)
	if e != nil || result != 1 || h.method != m || h.status != "returned" || h.steps != 2 || h.value == nil || !*h.value {
		t.Fatalf("observed result=%d err=%v host=%+v", result, e, h)
	}
	h.budget = 1
	_, _, e = g.CallWithFP(entry, nil, nil)
	if e == nil || h.status != "failed" || h.value != nil || h.steps != 1 {
		t.Fatalf("failure observation %v %+v", e, h)
	}
}
