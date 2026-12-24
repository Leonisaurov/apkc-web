package nativearm64

import (
	"encoding/binary"
	"testing"
)

func TestCPUExecutesAcquireReleaseHalfwordExclusives(t *testing.T) {
	const (
		codeBase = uint64(0x1000)
		dataBase = uint64(0x2000)
		stackTop = uint64(0x3000)
	)
	words := []uint32{
		0xd503249f, // bti j (ignored without guest branch-protection enforcement)
		0x485ffc0a, // ldaxrh w10, [x0]
		0x52824689, // movz w9, #0x1234
		0x480bfc09, // stlxrh w11, w9, [x0]
		0xd65f03c0, // ret
	}
	code := make([]byte, len(words)*4)
	for i, word := range words {
		binary.LittleEndian.PutUint32(code[i*4:], word)
	}
	memory := NewMemory()
	if err := memory.Map(codeBase, code); err != nil {
		t.Fatal(err)
	}
	data := make([]byte, 8)
	binary.LittleEndian.PutUint16(data, 0xabcd)
	if err := memory.Map(dataBase, data); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(stackTop-16, make([]byte, 16)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	if _, err := cpu.Call(codeBase, codeBase+uint64(len(code)), stackTop, []uint64{dataBase}, nil); err != nil {
		t.Fatalf("execute acquire/release exclusive sequence: %v", err)
	}
	if cpu.X[10] != 0xabcd || cpu.X[11] != 0 {
		t.Fatalf("LDAXRH/STLXRH registers: loaded=%#x status=%d", cpu.X[10], cpu.X[11])
	}
	if value, err := memory.ReadUint(dataBase, 2); err != nil || value != 0x1234 {
		t.Fatalf("exclusive halfword store=%#x, err=%v", value, err)
	}

	// An exclusive store without a live reservation fails and leaves memory intact.
	words = []uint32{0x52824689, 0x480bfc09, 0xd65f03c0}
	for i, word := range words {
		binary.LittleEndian.PutUint32(code[i*4:], word)
	}
	if err := memory.Write(codeBase, code); err != nil {
		t.Fatal(err)
	}
	if _, err := cpu.Call(codeBase, codeBase+12, stackTop, []uint64{dataBase}, nil); err != nil {
		t.Fatalf("execute unmatched exclusive store: %v", err)
	}
	if cpu.X[11] != 1 {
		t.Fatalf("unmatched STLXRH status=%d, want failure status 1", cpu.X[11])
	}
	if value, err := memory.ReadUint(dataBase, 2); err != nil || value != 0x1234 {
		t.Fatalf("unmatched exclusive store changed memory to %#x, err=%v", value, err)
	}

	// CLREX invalidates a real load reservation before the conditional store.
	words = []uint32{0x485ffc0a, 0xd5033f5f, 0x52824689, 0x480bfc09, 0xd65f03c0}
	for i, word := range words {
		binary.LittleEndian.PutUint32(code[i*4:], word)
	}
	if err := memory.Write(codeBase, code); err != nil {
		t.Fatal(err)
	}
	if _, err := cpu.Call(codeBase, codeBase+20, stackTop, []uint64{dataBase}, nil); err != nil {
		t.Fatalf("execute CLREX sequence: %v", err)
	}
	if cpu.X[11] != 1 {
		t.Fatalf("STLXRH after CLREX status=%d, want failure status 1", cpu.X[11])
	}
}

func TestCPUExecutesAcquireLoadAndReleaseStore(t *testing.T) {
	const (
		codeBase = uint64(0x1000)
		dataBase = uint64(0x2000)
		stackTop = uint64(0x3000)
	)
	words := []uint32{
		0x08dffc0a, // ldarb w10, [x0]
		0x52800aa9, // movz w9, #0x55
		0x489ffc09, // stlrh w9, [x0]
		0xd65f03c0, // ret
	}
	code := make([]byte, len(words)*4)
	for i, word := range words {
		binary.LittleEndian.PutUint32(code[i*4:], word)
	}
	memory := NewMemory()
	if err := memory.Map(codeBase, code); err != nil {
		t.Fatal(err)
	}
	data := make([]byte, 8)
	data[0] = 0xcd
	if err := memory.Map(dataBase, data); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(stackTop-16, make([]byte, 16)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	if _, err := cpu.Call(codeBase, codeBase+uint64(len(code)), stackTop, []uint64{dataBase}, nil); err != nil {
		t.Fatalf("execute LDARB/STLRH: %v", err)
	}
	if cpu.X[10] != 0xcd {
		t.Fatalf("LDARB result=%#x, want %#x", cpu.X[10], 0xcd)
	}
	if value, err := memory.ReadUint(dataBase, 2); err != nil || value != 0x55 {
		t.Fatalf("STLRH value=%#x, err=%v", value, err)
	}
}

func TestCPUMRSReportsDCZVAAsUnavailable(t *testing.T) {
	const (
		codeBase = uint64(0x1000)
		stackTop = uint64(0x3000)
	)
	code := make([]byte, 8)
	binary.LittleEndian.PutUint32(code, 0xd53b00e5) // mrs x5, dczid_el0
	binary.LittleEndian.PutUint32(code[4:], 0xd65f03c0)
	memory := NewMemory()
	if err := memory.Map(codeBase, code); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(stackTop-16, make([]byte, 16)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	if _, err := cpu.Call(codeBase, codeBase+8, stackTop, nil, nil); err != nil {
		t.Fatalf("read DCZID_EL0: %v", err)
	}
	if cpu.X[5] != 1<<4 {
		t.Fatalf("DCZID_EL0=%#x, want DZP set so code uses regular stores", cpu.X[5])
	}
}
