package nativearm64

import (
	"encoding/binary"
	"testing"
)

func TestProcessForkCloneAndWait4RunExitedChild(t *testing.T) {
	memory := NewMemory()
	code := make([]byte, 24)
	binary.LittleEndian.PutUint32(code[4:], 0xd2800201)  // movz x1, #0x10
	binary.LittleEndian.PutUint32(code[8:], 0xf2ae2201)  // movk x1, #0x7110, lsl #16
	binary.LittleEndian.PutUint32(code[12:], 0xb9400020) // ldr w0, [x1]
	binary.LittleEndian.PutUint32(code[16:], 0xd2800ba8) // movz x8, #93 (exit)
	binary.LittleEndian.PutUint32(code[20:], 0xd4000001) // svc #0
	if err := memory.Map(0x1000, code); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(0x2000, make([]byte, 8)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(0x3000, make([]byte, 4)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(0x4000, make([]byte, 144)); err != nil {
		t.Fatal(err)
	}
	if err := initializeProcessThreadTLS(memory, 1000); err != nil {
		t.Fatal(err)
	}
	parentCPU := NewCPU(memory)
	parentCPU.TLS = processTLSBase
	parentCPU.PC = 0x1004 // clone returns to the instruction after SVC.
	parentCPU.X[0] = linuxCloneSIGCHLD | linuxCloneChildSetTID | linuxCloneChildClearTID
	parentCPU.X[4] = 0x2000
	parentResult := &ProcessResult{GuestUID: 10000, GuestGID: 10000, GuestPID: 1000, WorkingDirectory: "/"}
	process := &LinkedProcess{Memory: memory, TLS: processTLSBase, GuestPID: 1000, GuestPPID: 1, GuestUID: 10000,
		GuestGID: 10000, WorkingDirectory: "/"}
	ids := &guestProcessIDAllocator{next: 1001, count: 1}
	pid, err := runLinkedProcessFork(process, parentCPU, parentResult, ids, 0)
	if err != nil || pid != 1001 {
		t.Fatalf("fork result=%d error=%v; want child PID 1001", pid, err)
	}
	if got, err := memory.ReadUint(0x2000, 4); err != nil || got != 0 {
		t.Fatalf("child TID write escaped its forked address space: value=%d error=%v", got, err)
	}
	child := parentResult.children[1001]
	if child == nil || !child.exited || child.exitCode != 233 {
		t.Fatalf("fork child state=%+v; want the low byte of its copied Bionic TID 1001", child)
	}
	for _, offset := range []uint64{processThreadTIDOffset, processThreadCachedPID} {
		if got, err := memory.ReadUint(processThreadBase+offset, 4); err != nil || got != 1000 {
			t.Fatalf("parent Bionic identity at +%#x=%d err=%v; want 1000", offset, got, err)
		}
	}
	waitCPU := NewCPU(memory)
	status := processWait4(waitCPU, parentResult, 1001, 0x3000, 0, 0x4000, parentResult.children)
	statusWord, readErr := memory.ReadUint(0x3000, 4)
	if status != 1001 || readErr != nil || statusWord != 233<<8 {
		t.Fatalf("wait4 pid=%d status=%#x error=%v; want pid=1001 status=%#x",
			status, statusWord, readErr, uint32(233<<8))
	}
	if _, stillPresent := parentResult.children[1001]; stillPresent {
		t.Fatal("wait4 did not reap the exited child")
	}
}

func TestProcessWait4RejectsInvalidStatusPointerAndUnsupportedCloneMode(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x1000, make([]byte, 4)); err != nil {
		t.Fatal(err)
	}
	children := map[int32]*guestChildProcess{1001: {pid: 1001, exitCode: 3, exited: true}}
	cpu := NewCPU(memory)
	if got := processWait4(cpu, &ProcessResult{}, 1001, 0x8000, 0, 0, children); got != ^uint64(14) {
		t.Fatalf("wait4 invalid status pointer returned %#x; want -EFAULT", got)
	}
	if _, stillPresent := children[1001]; !stillPresent {
		t.Fatal("wait4 reaped a child after failing to write its status")
	}
	process := &LinkedProcess{Memory: memory}
	parentCPU := NewCPU(memory)
	parentCPU.X[0] = linuxCloneSIGCHLD | 0x100 // unsupported shared/thread clone flag
	parentResult := &ProcessResult{GuestPID: 1000}
	if got, err := runLinkedProcessFork(process, parentCPU, parentResult, &guestProcessIDAllocator{next: 1001, count: 1}, 0); err != nil || got != ^uint64(38) {
		t.Fatalf("unsupported clone returned %#x, error=%v; want -ENOSYS", got, err)
	}
}

func TestCloneProcessResultInheritsAlternateSignalStack(t *testing.T) {
	parent := &ProcessResult{GuestPID: 1000, signalStack: processSignalStack{
		sp: 0x72001000, size: linuxMinSignalStackSize,
	}}
	child := cloneProcessResultForFork(parent, 1001, 1000)
	if child.signalStack != parent.signalStack {
		t.Fatalf("fork child signal stack=%+v; want inherited parent stack %+v", child.signalStack, parent.signalStack)
	}
}
