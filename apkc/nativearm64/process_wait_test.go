package nativearm64

import (
	"encoding/binary"
	"testing"
)

func TestLinkedProcessExecutionResumesPselect6AfterPTYInput(t *testing.T) {
	memory := NewMemory()
	code := make([]byte, 12)
	binary.LittleEndian.PutUint32(code[0:], 0xd2800ba8) // movz x8, #93 (exit)
	binary.LittleEndian.PutUint32(code[4:], 0xd2800220) // movz x0, #17
	binary.LittleEndian.PutUint32(code[8:], 0xd4000001) // svc #0
	if err := memory.Map(0x1000, code); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(0x2000, make([]byte, 8)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(0x3000, make([]byte, 16)); err != nil {
		t.Fatal(err)
	}
	if err := memory.WriteUint(0x2000, 8, 1); err != nil {
		t.Fatal(err)
	}
	if err := memory.WriteUint(0x3000, 8, 1); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.PC = 0x1000 // pselect6 has returned; resume at the guest's next instruction.
	process := &LinkedProcess{Memory: memory}
	result := &ProcessResult{terminal: true, terminalCanonical: true, terminalEcho: true}
	ready, wait, blocked := processPselect6(cpu, result, 1, 0x2000, 0, 0, 0x3000, 0)
	if ready != 0 || !blocked || wait == nil || !result.blocked {
		t.Fatalf("initial pselect6=(%d,%+v,%v), blocked=%v; want suspended wait", ready, wait, blocked, result.blocked)
	}
	result.pendingWait = wait
	execution := &LinkedProcessExecution{process: process, cpu: cpu, result: result, stdoutOffset: 0, stderrOffset: 0}
	_, firstOutput, _, err := execution.Resume([]byte("hel"))
	if err != nil || string(firstOutput) != "hel" || !result.blocked || result.stdinData == nil {
		t.Fatalf("partial PTY input output=%q blocked=%v stdin=%q err=%v; want echoed partial input and suspension",
			firstOutput, result.blocked, result.stdinData, err)
	}
	completed, secondOutput, _, err := execution.Resume([]byte("lo\r"))
	if err != nil || completed != result || completed.blocked || completed.execution != nil || completed.ExitCode != 17 {
		t.Fatalf("resumed process=%+v blocked=%v execution=%p err=%v; want completed status 17",
			completed, completed.blocked, completed.execution, err)
	}
	if string(secondOutput) != "lo\r\n" {
		t.Fatalf("resumed PTY output=%q; want only new CRLF-echoed bytes", secondOutput)
	}
	if got := string(append(firstOutput, secondOutput...)); got != "hello\r\n" {
		t.Fatalf("PTY echo=%q; want one complete line", got)
	}
	if got, err := memory.ReadUint(0x2000, 8); err != nil || got != 1 {
		t.Fatalf("pselect6 readable set=%#x err=%v; want stdin fd set", got, err)
	}
}

func TestHostPTYResizeUpdatesSuspendedLinkedProcessWinsize(t *testing.T) {
	guest, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	fd, err := guest.OpenVirtualPTY()
	if err != nil {
		t.Fatal(err)
	}
	file := guest.fileDescriptors[fd]
	result := &ProcessResult{terminal: true, terminalRows: 37, terminalColumns: 113}
	process := &LinkedProcess{linkOptions: ProcessLinkOptions{Terminal: true, TerminalRows: 37, TerminalColumns: 113}}
	execution := &LinkedProcessExecution{process: process, result: result}
	file.pty.shell = &virtualShellSession{terminal: true, terminalRows: 37, terminalColumns: 113,
		linkedExecution: execution}

	memory := NewMemory()
	if err := memory.Map(0x1000, make([]byte, 8)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	if got := processIoctl(cpu, result, 0, guestTIOCGWINSZ, 0x1000); got != 0 {
		t.Fatalf("initial TIOCGWINSZ=%#x; want success", got)
	}
	var winsize [8]byte
	if err := memory.Read(0x1000, winsize[:]); err != nil {
		t.Fatal(err)
	}
	if rows, columns := binary.LittleEndian.Uint16(winsize[0:2]), binary.LittleEndian.Uint16(winsize[2:4]); rows != 37 || columns != 113 {
		t.Fatalf("initial linked process winsize=%dx%d; want 113x37", columns, rows)
	}

	if err := guest.SetVirtualPTYWindowSize(fd, 31, 97, 776, 496); err != nil {
		t.Fatalf("resize active PTY: %v", err)
	}
	if got := processIoctl(cpu, result, 0, guestTIOCGWINSZ, 0x1000); got != 0 {
		t.Fatalf("TIOCGWINSZ after resize=%#x; want success", got)
	}
	if err := memory.Read(0x1000, winsize[:]); err != nil {
		t.Fatal(err)
	}
	if rows, columns := binary.LittleEndian.Uint16(winsize[0:2]), binary.LittleEndian.Uint16(winsize[2:4]); rows != 31 || columns != 97 {
		t.Fatalf("resized linked process winsize=%dx%d; want 97x31", columns, rows)
	}
	if file.pty.shell.terminalRows != 31 || file.pty.shell.terminalColumns != 97 ||
		process.linkOptions.TerminalRows != 31 || process.linkOptions.TerminalColumns != 97 {
		t.Fatalf("resize did not reach shell/future exec state: shell=%dx%d options=%dx%d",
			file.pty.shell.terminalColumns, file.pty.shell.terminalRows,
			process.linkOptions.TerminalColumns, process.linkOptions.TerminalRows)
	}
}

func TestHostPTYResizeDeliversSIGWINCHAndRestoresGuestContext(t *testing.T) {
	const (
		stackBase = uint64(0x70000000)
		stackTop  = uint64(0x70008000)
		handlerPC = uint64(0x2000)
		resumePC  = uint64(0x4000)
	)
	guest, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	fd, err := guest.OpenVirtualPTY()
	if err != nil {
		t.Fatal(err)
	}
	memory := NewMemory()
	if err := memory.Map(stackBase, make([]byte, 0x10000)); err != nil {
		t.Fatal(err)
	}
	const altStackBase = uint64(0x71000000)
	if err := memory.Map(altStackBase, make([]byte, 0x10000)); err != nil {
		t.Fatal(err)
	}
	handlerCode := make([]byte, 28)
	for index, instruction := range []uint32{
		0xf9000420, // str x0, [x1, #8] — signal number into siginfo.si_code
		0xd2800540, // movz x0, #42
		0xf9000820, // str x0, [x1, #16] — handler execution marker
		0xf9000c22, // str x2, [x1, #24] — ucontext pointer observed by the handler
		0x4f00e400, // movi v0.16b, #0 — clobber SIMD state before rt_sigreturn
		0xd51b443f, // msr fpsr, xzr — clear cumulative saturation before rt_sigreturn
		0xd65f03c0, // ret to the guest sigreturn trampoline
	} {
		binary.LittleEndian.PutUint32(handlerCode[index*4:], instruction)
	}
	if err := memory.Map(handlerPC, handlerCode); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(0x1000, make([]byte, 8)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(0x3000, make([]byte, 16)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(0x4000, make([]byte, 8)); err != nil {
		t.Fatal(err)
	}
	if err := memory.WriteUint(0x1000, 8, 1); err != nil {
		t.Fatal(err)
	}
	if err := memory.WriteUint(0x3000, 8, 0x4000); err != nil {
		t.Fatal(err)
	}
	if err := memory.WriteUint(0x3008, 8, 8); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	for index := range cpu.X {
		cpu.X[index] = uint64(0x100 + index)
	}
	for index := range cpu.V {
		for lane := range cpu.V[index] {
			cpu.V[index][lane] = byte(index + lane)
		}
	}
	cpu.SP, cpu.PC = stackTop, resumePC
	cpu.N, cpu.Z, cpu.C, cpu.VFlag = true, false, true, true
	cpu.QC = true
	originalX, originalV := cpu.X, cpu.V
	var continuationCalled bool
	var savedX [31]uint64
	var savedSP, savedPC uint64
	cpu.Imports[resumePC] = func(cpu *CPU) error {
		continuationCalled = true
		savedX, savedSP, savedPC = cpu.X, cpu.SP, cpu.PC
		cpu.halted = true
		cpu.X[30] = resumePC
		return nil
	}
	result := &ProcessResult{terminal: true, signalMask: processSignalBit(linuxSIGWINCH),
		signalStack: processSignalStack{sp: altStackBase, size: 0x10000},
		signalActions: map[uint64]processSignalAction{
			linuxSIGWINCH: {handler: handlerPC, flags: linuxSAOnStack},
		}}
	process := &LinkedProcess{}
	execution := &LinkedProcessExecution{process: process, cpu: cpu, result: result}
	result.execution = execution
	_, wait, blocked := processPselect6(cpu, result, 1, 0x1000, 0, 0, 0, 0x3000)
	if !blocked || wait == nil || wait.signalMask != 0 || wait.previousSignalMask != processSignalBit(linuxSIGWINCH) ||
		!wait.signalMaskSet || result.signalMask != 0 {
		t.Fatalf("pselect6 did not atomically unblock SIGWINCH while waiting: wait=%+v blocked=%v mask=%#x",
			wait, blocked, result.signalMask)
	}
	result.pendingWait = wait
	pty := guest.fileDescriptors[fd].pty
	pty.shell = &virtualShellSession{terminal: true, linkedExecution: execution}

	winsizeAddress, err := guest.allocate(8)
	if err != nil {
		t.Fatal(err)
	}
	var winsize [8]byte
	binary.LittleEndian.PutUint16(winsize[0:2], 31)
	binary.LittleEndian.PutUint16(winsize[2:4], 97)
	binary.LittleEndian.PutUint16(winsize[4:6], 776)
	binary.LittleEndian.PutUint16(winsize[6:8], 496)
	if err := guest.memory.Write(winsizeAddress, winsize[:]); err != nil {
		t.Fatal(err)
	}
	if _, err := guest.Call(guest.stub("ioctl"), []uint64{uint64(fd), guestTIOCSWINSZ, winsizeAddress}, nil); err != nil {
		t.Fatalf("ioctl(TIOCSWINSZ) and deliver SIGWINCH: %v", err)
	}
	if !continuationCalled {
		t.Fatal("guest did not continue after SIGWINCH handler returned")
	}
	frameAddress := (altStackBase + 0x10000 - linuxRTSignalFrameBytes) &^ uint64(15)
	if signalCode, _ := memory.ReadUint(frameAddress+8, 4); signalCode != linuxSIGWINCH {
		t.Fatalf("guest handler received signo=%d, want %d", signalCode, linuxSIGWINCH)
	}
	if marker, _ := memory.ReadUint(frameAddress+16, 8); marker != 42 {
		t.Fatalf("guest ARM64 signal handler marker=%d, want 42", marker)
	}
	if context, _ := memory.ReadUint(frameAddress+24, 8); context != frameAddress+linuxSIGInfoBytes {
		t.Fatalf("guest ARM64 signal handler ucontext=%#x, want %#x", context, frameAddress+linuxSIGInfoBytes)
	}
	wantX := originalX
	wantX[0] = ^uint64(3) // the interrupted pselect6 returns -EINTR after rt_sigreturn.
	if savedX != wantX || savedSP != stackTop || savedPC != resumePC || cpu.V != originalV ||
		!cpu.N || cpu.Z || !cpu.C || !cpu.VFlag || !cpu.QC {
		t.Fatalf("rt_sigreturn did not restore CPU context: x=%v sp=%#x pc=%#x NZCV=%v%v%v%v",
			savedX, savedSP, savedPC, cpu.N, cpu.Z, cpu.C, cpu.VFlag)
	}
	if result.signalMask != processSignalBit(linuxSIGWINCH) || len(result.signalFrames) != 0 ||
		result.pendingSignals != 0 || result.execution != nil || result.signalOnAltStack {
		t.Fatalf("signal state after return: mask=%#x frames=%d pending=%#x execution=%p onAltStack=%v",
			result.signalMask, len(result.signalFrames), result.pendingSignals, result.execution, result.signalOnAltStack)
	}
	if !pty.shell.exited {
		t.Fatal("test continuation did not leave the linked process in a completed state")
	}
}

func TestProcessPselect6ZeroTimeoutPollDoesNotSuspendPTY(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x2000, make([]byte, 8)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(0x3000, make([]byte, 16)); err != nil {
		t.Fatal(err)
	}
	if err := memory.WriteUint(0x2000, 8, 1); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	result := &ProcessResult{terminal: true}
	ready, wait, blocked := processPselect6(cpu, result, 1, 0x2000, 0, 0, 0x3000, 0)
	if ready != 0 || wait != nil || blocked || result.blocked {
		t.Fatalf("zero-timeout pselect6=(%d,%+v,%v), result blocked=%v; want immediate poll timeout",
			ready, wait, blocked, result.blocked)
	}
}

func TestAArch64RTSignalFrameUsesLinuxKernelOffsets(t *testing.T) {
	if linuxRTSignalFrameBytes != 4560 || linuxSignalMaskOffset != 168 || linuxSignalStackOffset != 144 ||
		linuxSignalRegsOffset != 184 || linuxSignalSPOffset != 432 || linuxSignalPCOffset != 440 ||
		linuxSignalPStateOffset != 448 || linuxSignalContextReservedOffset != 464 {
		t.Fatalf("AArch64 signal frame layout: size=%d mask=%d stack=%d regs=%d sp=%d pc=%d pstate=%d reserved=%d",
			linuxRTSignalFrameBytes, linuxSignalMaskOffset, linuxSignalStackOffset, linuxSignalRegsOffset,
			linuxSignalSPOffset, linuxSignalPCOffset, linuxSignalPStateOffset, linuxSignalContextReservedOffset)
	}
}

func TestRtSigreturnWithoutSignalFrameTerminatesGuest(t *testing.T) {
	cpu := NewCPU(NewMemory())
	cpu.X[8] = linuxSysRtSigreturn
	result := &ProcessResult{GuestPID: 4321}
	stop, err := handleProcessSyscall(cpu, result)
	if err != nil || !stop || result.ExitCode != 139 {
		t.Fatalf("rt_sigreturn without frame stop=%v exit=%d err=%v; want fatal SIGSEGV (139)", stop, result.ExitCode, err)
	}
}

func TestPselect6DeliversPendingSignalUsingTemporaryMask(t *testing.T) {
	const (
		signalHandler = uint64(0x2000)
		previousMask  = uint64(1) << (linuxSIGWINCH - 1)
	)
	memory := NewMemory()
	for _, mapping := range []struct {
		base uint64
		data []byte
	}{
		{0x1000, make([]byte, 8)},
		{0x3000, make([]byte, 16)},
		{0x4000, make([]byte, 8)},
		{0x70000000, make([]byte, 0x10000)},
	} {
		if err := memory.Map(mapping.base, mapping.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := memory.WriteUint(0x1000, 8, 1); err != nil {
		t.Fatal(err)
	}
	if err := memory.WriteUint(0x3000, 8, 0x4000); err != nil {
		t.Fatal(err)
	}
	if err := memory.WriteUint(0x3008, 8, 8); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.SP, cpu.PC = 0x70008000, 0x5000
	result := &ProcessResult{terminal: true, signalMask: previousMask, pendingSignals: previousMask,
		signalActions: map[uint64]processSignalAction{linuxSIGWINCH: {handler: signalHandler}}}
	ready, wait, blocked := processPselect6(cpu, result, 1, 0x1000, 0, 0, 0, 0x3000)
	if ready != ^uint64(3) || wait != nil || blocked || result.signalMask != 0 ||
		!result.signalRestoreMaskSet || result.signalRestoreMask != previousMask {
		t.Fatalf("pselect6 pending signal=(%#x,%+v,%v), mask=%#x restore=%#x/%v",
			ready, wait, blocked, result.signalMask, result.signalRestoreMask, result.signalRestoreMaskSet)
	}
	if stop, err := processDeliverPendingSignal(cpu, result); stop || err != nil {
		t.Fatalf("deliver unblocked pending signal stop=%v err=%v", stop, err)
	}
	if cpu.PC != signalHandler || result.pendingSignals != 0 || result.signalMask != previousMask|processSignalBit(linuxSIGWINCH) ||
		result.signalRestoreMaskSet {
		t.Fatalf("delivered pending signal pc=%#x pending=%#x mask=%#x restoreSet=%v",
			cpu.PC, result.pendingSignals, result.signalMask, result.signalRestoreMaskSet)
	}
	if savedMask, err := memory.ReadUint(cpu.SP+linuxSignalMaskOffset, 8); err != nil || savedMask != previousMask {
		t.Fatalf("signal frame mask=%#x err=%v, want pre-pselect mask %#x", savedMask, err, previousMask)
	}
}
