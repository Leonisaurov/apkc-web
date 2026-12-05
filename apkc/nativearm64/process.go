package nativearm64

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
)

const (
	processImageBase      = uint64(0x40000000)
	processStackBase      = uint64(0x70000000)
	processStackSize      = 1 << 20
	processMaxArgs        = 256
	processMaxEnv         = 256
	processMaxStringBytes = 64 << 10
	processMaxWriteBytes  = 64 << 10
	processMaxOutputBytes = 1 << 20

	linuxATNull   = 0
	linuxATPHDR   = 3
	linuxATPHENT  = 4
	linuxATPHNUM  = 5
	linuxATPageSz = 6
	linuxATBase   = 7
	linuxATEntry  = 9
	linuxATUID    = 11
	linuxATEUID   = 12
	linuxATGID    = 13
	linuxATEGID   = 14
	linuxATExecFN = 31

	linuxSysWrite     = 64
	linuxSysExit      = 93
	linuxSysExitGroup = 94
)

// ExecutableInfo contains bounded ELF metadata used before a guest process is launched.
type ExecutableInfo struct {
	Type             elf.Type
	Machine          elf.Machine
	Entry            uint64
	Interpreter      string
	Needed           []string
	HasDynamicTable  bool
	ProgramHeaders   uint16
	ProgramHeaderSz  uint16
	ProgramHeaderVA  uint64
	ProgramHeaderOff uint64
}

// InspectExecutable validates an ARM64 ELF process image and reports the interpreter and shared
// objects requested by its dynamic table. It reads metadata only; it never executes guest bytes.
func InspectExecutable(data []byte) (*ExecutableInfo, error) {
	if len(data) == 0 || uint64(len(data)) > maxImageSpan {
		return nil, fmt.Errorf("ELF executable size %d is empty or exceeds %d bytes", len(data), maxImageSpan)
	}
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("read ELF executable: %w", err)
	}
	if f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB || f.Machine != elf.EM_AARCH64 {
		return nil, fmt.Errorf("unsupported executable identity: class=%v data=%v machine=%v", f.Class, f.Data, f.Machine)
	}
	if f.Type != elf.ET_DYN && f.Type != elf.ET_EXEC {
		return nil, fmt.Errorf("unsupported executable ELF type %v", f.Type)
	}
	info := &ExecutableInfo{
		Type: f.Type, Machine: f.Machine, Entry: f.Entry,
		ProgramHeaders:   binary.LittleEndian.Uint16(data[56:58]),
		ProgramHeaderSz:  binary.LittleEndian.Uint16(data[54:56]),
		ProgramHeaderOff: binary.LittleEndian.Uint64(data[32:40]),
	}
	if uint64(info.ProgramHeaders) != uint64(len(f.Progs)) || info.ProgramHeaderSz != 56 {
		return nil, fmt.Errorf("unsupported ELF program header table: count=%d parsed=%d entry-size=%d",
			info.ProgramHeaders, len(f.Progs), info.ProgramHeaderSz)
	}
	if info.ProgramHeaders != 0 {
		info.ProgramHeaderVA = programHeaderAddress(f, info.ProgramHeaderOff, info.ProgramHeaderSz, info.ProgramHeaders)
	}
	entryExecutable := false
	for _, program := range f.Progs {
		if program.Type == elf.PT_DYNAMIC {
			info.HasDynamicTable = true
		}
		if program.Type == elf.PT_LOAD && program.Flags&elf.PF_X != 0 &&
			f.Entry >= program.Vaddr && f.Entry-program.Vaddr < program.Memsz {
			entryExecutable = true
		}
		if program.Type != elf.PT_INTERP {
			continue
		}
		if info.Interpreter != "" || program.Filesz < 2 || program.Filesz > 4096 {
			return nil, fmt.Errorf("invalid or duplicate PT_INTERP segment")
		}
		interpreter, err := io.ReadAll(io.LimitReader(program.Open(), 4097))
		if err != nil || uint64(len(interpreter)) != program.Filesz {
			return nil, fmt.Errorf("read PT_INTERP: truncated segment")
		}
		if interpreter[len(interpreter)-1] != 0 || bytes.IndexByte(interpreter[:len(interpreter)-1], 0) >= 0 {
			return nil, fmt.Errorf("PT_INTERP must contain one NUL-terminated path")
		}
		info.Interpreter = string(interpreter[:len(interpreter)-1])
		if !strings.HasPrefix(info.Interpreter, "/") {
			return nil, fmt.Errorf("PT_INTERP path %q is not absolute", info.Interpreter)
		}
	}
	if !entryExecutable {
		return nil, fmt.Errorf("ELF entry %#x is not inside an executable PT_LOAD segment", f.Entry)
	}
	if info.HasDynamicTable {
		needed, err := executableNeededLibraries(f)
		if err != nil {
			return nil, err
		}
		info.Needed = needed
	}
	return info, nil
}

func executableNeededLibraries(f *elf.File) ([]string, error) {
	dynamic, err := readDynamicInfo(f.Progs)
	if errors.Is(err, errNoPTDynamic) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read executable PT_DYNAMIC: %w", err)
	}
	var nameOffsets []uint64
	for _, program := range f.Progs {
		if program.Type != elf.PT_DYNAMIC {
			continue
		}
		data, err := io.ReadAll(program.Open())
		if err != nil || uint64(len(data)) != program.Filesz {
			return nil, fmt.Errorf("read executable DT_NEEDED entries: truncated PT_DYNAMIC")
		}
		for offset := 0; offset < len(data); offset += 16 {
			tag := elf.DynTag(int64(binary.LittleEndian.Uint64(data[offset:])))
			value := binary.LittleEndian.Uint64(data[offset+8:])
			if tag == elf.DT_NULL {
				break
			}
			if tag == elf.DT_NEEDED {
				nameOffsets = append(nameOffsets, value)
			}
		}
	}
	if len(nameOffsets) == 0 {
		return nil, nil
	}
	stringAddress, hasStringAddress := dynamic[elf.DT_STRTAB]
	stringSize, hasStringSize := dynamic[elf.DT_STRSZ]
	if !hasStringAddress || !hasStringSize || stringSize == 0 || stringSize > maxImageSpan {
		return nil, fmt.Errorf("DT_NEEDED has no bounded DT_STRTAB/DT_STRSZ")
	}
	var stringTable []byte
	for _, program := range f.Progs {
		if program.Type != elf.PT_LOAD || stringAddress < program.Vaddr {
			continue
		}
		delta := stringAddress - program.Vaddr
		if delta > program.Filesz || stringSize > program.Filesz-delta {
			continue
		}
		loadBytes, err := io.ReadAll(program.Open())
		if err != nil || uint64(len(loadBytes)) != program.Filesz {
			return nil, fmt.Errorf("read executable PT_LOAD for DT_STRTAB: truncated segment")
		}
		stringTable = loadBytes[delta : delta+stringSize]
		break
	}
	if stringTable == nil {
		return nil, fmt.Errorf("DT_STRTAB range %#x+%d is not file-backed by PT_LOAD", stringAddress, stringSize)
	}
	needed := make([]string, len(nameOffsets))
	for i, nameOffset := range nameOffsets {
		if nameOffset >= uint64(len(stringTable)) {
			return nil, fmt.Errorf("DT_NEEDED string offset %d exceeds DT_STRSZ %d", nameOffset, len(stringTable))
		}
		nameBytes := stringTable[nameOffset:]
		end := bytes.IndexByte(nameBytes, 0)
		if end <= 0 {
			return nil, fmt.Errorf("DT_NEEDED string at offset %d is empty or unterminated", nameOffset)
		}
		needed[i] = string(nameBytes[:end])
	}
	return needed, nil
}

func programHeaderAddress(f *elf.File, headerOffset uint64, headerSize, headerCount uint16) uint64 {
	for _, program := range f.Progs {
		if program.Type == elf.PT_PHDR {
			return program.Vaddr
		}
		if program.Type != elf.PT_LOAD || headerOffset < program.Off {
			continue
		}
		headerBytes := uint64(headerCount) * uint64(headerSize)
		if headerBytes <= program.Filesz && headerOffset-program.Off <= program.Filesz-headerBytes {
			return program.Vaddr + (headerOffset - program.Off)
		}
	}
	return 0
}

// ProcessResult is the bounded result of one standalone guest process.
type ProcessResult struct {
	ExitCode int32
	Stdout   []byte
	Stderr   []byte
	Steps    uint64
}

type initialStackAux struct {
	tag   uint64
	value uint64
}

// RunStaticPIE runs an ET_DYN image only when it has no PT_INTERP or shared-library dependency.
// The initial runner models AArch64 write(1/2) and exit/exit_group in Go; all other syscalls fail
// closed. Android's linker and libc are intentionally outside this first process slice.
func RunStaticPIE(data []byte, argv, envp []string) (*ProcessResult, error) {
	info, err := InspectExecutable(data)
	if err != nil {
		return nil, err
	}
	if info.Type != elf.ET_DYN {
		return nil, fmt.Errorf("standalone PIE runner requires ET_DYN, got %v", info.Type)
	}
	if info.Interpreter != "" {
		return nil, fmt.Errorf("ELF requires guest interpreter %q; dynamic linker execution is not implemented", info.Interpreter)
	}
	if info.HasDynamicTable || len(info.Needed) != 0 {
		return nil, fmt.Errorf("standalone PIE runner does not yet support PT_DYNAMIC or DT_NEEDED")
	}
	if len(argv) == 0 || len(argv) > processMaxArgs || len(envp) > processMaxEnv {
		return nil, fmt.Errorf("invalid process argument/environment counts: argv=%d envp=%d", len(argv), len(envp))
	}
	for _, value := range append(append([]string(nil), argv...), envp...) {
		if strings.IndexByte(value, 0) >= 0 {
			return nil, fmt.Errorf("process argument or environment contains NUL")
		}
	}
	image, err := LoadAt(data, processImageBase, nil)
	if err != nil {
		return nil, fmt.Errorf("load standalone PIE: %w", err)
	}
	memory := NewMemory()
	if err := memory.Map(image.Base+image.MinVAddr, image.Memory); err != nil {
		return nil, fmt.Errorf("map standalone PIE: %w", err)
	}
	stack := make([]byte, processStackSize)
	if err := memory.Map(processStackBase, stack); err != nil {
		return nil, fmt.Errorf("map process stack: %w", err)
	}
	entry := image.Base + info.Entry
	stackPointer, err := buildInitialProcessStack(memory, processStackBase, processStackSize,
		argv, envp, initialProcessAuxv(info, entry))
	if err != nil {
		return nil, err
	}
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	if err := cpu.Run(entry, stackPointer, func(cpu *CPU, immediate uint16) (bool, error) {
		if immediate != 0 {
			return false, fmt.Errorf("unsupported SVC immediate %#x", immediate)
		}
		return handleProcessSyscall(cpu, result)
	}); err != nil {
		return nil, err
	}
	result.Steps = cpu.Steps
	return result, nil
}

func initialProcessAuxv(info *ExecutableInfo, entry uint64) []initialStackAux {
	return []initialStackAux{
		{tag: linuxATPHDR, value: info.ProgramHeaderVA + processImageBase},
		{tag: linuxATPHENT, value: uint64(info.ProgramHeaderSz)},
		{tag: linuxATPHNUM, value: uint64(info.ProgramHeaders)},
		{tag: linuxATPageSz, value: pageSize},
		{tag: linuxATBase, value: 0},
		{tag: linuxATEntry, value: entry},
		{tag: linuxATUID, value: 10000},
		{tag: linuxATEUID, value: 10000},
		{tag: linuxATGID, value: 10000},
		{tag: linuxATEGID, value: 10000},
	}
}

func buildInitialProcessStack(memory *Memory, base uint64, size int, argv, envp []string, auxv []initialStackAux) (uint64, error) {
	if memory == nil || size <= 0 || uint64(size) > math.MaxUint64-base || len(argv) == 0 ||
		len(argv) > processMaxArgs || len(envp) > processMaxEnv {
		return 0, fmt.Errorf("invalid initial process stack parameters")
	}
	totalStrings := 0
	for _, value := range append(append([]string(nil), argv...), envp...) {
		if strings.IndexByte(value, 0) >= 0 {
			return 0, fmt.Errorf("process argument or environment contains NUL")
		}
		if len(value)+1 > processMaxStringBytes-totalStrings {
			return 0, fmt.Errorf("initial process strings exceed %d bytes", processMaxStringBytes)
		}
		totalStrings += len(value) + 1
	}
	top := base + uint64(size)
	cursor := top
	writeStrings := func(values []string) ([]uint64, error) {
		pointers := make([]uint64, len(values))
		for i := len(values) - 1; i >= 0; i-- {
			value := values[i]
			bytes := append([]byte(value), 0)
			if uint64(len(bytes)) > cursor-base {
				return nil, fmt.Errorf("initial process strings exceed mapped stack")
			}
			cursor -= uint64(len(bytes))
			if err := memory.Write(cursor, bytes); err != nil {
				return nil, fmt.Errorf("write initial process string: %w", err)
			}
			pointers[i] = cursor
		}
		return pointers, nil
	}
	argvPointers, err := writeStrings(argv)
	if err != nil {
		return 0, err
	}
	envpPointers, err := writeStrings(envp)
	if err != nil {
		return 0, err
	}
	hasExecFN := false
	for _, item := range auxv {
		if item.tag == linuxATExecFN {
			hasExecFN = true
			break
		}
	}
	if !hasExecFN {
		auxv = append(append([]initialStackAux(nil), auxv...), initialStackAux{tag: linuxATExecFN, value: argvPointers[0]})
	}
	words := 1 + len(argvPointers) + 1 + len(envpPointers) + 1 + 2*(len(auxv)+1)
	tableBytes := uint64(words * 8)
	if tableBytes > cursor-base {
		return 0, fmt.Errorf("initial process vector exceeds mapped stack")
	}
	stackPointer := (cursor - tableBytes) &^ uint64(15)
	if stackPointer < base {
		return 0, fmt.Errorf("initial process stack underflows mapped region")
	}
	table := make([]byte, words*8)
	values := []uint64{uint64(len(argvPointers))}
	values = append(values, argvPointers...)
	values = append(values, 0)
	values = append(values, envpPointers...)
	values = append(values, 0)
	for _, item := range auxv {
		values = append(values, item.tag, item.value)
	}
	values = append(values, linuxATNull, 0)
	if len(values) != words {
		return 0, fmt.Errorf("internal initial process vector size mismatch")
	}
	for i, value := range values {
		binary.LittleEndian.PutUint64(table[i*8:], value)
	}
	if err := memory.Write(stackPointer, table); err != nil {
		return 0, fmt.Errorf("write initial process vectors: %w", err)
	}
	return stackPointer, nil
}

func handleProcessSyscall(cpu *CPU, result *ProcessResult) (bool, error) {
	switch cpu.X[8] {
	case linuxSysWrite:
		fd, address, count := cpu.X[0], cpu.X[1], cpu.X[2]
		if fd != 1 && fd != 2 {
			cpu.X[0] = ^uint64(8) // -EBADF
			return false, nil
		}
		if count == 0 {
			cpu.X[0] = 0
			return false, nil
		}
		if count > processMaxWriteBytes {
			cpu.X[0] = ^uint64(21) // -EINVAL
			return false, nil
		}
		output := &result.Stdout
		if fd == 2 {
			output = &result.Stderr
		}
		remaining := processMaxOutputBytes - len(*output)
		if remaining <= 0 {
			cpu.X[0] = ^uint64(27) // -ENOSPC
			return false, nil
		}
		accepted := int(count)
		if accepted > remaining {
			accepted = remaining
		}
		data := make([]byte, accepted)
		if err := cpu.Memory.Read(address, data); err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		*output = append(*output, data...)
		cpu.X[0] = uint64(accepted)
		return false, nil
	case linuxSysExit, linuxSysExitGroup:
		result.ExitCode = int32(uint8(cpu.X[0]))
		return true, nil
	default:
		return false, fmt.Errorf("unsupported AArch64 guest syscall %d", cpu.X[8])
	}
}
