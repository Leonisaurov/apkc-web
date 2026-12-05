package nativearm64

import (
	"bytes"
	"crypto/rand"
	"debug/elf"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"path"
	"strings"
	"syscall"
)

const (
	processImageBase              = uint64(0x40000000)
	processStackBase              = uint64(0x70000000)
	processStackSize              = 1 << 20
	processMaxArgs                = 256
	processMaxEnv                 = 256
	processMaxStringBytes         = 64 << 10
	processMaxWriteBytes          = 64 << 10
	processMaxOutputBytes         = 1 << 20
	processMaxPathBytes           = 4096
	processMaxMissingPaths        = 256
	processMaxOpenFiles           = 256
	processMaxDirectoryEntries    = 4096
	processMaxDirectoryEntryBytes = 1 << 20
	processMaxOpenFileBytes       = 128 << 20
	MaxProcessFileBytes           = 128 << 20
	linuxATFDCWD                  = ^uint64(99)
	linuxATSymlinkNoFollow        = uint64(0x100)
	linuxATEmptyPath              = uint64(0x1000)
	linuxOAccess                  = uint64(3)
	linuxOWriteOnly               = uint64(1)
	linuxOReadWrite               = uint64(2)
	linuxOCreate                  = uint64(0x40)
	linuxOExcl                    = uint64(0x80)
	linuxOTrunc                   = uint64(0x200)
	linuxOAppend                  = uint64(0x400)
	linuxONoCtty                  = uint64(0x100)
	linuxONonblock                = uint64(0x800)
	linuxODirectory               = uint64(0x4000)
	linuxOLargeFile               = uint64(0)
	linuxOCloexec                 = uint64(0x80000)
	processMmapBase               = uint64(0x72000000)
	processMaxMmapBytes           = uint64(256 << 20)
	processGuestAddressLimit      = uint64(1 << 32)
	linuxMAPPrivate               = uint64(0x02)
	linuxMAPFixed                 = uint64(0x10)
	linuxMAPAnonymous             = uint64(0x20)
	linuxMAPNoReserve             = uint64(0x4000)
	linuxMAPFixedNoReplace        = uint64(0x100000)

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

	linuxSysOpenAt       = 56
	linuxSysClose        = 57
	linuxSysFsync        = 82
	linuxSysFdatasync    = 83
	linuxSysUnlinkAt     = 35
	linuxSysSymlinkAt    = 36
	linuxSysRenameAt     = 38
	linuxSysGetdents64   = 61
	linuxSysLseek        = 62
	linuxSysRead         = 63
	linuxSysNewfstatAt   = 79
	linuxSysFstat        = 80
	linuxSysGetrandom    = 169
	linuxSysMmap         = 222
	linuxSysMunmap       = 215
	linuxSysPrctl        = 167
	linuxSysUmask        = 166
	linuxSysClockGetTime = 113
	linuxSysWrite        = 64
	linuxSysExit         = 93
	linuxSysExitGroup    = 94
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
	ExitCode      int32
	Stdout        []byte
	Stderr        []byte
	MissingPaths  []string
	Steps         uint64
	mmapNext      uint64
	mmapBytes     uint64
	mmapRegions   []processGuestMapping
	umask         uint32
	umaskSet      bool
	openFiles     map[uint64]*processGuestFile
	closedFDs     map[uint64]bool
	openFileBytes uint64
}

type processGuestFile struct {
	path          string
	data          []byte
	offset        int64
	inode         uint64
	mode          uint32
	readable      bool
	writable      bool
	append        bool
	directory     bool
	dirEntries    []VirtualProcessDirEntry
	dirOffset     int64
	dirEntryBytes uint64
}

type processGuestMapping struct {
	base uint64
	end  uint64
}

func (result *ProcessResult) mappedOverlapBytes(base, end uint64) uint64 {
	var overlap uint64
	for _, region := range result.mmapRegions {
		start := max(base, region.base)
		stop := min(end, region.end)
		if start < stop {
			overlap += stop - start
		}
	}
	return overlap
}

func (result *ProcessResult) unmapTrackedRange(base, end uint64) {
	remaining := make([]processGuestMapping, 0, len(result.mmapRegions)+1)
	for _, region := range result.mmapRegions {
		start := max(base, region.base)
		stop := min(end, region.end)
		if start >= stop {
			remaining = append(remaining, region)
			continue
		}
		result.mmapBytes -= stop - start
		if region.base < start {
			remaining = append(remaining, processGuestMapping{base: region.base, end: start})
		}
		if stop < region.end {
			remaining = append(remaining, processGuestMapping{base: stop, end: region.end})
		}
	}
	result.mmapRegions = remaining
}

func (result *ProcessResult) trackMapping(base, size uint64) {
	result.mmapRegions = append(result.mmapRegions, processGuestMapping{base: base, end: base + size})
	result.mmapBytes += size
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
	return handleProcessSyscallWithFilesystem(cpu, result, nil, "/")
}

func handleProcessSyscallWithFilesystem(cpu *CPU, result *ProcessResult, filesystem VirtualFileSystem, workingDirectory string) (bool, error) {
	switch cpu.X[8] {
	case linuxSysUmask:
		if !result.umaskSet {
			result.umask = 0o22
			result.umaskSet = true
		}
		previous := result.umask
		result.umask = uint32(cpu.X[0]) & 0o777
		cpu.X[0] = uint64(previous)
		return false, nil
	case linuxSysMunmap:
		address, length := cpu.X[0], cpu.X[1]
		if address%pageSize != 0 || length == 0 || length > math.MaxUint64-(pageSize-1) {
			cpu.X[0] = ^uint64(21) // -EINVAL
			return false, nil
		}
		mappedSize := alignUp(length, pageSize)
		if err := cpu.Memory.Unmap(address, mappedSize); err != nil {
			cpu.X[0] = ^uint64(21) // -EINVAL
			return false, nil
		}
		result.unmapTrackedRange(address, address+mappedSize)
		cpu.X[0] = 0
		return false, nil
	case linuxSysClockGetTime:
		clockID := int32(cpu.X[0])
		switch clockID {
		case 1, 2, 3, 4, 6, 7: // monotonic/process/thread CPU clocks; deterministic guest ticks
		default:
			cpu.X[0] = ^uint64(38) // -ENOSYS until a guest wall-clock provider is attached
			return false, nil
		}
		nanoseconds := cpu.Steps * 1000
		timespec := make([]byte, 16)
		binary.LittleEndian.PutUint64(timespec[0:8], nanoseconds/1_000_000_000)
		binary.LittleEndian.PutUint64(timespec[8:16], nanoseconds%1_000_000_000)
		if err := cpu.Memory.Write(cpu.X[1], timespec); err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = 0
		return false, nil
	case linuxSysPrctl:
		if cpu.X[0] != 0x53564d41 || cpu.X[1] != 0 { // PR_SET_VMA / PR_SET_VMA_ANON_NAME
			cpu.X[0] = ^uint64(21) // -EINVAL
			return false, nil
		}
		if _, err := readGuestCString(cpu.Memory, cpu.X[4], 256); err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = 0 // guest mapping names are advisory metadata
		return false, nil
	case linuxSysMmap:
		length := cpu.X[1]
		flags := cpu.X[3]
		fixed := flags&linuxMAPFixed != 0
		noReplace := flags&linuxMAPFixedNoReplace != 0
		allowedFlags := linuxMAPPrivate | linuxMAPAnonymous | linuxMAPNoReserve | linuxMAPFixed | linuxMAPFixedNoReplace
		if length == 0 || flags&(linuxMAPPrivate|linuxMAPAnonymous) != (linuxMAPPrivate|linuxMAPAnonymous) ||
			flags&^allowedFlags != 0 || fixed && noReplace {
			cpu.X[0] = ^uint64(21) // -EINVAL
			return false, nil
		}
		if length > processMaxMmapBytes || length > math.MaxUint64-(pageSize-1) {
			cpu.X[0] = ^uint64(11) // -ENOMEM
			return false, nil
		}
		mappedSize := alignUp(length, pageSize)
		base := result.mmapNext
		if fixed || noReplace {
			base = cpu.X[0]
			if base == 0 || base%pageSize != 0 {
				cpu.X[0] = ^uint64(21) // -EINVAL
				return false, nil
			}
		} else if base == 0 {
			base = processMmapBase
		}
		if base > processGuestAddressLimit || mappedSize > processGuestAddressLimit-base {
			cpu.X[0] = ^uint64(11) // -ENOMEM
			return false, nil
		}
		reclaimedBytes := uint64(0)
		if fixed {
			reclaimedBytes = result.mappedOverlapBytes(base, base+mappedSize)
		}
		activeBytes := result.mmapBytes - reclaimedBytes
		if mappedSize > processMaxMmapBytes-activeBytes {
			cpu.X[0] = ^uint64(11) // -ENOMEM
			return false, nil
		}
		if fixed {
			if err := cpu.Memory.Unmap(base, mappedSize); err != nil {
				cpu.X[0] = ^uint64(11) // -ENOMEM
				return false, nil
			}
			result.unmapTrackedRange(base, base+mappedSize)
		}
		if err := cpu.Memory.Map(base, make([]byte, int(mappedSize))); err != nil {
			if noReplace {
				cpu.X[0] = ^uint64(16) // -EEXIST
			} else {
				cpu.X[0] = ^uint64(11) // -ENOMEM
			}
			return false, nil
		}
		if !fixed && !noReplace {
			result.mmapNext = alignUp(base+mappedSize+pageSize, pageSize)
		}
		result.trackMapping(base, mappedSize)
		cpu.X[0] = base
		return false, nil
	case linuxSysOpenAt:
		path, err := readGuestCString(cpu.Memory, cpu.X[1], processMaxPathBytes)
		if err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = processOpenAt(cpu, result, filesystem, workingDirectory, path, cpu.X[0], cpu.X[2], cpu.X[3])
		return false, nil
	case linuxSysUnlinkAt:
		guestPath, err := readGuestCString(cpu.Memory, cpu.X[1], processMaxPathBytes)
		if err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = processUnlinkAt(filesystem, workingDirectory, guestPath, cpu.X[0], cpu.X[2])
		return false, nil
	case linuxSysSymlinkAt:
		target, targetErr := readGuestCString(cpu.Memory, cpu.X[0], processMaxPathBytes)
		linkPath, linkErr := readGuestCString(cpu.Memory, cpu.X[2], processMaxPathBytes)
		if targetErr != nil || linkErr != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = processSymlinkAt(filesystem, workingDirectory, target, linkPath, cpu.X[1])
		return false, nil
	case linuxSysRenameAt:
		oldPath, oldErr := readGuestCString(cpu.Memory, cpu.X[1], processMaxPathBytes)
		newPath, newErr := readGuestCString(cpu.Memory, cpu.X[3], processMaxPathBytes)
		if oldErr != nil || newErr != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = processRenameAt(filesystem, workingDirectory, oldPath, cpu.X[0], newPath, cpu.X[2])
		return false, nil
	case linuxSysRead:
		cpu.X[0] = processRead(cpu, result, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysGetdents64:
		cpu.X[0] = processGetdents64(cpu, result, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysGetrandom:
		cpu.X[0] = processGetrandom(cpu, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysFstat:
		cpu.X[0] = processFstat(cpu, result, cpu.X[0], cpu.X[1])
		return false, nil
	case linuxSysNewfstatAt:
		guestPath, err := readGuestCString(cpu.Memory, cpu.X[1], processMaxPathBytes)
		if err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = processNewfstatAt(cpu, result, filesystem, workingDirectory, guestPath, cpu.X[0], cpu.X[2], cpu.X[3])
		return false, nil
	case linuxSysClose:
		fd := cpu.X[0]
		if result.closedFDs[fd] {
			cpu.X[0] = ^uint64(8) // -EBADF
			return false, nil
		}
		if fd <= 2 {
			if result.closedFDs == nil {
				result.closedFDs = make(map[uint64]bool)
			}
			result.closedFDs[fd] = true
			cpu.X[0] = 0
			return false, nil
		}
		if result.openFiles == nil || result.openFiles[fd] == nil {
			cpu.X[0] = ^uint64(8) // -EBADF
			return false, nil
		}
		file := result.openFiles[fd]
		result.openFileBytes -= uint64(len(file.data)) + file.dirEntryBytes
		delete(result.openFiles, fd)
		cpu.X[0] = 0
		return false, nil
	case linuxSysFsync, linuxSysFdatasync:
		cpu.X[0] = processSyncFile(result, cpu.X[0])
		return false, nil
	case linuxSysLseek:
		fd, offset, whence := cpu.X[0], int64(cpu.X[1]), cpu.X[2]
		if fd < 3 || result.openFiles == nil || result.openFiles[fd] == nil {
			cpu.X[0] = ^uint64(8) // -EBADF
			return false, nil
		}
		file := result.openFiles[fd]
		if file.directory {
			entryCount := int64(len(file.dirEntries) + 2)
			var base int64
			switch whence {
			case 0: // SEEK_SET
			case 1: // SEEK_CUR
				base = file.dirOffset
			case 2: // SEEK_END
				base = entryCount
			default:
				cpu.X[0] = ^uint64(21) // -EINVAL
				return false, nil
			}
			if offset > 0 && base > math.MaxInt64-offset || offset < 0 && base < math.MinInt64-offset || base+offset < 0 || base+offset > entryCount {
				cpu.X[0] = ^uint64(21) // -EINVAL
				return false, nil
			}
			file.dirOffset = base + offset
			cpu.X[0] = uint64(file.dirOffset)
			return false, nil
		}
		var base int64
		switch whence {
		case 0: // SEEK_SET
		case 1: // SEEK_CUR
			base = file.offset
		case 2: // SEEK_END
			base = int64(len(file.data))
		default:
			cpu.X[0] = ^uint64(21) // -EINVAL
			return false, nil
		}
		if offset > 0 && base > math.MaxInt64-offset || offset < 0 && base < math.MinInt64-offset || base+offset < 0 {
			cpu.X[0] = ^uint64(21) // -EINVAL
			return false, nil
		}
		file.offset = base + offset
		cpu.X[0] = uint64(file.offset)
		return false, nil
	case linuxSysWrite:
		cpu.X[0] = processWrite(cpu, result, filesystem, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysExit, linuxSysExitGroup:
		result.ExitCode = int32(uint8(cpu.X[0]))
		return true, nil
	default:
		return false, fmt.Errorf("unsupported AArch64 guest syscall %d", cpu.X[8])
	}
}

func processSyncFile(result *ProcessResult, fd uint64) uint64 {
	if result.closedFDs[fd] {
		return ^uint64(8) // -EBADF
	}
	if fd <= 2 {
		return ^uint64(21) // -EINVAL: standard streams are not regular files
	}
	if result.openFiles == nil || result.openFiles[fd] == nil {
		return ^uint64(8) // -EBADF
	}
	// Every write syscall has already committed through the guest filesystem capability.
	return 0
}

func processUnlinkAt(filesystem VirtualFileSystem, workingDirectory, guestPath string, dirfd, flags uint64) uint64 {
	if flags != 0 {
		return ^uint64(21) // -EINVAL; AT_REMOVEDIR is not modeled
	}
	resolvedPath, errno := processResolveAtPath(guestPath, workingDirectory, dirfd)
	if errno != 0 {
		return errno
	}
	if filesystem == nil {
		return ^uint64(1) // -ENOENT
	}
	removeFilesystem, ok := filesystem.(VirtualRemoveFileSystem)
	if !ok {
		return ^uint64(29) // -EROFS
	}
	if err := removeFilesystem.RemoveFile(resolvedPath); err != nil {
		return processFilesystemError(err)
	}
	return 0
}

func processSymlinkAt(filesystem VirtualFileSystem, workingDirectory, target, linkPath string, dirfd uint64) uint64 {
	if target == "" || len(target) > processMaxPathBytes || strings.IndexByte(target, 0) >= 0 {
		return ^uint64(21) // -EINVAL
	}
	resolvedPath, errno := processResolveAtPath(linkPath, workingDirectory, dirfd)
	if errno != 0 {
		return errno
	}
	if filesystem == nil {
		return ^uint64(29) // -EROFS
	}
	symlinkFilesystem, ok := filesystem.(VirtualSymlinkFileSystem)
	if !ok {
		return ^uint64(29) // -EROFS
	}
	if err := symlinkFilesystem.Symlink(target, resolvedPath); err != nil {
		return processFilesystemError(err)
	}
	return 0
}

func processRenameAt(filesystem VirtualFileSystem, workingDirectory, oldPath string, oldDirFD uint64, newPath string, newDirFD uint64) uint64 {
	resolvedOld, errno := processResolveAtPath(oldPath, workingDirectory, oldDirFD)
	if errno != 0 {
		return errno
	}
	resolvedNew, errno := processResolveAtPath(newPath, workingDirectory, newDirFD)
	if errno != 0 {
		return errno
	}
	if filesystem == nil {
		return ^uint64(29) // -EROFS
	}
	renameFilesystem, ok := filesystem.(VirtualRenameFileSystem)
	if !ok {
		return ^uint64(29) // -EROFS
	}
	if err := renameFilesystem.RenameProcessPath(resolvedOld, resolvedNew); err != nil {
		return processFilesystemError(err)
	}
	return 0
}

func processOpenAt(cpu *CPU, result *ProcessResult, filesystem VirtualFileSystem, workingDirectory, guestPath string, dirfd, flags, modeArg uint64) uint64 {
	access := flags & linuxOAccess
	if access == 3 {
		return ^uint64(21) // -EINVAL
	}
	allowedFlags := linuxOAccess | linuxOCreate | linuxOExcl | linuxOTrunc | linuxOAppend |
		linuxOCloexec | linuxOLargeFile | linuxONoCtty | linuxONonblock | linuxODirectory
	if flags & ^allowedFlags != 0 {
		return ^uint64(21) // -EINVAL
	}
	writeFilesystem, canWrite := filesystem.(VirtualProcessWriteFileSystem)
	writeRequested := access != 0 || flags&(linuxOCreate|linuxOTrunc) != 0
	resolvedPath, errno := processResolveAtPath(guestPath, workingDirectory, dirfd)
	if errno != 0 {
		return errno
	}
	if filesystem == nil {
		appendMissingProcessPath(result, resolvedPath)
		if writeRequested {
			return ^uint64(29) // -EROFS: no guest writer is attached
		}
		return ^uint64(1) // -ENOENT: the process has no attached guest filesystem
	}
	if len(result.openFiles) >= processMaxOpenFiles {
		return ^uint64(23) // -ENFILE
	}
	var statInfo VirtualPathInfo
	statKnown := false
	if statFilesystem, ok := filesystem.(VirtualStatFileSystem); ok {
		info, statErr := statFilesystem.Stat(resolvedPath)
		if statErr == nil {
			statInfo, statKnown = info, true
		} else if !errors.Is(statErr, fs.ErrNotExist) {
			return processFilesystemError(statErr)
		}
	}
	if statKnown && statInfo.IsDir {
		if access != 0 || writeRequested {
			return ^uint64(20) // -EISDIR
		}
		directoryFilesystem, ok := filesystem.(VirtualProcessDirectoryFileSystem)
		if !ok {
			return ^uint64(95) // -EOPNOTSUPP: the guest VFS cannot enumerate directories
		}
		entries, err := directoryFilesystem.ReadProcessDir(resolvedPath)
		if err != nil {
			return processFilesystemError(err)
		}
		if len(entries) > processMaxDirectoryEntries {
			return ^uint64(6) // -E2BIG
		}
		entries = append([]VirtualProcessDirEntry(nil), entries...)
		entryBytes := 0
		for index, entry := range entries {
			if !validProcessDirEntryName(entry.Name) {
				return ^uint64(4) // -EIO: malformed guest directory entry
			}
			if len(entry.Name)+24 > processMaxDirectoryEntryBytes-entryBytes {
				return ^uint64(6) // -E2BIG
			}
			entryBytes += len(entry.Name) + 24
			if entry.Inode == 0 {
				entries[index].Inode = processGuestInode(path.Join(resolvedPath, entry.Name))
			}
		}
		if uint64(entryBytes) > processMaxOpenFileBytes-result.openFileBytes {
			return ^uint64(11) // -ENOMEM: process-owned directory snapshot budget exhausted
		}
		fd := processAllocateOpenFile(result, &processGuestFile{
			path: resolvedPath, inode: processGuestInode(resolvedPath), mode: processStatMode(statInfo),
			readable: true, directory: true, dirEntries: entries, dirEntryBytes: uint64(entryBytes),
		})
		result.openFileBytes += uint64(entryBytes)
		return fd
	}
	if flags&linuxODirectory != 0 && statKnown {
		return ^uint64(20) // -ENOTDIR
	}
	contents, err := processReadGuestFile(filesystem, resolvedPath)
	exists := err == nil
	if err != nil && !(flags&linuxOCreate != 0 && errors.Is(err, fs.ErrNotExist)) {
		appendMissingProcessPath(result, resolvedPath)
		return processFilesystemError(err)
	}
	if err != nil && statKnown {
		return processFilesystemError(err)
	}
	if flags&linuxODirectory != 0 {
		if !exists {
			return ^uint64(1) // -ENOENT
		}
		return ^uint64(20) // -ENOTDIR
	}
	if exists {
		if flags&linuxOCreate != 0 && flags&linuxOExcl != 0 {
			return ^uint64(16) // -EEXIST
		}
	} else {
		contents = nil
	}
	mutatesExisting := exists && (access == linuxOWriteOnly || access == linuxOReadWrite || flags&linuxOTrunc != 0)
	createsFile := !exists && flags&linuxOCreate != 0
	if (mutatesExisting || createsFile) && !canWrite {
		return ^uint64(29) // -EROFS: the attached guest filesystem is read-only
	}
	if len(contents) > MaxProcessFileBytes {
		return ^uint64(26) // -EFBIG
	}
	mode := uint32(0x8000 | 0o444) // regular file, read-only fallback metadata
	if exists {
		if statKnown {
			mode = processStatMode(statInfo)
		} else if canWrite {
			mode = 0x8000 | 0o666 // writable filesystems without stat metadata use a permissive fallback
		}
	} else {
		umask := result.umask
		if !result.umaskSet {
			umask = 0o22
		}
		mode = 0x8000 | uint32(modeArg)&0o7777&^umask
	}
	if mutatesExisting && mode&0o200 == 0 {
		return ^uint64(13) // -EACCES: the guest process cannot write this file
	}
	if flags&linuxOTrunc != 0 {
		contents = nil
	}
	projectedOpenBytes := result.openFileBytes
	if flags&linuxOTrunc != 0 && exists {
		var withinLimit bool
		projectedOpenBytes, withinLimit = processOpenFileBytesAfterReplacement(result, resolvedPath, 0)
		if !withinLimit {
			return ^uint64(11) // -ENOMEM: process-owned file cache budget exhausted
		}
	}
	if projectedOpenBytes > processMaxOpenFileBytes || uint64(len(contents)) > processMaxOpenFileBytes-projectedOpenBytes {
		return ^uint64(11) // -ENOMEM: process-owned file cache budget exhausted
	}
	if !exists || flags&linuxOTrunc != 0 {
		if err := writeFilesystem.WriteProcessFile(resolvedPath, nil, mode&0o7777); err != nil {
			return processFilesystemError(err)
		}
	}
	if flags&linuxOTrunc != 0 && exists {
		processReplaceOpenFileContents(result, resolvedPath, nil, mode, projectedOpenBytes)
	} else {
		result.openFileBytes = projectedOpenBytes
	}
	file := &processGuestFile{
		path: resolvedPath, data: cloneProcessFileBytes(contents), inode: processGuestInode(resolvedPath), mode: mode,
		readable: access != linuxOWriteOnly, writable: access == linuxOWriteOnly || access == linuxOReadWrite,
		append: flags&linuxOAppend != 0,
	}
	fd := processAllocateOpenFile(result, file)
	result.openFileBytes += uint64(len(file.data))
	return fd
}

func processAllocateOpenFile(result *ProcessResult, file *processGuestFile) uint64 {
	if result.openFiles == nil {
		result.openFiles = make(map[uint64]*processGuestFile)
	}
	fd := uint64(3)
	for result.openFiles[fd] != nil {
		fd++
	}
	result.openFiles[fd] = file
	return fd
}

func processReadGuestFile(filesystem VirtualFileSystem, guestPath string) ([]byte, error) {
	if pseudo, ok := filesystem.(VirtualPseudoFileSystem); ok {
		data, handled, err := pseudo.ReadPseudoFile(guestPath)
		if err != nil || handled {
			return data, err
		}
	}
	if processFilesystem, ok := filesystem.(VirtualProcessFileSystem); ok {
		return processFilesystem.ReadProcessFile(guestPath)
	}
	return filesystem.ReadFile(guestPath)
}

func appendMissingProcessPath(result *ProcessResult, guestPath string) {
	if len(result.MissingPaths) < processMaxMissingPaths {
		result.MissingPaths = append(result.MissingPaths, guestPath)
	}
}

func processStatMode(info VirtualPathInfo) uint32 {
	if info.Mode&0xf000 != 0 {
		return info.Mode
	}
	permissions := info.Mode & 0o7777
	if permissions == 0 {
		if info.IsDir {
			permissions = 0o555
		} else if info.IsExecutable {
			permissions = 0o555
		} else {
			permissions = 0o444
		}
	}
	if info.IsDir {
		return 0x4000 | permissions
	}
	return 0x8000 | permissions
}

func processResolveAtPath(guestPath, workingDirectory string, dirfd uint64) (string, uint64) {
	if guestPath == "" {
		return "", ^uint64(1) // -ENOENT
	}
	if len(guestPath) > processMaxPathBytes || strings.IndexByte(guestPath, 0) >= 0 {
		return "", ^uint64(21) // -EINVAL
	}
	resolvedPath := guestPath
	if !path.IsAbs(guestPath) {
		if dirfd != linuxATFDCWD {
			return "", ^uint64(8) // -EBADF: directory descriptors are not modeled
		}
		if workingDirectory == "" {
			workingDirectory = "/"
		}
		if !path.IsAbs(workingDirectory) {
			return "", ^uint64(21) // -EINVAL
		}
		resolvedPath = path.Join(workingDirectory, guestPath)
	}
	resolvedPath = path.Clean(resolvedPath)
	if len(resolvedPath) > processMaxPathBytes {
		return "", ^uint64(21) // -EINVAL
	}
	return resolvedPath, 0
}

func processRead(cpu *CPU, result *ProcessResult, fd, address, count uint64) uint64 {
	if result.closedFDs[fd] {
		return ^uint64(8) // -EBADF
	}
	if fd == 0 {
		return 0 // stdin is currently an empty guest stream
	}
	if fd < 3 || result.openFiles == nil || result.openFiles[fd] == nil {
		return ^uint64(8) // -EBADF
	}
	file := result.openFiles[fd]
	if file.directory {
		return ^uint64(20) // -EISDIR
	}
	if !file.readable {
		return ^uint64(8) // -EBADF
	}
	if count == 0 {
		return 0
	}
	if file.offset >= int64(len(file.data)) {
		return 0
	}
	readCount := min(count, processMaxWriteBytes)
	remaining := uint64(int64(len(file.data)) - file.offset)
	readCount = min(readCount, remaining)
	contents := file.data[file.offset : file.offset+int64(readCount)]
	if err := cpu.Memory.Write(address, contents); err != nil {
		return ^uint64(13) // -EFAULT
	}
	file.offset += int64(readCount)
	return readCount
}

func processGetdents64(cpu *CPU, result *ProcessResult, fd, address, count uint64) uint64 {
	if result.closedFDs[fd] {
		return ^uint64(8) // -EBADF
	}
	if fd < 3 || result.openFiles == nil || result.openFiles[fd] == nil {
		return ^uint64(8) // -EBADF
	}
	directory := result.openFiles[fd]
	if !directory.directory {
		return ^uint64(19) // -ENOTDIR
	}
	if !directory.readable {
		return ^uint64(8) // -EBADF
	}
	if count == 0 {
		return ^uint64(21) // -EINVAL: no dirent can fit
	}
	bufferLimit := min(count, uint64(processMaxWriteBytes))
	buffer := make([]byte, 0, int(bufferLimit))
	entryCount := int64(len(directory.dirEntries) + 2) // Linux directory streams include . and ..
	position := directory.dirOffset
	for position < entryCount {
		entry := processDirectoryEntryAt(directory, position)
		name := []byte(entry.Name)
		recordSize := (19 + len(name) + 1 + 7) &^ 7
		if uint64(recordSize) > bufferLimit-uint64(len(buffer)) {
			if len(buffer) == 0 {
				return ^uint64(21) // -EINVAL: buffer cannot fit one dirent
			}
			break
		}
		record := make([]byte, recordSize)
		binary.LittleEndian.PutUint64(record[0:8], entry.Inode)
		binary.LittleEndian.PutUint64(record[8:16], uint64(position+1))
		binary.LittleEndian.PutUint16(record[16:18], uint16(recordSize))
		record[18] = processDirectoryEntryType(entry.Mode)
		copy(record[19:], name)
		buffer = append(buffer, record...)
		position++
	}
	if len(buffer) == 0 {
		return 0
	}
	if err := cpu.Memory.Write(address, buffer); err != nil {
		return ^uint64(13) // -EFAULT
	}
	directory.dirOffset = position
	return uint64(len(buffer))
}

func processGetrandom(cpu *CPU, address, count, flags uint64) uint64 {
	if flags&^uint64(0x7) != 0 {
		return ^uint64(21) // -EINVAL
	}
	if count == 0 {
		return 0
	}
	readCount := min(count, uint64(processMaxWriteBytes))
	data := make([]byte, int(readCount))
	if _, err := rand.Read(data); err != nil {
		return ^uint64(4) // -EIO
	}
	if err := cpu.Memory.Write(address, data); err != nil {
		return ^uint64(13) // -EFAULT
	}
	return readCount
}

func processDirectoryEntryAt(directory *processGuestFile, position int64) VirtualProcessDirEntry {
	switch position {
	case 0:
		return VirtualProcessDirEntry{Name: ".", Mode: 0x4000, Inode: directory.inode}
	case 1:
		parent := path.Dir(directory.path)
		return VirtualProcessDirEntry{Name: "..", Mode: 0x4000, Inode: processGuestInode(parent)}
	default:
		return directory.dirEntries[position-2]
	}
}

func processDirectoryEntryType(mode uint32) byte {
	switch mode & 0xf000 {
	case 0x1000:
		return 1 // DT_FIFO
	case 0x2000:
		return 2 // DT_CHR
	case 0x4000:
		return 4 // DT_DIR
	case 0x6000:
		return 6 // DT_BLK
	case 0x8000:
		return 8 // DT_REG
	case 0xa000:
		return 10 // DT_LNK
	case 0xc000:
		return 12 // DT_SOCK
	default:
		return 0 // DT_UNKNOWN
	}
}

func validProcessDirEntryName(name string) bool {
	return name != "" && name != "." && name != ".." && len(name) <= 255 &&
		!strings.ContainsAny(name, "/\x00")
}

func processWrite(cpu *CPU, result *ProcessResult, filesystem VirtualFileSystem, fd, address, count uint64) uint64 {
	if result.closedFDs[fd] {
		return ^uint64(8) // -EBADF
	}
	if fd == 1 || fd == 2 {
		if count == 0 {
			return 0
		}
		if count > processMaxWriteBytes {
			return ^uint64(21) // -EINVAL
		}
		output := &result.Stdout
		if fd == 2 {
			output = &result.Stderr
		}
		remaining := processMaxOutputBytes - len(*output)
		if remaining <= 0 {
			return ^uint64(27) // -ENOSPC
		}
		accepted := int(count)
		if accepted > remaining {
			accepted = remaining
		}
		data := make([]byte, accepted)
		if err := cpu.Memory.Read(address, data); err != nil {
			return ^uint64(13) // -EFAULT
		}
		*output = append(*output, data...)
		return uint64(accepted)
	}
	if fd < 3 || result.openFiles == nil || result.openFiles[fd] == nil {
		return ^uint64(8) // -EBADF
	}
	file := result.openFiles[fd]
	if file.directory {
		return ^uint64(20) // -EISDIR
	}
	if !file.writable {
		return ^uint64(8) // -EBADF
	}
	if count == 0 {
		return 0
	}
	if count > processMaxWriteBytes {
		return ^uint64(21) // -EINVAL
	}
	data := make([]byte, int(count))
	if err := cpu.Memory.Read(address, data); err != nil {
		return ^uint64(13) // -EFAULT
	}
	start := file.offset
	if file.append {
		start = int64(len(file.data))
	}
	if start < 0 || start > int64(MaxProcessFileBytes)-int64(len(data)) {
		return ^uint64(26) // -EFBIG
	}
	end := start + int64(len(data))
	newSize := int64(len(file.data))
	if end > newSize {
		newSize = end
	}
	if uint64(newSize) > processMaxOpenFileBytes {
		return ^uint64(11) // -ENOMEM: process-owned file cache budget exhausted
	}
	projectedOpenBytes, withinLimit := processOpenFileBytesAfterReplacement(result, file.path, uint64(newSize))
	if !withinLimit {
		return ^uint64(11) // -ENOMEM: process-owned file cache budget exhausted
	}
	writeFilesystem, ok := filesystem.(VirtualProcessWriteFileSystem)
	if !ok {
		return ^uint64(29) // -EROFS: the file has no guest writer
	}
	contents := make([]byte, int(newSize))
	copy(contents, file.data)
	copy(contents[start:end], data)
	if err := writeFilesystem.WriteProcessFile(file.path, contents, file.mode&0o7777); err != nil {
		return processFilesystemError(err)
	}
	processReplaceOpenFileContents(result, file.path, contents, file.mode, projectedOpenBytes)
	file.offset = end
	return uint64(len(data))
}

func processOpenFileBytesAfterReplacement(result *ProcessResult, guestPath string, replacementSize uint64) (uint64, bool) {
	if result.openFileBytes > processMaxOpenFileBytes {
		return 0, false
	}
	projected := result.openFileBytes
	if result.openFiles == nil {
		return projected, true
	}
	for _, file := range result.openFiles {
		if file == nil || file.path != guestPath {
			continue
		}
		oldSize := uint64(len(file.data)) + file.dirEntryBytes
		if oldSize > projected {
			return 0, false
		}
		projected -= oldSize
		if replacementSize > processMaxOpenFileBytes-projected {
			return 0, false
		}
		projected += replacementSize
	}
	return projected, true
}

func processReplaceOpenFileContents(result *ProcessResult, guestPath string, contents []byte, mode uint32, projectedBytes uint64) {
	if result.openFiles != nil {
		for _, file := range result.openFiles {
			if file == nil || file.path != guestPath {
				continue
			}
			file.data = cloneProcessFileBytes(contents)
			file.mode = mode
		}
	}
	result.openFileBytes = projectedBytes
}

func cloneProcessFileBytes(contents []byte) []byte {
	if len(contents) == 0 {
		return nil
	}
	clone := make([]byte, len(contents))
	copy(clone, contents)
	return clone
}

func processFstat(cpu *CPU, result *ProcessResult, fd, address uint64) uint64 {
	if result.closedFDs[fd] {
		return ^uint64(8) // -EBADF
	}
	var size int64
	var mode uint32
	if fd <= 2 {
		mode = 0x2000 | 0o600 // S_IFCHR | 0600
	} else {
		file := result.openFiles[fd]
		if file == nil {
			return ^uint64(8) // -EBADF
		}
		size = int64(len(file.data))
		mode = file.mode
		if mode == 0 {
			mode = 0x8000 | 0o444 // S_IFREG | 0444
		}
	}
	inode := fd + 1
	if fd > 2 {
		inode = result.openFiles[fd].inode
	}
	if err := writeProcessStat(cpu.Memory, address, inode, uint64(size), mode); err != nil {
		return ^uint64(13) // -EFAULT
	}
	return 0
}

func processNewfstatAt(cpu *CPU, result *ProcessResult, filesystem VirtualFileSystem, workingDirectory, guestPath string, dirfd, address, flags uint64) uint64 {
	if flags & ^(linuxATEmptyPath|linuxATSymlinkNoFollow) != 0 {
		return ^uint64(21) // -EINVAL
	}
	if guestPath == "" {
		if flags&linuxATEmptyPath == 0 {
			return ^uint64(1) // -ENOENT
		}
		return processFstat(cpu, result, dirfd, address)
	}
	resolvedPath, errno := processResolveAtPath(guestPath, workingDirectory, dirfd)
	if errno != 0 {
		return errno
	}
	if filesystem == nil {
		appendMissingProcessPath(result, resolvedPath)
		return ^uint64(1) // -ENOENT
	}
	var info VirtualPathInfo
	var err error
	if flags&linuxATSymlinkNoFollow != 0 {
		lstatFilesystem, ok := filesystem.(VirtualLstatFileSystem)
		if !ok {
			return ^uint64(95) // -EOPNOTSUPP: final symlink metadata is unavailable
		}
		info, err = lstatFilesystem.Lstat(resolvedPath)
	} else if statFilesystem, ok := filesystem.(VirtualStatFileSystem); ok {
		info, err = statFilesystem.Stat(resolvedPath)
	} else {
		var contents []byte
		contents, err = processReadGuestFile(filesystem, resolvedPath)
		if err == nil {
			info = VirtualPathInfo{Size: uint64(len(contents)), Mode: 0x8000 | 0o444}
		}
	}
	if err != nil {
		appendMissingProcessPath(result, resolvedPath)
		return processFilesystemError(err)
	}
	if err := writeProcessStat(cpu.Memory, address, processGuestInode(resolvedPath), info.Size, processStatMode(info)); err != nil {
		return ^uint64(13) // -EFAULT
	}
	return 0
}

func processGuestInode(guestPath string) uint64 {
	hash := uint64(14695981039346656037)
	for i := 0; i < len(guestPath); i++ {
		hash ^= uint64(guestPath[i])
		hash *= 1099511628211
	}
	return hash
}

func writeProcessStat(memory *Memory, address, inode, size uint64, mode uint32) error {
	stat := make([]byte, 128) // Linux AArch64 struct stat
	binary.LittleEndian.PutUint64(stat[8:], inode)
	binary.LittleEndian.PutUint32(stat[16:], mode)
	binary.LittleEndian.PutUint32(stat[20:], 1)
	binary.LittleEndian.PutUint32(stat[24:], 10000)
	binary.LittleEndian.PutUint32(stat[28:], 10000)
	binary.LittleEndian.PutUint64(stat[48:], size)
	binary.LittleEndian.PutUint32(stat[56:], 4096)
	binary.LittleEndian.PutUint64(stat[64:], (size+511)/512)
	return memory.Write(address, stat)
}

func processFilesystemError(err error) uint64 {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return ^uint64(1) // -ENOENT
	case errors.Is(err, fs.ErrPermission):
		return ^uint64(12) // -EACCES
	case errors.Is(err, fs.ErrExist):
		return ^uint64(16) // -EEXIST
	case errors.Is(err, fs.ErrInvalid):
		return ^uint64(21) // -EINVAL
	case errors.Is(err, syscall.ENOTDIR):
		return ^uint64(19) // -ENOTDIR
	case errors.Is(err, syscall.EISDIR):
		return ^uint64(20) // -EISDIR
	case errors.Is(err, syscall.ENOTEMPTY):
		return ^uint64(39) // -ENOTEMPTY
	case errors.Is(err, ErrVirtualShellSourceTooLarge):
		return ^uint64(26) // -EFBIG
	default:
		return ^uint64(4) // -EIO
	}
}

func readGuestCString(memory *Memory, address uint64, limit int) (string, error) {
	if memory == nil || address == 0 || limit <= 0 {
		return "", fmt.Errorf("invalid guest string address or limit")
	}
	value := make([]byte, 0, min(limit, 128))
	for offset := 0; offset < limit; offset++ {
		byteValue, err := memory.ReadUint(address+uint64(offset), 1)
		if err != nil {
			return "", err
		}
		if byteValue == 0 {
			return string(value), nil
		}
		value = append(value, byte(byteValue))
	}
	return "", fmt.Errorf("guest string at %#x exceeds %d bytes", address, limit)
}
