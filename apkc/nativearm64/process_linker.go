package nativearm64

import (
	"debug/elf"
	"fmt"
	"math"
)

const (
	processProbeBase      = uint64(0x01000000)
	processLibraryBase    = uint64(0x50000000)
	processImageGap       = uint64(0x10000)
	processMaxLibraries   = 128
	processMaxMappedBytes = 256 << 20
	processMaxLibraryEnd  = processStackBase - processStackSize
	processTLSBase        = uint64(0x71000000)
	processThreadBase     = uint64(0x71100000)
	processTLSSize        = 4096
)

// ProcessLibraryRequest gives a Go guest filesystem enough context to implement Android's
// DT_NEEDED search order. The linker preserves the caller's RUNPATH/RPATH; the opener chooses the
// corresponding file in the guest filesystem and returns its bytes.
type ProcessLibraryRequest struct {
	RequesterSONAME string
	ExecutablePath  string
	Needed          string
	RunPath         []string
	RPath           []string
}

// ProcessLibraryOpener opens one dependency from the guest filesystem. It must return the ELF
// bytes for the requested SONAME, or an error that identifies the unavailable guest path.
type ProcessLibraryOpener func(ProcessLibraryRequest) ([]byte, error)

// ProcessBuiltinLibrary describes a Go-implemented shared library. Export addresses are guest
// trampoline addresses; Functions supplies their Go handlers to the process runner. A loader can
// link the object before those handlers are implemented, but such addresses must fail closed if
// execution reaches them.
type ProcessBuiltinLibrary struct {
	SONAME    string
	Exports   map[SymbolVersion]DynamicSymbol
	Functions map[uint64]ImportFunc
}

// ProcessLinkOptions supplies guest ELF files and Go-backed shared libraries to LinkDynamicProcess.
type ProcessLinkOptions struct {
	OpenLibrary      ProcessLibraryOpener
	Builtins         []ProcessBuiltinLibrary
	// SystemProfile takes precedence for Android platform SONAMEs; app libraries remain in OpenLibrary.
	SystemProfile    *AndroidGuestSystemProfile
	Filesystem       VirtualFileSystem
	WorkingDirectory string
	ExecutablePath   string
}

// LinkedProcess owns the main image, the recursively loaded ELF dependency graph, guest memory and
// the initial stack. LinkDynamicProcess prepares and relocates the process; it does not execute the
// PT_INTERP image, constructors, TLS callbacks, or the main entry point.
type LinkedProcess struct {
	Info             *ExecutableInfo
	Interpreter      string
	Main             *Image
	Libraries        []*Image
	BuiltinLibraries []ProcessBuiltinLibrary
	Memory           *Memory
	Entry            uint64
	StackPointer     uint64
	TLS              uint64
	Imports          map[uint64]ImportFunc
	Filesystem       VirtualFileSystem
	WorkingDirectory string
}

type processLinkNode struct {
	soname  string
	data    []byte
	probe   *Image
	base    uint64
	builtin *ProcessBuiltinLibrary
}

// LinkDynamicProcess recursively loads PT_LOAD-backed ARM64 ELF dependencies, matches each import
// by SONAME/version/type, applies relocations, maps the complete ELF set, and builds argv/envp/auxv.
// Android's /system/bin/linker64 path is handled by this Go linker; it is recorded in the result
// rather than loaded as a guest ELF. The runtime still needs constructors, TLS, Bionic/libdl
// semantics and process syscalls before this can run an arbitrary Android PIE.
func LinkDynamicProcess(data []byte, argv, envp []string, options ProcessLinkOptions) (*LinkedProcess, error) {
	info, err := InspectExecutable(data)
	if err != nil {
		return nil, err
	}
	if info.Type != elf.ET_DYN {
		return nil, fmt.Errorf("dynamic Android process linker requires ET_DYN, got %v", info.Type)
	}
	if info.Interpreter != "" && info.Interpreter != "/system/bin/linker64" && info.Interpreter != "/system/bin/linker" {
		return nil, fmt.Errorf("unsupported process interpreter %q", info.Interpreter)
	}
	if !info.HasDynamicTable {
		return nil, fmt.Errorf("dynamic Android process linker requires PT_DYNAMIC")
	}
	if uint64(len(data)) > MaxProcessFileBytes {
		return nil, fmt.Errorf("main process ELF is %d bytes; limit is %d", len(data), MaxProcessFileBytes)
	}
	if len(argv) == 0 || len(argv) > processMaxArgs || len(envp) > processMaxEnv {
		return nil, fmt.Errorf("invalid process argument/environment counts: argv=%d envp=%d", len(argv), len(envp))
	}
	for _, value := range append(append([]string(nil), argv...), envp...) {
		if containsNUL(value) {
			return nil, fmt.Errorf("process argument or environment contains NUL")
		}
	}

	builtins, err := indexBuiltinLibraries(options.Builtins)
	if err != nil {
		return nil, err
	}
	probeResolver := func(ImportRequirement) (uint64, bool) { return processProbeBase + maxImageSpan, true }
	mainProbe, err := LoadAtVersioned(data, processProbeBase, probeResolver)
	if err != nil {
		return nil, fmt.Errorf("inspect main process dynamic image: %w", err)
	}
	main := &processLinkNode{data: data, probe: mainProbe}
	mappedBytes := mainProbe.MaxVAddr - mainProbe.MinVAddr
	if mappedBytes > processMaxMappedBytes {
		return nil, fmt.Errorf("main process image maps %d bytes; limit is %d", mappedBytes, processMaxMappedBytes)
	}

	bySONAME := make(map[string]*processLinkNode)
	ordered := make([]*processLinkNode, 0, 8)
	var loadDependency func(requester *Image, needed string) error
	loadDependency = func(requester *Image, needed string) error {
		if needed == "" || containsNUL(needed) || needed == "." || needed == ".." {
			return fmt.Errorf("invalid DT_NEEDED entry %q from %q", needed, requester.SONAME)
		}
		if _, exists := bySONAME[needed]; exists {
			return nil
		}
		if builtin, exists := builtins[needed]; exists {
			if len(ordered)+1 > processMaxLibraries {
				return fmt.Errorf("ELF dependency graph exceeds %d libraries", processMaxLibraries)
			}
			node := &processLinkNode{soname: needed, builtin: builtin}
			bySONAME[needed] = node
			ordered = append(ordered, node)
			return nil
		}
		var libraryData []byte
		var err error
		if options.SystemProfile != nil && isGuestSystemLibrary(needed) {
			libraryData, err = options.SystemProfile.OpenLibrary(needed)
			if err != nil {
				return fmt.Errorf("resolve Android system dependency %s from %s using %s: %w",
					needed, requester.SONAME, options.SystemProfile.Identity(), err)
			}
		} else if options.OpenLibrary == nil {
			return fmt.Errorf("%s needs %s, but no guest library opener is configured", requester.SONAME, needed)
		} else {
			request := ProcessLibraryRequest{
				RequesterSONAME: requester.SONAME,
				ExecutablePath:  options.ExecutablePath,
				Needed:          needed,
				RunPath:         append([]string(nil), requester.RunPath...),
				RPath:           append([]string(nil), requester.RPath...),
			}
			libraryData, err = options.OpenLibrary(request)
			if err != nil {
				return fmt.Errorf("resolve DT_NEEDED %s from %s: %w", needed, requester.SONAME, err)
			}
		}
		if len(libraryData) == 0 {
			return fmt.Errorf("resolve DT_NEEDED %s from %s: guest library is empty", needed, requester.SONAME)
		}
		if uint64(len(libraryData)) > MaxProcessFileBytes {
			return fmt.Errorf("resolve DT_NEEDED %s from %s: guest ELF is %d bytes; limit is %d",
				needed, requester.SONAME, len(libraryData), MaxProcessFileBytes)
		}
		probe, err := LoadAtVersioned(libraryData, processProbeBase, probeResolver)
		if err != nil {
			return fmt.Errorf("inspect dependency %s: %w", needed, err)
		}
		if probe.SONAME != needed {
			return fmt.Errorf("dependency %s resolved to ELF SONAME %q", needed, probe.SONAME)
		}
		span := probe.MaxVAddr - probe.MinVAddr
		if span > processMaxMappedBytes-mappedBytes {
			return fmt.Errorf("ELF dependency graph maps more than %d bytes", processMaxMappedBytes)
		}
		if len(ordered)+1 > processMaxLibraries {
			return fmt.Errorf("ELF dependency graph exceeds %d libraries", processMaxLibraries)
		}
		node := &processLinkNode{soname: needed, data: libraryData, probe: probe}
		// Insert before recursing so a valid SONAME cycle cannot recurse without bound.
		bySONAME[needed] = node
		ordered = append(ordered, node)
		mappedBytes += span
		for _, child := range probe.Needed {
			if err := loadDependency(probe, child); err != nil {
				return err
			}
		}
		return nil
	}
	for _, needed := range mainProbe.Needed {
		if err := loadDependency(mainProbe, needed); err != nil {
			return nil, err
		}
	}

	main.base = processImageBase
	cursor := processLibraryBase
	for _, node := range ordered {
		if node.builtin != nil {
			continue
		}
		node.base = cursor
		if node.probe.MaxVAddr > math.MaxUint64-cursor-processImageGap {
			return nil, fmt.Errorf("guest address range overflows while placing %s", node.soname)
		}
		end := cursor + node.probe.MaxVAddr + processImageGap
		cursor = alignUp(end, pageSize)
		if cursor >= processMaxLibraryEnd {
			return nil, fmt.Errorf("guest dependency images collide with the process stack at %#x", cursor)
		}
	}

	providers := make([]*Image, 0, len(ordered)+1)
	providers = append(providers, rebaseProviderImage(mainProbe, main.base))
	for _, node := range ordered {
		if node.builtin != nil {
			providers = append(providers, builtinProviderImage(node.builtin))
		} else {
			providers = append(providers, rebaseProviderImage(node.probe, node.base))
		}
	}
	resolve := func(requirement ImportRequirement) (uint64, bool) {
		for _, provider := range providers {
			if requirement.Library != "" && provider.SONAME != requirement.Library {
				continue
			}
			if definition, ok := ResolveDynamicImport(requirement, provider); ok {
				return definition.Address, true
			}
		}
		if requirement.Binding == elf.STB_WEAK {
			return 0, true
		}
		return 0, false
	}

	mainImage, err := LoadAtVersioned(data, main.base, resolve)
	if err != nil {
		return nil, fmt.Errorf("relocate main process image: %w", err)
	}
	memory := NewMemory()
	if err := memory.Map(mainImage.Base+mainImage.MinVAddr, mainImage.Memory); err != nil {
		return nil, fmt.Errorf("map main process image: %w", err)
	}
	libraries := make([]*Image, 0, len(ordered))
	for _, node := range ordered {
		if node.builtin != nil {
			continue
		}
		image, err := LoadAtVersioned(node.data, node.base, resolve)
		if err != nil {
			return nil, fmt.Errorf("relocate dependency %s: %w", node.soname, err)
		}
		if err := memory.Map(image.Base+image.MinVAddr, image.Memory); err != nil {
			return nil, fmt.Errorf("map dependency %s: %w", node.soname, err)
		}
		libraries = append(libraries, image)
	}
	if err := initializeProcessThreadTLS(memory); err != nil {
		return nil, fmt.Errorf("initialize guest thread TLS: %w", err)
	}
	if err := memory.Map(processStackBase, make([]byte, processStackSize)); err != nil {
		return nil, fmt.Errorf("map process stack: %w", err)
	}
	entry := mainImage.Base + info.Entry
	stackPointer, err := buildInitialProcessStack(memory, processStackBase, processStackSize,
		argv, envp, initialProcessAuxv(info, entry))
	if err != nil {
		return nil, err
	}
	usedBuiltins := make([]ProcessBuiltinLibrary, 0)
	for _, node := range ordered {
		if node.builtin != nil {
			usedBuiltins = append(usedBuiltins, *node.builtin)
		}
	}
	imports, builtinList, err := collectBuiltinFunctions(usedBuiltins)
	if err != nil {
		return nil, err
	}
	return &LinkedProcess{
		Info: info, Interpreter: info.Interpreter, Main: mainImage, Libraries: libraries,
		BuiltinLibraries: builtinList, Memory: memory, Entry: entry, StackPointer: stackPointer,
		TLS: processTLSBase, Imports: imports, Filesystem: options.Filesystem,
		WorkingDirectory: options.WorkingDirectory,
	}, nil
}

func initializeProcessThreadTLS(memory *Memory) error {
	if memory == nil {
		return fmt.Errorf("guest memory is nil")
	}
	if err := memory.Map(processTLSBase, make([]byte, processTLSSize)); err != nil {
		return fmt.Errorf("map TLS control block: %w", err)
	}
	if err := memory.Map(processThreadBase, make([]byte, processTLSSize)); err != nil {
		return fmt.Errorf("map single-thread Bionic state: %w", err)
	}
	// Bionic's AArch64 fast paths read the pthread state from TLS slot 1 and its
	// thread-specific-data pointer from slot 5. The minimal process runner has a
	// single guest thread, so both slots point at its zeroed pthread storage.
	if err := memory.WriteUint(processTLSBase+8, 8, processThreadBase); err != nil {
		return fmt.Errorf("initialize Bionic TLS thread slot: %w", err)
	}
	if err := memory.WriteUint(processTLSBase+40, 8, processThreadBase); err != nil {
		return fmt.Errorf("initialize Bionic TLS-specific-data slot: %w", err)
	}
	return nil
}

// RunLinkedProcess starts the main ELF entry using the Go linker state, a minimal single-thread
// Bionic TLS block, and explicitly dispatched Go import handlers. It does not execute the guest
// linker ELF or run ELF init arrays and constructors.
func RunLinkedProcess(process *LinkedProcess) (*ProcessResult, error) {
	if process == nil || process.Memory == nil || process.Entry == 0 || process.StackPointer == 0 || process.TLS == 0 {
		return nil, fmt.Errorf("linked process has incomplete guest state")
	}
	cpu := NewCPU(process.Memory)
	cpu.Imports = process.Imports
	cpu.TLS = process.TLS
	result := &ProcessResult{}
	if err := cpu.Run(process.Entry, process.StackPointer, func(cpu *CPU, immediate uint16) (bool, error) {
		if immediate != 0 {
			return false, fmt.Errorf("unsupported SVC immediate %#x", immediate)
		}
		return handleProcessSyscallWithFilesystem(cpu, result, process.Filesystem, process.WorkingDirectory)
	}); err != nil {
		return nil, err
	}
	result.Steps = cpu.Steps
	return result, nil
}

func indexBuiltinLibraries(builtins []ProcessBuiltinLibrary) (map[string]*ProcessBuiltinLibrary, error) {
	indexed := make(map[string]*ProcessBuiltinLibrary, len(builtins))
	for i := range builtins {
		builtin := &builtins[i]
		if builtin.SONAME == "" || containsNUL(builtin.SONAME) {
			return nil, fmt.Errorf("Go process library has an invalid SONAME %q", builtin.SONAME)
		}
		if _, duplicate := indexed[builtin.SONAME]; duplicate {
			return nil, fmt.Errorf("duplicate Go process library SONAME %q", builtin.SONAME)
		}
		for symbol, definition := range builtin.Exports {
			if symbol.Name == "" || definition.Address == 0 ||
				(definition.Binding != elf.STB_GLOBAL && definition.Binding != elf.STB_WEAK) ||
				(definition.Visibility != elf.STV_DEFAULT && definition.Visibility != elf.STV_PROTECTED) {
				return nil, fmt.Errorf("Go process library %s has invalid export %q", builtin.SONAME, symbol.Name)
			}
			if definition.Type == elf.STT_FUNC {
				if _, implemented := builtin.Functions[definition.Address]; !implemented {
					return nil, fmt.Errorf("Go process library %s export %q has no Go function handler at %#x",
						builtin.SONAME, symbol.Name, definition.Address)
				}
			}
		}
		indexed[builtin.SONAME] = builtin
	}
	return indexed, nil
}

func builtinProviderImage(builtin *ProcessBuiltinLibrary) *Image {
	provider := &Image{SONAME: builtin.SONAME, DynamicSymbols: make(map[SymbolVersion]DynamicSymbol, len(builtin.Exports))}
	for symbol, definition := range builtin.Exports {
		provider.DynamicSymbols[symbol] = definition
	}
	return provider
}

func rebaseProviderImage(probe *Image, base uint64) *Image {
	provider := *probe
	provider.Base = base
	provider.DynamicSymbols = make(map[SymbolVersion]DynamicSymbol, len(probe.DynamicSymbols))
	oldStart, oldEnd := probe.Base+probe.MinVAddr, probe.Base+probe.MaxVAddr
	for symbol, definition := range probe.DynamicSymbols {
		if definition.Address >= oldStart && definition.Address < oldEnd {
			definition.Address = base + (definition.Address - probe.Base)
		}
		provider.DynamicSymbols[symbol] = definition
	}
	return &provider
}

func collectBuiltinFunctions(builtins []ProcessBuiltinLibrary) (map[uint64]ImportFunc, []ProcessBuiltinLibrary, error) {
	imports := make(map[uint64]ImportFunc)
	selected := make([]ProcessBuiltinLibrary, 0, len(builtins))
	for _, builtin := range builtins {
		selected = append(selected, builtin)
		for address, function := range builtin.Functions {
			if address == 0 || function == nil {
				return nil, nil, fmt.Errorf("Go process library %s has an invalid function trampoline %#x", builtin.SONAME, address)
			}
			if _, exists := imports[address]; exists {
				return nil, nil, fmt.Errorf("duplicate Go process function trampoline %#x", address)
			}
			imports[address] = function
		}
	}
	return imports, selected, nil
}

func containsNUL(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] == 0 {
			return true
		}
	}
	return false
}
