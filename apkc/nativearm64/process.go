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
	"strconv"
	"strings"
	"syscall"
)

const (
	virtualProcessEpochSeconds    = uint64(1_700_000_000)
	processImageBase              = uint64(0x40000000)
	processStackBase              = uint64(0x70000000)
	processStackSize              = 1 << 20
	processMaxArgs                = 256
	processMaxEnv                 = 256
	processMaxAuxv                = 64
	processMaxStringBytes         = 64 << 10
	processMaxWriteBytes          = 64 << 10
	processMaxOutputBytes         = 1 << 20
	processMaxPathBytes           = 4096
	processMaxMissingPaths        = 256
	processMaxOpenFiles           = 256
	processMaxDirectoryEntries    = 4096
	processMaxDirectoryEntryBytes = 1 << 20
	processMaxOpenFileBytes       = 128 << 20
	processMaxIOVecs              = 1024
	MaxProcessFileBytes           = 128 << 20
	linuxATFDCWD                  = ^uint64(99)
	linuxATFDCWDTruncated         = uint64(0xffffff9c)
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
	linuxFDGet                    = uint64(1)
	linuxFDSet                    = uint64(2)
	linuxFLGet                    = uint64(3)
	linuxFLSet                    = uint64(4)
	linuxFDup                     = uint64(0)
	linuxFDupCloseOnExec          = uint64(1030)
	linuxFDCloseOnExec            = uint64(1)
	linuxODirectory               = uint64(0x4000)
	linuxOPath                    = uint64(0x200000)
	linuxOLargeFile               = uint64(0x8000)
	linuxOCloexec                 = uint64(0x80000)
	processMmapBase               = uint64(0x72000000)
	processMaxMmapBytes           = uint64(8 << 30)
	processGuestAddressLimit      = uint64(1 << 47) // 48-bit AArch64 user virtual address space
	linuxMAPPrivate               = uint64(0x02)
	linuxMAPFixed                 = uint64(0x10)
	linuxMAPAnonymous             = uint64(0x20)
	linuxMAPNoReserve             = uint64(0x4000)
	linuxMAPFixedNoReplace        = uint64(0x100000)
	linuxSSDisable                = uint32(2)
	linuxMinSignalStackSize       = uint64(5120) // AArch64 UAPI MINSIGSTKSZ.
	linuxSignalStackBytes         = 24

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
	linuxATRandom = 25
	linuxATExecFN = 31

	linuxSysOpenAt        = 56
	linuxSysClose         = 57
	linuxSysGetcwd        = 17
	linuxSysFaccessat     = 48
	linuxSysFaccessat2    = 439
	linuxSysGetpid        = 172
	linuxSysGetppid       = 173
	linuxSysGettid        = 178
	linuxSysTgkill        = 131
	linuxSysSigaltstack   = 132
	linuxSysGetpgid       = 155
	linuxSysGetrlimit     = 163
	linuxSysFutex         = 98
	linuxSysDup           = 23
	linuxSysDup3          = 24
	linuxSysPselect6      = 72
	linuxSysClone         = 220
	linuxSysExecve        = 221
	linuxSysReadlinkAt    = 78
	linuxSysWait4         = 260
	linuxSysFsync         = 82
	linuxSysFdatasync     = 83
	linuxSysStatFS        = 43
	linuxSysFstatFS       = 44
	linuxSysUtimensAt     = 88
	linuxSysUnlinkAt      = 35
	linuxSysSymlinkAt     = 36
	linuxSysRenameAt      = 38
	linuxSysMkdirAt       = 34
	linuxSysGetdents64    = 61
	linuxSysLseek         = 62
	linuxSysRead          = 63
	linuxSysChdir         = 49
	linuxSysFchdir        = 50
	linuxSysFchmod        = 52
	linuxSysUname         = 160
	linuxSysIoctl         = 29
	linuxSysGetUID        = 174
	linuxSysGetEUID       = 175
	linuxSysGetGID        = 176
	linuxSysGetEGID       = 177
	linuxSysRtSigaction   = 134
	linuxSysRtSigreturn   = 139
	linuxSysGetTimeOfDay  = 169
	linuxSysFadvise64     = 223
	linuxSysRtSigprocmask = 135
	linuxSysNewfstatAt    = 79
	linuxSysFstat         = 80
	linuxSysGetrandom     = 278
	linuxSysMmap          = 222
	linuxSysMunmap        = 215
	linuxSysMprotect      = 226
	linuxSysFcntl         = 25
	linuxSysPrctl         = 167
	linuxSysUmask         = 166
	linuxSysClockGetTime  = 113
	linuxSysSocket        = 198
	linuxSysConnect       = 203
	linuxSysGetsockname   = 204
	linuxSysGetpeername   = 205
	linuxSysSetTidAddress = 96
	linuxSysWrite         = 64
	linuxSysWritev        = 66
	linuxSysExit          = 93
	linuxSysExitGroup     = 94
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
	ExitCode             int32
	GuestUID             int32 `json:"-"`
	GuestGID             int32 `json:"-"`
	GuestPID             int32 `json:"-"`
	GuestPPID            int32 `json:"-"`
	Stdout               []byte
	Stderr               []byte
	MissingPaths         []string
	GuestELFAttempts     []VirtualGuestELFAttempt `json:"-"`
	GuestSystemLogs      []GuestSystemLogEntry    `json:"-"`
	Steps                uint64
	WorkingDirectory     string `json:"-"`
	standardCloseOnExec  [3]bool
	standardNonblock     [3]bool
	fdCloseOnExec        map[uint64]bool
	fdAliases            map[uint64]uint64
	fdAliasFiles         map[uint64]*processGuestFile
	mmapNext             uint64
	mmapBytes            uint64
	mmapRegions          []processGuestMapping
	umask                uint32
	umaskSet             bool
	openFiles            map[uint64]*processGuestFile
	statTimes            map[string]processStatTimes
	signalActions        map[uint64]processSignalAction
	closedFDs            map[uint64]bool
	openFileBytes        uint64
	FailedSyscall        ProcessSyscallFailure `json:"-"`
	signalMask           uint64
	children             map[int32]*guestChildProcess
	clearTIDAddress      uint64
	terminal             bool
	terminalRows         uint16
	terminalColumns      uint16
	terminalEcho         bool
	terminalCanonical    bool
	signalStack          processSignalStack
	pendingSignals       uint64
	signalRestoreMask    uint64
	signalRestoreMaskSet bool
	signalFrames         []uint64
	signalOnAltStack     bool
	stdinData            []byte
	stdinEOF             bool
	blocked              bool
	pendingWait          *processWaitState
	execution            *LinkedProcessExecution
}

// ProcessSyscallFailure records the last errno returned to a process that exits unsuccessfully.
// It is diagnostic metadata only; it does not change syscall results or guest control flow.
type ProcessSyscallFailure struct {
	Number uint16
	Errno  uint16
	Args   [4]uint64 `json:"-"`
	Path   string    `json:"-"`
}

type processGuestFile struct {
	path          string
	data          []byte
	size          uint64
	offset        int64
	inode         uint64
	mode          uint32
	readable      bool
	writable      bool
	append        bool
	nonblock      bool
	directory     bool
	pathOnly      bool
	dirEntries    []VirtualProcessDirEntry
	dirOffset     int64
	dirEntryBytes uint64
	times         processStatTimes
	socket        bool
	socketDomain  uint64
	socketType    uint64
	binder        *guestBinderDevice
}

type processStatTimes struct {
	atimeSec  int64
	atimeNsec int64
	mtimeSec  int64
	mtimeNsec int64
	ctimeSec  int64
	ctimeNsec int64
}

type processSignalAction struct {
	handler  uint64
	flags    uint64
	restorer uint64
	mask     uint64
}

type processSignalStack struct {
	sp    uint64
	size  uint64
	flags uint32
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
	if err := memory.MapImage(image); err != nil {
		return nil, fmt.Errorf("map standalone PIE: %w", err)
	}
	stack := make([]byte, processStackSize)
	if err := memory.Map(processStackBase, stack); err != nil {
		return nil, fmt.Errorf("map process stack: %w", err)
	}
	entry := image.Base + info.Entry
	stackPointer, err := buildInitialProcessStack(memory, processStackBase, processStackSize,
		argv, envp, initialProcessAuxv(info, entry, 10000, 10000))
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

func initialProcessAuxv(info *ExecutableInfo, entry, uid, gid uint64) []initialStackAux {
	return []initialStackAux{
		{tag: linuxATPHDR, value: info.ProgramHeaderVA + processImageBase},
		{tag: linuxATPHENT, value: uint64(info.ProgramHeaderSz)},
		{tag: linuxATPHNUM, value: uint64(info.ProgramHeaders)},
		{tag: linuxATPageSz, value: pageSize},
		{tag: linuxATBase, value: 0},
		{tag: linuxATEntry, value: entry},
		{tag: linuxATUID, value: uid},
		{tag: linuxATEUID, value: uid},
		{tag: linuxATGID, value: gid},
		{tag: linuxATEGID, value: gid},
		{tag: linuxATRandom},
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
	for index := range auxv {
		if auxv[index].tag != linuxATRandom {
			continue
		}
		var randomBytes [16]byte
		if _, err := rand.Read(randomBytes[:]); err != nil {
			return 0, fmt.Errorf("read process startup randomness: %w", err)
		}
		cursor &^= 15
		if cursor < base || uint64(len(randomBytes)) > cursor-base {
			return 0, fmt.Errorf("initial process random bytes exceed mapped stack")
		}
		cursor -= uint64(len(randomBytes))
		if err := memory.Write(cursor, randomBytes[:]); err != nil {
			return 0, fmt.Errorf("write process startup randomness: %w", err)
		}
		auxv[index].value = cursor
		break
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

func readInitialProcessAuxvValue(memory *Memory, stackPointer, wantedTag uint64) (uint64, error) {
	if memory == nil || stackPointer == 0 || stackPointer > math.MaxUint64-8 {
		return 0, fmt.Errorf("invalid initial process stack pointer")
	}
	argc, err := memory.ReadUint(stackPointer, 8)
	if err != nil {
		return 0, fmt.Errorf("read initial process argc %d: %w", argc, err)
	}
	if argc > processMaxArgs || argc > math.MaxUint64/8-2 {
		return 0, fmt.Errorf("invalid initial process argc %d", argc)
	}
	vectorBytes := (argc + 2) * 8
	if vectorBytes > math.MaxUint64-stackPointer {
		return 0, fmt.Errorf("initial process envp pointer overflow")
	}
	envp := stackPointer + vectorBytes
	foundEnd := false
	for index := uint64(0); index <= processMaxEnv; index++ {
		if envp > math.MaxUint64-index*8 {
			return 0, fmt.Errorf("initial process envp pointer overflow")
		}
		entry, err := memory.ReadUint(envp+index*8, 8)
		if err != nil {
			return 0, fmt.Errorf("read initial process envp[%d]: %w", index, err)
		}
		if entry == 0 {
			if envp+index*8 > math.MaxUint64-8 {
				return 0, fmt.Errorf("initial process auxv pointer overflow")
			}
			envp += (index + 1) * 8
			foundEnd = true
			break
		}
	}
	if !foundEnd {
		return 0, fmt.Errorf("initial process envp has no terminator")
	}
	for index := uint64(0); index < processMaxAuxv; index++ {
		if envp > math.MaxUint64-index*16-8 {
			return 0, fmt.Errorf("initial process auxv pointer overflow")
		}
		address := envp + index*16
		tag, err := memory.ReadUint(address, 8)
		if err != nil {
			return 0, fmt.Errorf("read initial process auxv tag %d: %w", index, err)
		}
		if tag == linuxATNull {
			break
		}
		if tag == wantedTag {
			value, err := memory.ReadUint(address+8, 8)
			if err != nil {
				return 0, fmt.Errorf("read initial process auxv value for tag %d: %w", tag, err)
			}
			return value, nil
		}
	}
	return 0, fmt.Errorf("initial process auxv has no tag %d", wantedTag)
}

func handleProcessSyscall(cpu *CPU, result *ProcessResult) (bool, error) {
	return handleProcessSyscallWithFilesystem(cpu, result, nil, "/")
}

func handleProcessSyscallWithFilesystem(cpu *CPU, result *ProcessResult, filesystem VirtualFileSystem, workingDirectory string) (bool, error) {
	if result != nil && result.WorkingDirectory != "" {
		workingDirectory = result.WorkingDirectory
	}
	switch cpu.X[8] {
	case linuxSysSetTidAddress:
		if result != nil {
			result.clearTIDAddress = cpu.X[0]
			if result.GuestPID > 0 {
				cpu.X[0] = uint64(result.GuestPID)
			} else {
				cpu.X[0] = 1000
			}
		} else {
			cpu.X[0] = 1000
		}
		return false, nil
	case linuxSysTgkill:
		stop, syscallResult := processTgkill(result, cpu.X[0], cpu.X[1], cpu.X[2])
		cpu.X[0] = syscallResult
		if stop {
			clearProcessTID(cpu, result)
			return true, nil
		}
		return processDeliverPendingSignal(cpu, result)
	case linuxSysSocket:
		cpu.X[0] = processSocket(result, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysConnect:
		cpu.X[0] = processSocketConnect(cpu, result, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysGetsockname:
		cpu.X[0] = processSocketName(cpu, result, cpu.X[0], cpu.X[1], cpu.X[2], false)
		return false, nil
	case linuxSysGetpeername:
		cpu.X[0] = processSocketName(cpu, result, cpu.X[0], cpu.X[1], cpu.X[2], true)
		return false, nil
	case linuxSysGetcwd:
		cpu.X[0] = processGetcwd(cpu, workingDirectory)
		return false, nil
	case linuxSysFaccessat:
		guestPath, err := readGuestCString(cpu.Memory, cpu.X[1], processMaxPathBytes)
		if err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = processFaccessAt(cpu, result, filesystem, workingDirectory,
			guestPath, cpu.X[0], cpu.X[2], 0)
		return false, nil
	case linuxSysFaccessat2:
		guestPath, err := readGuestCString(cpu.Memory, cpu.X[1], processMaxPathBytes)
		if err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = processFaccessAt(cpu, result, filesystem, workingDirectory,
			guestPath, cpu.X[0], cpu.X[2], cpu.X[3])
		return false, nil
	case linuxSysGetpid:
		if result != nil && result.GuestPID > 0 {
			cpu.X[0] = uint64(result.GuestPID)
		} else {
			cpu.X[0] = 1000
		}
		return false, nil
	case linuxSysGetppid:
		if result != nil && result.GuestPPID > 0 {
			cpu.X[0] = uint64(result.GuestPPID)
		} else {
			cpu.X[0] = 1
		}
		return false, nil
	case linuxSysGettid:
		if result != nil && result.GuestPID > 0 {
			cpu.X[0] = uint64(result.GuestPID)
		} else {
			cpu.X[0] = 1000
		}
		return false, nil
	case linuxSysGetpgid:
		currentPID := int32(1000)
		if result != nil && result.GuestPID > 0 {
			currentPID = result.GuestPID
		}
		pid := int32(uint32(cpu.X[0]))
		if pid == 0 {
			pid = currentPID
		}
		if pid != currentPID {
			cpu.X[0] = ^uint64(2) // -ESRCH: only the current guest process is modeled.
			return false, nil
		}
		// The single-process guest runner starts each process group with its own PID.
		cpu.X[0] = uint64(uint32(currentPID))
		return false, nil
	case linuxSysFutex:
		cpu.X[0] = processFutex(cpu, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysGetrlimit:
		resource := cpu.X[0]
		if resource > 15 {
			cpu.X[0] = ^uint64(21) // -EINVAL
			return false, nil
		}
		// The virtual process runner has no host limits to expose. Report Linux's
		// unlimited value for the supported resources until guest setrlimit state exists.
		address := cpu.X[1]
		if address > math.MaxUint64-15 {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		if err := cpu.Memory.WriteUint(address, 8, math.MaxUint64); err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		if err := cpu.Memory.WriteUint(address+8, 8, math.MaxUint64); err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = 0
		return false, nil
	case linuxSysReadlinkAt:
		guestPath, err := readGuestCString(cpu.Memory, cpu.X[1], processMaxPathBytes)
		if err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = processReadlinkAt(cpu, result, filesystem, workingDirectory,
			cpu.X[0], guestPath, cpu.X[2], cpu.X[3])
		return false, nil
	case linuxSysDup:
		cpu.X[0] = processDup(result, cpu.X[0])
		return false, nil
	case linuxSysDup3:
		cpu.X[0] = processDup3(result, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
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
	case linuxSysMprotect:
		address, length, protection := cpu.X[0], cpu.X[1], cpu.X[2]
		const allowedProtection = uint64(0x1 | 0x2 | 0x4) // PROT_READ | PROT_WRITE | PROT_EXEC
		if address%pageSize != 0 || length == 0 || length > math.MaxUint64-(pageSize-1) ||
			protection&^allowedProtection != 0 {
			cpu.X[0] = ^uint64(21) // -EINVAL
			return false, nil
		}
		mappedSize := alignUp(length, pageSize)
		if mappedSize > processMaxMmapBytes || !cpu.Memory.Covers(address, mappedSize) {
			cpu.X[0] = ^uint64(12) // -ENOMEM
			return false, nil
		}
		if err := cpu.Memory.Protect(address, mappedSize, uint8(protection)); err != nil {
			cpu.X[0] = ^uint64(12) // -ENOMEM
			return false, nil
		}
		cpu.X[0] = 0
		return false, nil
	case linuxSysClockGetTime:
		clockID := int32(cpu.X[0])
		if clockID != 0 && clockID != 1 && clockID != 2 && clockID != 3 && clockID != 4 && clockID != 6 && clockID != 7 {
			cpu.X[0] = ^uint64(38) // -ENOSYS until a guest wall-clock provider is attached
			return false, nil
		}
		nanoseconds := cpu.Steps * 1000
		seconds := uint64(0)
		if clockID == 0 { // CLOCK_REALTIME uses the same deterministic epoch as gettimeofday.
			seconds = virtualProcessEpochSeconds
		}
		timespec := make([]byte, 16)
		binary.LittleEndian.PutUint64(timespec[0:8], seconds+nanoseconds/1_000_000_000)
		binary.LittleEndian.PutUint64(timespec[8:16], nanoseconds%1_000_000_000)
		if err := cpu.Memory.Write(cpu.X[1], timespec); err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = 0
		return false, nil
	case linuxSysGetTimeOfDay:
		cpu.X[0] = processGetTimeOfDay(cpu)
		return false, nil
	case linuxSysUname:
		cpu.X[0] = processUname(cpu, cpu.X[0])
		return false, nil
	case linuxSysUtimensAt:
		cpu.X[0] = processUtimensAt(cpu, result, cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3])
		return false, nil
	case linuxSysChdir:
		guestPath, err := readGuestCString(cpu.Memory, cpu.X[0], processMaxPathBytes)
		if err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		resolvedPath, errno := processResolveAtPath(guestPath, workingDirectory, linuxATFDCWD)
		if errno != 0 {
			cpu.X[0] = errno
			return false, nil
		}
		stat, ok := filesystem.(VirtualStatFileSystem)
		if !ok {
			appendMissingProcessPath(result, resolvedPath)
			cpu.X[0] = ^uint64(1) // -ENOENT
			return false, nil
		}
		info, err := stat.Stat(resolvedPath)
		if err != nil {
			appendMissingProcessPath(result, resolvedPath)
			cpu.X[0] = processFilesystemError(err)
			return false, nil
		}
		if !info.IsDir {
			cpu.X[0] = ^uint64(19) // -ENOTDIR
			return false, nil
		}
		if result != nil {
			result.WorkingDirectory = resolvedPath
		}
		cpu.X[0] = 0
		return false, nil
	case linuxSysFchdir:
		fd := uint64(uint32(cpu.X[0]))
		_, directory, ok := processResolveFD(result, fd)
		if !ok || directory == nil {
			cpu.X[0] = ^uint64(8) // -EBADF
			return false, nil
		}
		if !directory.directory {
			cpu.X[0] = ^uint64(19) // -ENOTDIR
			return false, nil
		}
		if directory.path == "" || !path.IsAbs(directory.path) || path.Clean(directory.path) != directory.path {
			cpu.X[0] = ^uint64(22) // -EINVAL
			return false, nil
		}
		result.WorkingDirectory = directory.path
		cpu.X[0] = 0
		return false, nil
	case linuxSysFchmod:
		cpu.X[0] = processFchmod(result, filesystem, cpu.X[0], cpu.X[1])
		return false, nil
	case linuxSysIoctl:
		cpu.X[0] = processIoctl(cpu, result, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysFadvise64:
		cpu.X[0] = processFadvise64(result, cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3])
		return false, nil
	case linuxSysGetUID, linuxSysGetEUID:
		cpu.X[0] = uint64(uint32(result.GuestUID))
		return false, nil
	case linuxSysGetGID, linuxSysGetEGID:
		cpu.X[0] = uint64(uint32(result.GuestGID))
		return false, nil
	case linuxSysRtSigprocmask:
		cpu.X[0] = processRtSigprocmask(cpu, result, cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3])
		if cpu.X[0] >= ^uint64(4094) {
			return false, nil
		}
		return processDeliverPendingSignal(cpu, result)
	case linuxSysSigaltstack:
		cpu.X[0] = processSigaltstack(cpu, result, cpu.X[0], cpu.X[1])
		return false, nil
	case linuxSysRtSigaction:
		cpu.X[0] = processRtSigaction(cpu, result, cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3])
		return false, nil
	case linuxSysRtSigreturn:
		stop := processRtSigreturn(cpu, result)
		if stop {
			return true, nil
		}
		return processDeliverPendingSignal(cpu, result)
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
		fd := uint64(uint32(cpu.X[4]))
		var binder *guestBinderDevice
		if file := result.openFiles[fd]; file != nil {
			binder = file.binder
		}
		anonymousMapping := flags&(linuxMAPPrivate|linuxMAPAnonymous) == (linuxMAPPrivate | linuxMAPAnonymous)
		binderMapping := binder != nil &&
			flags&(linuxMAPPrivate|linuxMAPNoReserve) == (linuxMAPPrivate|linuxMAPNoReserve) &&
			flags&linuxMAPAnonymous == 0 && flags&^(linuxMAPPrivate|linuxMAPNoReserve) == 0 &&
			cpu.X[2] == 1 && length == guestBinderVMSize && cpu.X[5] == 0 && !fixed && !noReplace
		if cpu.X[2]&^uint64(guestAll) != 0 || length == 0 || flags&^allowedFlags != 0 ||
			(!anonymousMapping && !binderMapping) || fixed && noReplace {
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
		if err := cpu.Memory.Reserve(base, mappedSize); err != nil {
			if noReplace {
				cpu.X[0] = ^uint64(16) // -EEXIST
			} else {
				cpu.X[0] = ^uint64(11) // -ENOMEM
			}
			return false, nil
		}
		// A newly reserved region has uniform permissions, including PROT_NONE.
		cpu.Memory.regions[len(cpu.Memory.regions)-1].protection = uint8(cpu.X[2])
		if !fixed && !noReplace {
			result.mmapNext = alignUp(base+mappedSize+pageSize, pageSize)
		}
		result.trackMapping(base, mappedSize)
		if binderMapping {
			binder.mappedBase = base
			binder.mappedSize = mappedSize
		}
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
	case linuxSysMkdirAt:
		guestPath, err := readGuestCString(cpu.Memory, cpu.X[1], processMaxPathBytes)
		if err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		resolvedPath, errno := processResolveAtPathWithFiles(guestPath, workingDirectory, cpu.X[0], result)
		if errno != 0 {
			cpu.X[0] = errno
			return false, nil
		}
		if filesystem == nil {
			cpu.X[0] = ^uint64(29) // -EROFS
			return false, nil
		}
		mkdirFilesystem, ok := filesystem.(VirtualMkdirFileSystem)
		if !ok {
			cpu.X[0] = ^uint64(29) // -EROFS
			return false, nil
		}
		if err := mkdirFilesystem.MkdirAll(resolvedPath); err != nil {
			cpu.X[0] = processFilesystemError(err)
			return false, nil
		}
		cpu.X[0] = 0
		return false, nil
	case linuxSysUnlinkAt:
		guestPath, err := readGuestCString(cpu.Memory, cpu.X[1], processMaxPathBytes)
		if err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = processUnlinkAt(result, filesystem, workingDirectory, guestPath, cpu.X[0], cpu.X[2])
		return false, nil
	case linuxSysSymlinkAt:
		target, targetErr := readGuestCString(cpu.Memory, cpu.X[0], processMaxPathBytes)
		linkPath, linkErr := readGuestCString(cpu.Memory, cpu.X[2], processMaxPathBytes)
		if targetErr != nil || linkErr != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = processSymlinkAt(result, filesystem, workingDirectory, target, linkPath, cpu.X[1])
		return false, nil
	case linuxSysRenameAt:
		oldPath, oldErr := readGuestCString(cpu.Memory, cpu.X[1], processMaxPathBytes)
		newPath, newErr := readGuestCString(cpu.Memory, cpu.X[3], processMaxPathBytes)
		if oldErr != nil || newErr != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = processRenameAt(result, filesystem, workingDirectory, oldPath, cpu.X[0], newPath, cpu.X[2])
		return false, nil
	case linuxSysRead:
		cpu.X[0] = processRead(cpu, result, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysGetdents64:
		cpu.X[0] = processGetdents64(cpu, result, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysFcntl:
		cpu.X[0] = processFcntl(result, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysGetrandom:
		cpu.X[0] = processGetrandom(cpu, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysFstat:
		cpu.X[0] = processFstat(cpu, result, cpu.X[0], cpu.X[1])
		return false, nil
	case linuxSysStatFS:
		guestPath, err := readGuestCString(cpu.Memory, cpu.X[0], processMaxPathBytes)
		if err != nil {
			cpu.X[0] = ^uint64(13) // -EFAULT
			return false, nil
		}
		cpu.X[0] = processStatFS(cpu, result, filesystem, workingDirectory, guestPath, cpu.X[1])
		return false, nil
	case linuxSysFstatFS:
		cpu.X[0] = processFstatFS(cpu, result, cpu.X[0], cpu.X[1])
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
		fd := uint64(uint32(cpu.X[0]))
		if !processFDOpen(result, fd) {
			cpu.X[0] = ^uint64(8) // -EBADF
			return false, nil
		}
		processMarkFDClosed(result, fd)
		cpu.X[0] = 0
		return false, nil
	case linuxSysFsync, linuxSysFdatasync:
		cpu.X[0] = processSyncFile(result, cpu.X[0])
		return false, nil
	case linuxSysLseek:
		cpu.X[0] = processLseek(result, cpu.X[0], int64(cpu.X[1]), cpu.X[2])
		return false, nil
	case linuxSysWrite:
		cpu.X[0] = processWrite(cpu, result, filesystem, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysWritev:
		cpu.X[0] = processWritev(cpu, result, filesystem, cpu.X[0], cpu.X[1], cpu.X[2])
		return false, nil
	case linuxSysExit, linuxSysExitGroup:
		result.ExitCode = int32(uint8(cpu.X[0]))
		clearProcessTID(cpu, result)
		return true, nil
	default:
		return false, fmt.Errorf("unsupported AArch64 guest syscall %d (args %#x, %#x, %#x, %#x)",
			cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3])
	}
}

func clearProcessTID(cpu *CPU, result *ProcessResult) {
	if cpu == nil || cpu.Memory == nil || result == nil || result.clearTIDAddress == 0 {
		return
	}
	_ = cpu.Memory.WriteUint(result.clearTIDAddress, 4, 0)
	result.clearTIDAddress = 0
}

func processGetcwd(cpu *CPU, workingDirectory string) uint64 {
	if workingDirectory == "" {
		workingDirectory = "/"
	}
	if !path.IsAbs(workingDirectory) || path.Clean(workingDirectory) != workingDirectory {
		return ^uint64(22) // -EINVAL
	}
	if len(workingDirectory) >= processMaxPathBytes {
		return ^uint64(36) // -ENAMETOOLONG
	}
	buffer := cpu.X[0]
	bufferSize := cpu.X[1]
	needed := uint64(len(workingDirectory) + 1)
	if bufferSize < needed {
		return ^uint64(34) // -ERANGE
	}
	data := append([]byte(workingDirectory), 0)
	if err := cpu.Memory.Write(buffer, data); err != nil {
		return ^uint64(13) // -EFAULT
	}
	return needed
}

func processSyncFile(result *ProcessResult, fd uint64) uint64 {
	standard, file, ok := processResolveFD(result, fd)
	if !ok {
		return ^uint64(8) // -EBADF
	}
	if file == nil && standard <= 2 {
		return ^uint64(21) // -EINVAL: standard streams are not regular files
	}
	if file == nil {
		return ^uint64(8) // -EBADF
	}
	// Every write syscall has already committed through the guest filesystem capability.
	return 0
}

func processIoctl(cpu *CPU, result *ProcessResult, fd, request, argument uint64) uint64 {
	standard, file, ok := processResolveFD(result, fd)
	if !ok {
		return ^uint64(8) // -EBADF
	}
	if file == nil && standard <= 2 && result.terminal {
		switch request {
		case 0x5401: // TCGETS: a minimally configured canonical terminal.
			var termios [36]byte
			binary.LittleEndian.PutUint32(termios[0:4], 0x100) // ICRNL
			binary.LittleEndian.PutUint32(termios[4:8], 1)     // OPOST
			binary.LittleEndian.PutUint32(termios[8:12], 0x00b0|0x0030|0x0080)
			localFlags := uint32(0x0008 | 0x0002 | 0x0001 | 0x0040 | 0x0080 | 0x0800)
			if !result.terminalEcho {
				localFlags &^= 0x0008
			}
			if !result.terminalCanonical {
				localFlags &^= 0x0002
			}
			binary.LittleEndian.PutUint32(termios[12:16], localFlags)
			if err := cpu.Memory.Write(argument, termios[:]); err != nil {
				return ^uint64(14) // -EFAULT
			}
			return 0
		case 0x5402, 0x5403, 0x5404: // TCSETS, TCSETSW, TCSETSF
			var termios [36]byte
			if err := cpu.Memory.Read(argument, termios[:]); err != nil {
				return ^uint64(14) // -EFAULT
			}
			localFlags := binary.LittleEndian.Uint32(termios[12:16])
			result.terminalEcho = localFlags&0x0008 != 0
			result.terminalCanonical = localFlags&0x0002 != 0
			return 0
		case 0x5413: // TIOCGWINSZ
			rows, columns := result.terminalRows, result.terminalColumns
			if rows == 0 {
				rows = 24
			}
			if columns == 0 {
				columns = 80
			}
			var winsize [8]byte
			binary.LittleEndian.PutUint16(winsize[0:2], rows)
			binary.LittleEndian.PutUint16(winsize[2:4], columns)
			if err := cpu.Memory.Write(argument, winsize[:]); err != nil {
				return ^uint64(14) // -EFAULT
			}
			return 0
		case 0x540f: // TIOCGPGRP
			if err := cpu.Memory.WriteUint(argument, 4, uint64(uint32(result.GuestPID))); err != nil {
				return ^uint64(14) // -EFAULT
			}
			return 0
		case 0x5410: // TIOCSPGRP
			if _, err := cpu.Memory.ReadUint(argument, 4); err != nil {
				return ^uint64(14) // -EFAULT
			}
			return 0
		}
	}
	// Processes without a PTY receive Linux's normal ENOTTY response for terminal requests.
	return ^uint64(24) // -ENOTTY
}

func processReadlinkAt(cpu *CPU, result *ProcessResult, filesystem VirtualFileSystem,
	workingDirectory string, dirfd uint64, guestPath string, buffer, size uint64) uint64 {
	if size == 0 {
		return ^uint64(21) // -EINVAL
	}
	resolvedPath, errno := processResolveAtPathWithFiles(guestPath, workingDirectory, dirfd, result)
	if errno != 0 {
		return errno
	}
	var target string
	if result != nil && result.terminal {
		const fdPrefix = "/proc/self/fd/"
		if strings.HasPrefix(resolvedPath, fdPrefix) {
			fd, err := strconv.ParseUint(strings.TrimPrefix(resolvedPath, fdPrefix), 10, 32)
			if err == nil && fd <= 2 && !result.closedFDs[fd] {
				target = "/dev/pts/0"
			}
		}
	}
	if target == "" {
		readlinkFilesystem, ok := filesystem.(VirtualReadlinkFileSystem)
		if !ok {
			return ^uint64(21) // -EINVAL for paths whose final component is not modeled as a symlink.
		}
		var err error
		target, err = readlinkFilesystem.Readlink(resolvedPath)
		if err != nil {
			return processFilesystemError(err)
		}
	}
	if uint64(len(target)) > size {
		target = target[:size]
	}
	if err := cpu.Memory.Write(buffer, []byte(target)); err != nil {
		return ^uint64(13) // -EFAULT
	}
	return uint64(len(target))
}

func processFadvise64(result *ProcessResult, fd, offset, length, advice uint64) uint64 {
	standard, file, ok := processResolveFD(result, fd)
	if !ok || file == nil || standard <= 2 {
		return ^uint64(8) // -EBADF
	}
	if file.directory {
		return ^uint64(28) // -ESPIPE: directory snapshots are not seekable regular files
	}
	if file.pathOnly {
		return ^uint64(8) // -EBADF: O_PATH descriptors do not support data operations
	}
	if int64(offset) < 0 || int64(length) < 0 || advice > 5 {
		return ^uint64(21) // -EINVAL
	}
	// Access pattern hints do not change the bounded in-memory guest file cache.
	return 0
}

func processRtSigprocmask(cpu *CPU, result *ProcessResult, how, setAddress, oldSetAddress, setSize uint64) uint64 {
	if result == nil {
		return ^uint64(14)
	}
	return guestRtSigprocmask(cpu, &result.signalMask, how, setAddress, oldSetAddress, setSize)
}

// Model the kernel mask in guest memory only; never change host signals.
func guestRtSigprocmask(cpu *CPU, mask *uint64, how, setAddress, oldSetAddress, setSize uint64) uint64 {
	if setSize != 8 {
		return ^uint64(21) // -EINVAL: AArch64 kernel sigset_t is 64 bits
	}
	var nextMask uint64
	if setAddress != 0 {
		value, err := cpu.Memory.ReadUint(setAddress, 8)
		if err != nil {
			return ^uint64(13) // -EFAULT
		}
		nextMask = value
	}
	if oldSetAddress != 0 {
		if err := cpu.Memory.WriteUint(oldSetAddress, 8, *mask); err != nil {
			return ^uint64(13) // -EFAULT
		}
	}
	if setAddress == 0 {
		return 0
	}
	// SIGKILL (9) and SIGSTOP (19) cannot be blocked, regardless of the requested operation.
	nextMask &^= (uint64(1) << (9 - 1)) | (uint64(1) << (19 - 1))
	switch how {
	case 0: // SIG_BLOCK
		*mask |= nextMask
	case 1: // SIG_UNBLOCK
		*mask &^= nextMask
	case 2: // SIG_SETMASK
		*mask = nextMask
	default:
		return ^uint64(21) // -EINVAL
	}
	return 0
}

func processSigaltstack(cpu *CPU, result *ProcessResult, newAddress, oldAddress uint64) uint64 {
	if result == nil {
		return ^uint64(14) // -EFAULT
	}
	var requested processSignalStack
	if newAddress != 0 {
		var raw [linuxSignalStackBytes]byte
		if err := cpu.Memory.Read(newAddress, raw[:]); err != nil {
			return ^uint64(13) // -EFAULT
		}
		requested = processSignalStack{
			sp:    binary.LittleEndian.Uint64(raw[0:8]),
			flags: binary.LittleEndian.Uint32(raw[8:12]),
			size:  binary.LittleEndian.Uint64(raw[16:24]),
		}
		switch requested.flags {
		case linuxSSDisable:
			requested = processSignalStack{flags: linuxSSDisable}
		case 0:
			if requested.size < linuxMinSignalStackSize {
				return ^uint64(12) // -ENOMEM: below AArch64 MINSIGSTKSZ
			}
			if requested.sp >= processGuestAddressLimit ||
				requested.size > processGuestAddressLimit-requested.sp {
				return ^uint64(13) // -EFAULT: stack range is outside guest user address space
			}
		default:
			// Signal delivery and SS_AUTODISARM are not modeled. SS_ONSTACK is an
			// output-only flag and the kernel rejects it when installing a stack.
			return ^uint64(22) // -EINVAL
		}
	}
	if oldAddress != 0 {
		previous := result.signalStack
		if previous.sp == 0 && previous.size == 0 && previous.flags == 0 {
			previous.flags = linuxSSDisable
		}
		var raw [linuxSignalStackBytes]byte
		binary.LittleEndian.PutUint64(raw[0:8], previous.sp)
		binary.LittleEndian.PutUint32(raw[8:12], previous.flags)
		binary.LittleEndian.PutUint64(raw[16:24], previous.size)
		if err := cpu.Memory.Write(oldAddress, raw[:]); err != nil {
			return ^uint64(13) // -EFAULT
		}
	}
	if newAddress != 0 {
		result.signalStack = requested
	}
	return 0
}

func processTgkill(result *ProcessResult, threadGroupID, threadID, signal uint64) (bool, uint64) {
	if result == nil {
		return false, ^uint64(13) // -EFAULT
	}
	currentPID := uint64(uint32(result.GuestPID))
	if currentPID == 0 {
		currentPID = 1000
	}
	if threadGroupID != currentPID || threadID != currentPID {
		return false, ^uint64(2) // -ESRCH: only the single guest thread is modeled.
	}
	if signal > 64 {
		return false, ^uint64(21) // -EINVAL
	}
	if signal == 0 {
		return false, 0
	}
	if action, exists := result.signalActions[signal]; exists {
		switch action.handler {
		case 1: // SIG_IGN
			return false, 0
		case 0: // SIG_DFL
		default:
			// A signal sent by tgkill is queued. Linked executions deliver it at the
			// next resumable boundary, where the interrupted CPU state is available.
			result.pendingSignals |= uint64(1) << (signal - 1)
			return false, 0
		}
	}
	switch signal {
	case 2, 3, 4, 6, 7, 8, 9, 15: // common default-fatal signals
		result.ExitCode = int32(128 + signal)
		return true, 0
	default:
		// Default-ignored and job-control signals have no scheduler or process-group model.
		return false, 0
	}
}

func processFutex(cpu *CPU, address, operation, value uint64) uint64 {
	const (
		futexWait        = uint64(0)
		futexWake        = uint64(1)
		futexPrivateFlag = uint64(128)
		futexCommandMask = uint64(0x7f)
		futexAllowedBits = futexPrivateFlag | futexCommandMask
	)
	if address&3 != 0 || operation&^futexAllowedBits != 0 {
		return ^uint64(21) // -EINVAL
	}
	word, err := cpu.Memory.ReadUint(address, 4)
	if err != nil {
		return ^uint64(13) // -EFAULT
	}
	switch operation & futexCommandMask {
	case futexWake:
		// The runner has one cooperative guest thread and no futex wait queue. A
		// valid wake therefore has no waiters and returns zero, as Linux does.
		return 0
	case futexWait:
		if uint32(word) != uint32(value) {
			return ^uint64(10) // -EAGAIN
		}
		return ^uint64(37) // -ENOSYS until the scheduler can suspend on futexes.
	default:
		return ^uint64(37) // -ENOSYS for operations outside the single-thread subset.
	}
}

func processRtSigaction(cpu *CPU, result *ProcessResult, signal, actionAddress, oldActionAddress, setSize uint64) uint64 {
	if setSize != 8 {
		return ^uint64(21) // -EINVAL: AArch64 kernel sigset_t is 64 bits
	}
	signal = uint64(uint32(signal))
	if signal == 0 || signal > 64 {
		return ^uint64(22) // -EINVAL
	}
	if result == nil {
		return ^uint64(14) // -EFAULT
	}
	if actionAddress != 0 && (signal == 9 || signal == 19) {
		return ^uint64(22) // -EINVAL: SIGKILL and SIGSTOP cannot have handlers
	}
	previous := result.signalActions[signal]
	if oldActionAddress != 0 {
		var raw [32]byte
		binary.LittleEndian.PutUint64(raw[0:8], previous.handler)
		binary.LittleEndian.PutUint64(raw[8:16], previous.flags)
		binary.LittleEndian.PutUint64(raw[16:24], previous.restorer)
		binary.LittleEndian.PutUint64(raw[24:32], previous.mask)
		if err := cpu.Memory.Write(oldActionAddress, raw[:]); err != nil {
			return ^uint64(13) // -EFAULT
		}
	}
	if actionAddress == 0 {
		return 0
	}
	var raw [32]byte
	if err := cpu.Memory.Read(actionAddress, raw[:]); err != nil {
		return ^uint64(13) // -EFAULT
	}
	action := processSignalAction{
		handler:  binary.LittleEndian.Uint64(raw[0:8]),
		flags:    binary.LittleEndian.Uint64(raw[8:16]),
		restorer: binary.LittleEndian.Uint64(raw[16:24]),
		mask:     binary.LittleEndian.Uint64(raw[24:32]),
	}
	// These signals are never blocked by Linux, including in sa_mask.
	action.mask &^= (uint64(1) << (9 - 1)) | (uint64(1) << (19 - 1))
	if result.signalActions == nil {
		result.signalActions = make(map[uint64]processSignalAction)
	}
	result.signalActions[signal] = action
	return 0
}

func processUnlinkAt(result *ProcessResult, filesystem VirtualFileSystem, workingDirectory, guestPath string, dirfd, flags uint64) uint64 {
	if flags != 0 {
		return ^uint64(21) // -EINVAL; AT_REMOVEDIR is not modeled
	}
	resolvedPath, errno := processResolveAtPathWithFiles(guestPath, workingDirectory, dirfd, result)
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

func processSymlinkAt(result *ProcessResult, filesystem VirtualFileSystem, workingDirectory, target, linkPath string, dirfd uint64) uint64 {
	if target == "" || len(target) > processMaxPathBytes || strings.IndexByte(target, 0) >= 0 {
		return ^uint64(21) // -EINVAL
	}
	resolvedPath, errno := processResolveAtPathWithFiles(linkPath, workingDirectory, dirfd, result)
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

func processRenameAt(result *ProcessResult, filesystem VirtualFileSystem, workingDirectory, oldPath string, oldDirFD uint64, newPath string, newDirFD uint64) uint64 {
	resolvedOld, errno := processResolveAtPathWithFiles(oldPath, workingDirectory, oldDirFD, result)
	if errno != 0 {
		return errno
	}
	resolvedNew, errno := processResolveAtPathWithFiles(newPath, workingDirectory, newDirFD, result)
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
		linuxOCloexec | linuxOLargeFile | linuxONoCtty | linuxONonblock | linuxODirectory |
		linuxOPath
	if flags & ^allowedFlags != 0 {
		return ^uint64(21) // -EINVAL
	}
	writeFilesystem, canWrite := filesystem.(VirtualProcessWriteFileSystem)
	writeRequested := access != 0 || flags&(linuxOCreate|linuxOTrunc) != 0
	resolvedPath, errno := processResolveAtPathWithFiles(guestPath, workingDirectory, dirfd, result)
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
	if flags&linuxOPath != 0 {
		if access != 0 || flags&(linuxOCreate|linuxOTrunc|linuxOAppend|linuxONoCtty|linuxONonblock) != 0 {
			return ^uint64(21) // -EINVAL: O_PATH descriptors do not perform file I/O
		}
		if !statKnown {
			appendMissingProcessPath(result, resolvedPath)
			return ^uint64(2) // -ENOENT
		}
		if flags&linuxODirectory != 0 && !statInfo.IsDir {
			return ^uint64(20) // -ENOTDIR
		}
		file := &processGuestFile{path: resolvedPath, size: statInfo.Size, times: result.statTimes[resolvedPath],
			inode: processGuestInode(resolvedPath), mode: processStatMode(statInfo),
			directory: statInfo.IsDir, pathOnly: true}
		fd := processAllocateOpenFile(result, file)
		if flags&linuxOCloexec != 0 {
			processSetCloseOnExec(result, fd, true)
		}
		return fd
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
			times: result.statTimes[resolvedPath],
		})
		if flags&linuxOCloexec != 0 {
			processSetCloseOnExec(result, fd, true)
		}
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
		append: flags&linuxOAppend != 0, times: result.statTimes[resolvedPath],
	}
	fd := processAllocateOpenFile(result, file)
	if flags&linuxOCloexec != 0 {
		processSetCloseOnExec(result, fd, true)
	}
	result.openFileBytes += uint64(len(file.data))
	return fd
}

func processAllocateOpenFile(result *ProcessResult, file *processGuestFile) uint64 {
	if result.openFiles == nil {
		result.openFiles = make(map[uint64]*processGuestFile)
	}
	fd := uint64(3)
	for processFDOpen(result, fd) {
		fd++
	}
	result.openFiles[fd] = file
	if result.closedFDs != nil {
		delete(result.closedFDs, fd)
	}
	delete(result.fdCloseOnExec, fd)
	return fd
}

func processFcntl(result *ProcessResult, fd, command, argument uint64) uint64 {
	fd = uint64(uint32(fd))
	if result == nil {
		return ^uint64(8) // -EBADF
	}
	standard, file, ok := processResolveFD(result, fd)
	if !ok {
		return ^uint64(8) // -EBADF
	}
	if command == linuxFDup || command == linuxFDupCloseOnExec {
		minimum := argument
		if minimum < 3 {
			minimum = 3
		}
		for duplicate := minimum; duplicate < 3+processMaxOpenFiles; duplicate++ {
			if !processFDOpen(result, duplicate) {
				return processDupTo(result, standard, file, duplicate, command == linuxFDupCloseOnExec)
			}
		}
		return ^uint64(24) // -EMFILE
	}
	if file == nil {
		switch command {
		case linuxFDGet:
			closeOnExec := result.standardCloseOnExec[standard]
			if fd > 2 {
				closeOnExec = result.fdCloseOnExec[fd]
			}
			if closeOnExec {
				return linuxFDCloseOnExec
			}
			return 0
		case linuxFDSet:
			if argument&^linuxFDCloseOnExec != 0 {
				return ^uint64(21) // -EINVAL
			}
			if fd <= 2 {
				result.standardCloseOnExec[fd] = argument&linuxFDCloseOnExec != 0
			} else {
				processSetCloseOnExec(result, fd, argument&linuxFDCloseOnExec != 0)
			}
			return 0
		case linuxFLGet:
			flags := uint64(0)
			if standard != 0 {
				flags = linuxOWriteOnly
			}
			if result.standardNonblock[standard] {
				flags |= linuxONonblock
			}
			return flags
		case linuxFLSet:
			result.standardNonblock[standard] = argument&linuxONonblock != 0
			return 0
		default:
			return ^uint64(22) // -EINVAL
		}
	}
	if file.pathOnly {
		switch command {
		case linuxFLGet:
			return linuxOPath
		case linuxFDGet:
			if result.fdCloseOnExec[fd] {
				return linuxFDCloseOnExec
			}
			return 0
		case linuxFDSet:
			if argument&^linuxFDCloseOnExec != 0 {
				return ^uint64(21) // -EINVAL
			}
			processSetCloseOnExec(result, fd, argument&linuxFDCloseOnExec != 0)
			return 0
		default:
			return ^uint64(8) // -EBADF
		}
	}
	switch command {
	case linuxFDGet:
		if result.fdCloseOnExec[fd] {
			return linuxFDCloseOnExec
		}
		return 0
	case linuxFDSet:
		if argument&^linuxFDCloseOnExec != 0 {
			return ^uint64(21) // -EINVAL
		}
		processSetCloseOnExec(result, fd, argument&linuxFDCloseOnExec != 0)
		return 0
	case linuxFLGet:
		flags := uint64(0)
		switch {
		case file.readable && file.writable:
			flags = linuxOReadWrite
		case file.writable:
			flags = linuxOWriteOnly
		}
		if file.append {
			flags |= linuxOAppend
		}
		if file.nonblock {
			flags |= linuxONonblock
		}
		return flags
	case linuxFLSet:
		file.append = argument&linuxOAppend != 0
		file.nonblock = argument&linuxONonblock != 0
		return 0
	case linuxFDup, linuxFDupCloseOnExec:
		return ^uint64(22) // handled before the open-file flag switch
	default:
		return ^uint64(22) // -EINVAL
	}
}

func processSetCloseOnExec(result *ProcessResult, fd uint64, enabled bool) {
	if result == nil {
		return
	}
	if enabled {
		if result.fdCloseOnExec == nil {
			result.fdCloseOnExec = make(map[uint64]bool)
		}
		result.fdCloseOnExec[fd] = true
		return
	}
	delete(result.fdCloseOnExec, fd)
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
	return processResolveAtPathWithFiles(guestPath, workingDirectory, dirfd, nil)
}

func processResolveAtPathWithFiles(guestPath, workingDirectory string, dirfd uint64, result *ProcessResult) (string, uint64) {
	if guestPath == "" {
		return "", ^uint64(1) // -ENOENT
	}
	if len(guestPath) > processMaxPathBytes || strings.IndexByte(guestPath, 0) >= 0 {
		return "", ^uint64(21) // -EINVAL
	}
	resolvedPath := guestPath
	if !path.IsAbs(guestPath) {
		dirfd = processNormalizeDirectoryFD(dirfd)
		if dirfd != linuxATFDCWD {
			_, directory, ok := processResolveFD(result, dirfd)
			if !ok || directory == nil {
				return "", ^uint64(8) // -EBADF
			}
			if !directory.directory {
				return "", ^uint64(19) // -ENOTDIR
			}
			workingDirectory = directory.path
		} else if workingDirectory == "" {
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

// AArch64 syscalls take dirfd as a C int. Callers commonly zero-extend the 32-bit -100
// AT_FDCWD value in a 64-bit register, so compare its signed low word instead of requiring
// sign extension to 64 bits.
func processNormalizeDirectoryFD(dirfd uint64) uint64 {
	fd := uint32(dirfd)
	if int32(fd) == -100 {
		return linuxATFDCWD
	}
	return uint64(fd)
}

func processRead(cpu *CPU, result *ProcessResult, fd, address, count uint64) uint64 {
	standard, file, ok := processResolveFD(result, fd)
	if !ok {
		return ^uint64(8) // -EBADF
	}
	if file == nil && standard == 0 {
		if count == 0 {
			return 0
		}
		if len(result.stdinData) == 0 {
			if result.stdinEOF || !result.terminal {
				return 0
			}
			return ^uint64(10) // -EAGAIN while an interactive PTY has no queued input.
		}
		readCount := min(count, uint64(len(result.stdinData)))
		if result.terminalCanonical {
			if newline := bytes.IndexByte(result.stdinData[:readCount], '\n'); newline >= 0 {
				readCount = uint64(newline + 1)
			}
		}
		if err := cpu.Memory.Write(address, result.stdinData[:readCount]); err != nil {
			return ^uint64(13) // -EFAULT
		}
		copy(result.stdinData, result.stdinData[readCount:])
		result.stdinData = result.stdinData[:len(result.stdinData)-int(readCount)]
		return readCount
	}
	if file == nil {
		return ^uint64(8) // -EBADF
	}
	if file.socket {
		return ^uint64(10) // -EAGAIN: the virtual profile has no queued socket data.
	}
	if file.pathOnly {
		return ^uint64(8) // -EBADF
	}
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

func processLseek(result *ProcessResult, fd uint64, offset int64, whence uint64) uint64 {
	standard, file, ok := processResolveFD(result, fd)
	if !ok {
		return ^uint64(8) // -EBADF
	}
	if file == nil {
		if standard == 0 && offset == 0 && whence <= 2 {
			return 0 // modeled stdin has no buffered input and starts at offset zero.
		}
		return ^uint64(28) // -ESPIPE
	}
	if file.pathOnly {
		return ^uint64(8) // -EBADF
	}
	if file.socket {
		return ^uint64(28) // -ESPIPE
	}
	var base int64
	if file.directory {
		entryCount := int64(len(file.dirEntries) + 2)
		switch whence {
		case 0:
		case 1:
			base = file.dirOffset
		case 2:
			base = entryCount
		default:
			return ^uint64(21) // -EINVAL
		}
		if offset > 0 && base > math.MaxInt64-offset || offset < 0 && base < math.MinInt64-offset ||
			base+offset < 0 || base+offset > entryCount {
			return ^uint64(21) // -EINVAL
		}
		file.dirOffset = base + offset
		return uint64(file.dirOffset)
	}
	switch whence {
	case 0:
	case 1:
		base = file.offset
	case 2:
		base = int64(len(file.data))
	default:
		return ^uint64(21) // -EINVAL
	}
	if offset > 0 && base > math.MaxInt64-offset || offset < 0 && base < math.MinInt64-offset || base+offset < 0 {
		return ^uint64(21) // -EINVAL
	}
	file.offset = base + offset
	return uint64(file.offset)
}

func processGetdents64(cpu *CPU, result *ProcessResult, fd, address, count uint64) uint64 {
	_, file, ok := processResolveFD(result, fd)
	if !ok || file == nil {
		return ^uint64(8) // -EBADF
	}
	directory := file
	if directory.pathOnly {
		return ^uint64(8) // -EBADF
	}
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

func processGetTimeOfDay(cpu *CPU) uint64 {
	elapsedNanoseconds := cpu.Steps * 1000
	if address := cpu.X[0]; address != 0 {
		timeval := make([]byte, 16) // AArch64 struct timeval: two signed 64-bit values.
		binary.LittleEndian.PutUint64(timeval[0:8], virtualProcessEpochSeconds+elapsedNanoseconds/1_000_000_000)
		binary.LittleEndian.PutUint64(timeval[8:16], (elapsedNanoseconds%1_000_000_000)/1000)
		if err := cpu.Memory.Write(address, timeval); err != nil {
			return ^uint64(13) // -EFAULT
		}
	}
	if address := cpu.X[1]; address != 0 {
		if err := cpu.Memory.Write(address, make([]byte, 8)); err != nil {
			return ^uint64(13) // -EFAULT
		}
	}
	return 0
}

func processUname(cpu *CPU, address uint64) uint64 {
	const fieldSize = 65
	fields := [...]string{"Linux", "localhost", "5.10.0-apkc", "#1 SMP PREEMPT", "aarch64", "localdomain"}
	var utsname [fieldSize * len(fields)]byte // Linux AArch64 struct utsname
	for index, value := range fields {
		copy(utsname[index*fieldSize:index*fieldSize+fieldSize-1], value)
	}
	if err := cpu.Memory.Write(address, utsname[:]); err != nil {
		return ^uint64(13) // -EFAULT
	}
	return 0
}

func processUtimensAt(cpu *CPU, result *ProcessResult, dirfd, guestPathAddress, timesAddress, flags uint64) uint64 {
	const (
		linuxATEmptyPath = uint64(0x1000)
		linuxUTimeNow    = int64(0x3fffffff)
		linuxUTimeOmit   = int64(0x3ffffffe)
		virtualEpoch     = int64(1_700_000_000)
	)
	if flags&^(linuxATEmptyPath|linuxATSymlinkNoFollow) != 0 {
		return ^uint64(21) // -EINVAL
	}
	fd := uint64(uint32(dirfd))
	_, file, ok := processResolveFD(result, fd)
	if !ok || file == nil {
		return ^uint64(8) // -EBADF
	}
	if file.pathOnly && file.directory {
		return ^uint64(21) // -EINVAL
	}
	if guestPathAddress != 0 {
		guestPath, err := readGuestCString(cpu.Memory, guestPathAddress, processMaxPathBytes)
		if err != nil {
			return ^uint64(14) // -EFAULT
		}
		if guestPath != "" || flags&linuxATEmptyPath == 0 {
			return ^uint64(95) // -EOPNOTSUPP: path-based timestamp mutation is not attached
		}
	}
	if timesAddress == 0 {
		nowNsec := int64(cpu.Steps * 1000)
		file.times.atimeSec, file.times.atimeNsec = virtualEpoch+nowNsec/1_000_000_000, nowNsec%1_000_000_000
		file.times.mtimeSec, file.times.mtimeNsec = file.times.atimeSec, file.times.atimeNsec
	} else {
		var raw [32]byte
		if err := cpu.Memory.Read(timesAddress, raw[:]); err != nil {
			return ^uint64(14) // -EFAULT
		}
		values := [4]int64{
			int64(binary.LittleEndian.Uint64(raw[0:8])), int64(binary.LittleEndian.Uint64(raw[8:16])),
			int64(binary.LittleEndian.Uint64(raw[16:24])), int64(binary.LittleEndian.Uint64(raw[24:32])),
		}
		for index := 1; index < len(values); index += 2 {
			if values[index] != linuxUTimeNow && values[index] != linuxUTimeOmit &&
				(values[index] < 0 || values[index] >= 1_000_000_000) {
				return ^uint64(22) // -EINVAL
			}
		}
		nowNsec := int64(cpu.Steps * 1000)
		nowSec, nowSubsec := virtualEpoch+nowNsec/1_000_000_000, nowNsec%1_000_000_000
		if values[1] != linuxUTimeOmit {
			file.times.atimeSec, file.times.atimeNsec = values[0], values[1]
			if values[1] == linuxUTimeNow {
				file.times.atimeSec, file.times.atimeNsec = nowSec, nowSubsec
			}
		}
		if values[3] != linuxUTimeOmit {
			file.times.mtimeSec, file.times.mtimeNsec = values[2], values[3]
			if values[3] == linuxUTimeNow {
				file.times.mtimeSec, file.times.mtimeNsec = nowSec, nowSubsec
			}
		}
	}
	nowNsec := int64(cpu.Steps * 1000)
	file.times.ctimeSec, file.times.ctimeNsec = virtualEpoch+nowNsec/1_000_000_000, nowNsec%1_000_000_000
	if file.path != "" {
		if result.statTimes == nil {
			result.statTimes = make(map[string]processStatTimes)
		}
		result.statTimes[file.path] = file.times
	}
	return 0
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
	if count == 0 {
		return processWriteBytes(result, filesystem, fd, nil)
	}
	if count > processMaxWriteBytes {
		return ^uint64(21) // -EINVAL
	}
	data := make([]byte, int(count))
	if err := cpu.Memory.Read(address, data); err != nil {
		return ^uint64(13) // -EFAULT
	}
	return processWriteBytes(result, filesystem, fd, data)
}

func processWritev(cpu *CPU, result *ProcessResult, filesystem VirtualFileSystem, fd, vectorAddress, vectorCount uint64) uint64 {
	if vectorCount == 0 {
		return processWriteBytes(result, filesystem, fd, nil)
	}
	if vectorCount > processMaxIOVecs || vectorAddress > math.MaxUint64-vectorCount*16 {
		return ^uint64(22) // -EINVAL
	}
	vectorBytes := make([]byte, int(vectorCount)*16)
	if err := cpu.Memory.Read(vectorAddress, vectorBytes); err != nil {
		return ^uint64(14) // -EFAULT
	}
	data := make([]byte, 0)
	for index := uint64(0); index < vectorCount; index++ {
		entry := vectorBytes[index*16 : index*16+16]
		address := binary.LittleEndian.Uint64(entry[:8])
		length := binary.LittleEndian.Uint64(entry[8:])
		if length > processMaxWriteBytes-uint64(len(data)) {
			return ^uint64(22) // -EINVAL
		}
		if length == 0 {
			continue
		}
		previousLength := len(data)
		data = append(data, make([]byte, int(length))...)
		if err := cpu.Memory.Read(address, data[previousLength:]); err != nil {
			return ^uint64(13) // -EFAULT
		}
	}
	return processWriteBytes(result, filesystem, fd, data)
}

func processWriteBytes(result *ProcessResult, filesystem VirtualFileSystem, fd uint64, data []byte) uint64 {
	standard, file, ok := processResolveFD(result, fd)
	if !ok {
		return ^uint64(8) // -EBADF
	}
	if file == nil && (standard == 1 || standard == 2) {
		if len(data) == 0 {
			return 0
		}
		output := &result.Stdout
		if standard == 2 {
			output = &result.Stderr
		}
		remaining := processMaxOutputBytes - len(*output)
		if remaining <= 0 {
			return ^uint64(27) // -ENOSPC
		}
		accepted := min(len(data), remaining)
		*output = append(*output, data[:accepted]...)
		return uint64(accepted)
	}
	if file == nil {
		return ^uint64(8) // -EBADF
	}
	if file.socket {
		return ^uint64(106) // -ENOTCONN
	}
	if file.pathOnly {
		return ^uint64(8) // -EBADF
	}
	if file.directory {
		return ^uint64(20) // -EISDIR
	}
	if !file.writable {
		return ^uint64(8) // -EBADF
	}
	if len(data) == 0 {
		return 0
	}
	if uint64(len(data)) > processMaxWriteBytes {
		return ^uint64(21) // -EINVAL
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
	seen := make(map[*processGuestFile]bool)
	account := func(file *processGuestFile) bool {
		if file == nil || file.path != guestPath || seen[file] {
			return true
		}
		seen[file] = true
		oldSize := uint64(len(file.data)) + file.dirEntryBytes
		if oldSize > projected {
			return false
		}
		projected -= oldSize
		if replacementSize > processMaxOpenFileBytes-projected {
			return false
		}
		projected += replacementSize
		return true
	}
	for _, file := range result.openFiles {
		if !account(file) {
			return 0, false
		}
	}
	for _, file := range result.fdAliasFiles {
		if !account(file) {
			return 0, false
		}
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
	if result.fdAliasFiles != nil {
		for _, file := range result.fdAliasFiles {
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
	standard, file, ok := processResolveFD(result, fd)
	if !ok {
		return ^uint64(8) // -EBADF
	}
	var size int64
	var mode uint32
	var times processStatTimes
	if file == nil && standard <= 2 {
		mode = 0x2000 | 0o600 // S_IFCHR | 0600
	} else {
		if file.pathOnly {
			size = int64(file.size)
		} else {
			size = int64(len(file.data))
		}
		mode = file.mode
		times = file.times
		if mode == 0 {
			mode = 0x8000 | 0o444 // S_IFREG | 0444
		}
	}
	inode := standard + 1
	if file != nil {
		inode = file.inode
	}
	if err := writeProcessStat(cpu.Memory, address, inode, uint64(size), mode,
		processResultUID(result), processResultGID(result), times); err != nil {
		return ^uint64(13) // -EFAULT
	}
	return 0
}

func processStatFS(cpu *CPU, result *ProcessResult, filesystem VirtualFileSystem,
	workingDirectory, guestPath string, address uint64) uint64 {
	resolvedPath, errno := processResolveAtPathWithFiles(guestPath, workingDirectory, linuxATFDCWD, result)
	if errno != 0 {
		return errno
	}
	if filesystem == nil {
		appendMissingProcessPath(result, resolvedPath)
		return ^uint64(1) // -ENOENT
	}
	if statFilesystem, ok := filesystem.(VirtualStatFileSystem); ok {
		if _, err := statFilesystem.Stat(resolvedPath); err != nil {
			appendMissingProcessPath(result, resolvedPath)
			return processFilesystemError(err)
		}
	} else if _, err := processReadGuestFile(filesystem, resolvedPath); err != nil {
		appendMissingProcessPath(result, resolvedPath)
		return processFilesystemError(err)
	}
	if err := writeProcessStatFS(cpu.Memory, address, resolvedPath); err != nil {
		return ^uint64(13) // -EFAULT
	}
	return 0
}

func processFstatFS(cpu *CPU, result *ProcessResult, fd, address uint64) uint64 {
	standard, file, ok := processResolveFD(result, fd)
	if !ok {
		return ^uint64(8) // -EBADF
	}
	filesystemType := uint64(0)
	if file != nil {
		if file.socket {
			filesystemType = linuxSockfsMagic
		} else if file.path != "" {
			filesystemType = processStatFSMagic(file.path)
		}
	} else if standard <= 2 {
		filesystemType = linuxPipefsMagic
		if result.terminal {
			filesystemType = linuxDevptsMagic
		}
	} else {
		return ^uint64(9) // -EBADF
	}
	if filesystemType == 0 {
		filesystemType = linuxExt4Magic
	}
	if err := writeProcessStatFSWithType(cpu.Memory, address, filesystemType); err != nil {
		return ^uint64(13) // -EFAULT
	}
	return 0
}

const (
	linuxRootfsMagic = uint64(0x858458f6)
	linuxProcfsMagic = uint64(0x00009fa0)
	linuxSysfsMagic  = uint64(0x62656572)
	linuxTmpfsMagic  = uint64(0x01021994)
	linuxDevptsMagic = uint64(0x00001cd1)
	linuxPipefsMagic = uint64(0x50495045)
	linuxSockfsMagic = uint64(0x534f434b)
	linuxExt4Magic   = uint64(0x0000ef53)
)

// writeProcessStatFS writes the 120-byte AArch64 struct statfs. The guest VFS currently exposes
// app-private ROM paths rather than host mounts, so capacity values are deterministic bounded
// metadata while f_type follows the Android mount namespace for the resolved virtual path.
func writeProcessStatFS(memory *Memory, address uint64, guestPath string) error {
	return writeProcessStatFSWithType(memory, address, processStatFSMagic(guestPath))
}

func processStatFSMagic(guestPath string) uint64 {
	switch {
	case guestPath == "/":
		return linuxRootfsMagic
	case guestPath == "/proc" || strings.HasPrefix(guestPath, "/proc/"):
		return linuxProcfsMagic
	case guestPath == "/sys" || strings.HasPrefix(guestPath, "/sys/"):
		return linuxSysfsMagic
	case guestPath == "/dev/pts" || strings.HasPrefix(guestPath, "/dev/pts/"):
		return linuxDevptsMagic
	case guestPath == "/dev" || strings.HasPrefix(guestPath, "/dev/"):
		return linuxTmpfsMagic
	default:
		return linuxExt4Magic
	}
}

func writeProcessStatFSWithType(memory *Memory, address, filesystemType uint64) error {
	if memory == nil || address == 0 {
		return fmt.Errorf("invalid guest statfs output address")
	}
	stat := make([]byte, 120)
	binary.LittleEndian.PutUint64(stat[0:], filesystemType) // f_type
	binary.LittleEndian.PutUint64(stat[8:], 4096)           // f_bsize
	binary.LittleEndian.PutUint64(stat[16:], 1<<20)         // f_blocks
	binary.LittleEndian.PutUint64(stat[24:], 1<<19)         // f_bfree
	binary.LittleEndian.PutUint64(stat[32:], 1<<19)         // f_bavail
	binary.LittleEndian.PutUint64(stat[40:], 1<<20)         // f_files
	binary.LittleEndian.PutUint64(stat[48:], 1<<20)         // f_ffree
	binary.LittleEndian.PutUint64(stat[64:], 255)           // f_namelen
	binary.LittleEndian.PutUint64(stat[72:], 4096)          // f_frsize
	return memory.Write(address, stat)
}

func processFchmod(result *ProcessResult, filesystem VirtualFileSystem, fd, mode uint64) uint64 {
	fd = uint64(uint32(fd))
	_, file, ok := processResolveFD(result, fd)
	if !ok || file == nil {
		return ^uint64(9) // -EBADF
	}
	if file.pathOnly {
		return ^uint64(9) // -EBADF
	}
	chmodFilesystem, ok := filesystem.(VirtualProcessChmodFileSystem)
	if !ok {
		return ^uint64(30) // -EROFS
	}
	permissions := uint32(mode) & 0o7777
	if err := chmodFilesystem.ChmodProcessFile(file.path, permissions); err != nil {
		return processFilesystemError(err)
	}
	file.mode = (file.mode & 0xf000) | permissions
	return 0
}

func processFaccessAt(cpu *CPU, result *ProcessResult, filesystem VirtualFileSystem,
	workingDirectory, guestPath string, dirfd, mode, flags uint64) uint64 {
	const (
		linuxFOK          = uint64(0)
		linuxXOK          = uint64(1)
		linuxWOK          = uint64(2)
		linuxROK          = uint64(4)
		linuxATEffective  = uint64(0x200)
		linuxATEmptyPath  = uint64(0x1000)
		allowedAccessMode = linuxXOK | linuxWOK | linuxROK
	)
	if mode&^allowedAccessMode != 0 || flags&^(linuxATEffective|linuxATSymlinkNoFollow|linuxATEmptyPath) != 0 {
		return ^uint64(21) // -EINVAL
	}
	if guestPath == "" {
		if flags&linuxATEmptyPath == 0 {
			return ^uint64(1) // -ENOENT
		}
		if processNormalizeDirectoryFD(dirfd) == linuxATFDCWD {
			if workingDirectory == "" {
				workingDirectory = "/"
			}
			guestPath = workingDirectory
		} else {
			fd := uint64(uint32(dirfd))
			_, file, ok := processResolveFD(result, fd)
			if !ok || file == nil {
				return ^uint64(8) // -EBADF
			}
			guestPath = file.path
			if guestPath == "" {
				return ^uint64(1) // -ENOENT
			}
		}
	}
	resolvedPath, errno := processResolveAtPathWithFiles(guestPath, workingDirectory, dirfd, result)
	if errno != 0 {
		return errno
	}
	if filesystem == nil {
		appendMissingProcessPath(result, resolvedPath)
		return ^uint64(2) // -ENOENT
	}
	var info VirtualPathInfo
	var err error
	if flags&linuxATSymlinkNoFollow != 0 {
		lstat, ok := filesystem.(VirtualLstatFileSystem)
		if !ok {
			return ^uint64(94) // -EOPNOTSUPP
		}
		info, err = lstat.Lstat(resolvedPath)
	} else if stat, ok := filesystem.(VirtualStatFileSystem); ok {
		info, err = stat.Stat(resolvedPath)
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
	if mode == linuxFOK {
		return 0
	}
	permissions := processStatMode(info) & 0o777
	if result != nil && result.GuestUID == 0 {
		if mode&(linuxROK|linuxWOK) != 0 || permissions&0o111 != 0 {
			return 0
		}
		return ^uint64(12) // -EACCES
	}
	shift := uint(6)
	if result == nil || processResultUID(result) != info.UID {
		if result != nil && processResultGID(result) == info.GID {
			shift = 3
		} else {
			shift = 0
		}
	}
	available := (permissions >> shift) & 0o7
	wanted := uint32(mode)
	if available&wanted != wanted {
		return ^uint64(12) // -EACCES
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
	resolvedPath, errno := processResolveAtPathWithFiles(guestPath, workingDirectory, dirfd, result)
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
	if result != nil {
		infoTimes := result.statTimes[resolvedPath]
		if err := writeProcessStat(cpu.Memory, address, processGuestInode(resolvedPath), info.Size,
			processStatMode(info), processResultUID(result), processResultGID(result), infoTimes); err != nil {
			return ^uint64(13) // -EFAULT
		}
		return 0
	}
	if err := writeProcessStat(cpu.Memory, address, processGuestInode(resolvedPath), info.Size,
		processStatMode(info), processResultUID(result), processResultGID(result), processStatTimes{}); err != nil {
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

func writeProcessStat(memory *Memory, address, inode, size uint64, mode, uid, gid uint32, times processStatTimes) error {
	stat := make([]byte, 128) // Linux AArch64 struct stat
	binary.LittleEndian.PutUint64(stat[8:], inode)
	binary.LittleEndian.PutUint32(stat[16:], mode)
	binary.LittleEndian.PutUint32(stat[20:], 1)
	binary.LittleEndian.PutUint32(stat[24:], uid)
	binary.LittleEndian.PutUint32(stat[28:], gid)
	binary.LittleEndian.PutUint64(stat[48:], size)
	binary.LittleEndian.PutUint32(stat[56:], 4096)
	binary.LittleEndian.PutUint64(stat[64:], (size+511)/512)
	binary.LittleEndian.PutUint64(stat[72:], uint64(times.atimeSec))
	binary.LittleEndian.PutUint64(stat[80:], uint64(times.atimeNsec))
	binary.LittleEndian.PutUint64(stat[88:], uint64(times.mtimeSec))
	binary.LittleEndian.PutUint64(stat[96:], uint64(times.mtimeNsec))
	binary.LittleEndian.PutUint64(stat[104:], uint64(times.ctimeSec))
	binary.LittleEndian.PutUint64(stat[112:], uint64(times.ctimeNsec))
	return memory.Write(address, stat)
}

func processResultUID(result *ProcessResult) uint32 {
	if result == nil || result.GuestUID <= 0 {
		return 10000
	}
	return uint32(result.GuestUID)
}

func processResultGID(result *ProcessResult) uint32 {
	if result == nil || result.GuestGID <= 0 {
		return processResultUID(result)
	}
	return uint32(result.GuestGID)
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
