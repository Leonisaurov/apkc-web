package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
)

type processWaitState struct {
	nfds                           uint64
	readfds, writefds, exceptfds   uint64
	timeout, sigmask               uint64
	signalMask, previousSignalMask uint64
	signalMaskSet                  bool
	setBytes                       int
}

// LinkedProcessExecution is a resumable guest process that yielded while waiting for PTY input.
// Resume continues the same CPU, memory, registers, and virtual file descriptors.
type LinkedProcessExecution struct {
	process                    *LinkedProcess
	cpu                        *CPU
	result                     *ProcessResult
	ids                        *guestProcessIDAllocator
	stdoutOffset, stderrOffset int
}

func processPselect6(cpu *CPU, result *ProcessResult, nfds, readfds, writefds, exceptfds, timeout, sigmask uint64) (uint64, *processWaitState, bool) {
	if nfds > 1024 {
		return ^uint64(22), nil, false // -EINVAL; bounded fd_set size.
	}
	previousMask := result.signalMask
	effectiveMask := previousMask
	signalMaskSet := false
	if sigmask != 0 {
		var sigsetArgument [16]byte
		if err := cpu.Memory.Read(sigmask, sigsetArgument[:]); err != nil {
			return ^uint64(14), nil, false // -EFAULT
		}
		setAddress := binary.LittleEndian.Uint64(sigsetArgument[0:8])
		setSize := binary.LittleEndian.Uint64(sigsetArgument[8:16])
		if setAddress != 0 {
			if setSize != 8 {
				return ^uint64(22), nil, false // -EINVAL: AArch64 kernel sigset_t is 64 bits
			}
			var rawMask [8]byte
			if err := cpu.Memory.Read(setAddress, rawMask[:]); err != nil {
				return ^uint64(14), nil, false // -EFAULT
			}
			effectiveMask = binary.LittleEndian.Uint64(rawMask[:])
			effectiveMask &^= processSignalBit(linuxSIGKILL) | processSignalBit(linuxSIGSTOP)
			signalMaskSet = true
		}
	}
	setBytes := int((nfds + 63) / 64 * 8)
	wait := &processWaitState{nfds: nfds, readfds: readfds, writefds: writefds,
		exceptfds: exceptfds, timeout: timeout, sigmask: sigmask, setBytes: setBytes,
		signalMask: effectiveMask, previousSignalMask: previousMask, signalMaskSet: signalMaskSet}
	if processHasDeliverablePendingSignal(result, effectiveMask) {
		result.signalMask = effectiveMask
		if signalMaskSet {
			result.signalRestoreMask = previousMask
			result.signalRestoreMaskSet = true
		}
		return ^uint64(3), nil, false // -EINTR
	}
	readSet, err := readProcessFDSet(cpu.Memory, readfds, setBytes)
	if err != nil {
		return ^uint64(14), nil, false // -EFAULT
	}
	writeSet, err := readProcessFDSet(cpu.Memory, writefds, setBytes)
	if err != nil {
		return ^uint64(14), nil, false
	}
	exceptSet, err := readProcessFDSet(cpu.Memory, exceptfds, setBytes)
	if err != nil {
		return ^uint64(14), nil, false
	}
	readReady, writeReady := processReadySets(result, nfds, readSet, writeSet)
	readyCount := processCountReadyFDs(readReady, writeReady)
	if readyCount == 0 && timeout != 0 {
		var timespec [16]byte
		if err := cpu.Memory.Read(timeout, timespec[:]); err != nil {
			return ^uint64(14), nil, false
		}
		seconds := int64(binary.LittleEndian.Uint64(timespec[:8]))
		nanoseconds := int64(binary.LittleEndian.Uint64(timespec[8:]))
		if seconds < 0 || nanoseconds < 0 || nanoseconds >= 1_000_000_000 {
			return ^uint64(22), nil, false // -EINVAL
		}
		if result.terminal && processFDSetContains(readSet, 0) && (seconds != 0 || nanoseconds != 0) {
			// Keep interactive processes alive when they wait for terminal input with a finite
			// pselect timeout. The browser/session owner resumes this wait when input arrives;
			// timer expiration is a separate event and is not synthesized here.
			result.signalMask = effectiveMask
			result.blocked = true
			return 0, wait, true
		}
	} else if readyCount == 0 && result.terminal && processFDSetContains(readSet, 0) {
		result.signalMask = effectiveMask
		result.blocked = true
		return 0, wait, true
	}
	result.signalMask = previousMask
	if err := writeProcessFDSet(cpu.Memory, readfds, readSet, readReady, setBytes); err != nil {
		return ^uint64(14), nil, false
	}
	if err := writeProcessFDSet(cpu.Memory, writefds, writeSet, writeReady, setBytes); err != nil {
		return ^uint64(14), nil, false
	}
	if exceptfds != 0 {
		if err := writeProcessFDSet(cpu.Memory, exceptfds, exceptSet, make([]uint64, len(exceptSet)), setBytes); err != nil {
			return ^uint64(14), nil, false
		}
	}
	return uint64(readyCount), nil, false
}

func processFDSetContains(set []uint64, fd uint64) bool {
	return int(fd/64) < len(set) && set[fd/64]&(uint64(1)<<(fd%64)) != 0
}

func readProcessFDSet(memory *Memory, address uint64, byteCount int) ([]uint64, error) {
	if address == 0 || byteCount == 0 {
		return nil, nil
	}
	raw := make([]byte, byteCount)
	if err := memory.Read(address, raw); err != nil {
		return nil, err
	}
	set := make([]uint64, byteCount/8)
	for index := range set {
		set[index] = binary.LittleEndian.Uint64(raw[index*8:])
	}
	return set, nil
}

func writeProcessFDSet(memory *Memory, address uint64, original, ready []uint64, byteCount int) error {
	if address == 0 || byteCount == 0 {
		return nil
	}
	raw := make([]byte, byteCount)
	for index := range ready {
		binary.LittleEndian.PutUint64(raw[index*8:], ready[index]&original[index])
	}
	return memory.Write(address, raw)
}

func processReadySets(result *ProcessResult, nfds uint64, requestedRead, requestedWrite []uint64) ([]uint64, []uint64) {
	readReady := make([]uint64, len(requestedRead))
	writeReady := make([]uint64, len(requestedWrite))
	for fd := uint64(0); fd < nfds; fd++ {
		mask := uint64(1) << (fd % 64)
		if len(requestedRead) != 0 && requestedRead[fd/64]&mask != 0 && processFDReadable(result, fd) {
			readReady[fd/64] |= mask
		}
		if len(requestedWrite) != 0 && requestedWrite[fd/64]&mask != 0 && processFDWritable(result, fd) {
			writeReady[fd/64] |= mask
		}
	}
	return readReady, writeReady
}

func processFDReadable(result *ProcessResult, fd uint64) bool {
	standard, file, ok := processResolveFD(result, fd)
	if !ok {
		return false
	}
	if file == nil {
		if standard == 0 {
			return !result.terminal || result.stdinEOF || len(result.stdinData) != 0 &&
				(!result.terminalCanonical || bytes.ContainsAny(result.stdinData, "\r\n"))
		}
		return false
	}
	if file.socket {
		return false
	}
	return !file.pathOnly && (file.directory || file.offset >= int64(len(file.data)) || file.readable)
}

func processFDWritable(result *ProcessResult, fd uint64) bool {
	standard, file, ok := processResolveFD(result, fd)
	if !ok {
		return false
	}
	if file == nil {
		return standard == 1 || standard == 2
	}
	return file.writable
}

func processCountReadyFDs(readSet, writeSet []uint64) int {
	count := 0
	words := max(len(readSet), len(writeSet))
	for index := 0; index < words; index++ {
		var readWord, writeWord uint64
		if index < len(readSet) {
			readWord = readSet[index]
		}
		if index < len(writeSet) {
			writeWord = writeSet[index]
		}
		count += bits.OnesCount64(readWord | writeWord)
	}
	return count
}

func (execution *LinkedProcessExecution) Resume(input []byte) (*ProcessResult, []byte, []byte, error) {
	if execution == nil || execution.cpu == nil || execution.result == nil || !execution.result.blocked ||
		execution.result.pendingWait == nil {
		return nil, nil, nil, fmt.Errorf("guest process is not waiting for PTY input")
	}
	filtered := make([]byte, 0, len(input))
	for _, value := range input {
		if value == 0x04 { // terminal Ctrl-D signals EOF to the foreground shell.
			execution.result.stdinEOF = true
			continue
		}
		if value == '\r' {
			value = '\n'
		}
		filtered = append(filtered, value)
	}
	execution.result.stdinData = append(execution.result.stdinData, filtered...)
	if len(filtered) != 0 && execution.result.terminalEcho {
		echo := make([]byte, 0, len(filtered)+4)
		for _, value := range filtered {
			if value == '\n' {
				echo = append(echo, '\r', '\n')
			} else {
				echo = append(echo, value)
			}
		}
		appendBoundedProcessOutput(&execution.result.Stdout, echo)
	}
	wait := execution.result.pendingWait
	execution.result.signalMask = wait.previousSignalMask
	ready, nextWait, blocked := processPselect6(execution.cpu, execution.result,
		wait.nfds, wait.readfds, wait.writefds, wait.exceptfds, wait.timeout, wait.sigmask)
	if blocked {
		execution.result.pendingWait = nextWait
		execution.result.execution = execution
		stdout, stderr := execution.outputSinceResume()
		return execution.result, stdout, stderr, nil
	}
	if ready >= ^uint64(4094) {
		return execution.result, nil, nil, fmt.Errorf("resume pselect6: errno %d", ^ready+1)
	}
	execution.result.pendingWait = nil
	execution.result.blocked = false
	execution.cpu.X[0] = ready
	stop, signalErr := processDeliverPendingSignal(execution.cpu, execution.result)
	if signalErr != nil {
		return execution.result, nil, nil, signalErr
	}
	if stop {
		execution.result.execution = nil
		stdout, stderr := execution.outputSinceResume()
		return execution.result, stdout, stderr, nil
	}
	return execution.runGuestFromState()
}

func (execution *LinkedProcessExecution) outputSinceResume() ([]byte, []byte) {
	stdout := append([]byte(nil), execution.result.Stdout[execution.stdoutOffset:]...)
	stderr := append([]byte(nil), execution.result.Stderr[execution.stderrOffset:]...)
	execution.stdoutOffset = len(execution.result.Stdout)
	execution.stderrOffset = len(execution.result.Stderr)
	return stdout, stderr
}
