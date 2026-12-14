package nativearm64

import (
	"bytes"
	"debug/elf"
	"fmt"
	"math"
	"path"
	"strings"
)

type processDlopenNode struct {
	soname string
	data   []byte
	probe  *Image
	base   uint64
}

type processDlopenInitializerError struct {
	cause error
}

func (e *processDlopenInitializerError) Error() string { return e.cause.Error() }

func (e *processDlopenInitializerError) Unwrap() error { return e.cause }

func (r *processLibdlRuntime) load(process *LinkedProcess, cpu *CPU, name string, flags uint64) (uint64, error) {
	if process == nil || cpu == nil || cpu.Memory == nil {
		return 0, fmt.Errorf("linked process and guest memory are required")
	}
	request, err := processDlopenRootRequest(process, r.objects(process), cpu.X[30], name)
	if err != nil {
		return 0, err
	}
	if len(request.Needed) == 0 || containsNUL(request.Needed) || request.Needed == "." || request.Needed == ".." {
		return 0, fmt.Errorf("invalid library name %q", name)
	}

	loaded := make(map[string]bool, len(process.Libraries)+len(process.BuiltinLibraries))
	for _, object := range r.objects(process) {
		loaded[object.soname] = true
	}
	builtinCatalog, err := indexBuiltinLibraries(process.linkOptions.Builtins)
	if err != nil {
		return 0, fmt.Errorf("index Go libraries for dlopen: %w", err)
	}
	for index := range process.BuiltinLibraries {
		builtin := &process.BuiltinLibraries[index]
		if builtin.SONAME != "" {
			builtinCatalog[builtin.SONAME] = builtin
		}
	}

	mappedBytes := uint64(0)
	if process.Main != nil {
		mappedBytes = uint64(len(process.Main.Memory))
		if mappedBytes > processMaxMappedBytes {
			return 0, fmt.Errorf("main ELF image already exceeds %d mapped bytes", processMaxMappedBytes)
		}
	}
	for _, image := range process.Libraries {
		if image == nil {
			continue
		}
		if uint64(len(image.Memory)) > processMaxMappedBytes-mappedBytes {
			return 0, fmt.Errorf("loaded ELF graph already exceeds %d mapped bytes", processMaxMappedBytes)
		}
		mappedBytes += uint64(len(image.Memory))
	}
	var stagedBytes, sourceBytes uint64
	newBySONAME := make(map[string]*processDlopenNode)
	newBuiltins := make(map[string]*ProcessBuiltinLibrary)
	newBuiltinOrder := make([]*ProcessBuiltinLibrary, 0)
	groupOrder := make([]string, 0)
	groupSeen := make(map[string]bool)
	ordered := make([]*processDlopenNode, 0)
	addGroupSONAME := func(soname string) {
		if soname != "" && !groupSeen[soname] {
			groupSeen[soname] = true
			groupOrder = append(groupOrder, soname)
		}
	}
	probeResolver := func(ImportRequirement) (uint64, bool) { return processProbeBase + maxImageSpan, true }
	open := func(request ProcessLibraryRequest) ([]byte, error) {
		if data, handled, err := process.linkOptions.SystemProfile.resolveDependency(request.RequesterSONAME, request.Needed); handled {
			return data, err
		}
		if isGuestSystemLibrary(request.Needed) && !legacyGuestPlatformLibrary(request.Needed) {
			return nil, fmt.Errorf("Android system library %s has no configured profile", request.Needed)
		}
		if process.linkOptions.OpenLibrary == nil {
			return nil, fmt.Errorf("no guest library opener is configured for %s", request.Needed)
		}
		return process.linkOptions.OpenLibrary(request)
	}
	var loadRequest func(ProcessLibraryRequest, string) (string, error)
	loadRequest = func(request ProcessLibraryRequest, expectedSONAME string) (string, error) {
		if err := process.linkOptions.SystemProfile.checkAccess(request.RequesterSONAME, request.Needed); err != nil {
			return "", err
		}
		if expectedSONAME != "" {
			if loaded[expectedSONAME] || newBySONAME[expectedSONAME] != nil || newBuiltins[expectedSONAME] != nil {
				addGroupSONAME(expectedSONAME)
				return expectedSONAME, nil
			}
		}
		if builtin := builtinCatalog[request.Needed]; builtin != nil && !process.linkOptions.SystemProfile.HasLibrary(request.Needed) && !(process.linkOptions.SystemProfile.strict() && (process.linkOptions.SystemProfile.HasLibrary(request.RequesterSONAME) || isGuestSystemLibrary(request.Needed))) {
			soname := builtin.SONAME
			if loaded[soname] {
				addGroupSONAME(soname)
				return soname, nil
			}
			if newBuiltins[soname] == nil {
				newBuiltins[soname] = builtin
				newBuiltinOrder = append(newBuiltinOrder, builtin)
			}
			addGroupSONAME(soname)
			return soname, nil
		}
		if 1+len(process.Libraries)+len(process.BuiltinLibraries)+len(ordered)+len(newBuiltinOrder) >= processMaxLibraries {
			return "", fmt.Errorf("loaded ELF graph would exceed %d libraries", processMaxLibraries)
		}
		data, err := open(request)
		if err != nil {
			return "", fmt.Errorf("resolve %s from %s: %w", request.Needed, request.RequesterSONAME, err)
		}
		if len(data) == 0 || uint64(len(data)) > MaxProcessFileBytes {
			return "", fmt.Errorf("guest DSO %s has invalid size %d", request.Needed, len(data))
		}
		if uint64(len(data)) > processMaxMappedBytes-sourceBytes {
			return "", fmt.Errorf("dlopen source graph exceeds %d bytes", processMaxMappedBytes)
		}
		probe, err := inspectProcessDlopenELF(data, processMaxMappedBytes-mappedBytes-stagedBytes, probeResolver)
		if err != nil {
			return "", fmt.Errorf("inspect guest DSO %s: %w", request.Needed, err)
		}
		soname := probe.SONAME
		if soname == "" {
			soname = request.Needed
		}
		if expectedSONAME != "" {
			if err := validateProcessDependencySONAME(expectedSONAME, probe.SONAME); err != nil {
				return "", err
			}
		}
		if process.linkOptions.SystemProfile.HasLibrary(soname) && soname != request.Needed {
			return "", fmt.Errorf("dlopen cannot impersonate system library %s", soname)
		}
		if loaded[soname] {
			addGroupSONAME(soname)
			return soname, nil
		}
		if newBySONAME[soname] != nil {
			addGroupSONAME(soname)
			return soname, nil
		}
		probe.SONAME = soname
		stagedBytes += probe.MaxVAddr - probe.MinVAddr
		sourceBytes += uint64(len(data))
		probe.Memory = nil
		node := &processDlopenNode{soname: soname, data: data, probe: probe}
		newBySONAME[soname] = node
		ordered = append(ordered, node)
		addGroupSONAME(soname)
		for _, needed := range probe.Needed {
			dependency := ProcessLibraryRequest{
				RequesterSONAME: soname,
				ExecutablePath:  process.linkOptions.ExecutablePath,
				Needed:          needed,
				RunPath:         append([]string(nil), probe.RunPath...),
				RPath:           append([]string(nil), probe.RPath...),
			}
			if _, err := loadRequest(dependency, needed); err != nil {
				return "", err
			}
		}
		return soname, nil
	}

	expectedSONAME := ""
	if !strings.Contains(name, "/") {
		expectedSONAME = request.Needed
	}
	rootSONAME, err := loadRequest(request, expectedSONAME)
	if err != nil {
		return 0, err
	}
	if len(ordered) == 0 && len(newBuiltinOrder) == 0 {
		if object := r.findObject(process, rootSONAME); object != nil {
			if flags&processRTLDGlobal != 0 {
				r.promote(process, rootSONAME)
			}
			return object.handle, nil
		}
		return 0, fmt.Errorf("resolved %s without a loaded ELF object", rootSONAME)
	}
	if 1+len(process.Libraries)+len(process.BuiltinLibraries)+len(ordered)+len(newBuiltinOrder) > processMaxLibraries {
		return 0, fmt.Errorf("loaded ELF graph would exceed %d libraries", processMaxLibraries)
	}

	cursor := processLibraryBase
	for _, image := range append(append([]*Image(nil), process.Libraries...), process.Main) {
		if image == nil || image.Base > math.MaxUint64-image.MaxVAddr-processImageGap {
			continue
		}
		end := alignUp(image.Base+image.MaxVAddr+processImageGap, pageSize)
		if end > cursor {
			cursor = end
		}
	}
	for _, node := range ordered {
		span := node.probe.MaxVAddr - node.probe.MinVAddr
		if span > processMaxMappedBytes-mappedBytes {
			return 0, fmt.Errorf("loaded ELF graph exceeds %d mapped bytes", processMaxMappedBytes)
		}
		mappedBytes += span
		node.base = cursor
		if node.probe.MaxVAddr > math.MaxUint64-cursor-processImageGap {
			return 0, fmt.Errorf("guest address range overflows while placing %s", node.soname)
		}
		cursor = alignUp(cursor+node.probe.MaxVAddr+processImageGap, pageSize)
		if cursor >= processMaxLibraryEnd {
			return 0, fmt.Errorf("guest DSO images collide with the process stack at %#x", cursor)
		}
	}

	allObjects := r.objects(process)
	globalObjects := processLibdlGlobalObjects(allObjects)
	providers := processDlopenProviders(globalObjects)
	providerSONAMEs := make(map[string]bool, len(providers)+len(groupOrder))
	for _, provider := range providers {
		providerSONAMEs[provider.SONAME] = true
	}
	objectsBySONAME := make(map[string]processLibdlObject, len(allObjects))
	for _, object := range allObjects {
		objectsBySONAME[object.soname] = object
	}
	preloaded := make(map[string]bool, len(process.preloadSONAMEs))
	for _, soname := range process.preloadSONAMEs {
		preloaded[soname] = true
	}
	preloadProviders := make([]*Image, 0, len(preloaded))
	for _, object := range r.objects(process) {
		if preloaded[object.soname] {
			if provider := processLibdlProviderImage(object); provider != nil {
				preloadProviders = append(preloadProviders, provider)
			}
		}
	}
	for _, soname := range groupOrder {
		if providerSONAMEs[soname] {
			continue
		}
		if builtin := newBuiltins[soname]; builtin != nil {
			providers = append(providers, builtinProviderImage(builtin))
			providerSONAMEs[soname] = true
		} else if node := newBySONAME[soname]; node != nil {
			providers = append(providers, rebaseProviderImage(node.probe, node.base))
			providerSONAMEs[soname] = true
		} else if object, exists := objectsBySONAME[soname]; exists {
			if provider := processLibdlProviderImage(object); provider != nil {
				providers = append(providers, provider)
				providerSONAMEs[soname] = true
			}
		}
	}
	overrideAddresses, err := indexProcessImportOverrides(process.linkOptions.Overrides)
	if err != nil {
		return 0, fmt.Errorf("index process overrides for dlopen: %w", err)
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

	newImages := make(map[string]*Image, len(ordered))
	for _, node := range ordered {
		image, err := loadAtVersionedWithLimit(node.data, node.base, node.probe.MaxVAddr-node.probe.MinVAddr, resolve)
		if err != nil {
			return 0, fmt.Errorf("relocate dynamically loaded DSO %s: %w", node.soname, err)
		}
		if image.SONAME == "" {
			image.SONAME = node.soname
		}
		newImages[node.soname] = image
	}
	mapped := make([]*Image, 0, len(ordered))
	for _, node := range ordered {
		image := newImages[node.soname]
		if err := cpu.Memory.MapImage(image); err != nil {
			for _, previous := range mapped {
				_ = cpu.Memory.Unmap(previous.Base+previous.MinVAddr, uint64(len(previous.Memory)))
			}
			return 0, fmt.Errorf("map dynamically loaded DSO %s: %w", node.soname, err)
		}
		mapped = append(mapped, image)
	}
	if process.Imports == nil {
		process.Imports = cpu.Imports
	}
	if cpu.Imports == nil {
		cpu.Imports = process.Imports
	}
	if process.Imports == nil {
		process.Imports = make(map[uint64]ImportFunc)
		cpu.Imports = process.Imports
	}
	newImports, _, err := collectBuiltinFunctions(processBuiltinValues(newBuiltinOrder))
	if err != nil {
		for _, image := range mapped {
			_ = cpu.Memory.Unmap(image.Base+image.MinVAddr, uint64(len(image.Memory)))
		}
		return 0, fmt.Errorf("collect dynamically loaded Go imports: %w", err)
	}
	for address := range newImports {
		_, processExists := process.Imports[address]
		_, cpuExists := cpu.Imports[address]
		if processExists || cpuExists {
			for _, image := range mapped {
				_ = cpu.Memory.Unmap(image.Base+image.MinVAddr, uint64(len(image.Memory)))
			}
			return 0, fmt.Errorf("dynamically loaded Go import trampoline %#x is already occupied", address)
		}
	}

	ensureProcessLibraryScope(process, allObjects)
	for _, node := range ordered {
		process.Libraries = append(process.Libraries, newImages[node.soname])
	}
	for _, builtin := range newBuiltinOrder {
		process.BuiltinLibraries = append(process.BuiltinLibraries, *builtin)
	}
	for address, function := range newImports {
		process.Imports[address] = function
		cpu.Imports[address] = function
	}
	if flags&processRTLDGlobal != 0 {
		r.promote(process, rootSONAME)
	}

	if err := runProcessDlopenInitializers(cpu, process, ordered, newImages, rootSONAME); err != nil {
		return 0, err
	}
	if object := r.findObject(process, rootSONAME); object != nil {
		return object.handle, nil
	}
	return 0, fmt.Errorf("loaded DSO %s has no handle", rootSONAME)
}

func processDlopenRootRequest(process *LinkedProcess, objects []processLibdlObject, caller uint64,
	name string) (ProcessLibraryRequest, error) {
	request := ProcessLibraryRequest{ExecutablePath: process.linkOptions.ExecutablePath, Needed: name}
	requesterSONAME := "<main>"
	for _, object := range objects {
		if object.image == nil || !processLibdlObjectContains(object, caller) {
			continue
		}
		requesterSONAME = object.soname
		request.RunPath = append([]string(nil), object.image.RunPath...)
		request.RPath = append([]string(nil), object.image.RPath...)
		break
	}
	request.RequesterSONAME = requesterSONAME
	if strings.Contains(name, "/") {
		origin := path.Dir(process.linkOptions.ExecutablePath)
		if origin == "." || origin == "" {
			origin = process.WorkingDirectory
		}
		name = strings.ReplaceAll(name, "${ORIGIN}", origin)
		name = strings.ReplaceAll(name, "$ORIGIN", origin)
		if !path.IsAbs(name) {
			name = path.Join(process.WorkingDirectory, name)
		}
		name = path.Clean(name)
		request.Needed = path.Base(name)
		request.RunPath = []string{path.Dir(name)}
		request.RPath = nil
	}
	if len(request.Needed) > processMaxPathBytes || containsNUL(request.Needed) {
		return ProcessLibraryRequest{}, fmt.Errorf("invalid guest library path")
	}
	return request, nil
}

func inspectProcessDlopenELF(data []byte, limit uint64, resolve ResolveVersionedImport) (*Image, error) {
	file, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("read ELF: %w", err)
	}
	if file.Type != elf.ET_DYN {
		return nil, fmt.Errorf("ELF type %v is not a shared object", file.Type)
	}
	hasDynamic := false
	for _, program := range file.Progs {
		if program.Type == elf.PT_DYNAMIC {
			hasDynamic = true
			break
		}
	}
	if !hasDynamic {
		return nil, fmt.Errorf("ELF has no PT_DYNAMIC segment")
	}
	return loadAtVersionedWithLimit(data, processProbeBase, limit, resolve)
}

func processDlopenProviders(objects []processLibdlObject) []*Image {
	providers := make([]*Image, 0, len(objects))
	for _, object := range objects {
		if provider := processLibdlProviderImage(object); provider != nil {
			providers = append(providers, provider)
		}
	}
	return providers
}

func processLibdlProviderImage(object processLibdlObject) *Image {
	if object.image != nil {
		return object.image
	}
	if object.builtin != nil {
		return builtinProviderImage(object.builtin)
	}
	return nil
}

func processBuiltinValues(builtins []*ProcessBuiltinLibrary) []ProcessBuiltinLibrary {
	values := make([]ProcessBuiltinLibrary, 0, len(builtins))
	for _, builtin := range builtins {
		if builtin != nil {
			values = append(values, *builtin)
		}
	}
	return values
}

func ensureProcessLibraryScope(process *LinkedProcess, objects []processLibdlObject) {
	if process.scopeSONAMEsInitialized {
		return
	}
	process.scopeSONAMEs = process.scopeSONAMEs[:0]
	for _, object := range objects {
		if object.soname == "<main>" {
			continue
		}
		appendProcessLibraryScope(process, object.soname)
	}
	process.scopeSONAMEsInitialized = true
}

func appendProcessLibraryScope(process *LinkedProcess, soname string) {
	for _, current := range process.scopeSONAMEs {
		if current == soname {
			return
		}
	}
	process.scopeSONAMEs = append(process.scopeSONAMEs, soname)
}

func (r *processLibdlRuntime) promote(process *LinkedProcess, soname string) {
	ensureProcessLibraryScope(process, r.objects(process))
	objects := r.objects(process)
	bySONAME := make(map[string]processLibdlObject, len(objects))
	for _, object := range objects {
		bySONAME[object.soname] = object
	}
	seen := make(map[string]bool, len(objects))
	var promoteDependencies func(string)
	promoteDependencies = func(current string) {
		if seen[current] {
			return
		}
		seen[current] = true
		object, exists := bySONAME[current]
		if !exists {
			return
		}
		appendProcessLibraryScope(process, current)
		if object.image != nil {
			for _, dependency := range object.image.Needed {
				promoteDependencies(dependency)
			}
		}
	}
	promoteDependencies(soname)
}

func runProcessDlopenInitializers(cpu *CPU, process *LinkedProcess, ordered []*processDlopenNode,
	images map[string]*Image, rootSONAME string) error {
	bySONAME := make(map[string]*processDlopenNode, len(ordered))
	for _, node := range ordered {
		bySONAME[node.soname] = node
	}
	visited := make(map[string]bool, len(ordered))
	var visit func(string) error
	visit = func(soname string) error {
		if visited[soname] {
			return nil
		}
		visited[soname] = true
		node := bySONAME[soname]
		if node == nil {
			return nil
		}
		for _, needed := range node.probe.Needed {
			if err := visit(needed); err != nil {
				return err
			}
		}
		image := images[soname]
		metadata, err := readProcessELFInitializers(node.data, image, false)
		if err != nil {
			return fmt.Errorf("read dynamically loaded %s initializers: %w", soname, err)
		}
		if err := callProcessDlopenInitializer(cpu, metadata.Init, soname, "DT_INIT"); err != nil {
			return &processDlopenInitializerError{cause: err}
		}
		for offset := uint64(0); offset < metadata.InitArraySize; offset += 8 {
			entry, err := cpu.Memory.ReadUint(metadata.InitArray+offset, 8)
			if err != nil {
				return fmt.Errorf("read %s DT_INIT_ARRAY[%d]: %w", soname, offset/8, err)
			}
			if err := callProcessDlopenInitializer(cpu, entry, soname, fmt.Sprintf("DT_INIT_ARRAY[%d]", offset/8)); err != nil {
				return &processDlopenInitializerError{cause: err}
			}
		}
		return nil
	}
	return visit(rootSONAME)
}

func callProcessDlopenInitializer(cpu *CPU, address uint64, soname, kind string) error {
	if address == 0 || address == math.MaxUint64 {
		return nil
	}
	outer := cpuSnapshot(cpu)
	if outer.steps >= outer.maxSteps {
		return fmt.Errorf("AArch64 instruction limit %d exhausted before %s in %q", outer.maxSteps, kind, soname)
	}
	cpu.MaxSteps = outer.maxSteps - outer.steps
	_, err := cpu.Call(address, 0xdeadbeef, outer.sp, nil, nil)
	used := cpu.Steps
	restoreCPUSnapshot(cpu, outer)
	cpu.Steps = outer.steps + used
	if err != nil {
		return fmt.Errorf("run %s for dynamically loaded %q at %#x: %w", kind, soname, address, err)
	}
	return nil
}

type processCPUSnapshot struct {
	x              [31]uint64
	v              [32]Vector
	sp, pc, steps  uint64
	maxSteps       uint64
	n, z, c, vFlag bool
	qc             bool
	halted         bool
	exclusiveAddr  uint64
	exclusiveSize  uint8
	exclusiveValid bool
}

func cpuSnapshot(cpu *CPU) processCPUSnapshot {
	return processCPUSnapshot{x: cpu.X, v: cpu.V, sp: cpu.SP, pc: cpu.PC, steps: cpu.Steps,
		maxSteps: cpu.MaxSteps, n: cpu.N, z: cpu.Z, c: cpu.C, vFlag: cpu.VFlag, qc: cpu.QC, halted: cpu.halted,
		exclusiveAddr: cpu.exclusiveAddr, exclusiveSize: cpu.exclusiveSize, exclusiveValid: cpu.exclusiveValid}
}

func restoreCPUSnapshot(cpu *CPU, snapshot processCPUSnapshot) {
	cpu.X, cpu.V = snapshot.x, snapshot.v
	cpu.SP, cpu.PC, cpu.MaxSteps = snapshot.sp, snapshot.pc, snapshot.maxSteps
	cpu.N, cpu.Z, cpu.C, cpu.VFlag, cpu.halted = snapshot.n, snapshot.z, snapshot.c, snapshot.vFlag, snapshot.halted
	cpu.QC = snapshot.qc
	cpu.exclusiveAddr, cpu.exclusiveSize, cpu.exclusiveValid = snapshot.exclusiveAddr, snapshot.exclusiveSize, snapshot.exclusiveValid
}
