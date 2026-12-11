package nativearm64

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path"
	"strings"
)

const (
	processProbeBase           = uint64(0x01000000)
	processLibraryBase         = uint64(0x50000000)
	processImageGap            = uint64(0x10000)
	processMaxLibraries        = 128
	processMaxMappedBytes      = 256 << 20
	processMaxPreloadLibraries = 16
	processMaxLibraryEnd       = processStackBase - processStackSize
	processThreadBase          = uint64(0x71100000)
	// Bionic Android 8 has nine TLS slots at pthread_internal_t + 0x98. The
	// pthread_key_data_t array starts immediately after those slots at +0xe0.
	processThreadTLSOffset      = uint64(0x98)
	processTLSErrnoOffset       = uint64(0x10) // API 26 TLS_SLOT_ERRNO (slot 2)
	processThreadTIDOffset      = uint64(0x10)
	processThreadCachedPID      = uint64(0x14)
	processThreadAltSignalStack = uint64(0x78)
	processThreadBionicTLS      = uint64(0xb00)
	processTLSBase              = processThreadBase + processThreadTLSOffset
	processBionicTLSBase        = uint64(0x71200000)
	processKernelArgsBase       = uint64(0x71300000)
	processLibdlStateBase       = uint64(0x71400000)
	processAltSignalStackBase   = uint64(0x71500000)
	processAltSignalStackSize   = uint64(20 << 10)
	processAltSignalStackGuard  = uint64(4 << 10)
	processLibdlStateSize       = uint64(64 << 10)
	processKernelArgsSize       = uint64(40)
	processTLSSize              = 4096
	processBionicTLSSize        = 16 << 10
	processImportOverrideBase   = uint64(0x30010000)
	processOverrideDataBase     = uint64(0x30020000)
)

// ProcessLibraryRequest gives a Go guest filesystem enough context to resolve a DT_NEEDED library
// or LD_PRELOAD entry. The linker preserves RUNPATH/RPATH; the opener chooses the guest file.
type ProcessLibraryRequest struct {
	RequesterSONAME string
	ExecutablePath  string
	Needed          string
	RunPath         []string
	RPath           []string
}

// ProcessLibraryOpener opens one dependency or preloaded DSO from the guest filesystem. It must
// return guest ELF bytes or an error that identifies the unavailable guest path.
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

// ProcessImportOverride supplies one explicitly selected function through a Go handler while the
// guest ELF libraries remain loaded normally. It is intended for narrow platform behaviors whose
// data or initialization is owned by the Go guest runtime.
type ProcessImportOverride struct {
	Library  string
	Name     string
	Version  string
	Function func(*CPU, []string) error
}

// ProcessLinkOptions supplies guest ELF files and Go-backed shared libraries to LinkDynamicProcess.
type ProcessLinkOptions struct {
	OpenLibrary ProcessLibraryOpener
	Builtins    []ProcessBuiltinLibrary
	Overrides   []ProcessImportOverride
	guestLogs   *guestSystemLogStore
	// SystemProfile takes precedence for Android platform SONAMEs; app libraries remain in OpenLibrary.
	SystemProfile    *AndroidGuestSystemProfile
	Filesystem       VirtualFileSystem
	WorkingDirectory string
	ExecutablePath   string
	GuestUID         int32
	GuestGID         int32
	GuestPID         int32
	GuestPPID        int32
	TargetSDKVersion uint32
	Terminal         bool
	TerminalRows     uint16
	TerminalColumns  uint16
	MaxSteps         uint64
	processIDs       *guestProcessIDAllocator
}

type processImportOverrideKey struct {
	library, name, version string
}

func processImportOverrideLookupKey(library, name, version string) processImportOverrideKey {
	return processImportOverrideKey{library: library, name: name, version: version}
}

func indexProcessImportOverrides(overrides []ProcessImportOverride) (map[processImportOverrideKey]uint64, error) {
	if len(overrides) > 4096 {
		return nil, fmt.Errorf("process import override count %d exceeds limit 4096", len(overrides))
	}
	addresses := make(map[processImportOverrideKey]uint64, len(overrides))
	for index, override := range overrides {
		if override.Library == "" || override.Name == "" || override.Version == "" || override.Function == nil ||
			strings.ContainsAny(override.Library+override.Name+override.Version, "\x00") {
			return nil, fmt.Errorf("invalid process import override at index %d", index)
		}
		key := processImportOverrideLookupKey(override.Library, override.Name, override.Version)
		if _, exists := addresses[key]; exists {
			return nil, fmt.Errorf("duplicate process import override %s!%s@%s", override.Library, override.Name, override.Version)
		}
		addresses[key] = processImportOverrideBase + uint64(index)*16
	}
	return addresses, nil
}

func validateProcessDependencySONAME(needed, actual string) error {
	if actual != "" && actual != needed {
		return fmt.Errorf("dependency %s resolved to ELF SONAME %q", needed, actual)
	}
	return nil
}

func processPreloadRequests(environment []string, workingDirectory, executable string) ([]ProcessLibraryRequest, error) {
	var value string
	for _, entry := range environment {
		if key, item, found := strings.Cut(entry, "="); found && key == "LD_PRELOAD" {
			value = item
			break
		}
	}
	if value == "" {
		return nil, nil
	}
	if len(value) > processMaxStringBytes {
		return nil, fmt.Errorf("LD_PRELOAD exceeds %d bytes", processMaxStringBytes)
	}
	workingDirectory = cleanGuestWorkingDirectory(workingDirectory)
	executable = cleanGuestExecutablePath(workingDirectory, executable)
	origin := path.Dir(executable)
	entries := strings.FieldsFunc(value, func(character rune) bool {
		return character == ':' || character == ' ' || character == '\t' || character == '\n'
	})
	if len(entries) > processMaxPreloadLibraries {
		return nil, fmt.Errorf("LD_PRELOAD has %d entries; limit is %d", len(entries), processMaxPreloadLibraries)
	}
	requests := make([]ProcessLibraryRequest, 0, len(entries))
	for _, entry := range entries {
		entry = strings.ReplaceAll(entry, "${ORIGIN}", origin)
		entry = strings.ReplaceAll(entry, "$ORIGIN", origin)
		if entry == "" || len(entry) > processMaxPathBytes || containsNUL(entry) {
			return nil, fmt.Errorf("invalid LD_PRELOAD entry %q", entry)
		}
		request := ProcessLibraryRequest{ExecutablePath: executable}
		if strings.Contains(entry, "/") {
			if !path.IsAbs(entry) {
				entry = path.Join(workingDirectory, entry)
			}
			entry = path.Clean(entry)
			if len(entry) > processMaxPathBytes || path.Base(entry) == "." || path.Base(entry) == "/" {
				return nil, fmt.Errorf("invalid LD_PRELOAD path %q", entry)
			}
			request.Needed = path.Base(entry)
			request.RunPath = []string{path.Dir(entry)}
		} else {
			request.Needed = entry
		}
		requests = append(requests, request)
	}
	return requests, nil
}

// LinkedProcess owns the main image, the recursively loaded ELF dependency graph, guest memory,
// initializer metadata, and the initial stack. LinkDynamicProcess prepares and relocates the
// process; RunLinkedProcess executes the bounded initializer set and main entry point.
type LinkedProcess struct {
	Info                    *ExecutableInfo
	Interpreter             string
	Main                    *Image
	Libraries               []*Image
	BuiltinLibraries        []ProcessBuiltinLibrary
	Memory                  *Memory
	Entry                   uint64
	StackPointer            uint64
	TLS                     uint64
	Imports                 map[uint64]ImportFunc
	preloadSONAMEs          []string
	scopeSONAMEs            []string
	scopeSONAMEsInitialized bool
	dlopenError             string
	preinit                 processELFInitializers
	initOrder               []processELFInitializers
	Filesystem              VirtualFileSystem
	WorkingDirectory        string
	GuestUID                int32
	GuestGID                int32
	GuestPID                int32
	GuestPPID               int32
	clearTIDAddress         uint64
	signalStack             processSignalStack
	linkOptions             ProcessLinkOptions
}

type processELFInitializers struct {
	SONAME           string
	Main             bool
	Init             uint64
	InitArray        uint64
	InitArraySize    uint64
	Fini             uint64
	FiniArray        uint64
	FiniArraySize    uint64
	PreinitArray     uint64
	PreinitArraySize uint64
}

type processLinkNode struct {
	soname   string
	data     []byte
	probe    *Image
	base     uint64
	builtin  *ProcessBuiltinLibrary
	preloads []*processLinkNode
}

// LinkDynamicProcess recursively loads PT_LOAD-backed ARM64 ELF dependencies, matches each import
// by SONAME/version/type, applies relocations, maps the complete ELF set, records constructor order,
// and builds argv/envp/auxv. Android's /system/bin/linker64 path is handled by this Go linker; it is
// recorded in the result rather than loaded as a guest ELF. The runtime models one Bionic thread and
// only prelinked-object libdl semantics; it is not a general Android dynamic linker.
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
	mainProbe, err := loadAtVersionedWithLimit(data, processProbeBase, processMaxMappedBytes, probeResolver)
	if err != nil {
		return nil, fmt.Errorf("inspect main process dynamic image: %w", err)
	}
	if options.SystemProfile.HasLibrary(mainProbe.SONAME) {
		return nil, fmt.Errorf("main process cannot impersonate system library %s", mainProbe.SONAME)
	}
	mainProbe.Memory = nil // probe keeps symbols and metadata, not relocated backing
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
		if err := options.SystemProfile.checkAccess(requester.SONAME, needed); err != nil {
			return err
		}
		if _, exists := bySONAME[needed]; exists {
			return nil
		}
		if builtin, exists := builtins[needed]; exists && !options.SystemProfile.HasLibrary(needed) && !(options.SystemProfile.strict() && (options.SystemProfile.HasLibrary(requester.SONAME) || isGuestSystemLibrary(needed))) {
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
		if resolved, handled, resolveErr := options.SystemProfile.resolveDependency(requester.SONAME, needed); handled {
			libraryData, err = resolved, resolveErr
			if err != nil {
				return fmt.Errorf("resolve Android system dependency %s from %s using %s: %w",
					needed, requester.SONAME, options.SystemProfile.Identity(), err)
			}
		} else if isGuestSystemLibrary(needed) && !legacyGuestPlatformLibrary(needed) {
			return fmt.Errorf("%s requires Android system library %s; no system profile is configured", requester.SONAME, needed)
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
		probe, err := loadAtVersionedWithLimit(libraryData, processProbeBase, processMaxMappedBytes-mappedBytes, probeResolver)
		if err != nil {
			return fmt.Errorf("inspect dependency %s: %w", needed, err)
		}
		// Android's loader accepts a shared object opened by its requested filename even when
		// the ELF omits DT_SONAME. The resolved guest path is already constrained by OpenLibrary;
		// reject a conflicting SONAME, but do not reject ordinary filename-only DSOs.
		if err := validateProcessDependencySONAME(needed, probe.SONAME); err != nil {
			return err
		}
		span := probe.MaxVAddr - probe.MinVAddr
		if span > processMaxMappedBytes-mappedBytes {
			return fmt.Errorf("ELF dependency graph maps more than %d bytes", processMaxMappedBytes)
		}
		if len(ordered)+1 > processMaxLibraries {
			return fmt.Errorf("ELF dependency graph exceeds %d libraries", processMaxLibraries)
		}
		probe.Memory = nil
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
	preloadRequests, err := processPreloadRequests(envp, options.WorkingDirectory, options.ExecutablePath)
	if err != nil {
		return nil, err
	}
	preloadNodes := make([]*processLinkNode, 0, len(preloadRequests))
	for _, request := range preloadRequests {
		request.RequesterSONAME = mainProbe.SONAME
		var preloadData []byte
		if resolved, handled, resolveErr := options.SystemProfile.resolveDependency("<app>", request.Needed); handled {
			preloadData, err = resolved, resolveErr
		} else if options.OpenLibrary == nil {
			return nil, fmt.Errorf("LD_PRELOAD %s has no guest library opener", request.Needed)
		} else {
			preloadData, err = options.OpenLibrary(request)
		}
		if err != nil {
			return nil, fmt.Errorf("load LD_PRELOAD %s: %w", request.Needed, err)
		}
		if len(preloadData) == 0 || uint64(len(preloadData)) > MaxProcessFileBytes {
			return nil, fmt.Errorf("LD_PRELOAD %s has invalid guest ELF size %d", request.Needed, len(preloadData))
		}
		preloadFile, err := elf.NewFile(bytes.NewReader(preloadData))
		if err != nil {
			return nil, fmt.Errorf("inspect LD_PRELOAD %s: %w", request.Needed, err)
		}
		hasDynamicTable := false
		for _, program := range preloadFile.Progs {
			if program.Type == elf.PT_DYNAMIC {
				hasDynamicTable = true
				break
			}
		}
		if preloadFile.Type != elf.ET_DYN || !hasDynamicTable {
			return nil, fmt.Errorf("LD_PRELOAD %s must be a dynamic shared object", request.Needed)
		}
		probe, err := loadAtVersionedWithLimit(preloadData, processProbeBase, processMaxMappedBytes-mappedBytes, probeResolver)
		if err != nil {
			return nil, fmt.Errorf("relocate LD_PRELOAD %s: %w", request.Needed, err)
		}
		soname := probe.SONAME
		if soname == "" {
			soname = request.Needed
		}
		if options.SystemProfile.HasLibrary(soname) && soname != request.Needed {
			return nil, fmt.Errorf("LD_PRELOAD cannot impersonate system library %s", soname)
		}
		if bySONAME[soname] != nil {
			continue
		}
		span := probe.MaxVAddr - probe.MinVAddr
		if span > processMaxMappedBytes-mappedBytes {
			return nil, fmt.Errorf("ELF process graph including LD_PRELOAD maps more than %d bytes", processMaxMappedBytes)
		}
		if len(ordered)+1 > processMaxLibraries {
			return nil, fmt.Errorf("ELF process graph including LD_PRELOAD exceeds %d libraries", processMaxLibraries)
		}
		probe.Memory = nil
		node := &processLinkNode{soname: soname, data: preloadData, probe: probe}
		bySONAME[soname] = node
		ordered = append(ordered, node)
		preloadNodes = append(preloadNodes, node)
		mappedBytes += span
		for _, needed := range probe.Needed {
			if err := loadDependency(probe, needed); err != nil {
				return nil, fmt.Errorf("resolve LD_PRELOAD %s dependency: %w", soname, err)
			}
		}
	}
	main.preloads = preloadNodes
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

	preloadProviders := make([]*Image, 0, len(preloadNodes))
	for _, node := range preloadNodes {
		preloadProviders = append(preloadProviders, rebaseProviderImage(node.probe, node.base))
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
	overrideAddresses, err := indexProcessImportOverrides(options.Overrides)
	if err != nil {
		return nil, err
	}
	resolve := func(requirement ImportRequirement) (uint64, bool) {
		for _, provider := range preloadProviders {
			if definition, ok := resolvePreloadedDynamicImport(requirement, provider); ok {
				return definition.Address, true
			}
		}
		if address, ok := overrideAddresses[processImportOverrideLookupKey(requirement.Library,
			requirement.Name, requirement.Version)]; ok {
			return address, true
		}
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

	mainImage, err := loadAtVersionedWithLimit(data, main.base, main.probe.MaxVAddr-main.probe.MinVAddr, resolve)
	if err != nil {
		return nil, fmt.Errorf("relocate main process image: %w", err)
	}
	memory := NewMemory()
	if err := memory.MapImage(mainImage); err != nil {
		return nil, fmt.Errorf("map main process image: %w", err)
	}
	libraries := make([]*Image, 0, len(ordered))
	imagesBySONAME := make(map[string]*Image, len(ordered))
	for _, node := range ordered {
		if node.builtin != nil {
			continue
		}
		image, err := loadAtVersionedWithLimit(node.data, node.base, node.probe.MaxVAddr-node.probe.MinVAddr, resolve)
		if err != nil {
			return nil, fmt.Errorf("relocate dependency %s: %w", node.soname, err)
		}
		if err := memory.MapImage(image); err != nil {
			return nil, fmt.Errorf("map dependency %s: %w", node.soname, err)
		}
		if image.SONAME == "" {
			image.SONAME = node.soname
		}
		libraries = append(libraries, image)
		imagesBySONAME[node.soname] = image
	}
	preinit, initOrder, err := processELFInitializerOrder(data, mainImage, main, bySONAME, imagesBySONAME)
	if err != nil {
		return nil, err
	}
	guestUID := options.GuestUID
	if guestUID <= 0 {
		guestUID = 10000
	}
	guestGID := options.GuestGID
	if guestGID <= 0 {
		guestGID = guestUID
	}
	guestPID := options.GuestPID
	if guestPID <= 0 {
		guestPID = 1000
	}
	guestPPID := options.GuestPPID
	if guestPPID <= 0 {
		guestPPID = 1
	}
	if err := initializeProcessThreadTLS(memory, guestPID); err != nil {
		return nil, fmt.Errorf("initialize guest thread TLS: %w", err)
	}
	if _, needsZoneStorage := overrideAddresses[processImportOverrideLookupKey("libc.so", "localtime_r", "LIBC")]; needsZoneStorage {
		if err := memory.Map(processOverrideDataBase, make([]byte, pageSize)); err != nil {
			return nil, fmt.Errorf("map Go libc override data: %w", err)
		}
	}
	if err := memory.Map(processStackBase, make([]byte, processStackSize)); err != nil {
		return nil, fmt.Errorf("map process stack: %w", err)
	}
	entry := mainImage.Base + info.Entry
	stackPointer, err := buildInitialProcessStack(memory, processStackBase, processStackSize,
		argv, envp, initialProcessAuxv(info, entry, uint64(uint32(guestUID)), uint64(uint32(guestGID))))
	if err != nil {
		return nil, err
	}
	if err := initializeProcessKernelArgumentBlock(memory, processTLSBase, stackPointer); err != nil {
		return nil, fmt.Errorf("initialize Bionic kernel arguments: %w", err)
	}
	if err := initializeProcessThreadStackGuard(memory, processTLSBase, stackPointer); err != nil {
		return nil, fmt.Errorf("initialize Bionic main-thread stack guard: %w", err)
	}
	if err := initializeProcessEnvironment(memory, libraries, stackPointer, len(argv)); err != nil {
		return nil, fmt.Errorf("initialize Bionic environment pointer: %w", err)
	}
	usedBuiltins := make([]ProcessBuiltinLibrary, 0)
	for _, node := range ordered {
		if node.builtin != nil {
			usedBuiltins = append(usedBuiltins, *node.builtin)
		}
	}
	preloadSONAMEs := make([]string, 0, len(preloadNodes))
	for _, node := range preloadNodes {
		preloadSONAMEs = append(preloadSONAMEs, node.soname)
	}
	scopeSONAMEs := make([]string, 0, len(ordered))
	for _, node := range ordered {
		scopeSONAMEs = append(scopeSONAMEs, node.soname)
	}
	imports, builtinList, err := collectBuiltinFunctions(usedBuiltins)
	if err != nil {
		return nil, err
	}
	for index, override := range options.Overrides {
		address := processImportOverrideBase + uint64(index)*16
		if _, exists := imports[address]; exists {
			return nil, fmt.Errorf("duplicate Go process function trampoline %#x", address)
		}
		function := override.Function
		environment := append([]string(nil), envp...)
		imports[address] = func(cpu *CPU) error { return function(cpu, environment) }
	}
	return &LinkedProcess{
		Info: info, Interpreter: info.Interpreter, Main: mainImage, Libraries: libraries,
		BuiltinLibraries: builtinList, Memory: memory, Entry: entry, StackPointer: stackPointer,
		TLS: processTLSBase, Imports: imports, preloadSONAMEs: preloadSONAMEs, scopeSONAMEs: scopeSONAMEs,
		scopeSONAMEsInitialized: true,
		preinit:                 preinit, initOrder: initOrder, Filesystem: options.Filesystem,
		WorkingDirectory: options.WorkingDirectory, GuestUID: guestUID, GuestGID: guestGID,
		GuestPID: guestPID, GuestPPID: guestPPID,
		clearTIDAddress: processThreadBase + processThreadTIDOffset,
		signalStack: processSignalStack{sp: processAltSignalStackBase + processAltSignalStackGuard,
			size: processAltSignalStackSize - processAltSignalStackGuard}, linkOptions: options,
	}, nil
}

func initializeProcessEnvironment(memory *Memory, libraries []*Image, stackPointer uint64, argc int) error {
	if memory == nil || stackPointer == 0 || argc < 0 ||
		uint64(argc+2) > math.MaxUint64/8 || stackPointer > math.MaxUint64-uint64(argc+2)*8 {
		return fmt.Errorf("invalid initial environment vector")
	}
	environmentVector := stackPointer + uint64(argc+2)*8
	for _, library := range libraries {
		if library == nil {
			continue
		}
		for symbol, definition := range library.DynamicSymbols {
			if symbol.Name != "environ" && symbol.Name != "__environ" {
				continue
			}
			if definition.Type != elf.STT_OBJECT || definition.Address == 0 {
				continue
			}
			if err := memory.WriteUint(definition.Address, 8, environmentVector); err != nil {
				return fmt.Errorf("write %s in %s: %w", symbol.Name, library.SONAME, err)
			}
		}
	}
	return nil
}

func initializeProcessThreadTLS(memory *Memory, guestTID int32) error {
	if memory == nil || guestTID <= 0 {
		return fmt.Errorf("guest memory and positive initial thread ID are required")
	}
	if err := memory.Map(processThreadBase, make([]byte, processTLSSize)); err != nil {
		return fmt.Errorf("map single-thread Bionic state: %w", err)
	}
	if err := memory.Map(processBionicTLSBase, make([]byte, processBionicTLSSize)); err != nil {
		return fmt.Errorf("map single-thread Bionic TLS state: %w", err)
	}
	// Keep Bionic's first 4 KiB guard page unmapped; the signal stack begins
	// immediately after it, while pthread_internal_t retains the mapping base.
	if err := memory.Map(processAltSignalStackBase+processAltSignalStackGuard,
		make([]byte, processAltSignalStackSize-processAltSignalStackGuard)); err != nil {
		return fmt.Errorf("map Bionic main-thread alternate signal stack: %w", err)
	}
	// Bionic API 26 stores its TLS slots inside pthread_internal_t. Slot zero is
	// the address of that array, slot one points back to pthread_internal_t and
	// slot five receives the stack guard after the initial Linux stack is built.
	if err := memory.WriteUint(processTLSBase, 8, processTLSBase); err != nil {
		return fmt.Errorf("initialize Bionic TLS self slot: %w", err)
	}
	if err := memory.WriteUint(processTLSBase+8, 8, processThreadBase); err != nil {
		return fmt.Errorf("initialize Bionic TLS thread slot: %w", err)
	}
	if err := updateProcessThreadIdentity(memory, processThreadBase, guestTID); err != nil {
		return err
	}
	// Bionic's pthread_internal_t points at its per-thread libc state. API 26 libc
	// stores passwd/group lookup buffers in this block, among other thread-local data.
	if err := memory.WriteUint(processThreadBase+processThreadBionicTLS, 8, processBionicTLSBase); err != nil {
		return fmt.Errorf("initialize Bionic libc thread state: %w", err)
	}
	if err := memory.WriteUint(processThreadBase+processThreadAltSignalStack, 8, processAltSignalStackBase); err != nil {
		return fmt.Errorf("initialize Bionic alternate signal stack pointer: %w", err)
	}
	return nil
}

func updateProcessThreadIdentity(memory *Memory, threadBase uint64, guestTID int32) error {
	if memory == nil || threadBase == 0 || guestTID <= 0 {
		return fmt.Errorf("guest memory, thread address and positive thread ID are required")
	}
	if err := memory.WriteUint(threadBase+processThreadTIDOffset, 4, uint64(uint32(guestTID))); err != nil {
		return fmt.Errorf("initialize Bionic main-thread TID: %w", err)
	}
	if err := memory.WriteUint(threadBase+processThreadCachedPID, 4, uint64(uint32(guestTID))); err != nil {
		return fmt.Errorf("initialize Bionic main-thread cached PID: %w", err)
	}
	return nil
}

func initializeProcessThreadStackGuard(memory *Memory, tlsBase, stackPointer uint64) error {
	randomAddress, err := readInitialProcessAuxvValue(memory, stackPointer, linuxATRandom)
	if err != nil {
		return err
	}
	guard, err := memory.ReadUint(randomAddress, 8)
	if err != nil {
		return fmt.Errorf("read AT_RANDOM stack guard bytes: %w", err)
	}
	if tlsBase > math.MaxUint64-40 {
		return fmt.Errorf("Bionic TLS stack guard pointer overflow")
	}
	if err := memory.WriteUint(tlsBase+40, 8, guard); err != nil {
		return fmt.Errorf("write TLS_SLOT_STACK_GUARD: %w", err)
	}
	return nil
}

func initializeProcessKernelArgumentBlock(memory *Memory, tlsBase, stackPointer uint64) error {
	if memory == nil || tlsBase == 0 || tlsBase > math.MaxUint64-24 ||
		stackPointer == 0 || stackPointer > math.MaxUint64-8 {
		return fmt.Errorf("invalid Bionic kernel argument block inputs")
	}
	argc, err := memory.ReadUint(stackPointer, 8)
	if err != nil {
		return fmt.Errorf("read initial argc: %w", err)
	}
	if argc > processMaxArgs {
		return fmt.Errorf("initial argc %d exceeds limit %d", argc, processMaxArgs)
	}
	argv := stackPointer + 8
	if argc+1 > math.MaxUint64/8 || argv > math.MaxUint64-(argc+1)*8 {
		return fmt.Errorf("initial argv vector overflows address space")
	}
	envp := argv + (argc+1)*8
	var auxv uint64
	for index := uint64(0); index <= processMaxEnv; index++ {
		if index > math.MaxUint64/8 || envp > math.MaxUint64-index*8 {
			return fmt.Errorf("initial environment vector overflows address space")
		}
		entry, readErr := memory.ReadUint(envp+index*8, 8)
		if readErr != nil {
			return fmt.Errorf("read initial envp[%d]: %w", index, readErr)
		}
		if entry == 0 {
			if envp+index*8 > math.MaxUint64-8 {
				return fmt.Errorf("initial auxiliary vector overflows address space")
			}
			auxv = envp + (index+1)*8
			break
		}
	}
	if auxv == 0 {
		return fmt.Errorf("initial environment vector has no terminator")
	}
	if err := memory.Map(processKernelArgsBase, make([]byte, processKernelArgsSize)); err != nil {
		return fmt.Errorf("map Bionic kernel argument block: %w", err)
	}
	for _, field := range []struct {
		offset uint64
		width  int
		value  uint64
	}{{0, 4, argc}, {8, 8, argv}, {16, 8, envp}, {24, 8, auxv}, {32, 8, 0}} {
		if err := memory.WriteUint(processKernelArgsBase+field.offset, field.width, field.value); err != nil {
			return fmt.Errorf("write Bionic kernel argument field at +%#x: %w", field.offset, err)
		}
	}
	if err := memory.WriteUint(tlsBase+24, 8, processKernelArgsBase); err != nil {
		return fmt.Errorf("set TLS_SLOT_BIONIC_PREINIT: %w", err)
	}
	return nil
}

// RunLinkedProcess initializes the prelinked ELF graph, then starts the main image using the Go
// linker state, a single-thread Bionic TLS block, and explicitly dispatched Go import handlers.
// It does not execute the guest linker ELF; dlopen can add bounded ELF objects through Go.
func RunLinkedProcess(process *LinkedProcess) (*ProcessResult, error) {
	if process == nil || process.Memory == nil || process.Entry == 0 || process.StackPointer == 0 || process.TLS == 0 {
		return nil, fmt.Errorf("linked process has incomplete guest state")
	}
	cpu := NewCPU(process.Memory)
	cpu.Imports = process.Imports
	cpu.TLS = process.TLS
	cpu.linkedProcess = process
	result := &ProcessResult{WorkingDirectory: process.WorkingDirectory,
		GuestUID: process.GuestUID, GuestGID: process.GuestGID,
		GuestPID: process.GuestPID, GuestPPID: process.GuestPPID,
		clearTIDAddress: process.clearTIDAddress,
		signalStack:     process.signalStack,
		terminal:        process.linkOptions.Terminal, terminalRows: process.linkOptions.TerminalRows,
		terminalColumns: process.linkOptions.TerminalColumns, terminalEcho: process.linkOptions.Terminal,
		terminalCanonical: process.linkOptions.Terminal}
	if process.linkOptions.MaxSteps > 0 && process.linkOptions.MaxSteps <= maxProcessInstructionLimit {
		cpu.MaxSteps = process.linkOptions.MaxSteps
	}
	instructionLimit := cpu.MaxSteps
	if process.linkOptions.processIDs == nil {
		process.linkOptions.processIDs = &guestProcessIDAllocator{next: process.GuestPID + 1, count: 1}
	}
	syscalls := func(cpu *CPU, immediate uint16) (bool, error) {
		return runLinkedProcessSyscall(process, cpu, result, process.linkOptions.processIDs, 0, immediate)
	}
	if err := initializeProcessLibdl(process, cpu); err != nil {
		return nil, fmt.Errorf("initialize guest libdl: %w", err)
	}
	cpu.syscallHandler = func(cpu *CPU, immediate uint16) (bool, error) {
		stop, err := syscalls(cpu, immediate)
		if err != nil {
			return false, err
		}
		if stop {
			return false, fmt.Errorf("ELF initializer attempted to terminate or block the process")
		}
		return false, nil
	}
	if err := runProcessELFInitializers(process, cpu, result, instructionLimit); err != nil {
		return result, err
	}
	if result.ExitCode != 0 || result.blocked {
		return result, nil
	}
	if result.Steps >= instructionLimit {
		return result, fmt.Errorf("AArch64 process instruction limit %d exhausted during ELF initialization", instructionLimit)
	}
	remaining := instructionLimit - result.Steps
	cpu.MaxSteps = remaining
	if err := cpu.Run(process.Entry, process.StackPointer, syscalls); err != nil {
		pc := cpu.PC - 4
		frameLR := uint64(0)
		if cpu.X[29] <= math.MaxUint64-16 {
			frameRecord := make([]byte, 16)
			if readErr := cpu.Memory.Read(cpu.X[29], frameRecord); readErr == nil {
				frameLR = binary.LittleEndian.Uint64(frameRecord[8:16])
			}
		}
		result.Steps += cpu.Steps
		return result, fmt.Errorf("guest execution fault at %s (LR %s, frame-LR %s, callers %s): %w",
			linkedProcessAddress(process, pc), linkedProcessAddress(process, cpu.X[30]),
			linkedProcessAddress(process, frameLR), linkedProcessBacktrace(process, cpu), err)
	}
	if result.ExitCode == 0 {
		result.FailedSyscall = ProcessSyscallFailure{}
	}
	result.Steps += cpu.Steps
	if result.blocked {
		result.execution = &LinkedProcessExecution{process: process, cpu: cpu, result: result,
			ids: process.linkOptions.processIDs, stdoutOffset: len(result.Stdout), stderrOffset: len(result.Stderr)}
	}
	return result, nil
}

func runLinkedProcessSyscall(process *LinkedProcess, cpu *CPU, result *ProcessResult,
	ids *guestProcessIDAllocator, depth int, immediate uint16) (bool, error) {
	if immediate != 0 {
		return false, fmt.Errorf("unsupported SVC immediate %#x", immediate)
	}
	number := cpu.X[8]
	args := [4]uint64{cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3]}
	var stop bool
	var syscallErr error
	switch number {
	case linuxSysClone:
		cpu.X[0], syscallErr = runLinkedProcessFork(process, cpu, result, ids, depth)
	case linuxSysWait4:
		cpu.X[0] = processWait4(cpu, result, int32(uint32(cpu.X[0])), cpu.X[1], cpu.X[2], cpu.X[3], resultChildren(result))
	case linuxSysExecve:
		cpu.X[0], stop, syscallErr = runLinkedProcessExec(process, cpu, result)
	case linuxSysPselect6:
		var wait *processWaitState
		cpu.X[0], wait, result.blocked = processPselect6(cpu, result, cpu.X[0], cpu.X[1], cpu.X[2],
			cpu.X[3], cpu.X[4], cpu.X[5])
		if result.blocked {
			result.pendingWait = wait
			stop = true
		}
	default:
		stop, syscallErr = handleProcessSyscallWithFilesystem(cpu, result, process.Filesystem, process.WorkingDirectory)
	}
	if syscallErr == nil && cpu.X[0] >= ^uint64(4094) {
		errno := ^cpu.X[0] + 1
		if number <= math.MaxUint16 && errno <= 4095 {
			failure := ProcessSyscallFailure{Number: uint16(number), Errno: uint16(errno), Args: args}
			switch number {
			case linuxSysOpenAt, linuxSysNewfstatAt:
				failure.Path, _ = readGuestCString(cpu.Memory, args[1], processMaxPathBytes)
			case linuxSysFstat:
				if file := result.openFiles[uint64(uint32(args[0]))]; file != nil {
					failure.Path = file.path
				}
			case linuxSysExecve:
				failure.Path, _ = readGuestCString(cpu.Memory, args[0], processMaxPathBytes)
			}
			result.FailedSyscall = failure
		}
	}
	if syscallErr == nil && !stop && !result.blocked {
		signalStop, signalErr := processDeliverPendingSignal(cpu, result)
		if signalErr != nil {
			return true, signalErr
		}
		if signalStop {
			return true, nil
		}
	}
	return stop, syscallErr
}

func runLinkedProcessExec(process *LinkedProcess, cpu *CPU, result *ProcessResult) (uint64, bool, error) {
	filename, err := readGuestCString(cpu.Memory, cpu.X[0], processMaxPathBytes)
	if err != nil {
		return ^uint64(13), false, nil // -EFAULT
	}
	arguments, err := readGuestStringVector(cpu.Memory, cpu.X[1], processMaxArgs)
	if err != nil {
		return ^uint64(7), false, nil // -E2BIG
	}
	environment, err := readGuestStringVector(cpu.Memory, cpu.X[2], processMaxEnv)
	if err != nil {
		return ^uint64(7), false, nil // -E2BIG
	}
	if !path.IsAbs(filename) {
		filename = path.Join(result.WorkingDirectory, filename)
	}
	filename = path.Clean(filename)
	contents, err := readVirtualExecutable(process.Filesystem, filename)
	if err != nil {
		return uint64(negativeProcessErrno(err)), false, nil
	}
	if len(arguments) == 0 {
		arguments = []string{filename}
	}
	linkOptions := process.linkOptions
	linkOptions.Filesystem = process.Filesystem
	linkOptions.WorkingDirectory = result.WorkingDirectory
	linkOptions.ExecutablePath = filename
	linkOptions.GuestUID = result.GuestUID
	linkOptions.GuestGID = result.GuestGID
	linkOptions.GuestPID = result.GuestPID
	linkOptions.GuestPPID = result.GuestPPID
	linkOptions.Terminal = result.terminal
	linkOptions.TerminalRows = result.terminalRows
	linkOptions.TerminalColumns = result.terminalColumns
	request := VirtualSubprocessRequest{Executable: filename, WorkingDirectory: result.WorkingDirectory,
		Arguments: arguments, Environment: environment, GuestUID: result.GuestUID,
		GuestPID: result.GuestPID, GuestPPID: result.GuestPPID, Filesystem: process.Filesystem,
		Terminal: result.terminal, TerminalRows: result.terminalRows, TerminalColumns: result.terminalColumns,
		ProcessLinkOptions: &linkOptions}
	var child virtualShellResult
	if isELF(contents) {
		child = runLinkedVirtualExecutableBytes(request, filename, arguments, contents)
	} else {
		child = runVirtualShell(request)
	}
	appendBoundedProcessOutput(&result.Stdout, child.stdout)
	appendBoundedProcessOutput(&result.Stderr, child.stderr)
	result.GuestELFAttempts = appendProcessGuestELFAttempts(result.GuestELFAttempts, child.guestELFs)
	result.GuestSystemLogs = appendProcessGuestLogs(result.GuestSystemLogs, child.guestLogs)
	result.Steps += child.steps
	result.ExitCode = int32(child.exitCode)
	result.FailedSyscall = ProcessSyscallFailure{}
	return 0, true, nil
}

func readGuestStringVector(memory *Memory, address uint64, limit int) ([]string, error) {
	if address == 0 {
		return nil, nil
	}
	values := make([]string, 0)
	for len(values) < limit {
		if address > math.MaxUint64-uint64(len(values))*8 {
			return nil, fmt.Errorf("guest string vector pointer overflow")
		}
		item, err := memory.ReadUint(address+uint64(len(values))*8, 8)
		if err != nil {
			return nil, err
		}
		if item == 0 {
			return values, nil
		}
		value, err := readGuestCString(memory, item, processMaxStringBytes)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return nil, fmt.Errorf("guest string vector exceeds %d entries", limit)
}

func negativeProcessErrno(err error) int {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return -2 // ENOENT
	case errors.Is(err, fs.ErrPermission):
		return -13 // EACCES
	case errors.Is(err, ErrVirtualShellSourceTooLarge):
		return -7 // E2BIG
	default:
		return -8 // ENOEXEC
	}
}

func linkedProcessBacktrace(process *LinkedProcess, cpu *CPU) string {
	if cpu == nil || cpu.Memory == nil {
		return "unavailable"
	}
	frame := cpu.X[29]
	addresses := make([]string, 0, 8)
	for depth := 0; depth < 16 && frame != 0 && frame%16 == 0 && frame <= math.MaxUint64-16; depth++ {
		record := make([]byte, 16)
		if err := cpu.Memory.Read(frame, record); err != nil {
			break
		}
		previous := binary.LittleEndian.Uint64(record[:8])
		returnAddress := binary.LittleEndian.Uint64(record[8:])
		if returnAddress == 0 {
			break
		}
		label := linkedProcessAddress(process, returnAddress)
		if strings.HasPrefix(label, "main+") && previous >= 8 {
			savedGuard, savedErr := cpu.Memory.ReadUint(previous-8, 8)
			tlsGuard, tlsErr := cpu.Memory.ReadUint(process.TLS+40, 8)
			if savedErr == nil && tlsErr == nil {
				label = fmt.Sprintf("%s(fp=%#x canary=%#x tls=%#x)", label, previous, savedGuard, tlsGuard)
			}
		}
		addresses = append(addresses, label)
		if previous <= frame {
			break
		}
		frame = previous
	}
	if len(addresses) == 0 {
		return "unavailable"
	}
	return strings.Join(addresses, " <- ")
}

func linkedProcessAddress(process *LinkedProcess, address uint64) string {
	if process == nil {
		return fmt.Sprintf("%#x", address)
	}
	images := make([]*Image, 0, len(process.Libraries)+1)
	images = append(images, process.Main)
	images = append(images, process.Libraries...)
	for _, image := range images {
		if image == nil || image.Base > math.MaxUint64-image.MinVAddr || image.Base > math.MaxUint64-image.MaxVAddr {
			continue
		}
		start, end := image.Base+image.MinVAddr, image.Base+image.MaxVAddr
		if address < start || address >= end {
			continue
		}
		name := image.SONAME
		if name == "" {
			name = "main"
		}
		return fmt.Sprintf("%s+%#x", name, address-image.Base)
	}
	return fmt.Sprintf("unmapped:%#x", address)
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
