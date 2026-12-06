package nativearm64

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"os"
	"strings"
	"testing"
)

func TestRunStaticPIEWritesAndExitsThroughGoSyscalls(t *testing.T) {
	data := minimalStaticPIE()
	result, err := RunStaticPIE(data, []string{"fixture", "--check"}, []string{"MODE=test"})
	if err != nil {
		t.Fatal(err)
	}
	if result.ExitCode != 7 || !bytes.Equal(result.Stdout, []byte("guest\n")) || len(result.Stderr) != 0 {
		t.Fatalf("static PIE result=%+v, want stdout guest\\n and exit 7", result)
	}
	if result.Steps != 8 {
		t.Fatalf("static PIE executed %d instructions, want 8", result.Steps)
	}
}

func TestBuildInitialProcessStackHasArgvEnvpAndAuxv(t *testing.T) {
	const base = uint64(0x100000)
	memory := NewMemory()
	if err := memory.Map(base, make([]byte, 4096)); err != nil {
		t.Fatal(err)
	}
	info := &ExecutableInfo{ProgramHeaderVA: 0x40, ProgramHeaderSz: 56, ProgramHeaders: 1}
	auxv := initialProcessAuxv(info, 0x40001000, 10000, 10000)
	stackPointer, err := buildInitialProcessStack(memory, base, 4096,
		[]string{"guest", "--check"}, []string{"MODE=test"}, auxv)
	if err != nil {
		t.Fatal(err)
	}
	if stackPointer%16 != 0 {
		t.Fatalf("initial stack pointer %#x is not 16-byte aligned", stackPointer)
	}
	readWord := func(index int) uint64 {
		t.Helper()
		value, err := memory.ReadUint(stackPointer+uint64(index*8), 8)
		if err != nil {
			t.Fatalf("read initial stack word %d: %v", index, err)
		}
		return value
	}
	if readWord(0) != 2 || readWord(3) != 0 || readWord(5) != 0 {
		t.Fatalf("argc/argv/envp delimiters = %d/%#x/%#x", readWord(0), readWord(3), readWord(5))
	}
	if got := readStackString(t, memory, readWord(1)); got != "guest" {
		t.Errorf("argv[0]=%q, want guest", got)
	}
	if got := readStackString(t, memory, readWord(2)); got != "--check" {
		t.Errorf("argv[1]=%q, want --check", got)
	}
	if got := readStackString(t, memory, readWord(4)); got != "MODE=test" {
		t.Errorf("envp[0]=%q, want MODE=test", got)
	}
	auxValues := make(map[uint64]uint64)
	for index := 6; index < 64; index += 2 {
		tag, value := readWord(index), readWord(index+1)
		if tag == linuxATNull {
			break
		}
		auxValues[tag] = value
	}
	for tag, want := range map[uint64]uint64{
		linuxATPHDR:   processImageBase + 0x40,
		linuxATPHENT:  56,
		linuxATPHNUM:  1,
		linuxATPageSz: pageSize,
		linuxATBase:   0,
		linuxATEntry:  0x40001000,
		linuxATUID:    10000,
		linuxATEUID:   10000,
		linuxATGID:    10000,
		linuxATEGID:   10000,
		linuxATExecFN: readWord(1),
	} {
		if got := auxValues[tag]; got != want {
			t.Errorf("auxv tag %d = %#x, want %#x", tag, got, want)
		}
	}
	randomAddress := auxValues[linuxATRandom]
	if randomAddress < base || randomAddress+16 > base+4096 {
		t.Fatalf("AT_RANDOM address %#x is outside initial stack", randomAddress)
	}
	var randomBytes [16]byte
	if err := memory.Read(randomAddress, randomBytes[:]); err != nil {
		t.Fatalf("read AT_RANDOM bytes: %v", err)
	}
	if bytes.Equal(randomBytes[:], make([]byte, len(randomBytes))) {
		t.Fatal("AT_RANDOM bytes are all zero")
	}
}

func TestRunStaticPIERejectsAndroidLinkerAndDynamicMetadata(t *testing.T) {
	t.Run("PT_INTERP", func(t *testing.T) {
		_, err := RunStaticPIE(minimalStaticPIEWithInterpreter(), []string{"update-alternatives"}, nil)
		if err == nil || !strings.Contains(err.Error(), `requires guest interpreter "/system/bin/linker64"`) {
			t.Fatalf("error=%v, want explicit linker64 requirement", err)
		}
	})
	t.Run("ELF ET_EXEC", func(t *testing.T) {
		data := minimalStaticPIE()
		binary.LittleEndian.PutUint16(data[16:], 2)
		_, err := RunStaticPIE(data, []string{"fixture"}, nil)
		if err == nil || !strings.Contains(err.Error(), "standalone PIE runner requires ET_DYN") {
			t.Fatalf("error=%v, want explicit ET_DYN-only limitation", err)
		}
	})
}

func TestRunStaticPIERejectsUnmodeledSVCAndSyscall(t *testing.T) {
	t.Run("unknown syscall", func(t *testing.T) {
		data := minimalStaticPIE()
		binary.LittleEndian.PutUint32(data[0x10c:], 0xd2807ce8) // movz x8, #999
		_, err := RunStaticPIE(data, []string{"fixture"}, nil)
		if err == nil || !strings.Contains(err.Error(), "unsupported AArch64 guest syscall 999") {
			t.Fatalf("error=%v, want unknown syscall rejection", err)
		}
	})
	t.Run("nonzero SVC immediate", func(t *testing.T) {
		data := minimalStaticPIE()
		binary.LittleEndian.PutUint32(data[0x110:], 0xd4000021) // svc #1
		_, err := RunStaticPIE(data, []string{"fixture"}, nil)
		if err == nil || !strings.Contains(err.Error(), "unsupported SVC immediate 0x1") {
			t.Fatalf("error=%v, want nonzero SVC rejection", err)
		}
	})
}

func TestInspectExecutableRejectsEntryOutsideExecutableSegment(t *testing.T) {
	data := minimalStaticPIE()
	binary.LittleEndian.PutUint64(data[24:], 0x3000)
	if _, err := InspectExecutable(data); err == nil || !strings.Contains(err.Error(), "not inside an executable PT_LOAD") {
		t.Fatalf("error=%v, want an out-of-segment entry error", err)
	}
}

func TestInspectRealTermuxUpdateAlternativesPIE(t *testing.T) {
	path := os.Getenv("APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE")
	if path == "" {
		t.Skip("set APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE to the binary extracted from Termux getZip JNI")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := InspectExecutable(data)
	if err != nil {
		t.Fatal(err)
	}
	if info.Type != elf.ET_DYN || info.Machine != elf.EM_AARCH64 || info.Entry != 0x5b50 ||
		info.Interpreter != "/system/bin/linker64" || len(info.Needed) != 1 || info.Needed[0] != "libc.so" ||
		!info.HasDynamicTable || info.ProgramHeaderVA != 0x40 || info.ProgramHeaders != 11 || info.ProgramHeaderSz != 56 {
		t.Fatalf("real update-alternatives metadata=%+v", info)
	}
	sectionlessData := withoutELFSectionHeaders(data)
	sectionless, err := InspectExecutable(sectionlessData)
	if err != nil {
		t.Fatalf("inspect the real PIE without section headers: %v", err)
	}
	if sectionless.Interpreter != info.Interpreter || len(sectionless.Needed) != 1 || sectionless.Needed[0] != "libc.so" {
		t.Fatalf("sectionless PIE metadata lost PT_INTERP/DT_NEEDED: %+v", sectionless)
	}
	stubAddresses := make(map[string]uint64)
	importTypes := make(map[string]elf.SymType)
	image, err := LoadAtVersioned(sectionlessData, 0x50000000, func(requirement ImportRequirement) (uint64, bool) {
		if requirement.Name == "" || requirement.Version != "LIBC" || requirement.Library != "libc.so" ||
			requirement.VersionIndex != 2 || requirement.Hidden ||
			(requirement.Type != elf.STT_FUNC && requirement.Type != elf.STT_OBJECT) {
			return 0, false
		}
		importTypes[requirement.Name] = requirement.Type
		if address, ok := stubAddresses[requirement.Name]; ok {
			return address, true
		}
		address := uint64(0x60000000 + len(stubAddresses)*16)
		stubAddresses[requirement.Name] = address
		return address, true
	})
	if err != nil {
		t.Fatalf("load the real Termux PIE with exact Go Bionic version requirements: %v", err)
	}
	if image.Relocations.Relative != 20 || image.Relocations.GlobDat != 4 || image.Relocations.JumpSlot != 60 ||
		image.Relocations.Abs64 != 0 || len(image.Imports) != len(stubAddresses) {
		t.Fatalf("real update-alternatives relocations=%+v imports=%d stubs=%d", image.Relocations,
			len(image.Imports), len(stubAddresses))
	}
	if image.SONAME != "" || !equalStrings(image.Needed, []string{"libc.so"}) ||
		!equalStrings(image.RunPath, []string{"/data/data/com.termux/files/usr/lib"}) {
		t.Fatalf("sectionless update-alternatives library metadata: SONAME=%q NEEDED=%v RUNPATH=%v",
			image.SONAME, image.Needed, image.RunPath)
	}
	t.Logf("loaded sectionless update-alternatives PIE at %#x with relocations=%+v and %d unique LIBC@libc.so imports bound to inert guest addresses; no instruction executed",
		image.Base, image.Relocations, len(image.Imports))
	if len(image.ImportRequirements) != 64 {
		t.Fatalf("real update-alternatives import requirements=%d, want 64", len(image.ImportRequirements))
	}
	if importTypes["fork"] != elf.STT_FUNC || importTypes["stdout"] != elf.STT_OBJECT {
		t.Fatalf("real update-alternatives import types: fork=%v stdout=%v", importTypes["fork"], importTypes["stdout"])
	}
	_, err = LoadAtVersioned(sectionlessData, 0x51000000, func(requirement ImportRequirement) (uint64, bool) {
		return 0x60000000, requirement.Library == "wrong-provider.so"
	})
	if err == nil || !strings.Contains(err.Error(), `version "LIBC" from "libc.so"`) {
		t.Fatalf("versioned loader mismatch diagnostic=%v, want LIBC/libc.so requirement", err)
	}
}

func readStackString(t *testing.T, memory *Memory, address uint64) string {
	t.Helper()
	var value []byte
	for offset := uint64(0); offset < 256; offset++ {
		b, err := memory.ReadUint(address+offset, 1)
		if err != nil {
			t.Fatalf("read guest string at %#x: %v", address+offset, err)
		}
		if b == 0 {
			return string(value)
		}
		value = append(value, byte(b))
	}
	t.Fatalf("guest string at %#x is not NUL-terminated within 256 bytes", address)
	return ""
}

func minimalStaticPIE() []byte {
	const (
		fileSize    = 0x180
		entry       = 0x100
		message     = 0x140
		phdrOff     = 64
		phdrSize    = 56
		messageText = "guest\n"
	)
	data := make([]byte, fileSize)
	copy(data, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1})
	binary.LittleEndian.PutUint16(data[16:], 3)   // ET_DYN
	binary.LittleEndian.PutUint16(data[18:], 183) // EM_AARCH64
	binary.LittleEndian.PutUint32(data[20:], 1)
	binary.LittleEndian.PutUint64(data[24:], entry)
	binary.LittleEndian.PutUint64(data[32:], phdrOff)
	binary.LittleEndian.PutUint16(data[52:], 64)
	binary.LittleEndian.PutUint16(data[54:], phdrSize)
	binary.LittleEndian.PutUint16(data[56:], 1)
	program := data[phdrOff : phdrOff+phdrSize]
	binary.LittleEndian.PutUint32(program, 1)     // PT_LOAD
	binary.LittleEndian.PutUint32(program[4:], 5) // PF_R | PF_X
	binary.LittleEndian.PutUint64(program[8:], 0)
	binary.LittleEndian.PutUint64(program[16:], 0)
	binary.LittleEndian.PutUint64(program[24:], 0)
	binary.LittleEndian.PutUint64(program[32:], fileSize)
	binary.LittleEndian.PutUint64(program[40:], fileSize)
	binary.LittleEndian.PutUint64(program[48:], 0x1000)
	words := []uint32{
		0xd2800020, // movz x0, #1: stdout fd
		0x100001e1, // adr x1, message
		0xd28000c2, // movz x2, #6
		0xd2800808, // movz x8, #64: write
		0xd4000001, // svc #0
		0xd28000e0, // movz x0, #7
		0xd2800ba8, // movz x8, #93: exit
		0xd4000001, // svc #0
	}
	for index, word := range words {
		binary.LittleEndian.PutUint32(data[entry+uint64(index*4):], word)
	}
	copy(data[message:], messageText)
	return data
}

func minimalStaticPIEWithInterpreter() []byte {
	const (
		phdrOff   = 64
		phdrSize  = 56
		interpOff = 0x180
	)
	data := minimalStaticPIE()
	data = append(data, make([]byte, interpOff+len("/system/bin/linker64\x00")-len(data))...)
	binary.LittleEndian.PutUint16(data[56:], 2)
	load := data[phdrOff : phdrOff+phdrSize]
	binary.LittleEndian.PutUint64(load[32:], uint64(len(data)))
	binary.LittleEndian.PutUint64(load[40:], uint64(len(data)))
	interp := data[phdrOff+phdrSize : phdrOff+2*phdrSize]
	binary.LittleEndian.PutUint32(interp, 3) // PT_INTERP
	binary.LittleEndian.PutUint32(interp[4:], 4)
	binary.LittleEndian.PutUint64(interp[8:], interpOff)
	binary.LittleEndian.PutUint64(interp[16:], interpOff)
	binary.LittleEndian.PutUint64(interp[24:], interpOff)
	path := append([]byte("/system/bin/linker64"), 0)
	binary.LittleEndian.PutUint64(interp[32:], uint64(len(path)))
	binary.LittleEndian.PutUint64(interp[40:], uint64(len(path)))
	binary.LittleEndian.PutUint64(interp[48:], 1)
	copy(data[interpOff:], path)
	return data
}
