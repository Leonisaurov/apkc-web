package nativearm64

import (
	"encoding/binary"
	"fmt"
)

const (
	linuxSIGWINCH                    = uint64(28)
	linuxSIGInfoBytes                = 128
	linuxSignalContextOffset         = 176
	linuxSignalContextBytes          = ((8 + 34*8 + 15) &^ 15) + 4096
	linuxRTSignalFrameBytes          = (linuxSignalContextOffset + linuxSignalContextBytes + 15) &^ 15
	linuxFPSIMDContextMagic          = uint32(0x46508001)
	linuxFPSIMDContextBytes          = 8 + 8 + 32*16
	linuxSignalContextReservedOffset = linuxSignalContextOffset + ((8 + 34*8 + 15) &^ 15)
	linuxSignalMaskOffset            = linuxSIGInfoBytes + 40
	linuxSignalStackOffset           = linuxSIGInfoBytes + 16
	linuxSignalRegsOffset            = linuxSignalContextOffset + 8
	linuxSignalSPOffset              = linuxSignalRegsOffset + 31*8
	linuxSignalPCOffset              = linuxSignalSPOffset + 8
	linuxSignalPStateOffset          = linuxSignalPCOffset + 8
	linuxSAOnStack                   = uint64(0x08000000)
	linuxSANodefer                   = uint64(0x40000000)
	linuxSAResetHand                 = uint64(0x80000000)
	linuxSSOnStack                   = uint32(1)
	linuxSIGKILL                     = uint64(9)
	linuxSIGSTOP                     = uint64(19)
)

func processSignalBit(signal uint64) uint64 {
	if signal == 0 || signal > 64 {
		return 0
	}
	return uint64(1) << (signal - 1)
}

// processDeliverPendingSignal enters at most one guest handler at a syscall boundary. The
// interrupted register file and FP/SIMD bank are saved in the Linux AArch64 rt_sigframe, so the
// guest's normal restorer can return through rt_sigreturn.
func processDeliverPendingSignal(cpu *CPU, result *ProcessResult) (bool, error) {
	if cpu == nil || result == nil {
		return false, nil
	}
	for signal := uint64(1); signal <= 64; signal++ {
		bit := processSignalBit(signal)
		if result.pendingSignals&bit == 0 || result.signalMask&bit != 0 {
			continue
		}
		result.pendingSignals &^= bit
		action := result.signalActions[signal]
		if action.handler == 1 { // SIG_IGN
			continue
		}
		if action.handler == 0 { // SIG_DFL
			if processSignalDefaultIgnored(signal) {
				continue
			}
			result.ExitCode = int32(128 + signal)
			clearProcessTID(cpu, result)
			return true, nil
		}
		savedMask := result.signalMask
		if result.signalRestoreMaskSet {
			savedMask = result.signalRestoreMask
			result.signalRestoreMaskSet = false
		}
		if err := processEnterSignalWithMask(cpu, result, signal, action, savedMask); err != nil {
			// Linux turns an unusable signal frame into a fatal SIGSEGV.
			result.ExitCode = 139
			clearProcessTID(cpu, result)
			appendBoundedProcessOutput(&result.Stderr, []byte(fmt.Sprintf("guest signal %d frame failed: %v\n", signal, err)))
			return true, nil
		}
		if action.flags&linuxSAResetHand != 0 {
			delete(result.signalActions, signal)
		}
		return false, nil
	}
	return false, nil
}

func processHasDeliverablePendingSignal(result *ProcessResult, mask uint64) bool {
	if result == nil {
		return false
	}
	for signal := uint64(1); signal <= 64; signal++ {
		bit := processSignalBit(signal)
		if result.pendingSignals&bit == 0 || mask&bit != 0 {
			continue
		}
		action := result.signalActions[signal]
		if action.handler == 1 || action.handler == 0 && processSignalDefaultIgnored(signal) {
			result.pendingSignals &^= bit
			continue
		}
		return true
	}
	return false
}

func processSignalDefaultIgnored(signal uint64) bool {
	switch signal {
	case 17, 18, 23, 28: // SIGCHLD, SIGCONT, SIGURG, SIGWINCH
		return true
	default:
		return false
	}
}

func processEnterSignal(cpu *CPU, result *ProcessResult, signal uint64, action processSignalAction) error {
	return processEnterSignalWithMask(cpu, result, signal, action, result.signalMask)
}

func processEnterSignalWithMask(cpu *CPU, result *ProcessResult, signal uint64, action processSignalAction,
	savedMask uint64) error {
	stackTop := cpu.SP
	wasOnAltStack := result.signalOnAltStack
	onAltStack := wasOnAltStack
	if action.flags&linuxSAOnStack != 0 && !onAltStack && result.signalStack.flags != linuxSSDisable && result.signalStack.sp != 0 {
		if result.signalStack.size > processGuestAddressLimit-result.signalStack.sp {
			return fmt.Errorf("alternate signal stack overflows guest address space")
		}
		stackTop = result.signalStack.sp + result.signalStack.size
		onAltStack = true
	}
	if stackTop < linuxRTSignalFrameBytes {
		return fmt.Errorf("guest stack underflows signal frame")
	}
	frame := (stackTop - linuxRTSignalFrameBytes) &^ uint64(15)
	raw := make([]byte, linuxRTSignalFrameBytes)
	put64 := func(offset int, value uint64) { binary.LittleEndian.PutUint64(raw[offset:offset+8], value) }
	put32 := func(offset int, value uint32) { binary.LittleEndian.PutUint32(raw[offset:offset+4], value) }

	// siginfo: SI_USER is sufficient for the current process-generated and PTY-generated events.
	binary.LittleEndian.PutUint32(raw[0:4], uint32(signal))
	put32(4, 0)
	put32(8, 0)
	if result.signalStack.flags == linuxSSDisable || result.signalStack.sp == 0 {
		put64(linuxSignalStackOffset, 0)
		put32(linuxSignalStackOffset+8, linuxSSDisable)
		put64(linuxSignalStackOffset+16, 0)
	} else {
		put64(linuxSignalStackOffset, result.signalStack.sp)
		flags := uint32(0)
		if wasOnAltStack {
			flags = linuxSSOnStack
		}
		put32(linuxSignalStackOffset+8, flags)
		put64(linuxSignalStackOffset+16, result.signalStack.size)
	}
	put64(linuxSignalMaskOffset, savedMask)
	for index, value := range cpu.X {
		put64(linuxSignalRegsOffset+index*8, value)
	}
	put64(linuxSignalSPOffset, cpu.SP)
	put64(linuxSignalPCOffset, cpu.PC)
	var pstate uint64
	if cpu.N {
		pstate |= 1 << 31
	}
	if cpu.Z {
		pstate |= 1 << 30
	}
	if cpu.C {
		pstate |= 1 << 29
	}
	if cpu.VFlag {
		pstate |= 1 << 28
	}
	put64(linuxSignalPStateOffset, pstate)
	reserved := linuxSignalContextReservedOffset
	put32(reserved, linuxFPSIMDContextMagic)
	put32(reserved+4, linuxFPSIMDContextBytes)
	if cpu.QC {
		put32(reserved+8, 1<<27)
	}
	for index := range cpu.V {
		copy(raw[reserved+16+index*16:], cpu.V[index][:])
	}
	terminator := reserved + linuxFPSIMDContextBytes
	put32(terminator, 0)
	put32(terminator+4, 8)
	if action.restorer == 0 {
		// AArch64 Linux supplies a sigreturn trampoline when SA_RESTORER is absent.
		// Keep the equivalent two instructions after the terminator in the reserved area.
		action.restorer = frame + uint64(terminator+8)
		put32(terminator+8, 0xd2801168)  // movz x8, #139
		put32(terminator+12, 0xd4000001) // svc #0
	}
	if err := cpu.Memory.Write(frame, raw); err != nil {
		return err
	}
	result.signalFrames = append(result.signalFrames, frame)
	result.signalOnAltStack = onAltStack
	result.signalMask = savedMask | action.mask
	if action.flags&linuxSANodefer == 0 {
		result.signalMask |= processSignalBit(signal)
	}
	result.signalMask &^= processSignalBit(linuxSIGKILL) | processSignalBit(linuxSIGSTOP)
	cpu.SP = frame
	cpu.X[0] = signal
	cpu.X[1] = frame
	cpu.X[2] = frame + linuxSIGInfoBytes
	cpu.X[30] = action.restorer
	cpu.PC = action.handler
	return nil
}

func processRtSigreturn(cpu *CPU, result *ProcessResult) bool {
	failFrame := func() bool {
		if result != nil {
			result.ExitCode = 139 // malformed rt_sigframe forces SIGSEGV in Linux.
			clearProcessTID(cpu, result)
		}
		return true
	}
	if cpu == nil || result == nil || len(result.signalFrames) == 0 {
		return failFrame()
	}
	frame := result.signalFrames[len(result.signalFrames)-1]
	if cpu.SP != frame {
		return failFrame()
	}
	var raw [linuxRTSignalFrameBytes]byte
	if err := cpu.Memory.Read(frame, raw[:]); err != nil {
		return failFrame()
	}
	get64 := func(offset int) uint64 { return binary.LittleEndian.Uint64(raw[offset : offset+8]) }
	for index := range cpu.X {
		cpu.X[index] = get64(linuxSignalRegsOffset + index*8)
	}
	cpu.SP = get64(linuxSignalSPOffset)
	cpu.PC = get64(linuxSignalPCOffset)
	pstate := get64(linuxSignalPStateOffset)
	cpu.N = pstate&(1<<31) != 0
	cpu.Z = pstate&(1<<30) != 0
	cpu.C = pstate&(1<<29) != 0
	cpu.VFlag = pstate&(1<<28) != 0
	reserved := linuxSignalContextReservedOffset
	if binary.LittleEndian.Uint32(raw[reserved:reserved+4]) == linuxFPSIMDContextMagic &&
		binary.LittleEndian.Uint32(raw[reserved+4:reserved+8]) == linuxFPSIMDContextBytes {
		cpu.QC = binary.LittleEndian.Uint32(raw[reserved+8:reserved+12])&(1<<27) != 0
		for index := range cpu.V {
			copy(cpu.V[index][:], raw[reserved+16+index*16:reserved+32+index*16])
		}
	}
	result.signalMask = get64(linuxSignalMaskOffset)
	result.signalMask &^= processSignalBit(linuxSIGKILL) | processSignalBit(linuxSIGSTOP)
	stackFlags := binary.LittleEndian.Uint32(raw[linuxSignalStackOffset+8 : linuxSignalStackOffset+12])
	result.signalOnAltStack = stackFlags&linuxSSOnStack != 0
	result.signalFrames = result.signalFrames[:len(result.signalFrames)-1]
	cpu.exclusiveValid = false
	return false
}

// Interrupt delivers a pending process signal at a resumable wait. Signals whose default action
// is ignored or whose handler is masked leave the guest wait intact.
func (execution *LinkedProcessExecution) Interrupt(signal uint64) (*ProcessResult, []byte, []byte, error) {
	if execution == nil || execution.cpu == nil || execution.result == nil || signal == 0 || signal > 64 {
		return nil, nil, nil, fmt.Errorf("invalid linked process signal %d", signal)
	}
	result := execution.result
	result.pendingSignals |= processSignalBit(signal)
	wait := result.pendingWait
	if !result.blocked || wait == nil {
		return result, nil, nil, nil
	}
	effectiveMask := result.signalMask
	if wait.signalMaskSet {
		effectiveMask = wait.signalMask
	}
	if effectiveMask&processSignalBit(signal) != 0 {
		return result, nil, nil, nil
	}
	action := result.signalActions[signal]
	if action.handler == 1 || action.handler == 0 && processSignalDefaultIgnored(signal) {
		result.pendingSignals &^= processSignalBit(signal)
		return result, nil, nil, nil
	}
	result.pendingWait = nil
	result.blocked = false
	if action.handler == 0 {
		result.pendingSignals &^= processSignalBit(signal)
		result.ExitCode = int32(128 + signal)
		clearProcessTID(execution.cpu, result)
		result.execution = nil
		stdout, stderr := execution.outputSinceResume()
		return result, stdout, stderr, nil
	}
	result.pendingSignals &^= processSignalBit(signal)
	execution.cpu.X[0] = ^uint64(3) // pselect6 is interrupted with -EINTR.
	if err := processEnterSignalWithMask(execution.cpu, result, signal, action, wait.previousSignalMask); err != nil {
		result.ExitCode = 139
		clearProcessTID(execution.cpu, result)
		result.execution = nil
		appendBoundedProcessOutput(&result.Stderr, []byte(fmt.Sprintf("guest signal %d frame failed: %v\n", signal, err)))
		stdout, stderr := execution.outputSinceResume()
		return result, stdout, stderr, nil
	}
	if action.flags&linuxSAResetHand != 0 {
		delete(result.signalActions, signal)
	}
	return execution.runGuestFromState()
}

func (execution *LinkedProcessExecution) runGuestFromState() (*ProcessResult, []byte, []byte, error) {
	execution.cpu.Steps = 0
	err := execution.cpu.runFromState(func(cpu *CPU, immediate uint16) (bool, error) {
		return runLinkedProcessSyscall(execution.process, cpu, execution.result, execution.ids, 0, immediate)
	})
	execution.result.Steps += execution.cpu.Steps
	if err != nil {
		pc := execution.cpu.PC - 4
		return execution.result, nil, nil, fmt.Errorf("guest resume fault at %s (LR %s, callers %s): %w",
			linkedProcessAddress(execution.process, pc), linkedProcessAddress(execution.process, execution.cpu.X[30]),
			linkedProcessBacktrace(execution.process, execution.cpu), err)
	}
	stdout, stderr := execution.outputSinceResume()
	if execution.result.blocked {
		execution.result.execution = execution
	} else {
		execution.result.execution = nil
	}
	return execution.result, stdout, stderr, nil
}
