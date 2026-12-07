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
