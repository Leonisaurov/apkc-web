package nativearm64

import "fmt"

// JNIExecutionPolicy is optional and applies only to public JNI calls, never to
// ELF constructors or a nested loader call. Default remains two million steps.
// The host may opt into a bounded larger budget for complex initialization.
type JNIExecutionPolicy interface{ JNIInstructionBudget() uint64 }

const maxJNIInstructionBudget = uint64(20_000_000)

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
