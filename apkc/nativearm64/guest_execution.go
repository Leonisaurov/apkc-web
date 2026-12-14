package nativearm64

import (
	"fmt"
	"io"
	"os"
)

// JNIExecutionPolicy is optional and applies only to public JNI calls, never to
// ELF constructors or a nested loader call. Default remains two million steps.
// The host may opt into a bounded larger budget for complex initialization.
type JNIExecutionPolicy interface{ JNIInstructionBudget() uint64 }

// Laboratory cap only: the default CPU budget remains unchanged.
const maxJNIInstructionBudget = uint64(800_000_000)

func (r *Guest) jniCallBudget() (uint64, error) {
	limit := r.cpu.MaxSteps
	if policy, ok := r.staticFields.(JNIExecutionPolicy); ok {
		requested := policy.JNIInstructionBudget()
		if requested != 0 {
			if requested > maxJNIInstructionBudget {
				return 0, fmt.Errorf("JNI instruction budget %d exceeds limit %d", requested, maxJNIInstructionBudget)
			}
			limit = requested
		}
	}
	return limit, nil
}

// JNIExecutionObserver reports actual return/exception/failure of a resolved
// Java native method, only when the host explicitly enables diagnostics.
// It does not inspect or expose the caller's argument data.
type JNIExecutionObserver interface {
	JNIExecutionDiagnosticsEnabled() bool
	ObserveJNIExecution(method NativeMethod, steps uint64, status string, booleanResult *bool)
}

func (r *Guest) observeJNIExecution(entry uint64, value uint64, err error) {
	observer, ok := r.staticFields.(JNIExecutionObserver)
	if !ok || !observer.JNIExecutionDiagnosticsEnabled() {
		return
	}
	var method NativeMethod
	for _, m := range r.nativeMethodCache {
		if m.Entry == entry {
			if method.Name != "" && method != m {
				return
			}
			method = m
		}
	}
	for _, m := range r.registered {
		if m.Entry == entry {
			if method.Name != "" && method != m {
				return
			}
			method = m
		}
	}
	if method.Name == "" {
		return
	}
	status := "returned"
	if err != nil {
		status = "failed"
	} else if r.pendingException != nil {
		status = "exception"
	}
	var boolean *bool
	if status == "returned" && len(method.Signature) > 0 && method.Signature[len(method.Signature)-1] == 'Z' {
		b := value != 0
		boolean = &b
	}
	observer.ObserveJNIExecution(method, r.cpu.Steps, status, boolean)
	r.observeGuestStdio(os.Stderr)
	if err != nil || method.Name == "step" || method.Name == "setup" || method.Name == "initialize" {
		r.writeHeapDiagnostics(os.Stderr)
		r.writeAssetDiagnostics(os.Stderr)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "JNI-FAIL %s.%s%s: %v\n", method.Class, method.Name, method.Signature, err)
		r.writeJNIFailureDetails(os.Stderr)
	}
	if s := &r.threads; s.mutexAcquisitions != 0 || s.mutexInits != 0 {
		fmt.Fprintf(os.Stderr, "JNI-MUTEX active=%d peak=%d inits=%d acquisitions=%d\n", len(r.pthreadMutexes), s.mutexPeak, s.mutexInits, s.mutexAcquisitions)
	}
	if s := &r.threads; s.created > 0 {
		fmt.Fprintf(os.Stderr, "JNI-THREADS created=%d executed=%d exited=%d switches=%d waits=%d wakes=%d live=%d\n", s.created, s.executed, s.exited, s.switches, s.waits, s.wakes, len(s.workers))
		fmt.Fprintf(os.Stderr, "JNI-THREAD-MAIN pc=%#x lr=%#x wait=%q\n", r.cpu.PC, r.cpu.X[30], s.mainWait.kind)
		for _, t := range s.workers {
			fmt.Fprintf(os.Stderr, "JNI-THREAD-WORKER id=%#x pc=%#x image=%q lr=%#x image=%q x0=%#x x1=%#x x2=%#x x8=%d state=%d wait=%q steps=%d\n",
				t.id, t.cpu.PC, r.jniFailureLocation(t.cpu.PC), t.cpu.X[30], r.jniFailureLocation(t.cpu.X[30]),
				t.cpu.X[0], t.cpu.X[1], t.cpu.X[2], t.cpu.X[8], t.state, t.wait.kind, t.cpu.Steps)
		}
	}
}

// Periodic main-thread samples, bounded by the existing JNI instruction limit.
// No guest memory is read and the budget is not changed.
func (r *Guest) writeJNIProgress(c *CPU) {
	fmt.Fprintf(os.Stderr, "JNI-PROGRESS steps=%d pc=%#x image=%q lr=%#x image=%q x19=%#x x20=%#x x21=%#x x22=%#x x23=%#x x24=%#x x25=%#x x26=%#x x27=%#x x28=%#x switches=%d live=%d heap_blocks=%d heap_low_used=%d heap_extra_used=%d asset_opens=%d asset_read_bytes=%d asset_last=%q asset_pos=%d\n",
		c.Steps, c.PC, r.jniFailureLocation(c.PC), c.X[30], r.jniFailureLocation(c.X[30]),
		c.X[19], c.X[20], c.X[21], c.X[22], c.X[23], c.X[24], c.X[25], c.X[26], c.X[27], c.X[28], r.threads.switches, len(r.threads.workers),
		len(r.heapAllocs), r.heapNext-probeHeap, r.heapExtraNext-guestExtraHeapBase, r.assets.opened, r.assets.readBytes, clipAssetDiagnosticName(r.assets.lastAccess), r.assets.lastPos)
}

// Resolve an address against the loaded guest images, not the host address space.
func (r *Guest) jniFailureLocation(address uint64) string {
	for name, img := range r.loaded {
		if img == nil || address < img.Base {
			continue
		}
		offset := address - img.Base
		if offset >= img.MinVAddr && offset < img.MaxVAddr {
			return fmt.Sprintf("%s+%#x", name, offset)
		}
	}
	return "unmapped-image"
}

// Called only on an opted-in JNI failure. These are bounded, quoted guest
// diagnostic records; no variadic format arguments or host data are read.
func (r *Guest) writeJNIFailureDetails(w io.Writer) {
	clip := func(s string, limit int) string {
		if len(s) > limit {
			return s[:limit] + "..."
		}
		return s
	}
	fmt.Fprintf(w, "JNI-LOCATION pc=%#x image=%q lr=%#x image=%q\n", r.cpu.PC, r.jniFailureLocation(r.cpu.PC), r.cpu.X[30], r.jniFailureLocation(r.cpu.X[30]))
	fmt.Fprintf(w, "JNI-REGISTERS x0=%#x x1=%#x x2=%#x x3=%#x x4=%#x fp=%#x sp=%#x\n",
		r.cpu.X[0], r.cpu.X[1], r.cpu.X[2], r.cpu.X[3], r.cpu.X[4], r.cpu.X[29], r.cpu.SP)
	r.writeJNIFrameChain(w)
	if e := r.guestProcessState.FailedSyscall; e.Errno != 0 {
		fmt.Fprintf(w, "JNI-LAST-SYSCALL number=%d errno=%d path=%q\n", e.Number, e.Errno, clip(e.Path, 512))
	}
	if r.dlopenError != "" {
		fmt.Fprintf(w, "JNI-LAST-DLERROR %q\n", clip(r.dlopenError, 512))
	}
	if b := r.guestProcessState.Stderr; len(b) != 0 {
		if len(b) > 1024 {
			b = b[len(b)-1024:]
		}
		fmt.Fprintf(w, "JNI-GUEST-STDERR %q\n", string(b))
	}
	startDiagnostics := len(r.guestDiagnostics) - 32
	if startDiagnostics < 0 {
		startDiagnostics = 0
	}
	for _, diagnostic := range r.guestDiagnostics[startDiagnostics:] {
		fmt.Fprintf(w, "JNI-GUEST-DIAG %q\n", clip(diagnostic, 512))
	}
	start := len(r.logs) - 16
	if start < 0 {
		start = 0
	}
	for _, e := range r.logs[start:] {
		fmt.Fprintf(w, "JNI-GUEST-LOG priority=%d tag=%q format-only=%q\n", e.Priority, clip(e.Tag, 128), clip(e.Format, 512))
	}
}

// writeJNIFrameChain follows bounded AArch64 frame records in guest memory.
// It never reads host memory and stops on malformed, non-monotonic, or unmapped links.
func (r *Guest) writeJNIFrameChain(w io.Writer) {
	if r == nil || r.cpu == nil || r.cpu.Memory == nil {
		return
	}
	fp := r.cpu.X[29]
	for depth := 0; depth < 12; depth++ {
		if fp == 0 || fp&15 != 0 {
			return
		}
		previous, err := r.cpu.Memory.ReadUint(fp, 8)
		if err != nil {
			return
		}
		lr, err := r.cpu.Memory.ReadUint(fp+8, 8)
		if err != nil || lr == 0 {
			return
		}
		fmt.Fprintf(w, "JNI-FRAME depth=%d fp=%#x lr=%#x image=%q\n",
			depth, fp, lr, r.jniFailureLocation(lr))
		if previous <= fp || previous-fp > 1<<20 {
			return
		}
		fp = previous
	}
}
