package nativearm64

import (
	"fmt"
	"os"
)

// JNIExecutionPolicy is optional and applies only to public JNI calls, never to
// ELF constructors or a nested loader call. Default remains two million steps.
// The host may opt into a bounded larger budget for complex initialization.
type JNIExecutionPolicy interface{ JNIInstructionBudget() uint64 }

// Laboratory cap only: the default CPU budget remains unchanged.
const maxJNIInstructionBudget = uint64(300_000_000)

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
	if err != nil {
		fmt.Fprintf(os.Stderr, "JNI-FAIL %s.%s%s: %v\n", method.Class, method.Name, method.Signature, err)
	}
	if s := &r.threads; s.created > 0 {
		fmt.Fprintf(os.Stderr, "JNI-THREADS created=%d executed=%d exited=%d switches=%d waits=%d wakes=%d live=%d\n", s.created, s.executed, s.exited, s.switches, s.waits, s.wakes, len(s.workers))
		fmt.Fprintf(os.Stderr, "JNI-THREAD-MAIN pc=%#x lr=%#x wait=%q\n", r.cpu.PC, r.cpu.X[30], s.mainWait.kind)
		for _, t := range s.workers {
			fmt.Fprintf(os.Stderr, "JNI-THREAD-WORKER id=%#x pc=%#x state=%d wait=%q steps=%d\n", t.id, t.cpu.PC, t.state, t.wait.kind, t.cpu.Steps)
		}
	}
}
