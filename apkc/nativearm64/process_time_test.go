package nativearm64

import (
	"encoding/binary"
	"testing"
)

func TestGuestStrftimeFormatsAndroidARM64TMFields(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x1000, make([]byte, 0x1000)); err != nil {
		t.Fatal(err)
	}
	tm := make([]byte, 56)
	for offset, value := range map[int]int32{
		0: 20, 4: 13, 8: 22, 12: 14, 16: 10, 20: 123, 24: 2, 28: 317,
	} {
		binary.LittleEndian.PutUint32(tm[offset:], uint32(value))
	}
	binary.LittleEndian.PutUint64(tm[40:], 0)
	binary.LittleEndian.PutUint64(tm[48:], 0x1100)
	if err := memory.Write(0x1000, tm); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(0x1100, append([]byte("UTC"), 0)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(0x1200, append([]byte("%F %T %Z %j %A"), 0)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3] = 0x1300, 64, 0x1200, 0x1000
	if err := guestStrftime(cpu, nil); err != nil {
		t.Fatal(err)
	}
	output, err := readGuestCString(memory, 0x1300, 64)
	if err != nil || output != "2023-11-14 22:13:20 UTC 318 Tuesday" || cpu.X[0] != uint64(len(output)) {
		t.Fatalf("strftime output=%q return=%d err=%v", output, cpu.X[0], err)
	}
}

func TestGuestLocaltimeRUsesGuestTimezoneAndStaticZoneName(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x1000, make([]byte, 0x1000)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(processOverrideDataBase, make([]byte, pageSize)); err != nil {
		t.Fatal(err)
	}
	if err := memory.WriteUint(0x1000, 8, virtualProcessEpochSeconds); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.X[0], cpu.X[1] = 0x1000, 0x1020
	if err := guestLocaltimeR(cpu, []string{"TZ=America/Mexico_City"}); err != nil {
		t.Fatal(err)
	}
	tm := make([]byte, 56)
	if err := memory.Read(0x1020, tm); err != nil {
		t.Fatal(err)
	}
	zoneAddress := binary.LittleEndian.Uint64(tm[48:])
	zone, err := readGuestCString(memory, zoneAddress, 64)
	if err != nil || zone != "CST" || int32(binary.LittleEndian.Uint32(tm[8:])) != 16 {
		t.Fatalf("localtime tm_hour=%d zone=%q err=%v", int32(binary.LittleEndian.Uint32(tm[8:])), zone, err)
	}
}
