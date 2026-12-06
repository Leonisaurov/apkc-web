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
