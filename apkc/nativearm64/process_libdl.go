package nativearm64

import (
	"debug/elf"
	"errors"
	"fmt"
	"math"
	"path"
	"sort"
)

const (
	processLibdlErrorLimit = 2048
	processRTLDDefault     = uint64(0)
	processRTLDNext        = math.MaxUint64
	processRTLDNoLoad      = uint64(4)
	processRTLDGlobal      = uint64(0x100)
)

type processLibdlRuntime struct {
	process *LinkedProcess
}

type processLibdlObject struct {
	handle  uint64
	soname  string
	image   *Image
	builtin *ProcessBuiltinLibrary
	global  bool
}

func initializeProcessLibdl(process *LinkedProcess, cpu *CPU) error {
	if process == nil || cpu == nil {
		return fmt.Errorf("linked process and CPU are required")
	}
	var builtin *ProcessBuiltinLibrary
	for index := range process.BuiltinLibraries {
		if process.BuiltinLibraries[index].SONAME == "libdl.so" {
			builtin = &process.BuiltinLibraries[index]
			break
		}
	}
	if builtin == nil {
		return nil
	}
	process.Imports = cpu.Imports
	if err := process.Memory.Map(processLibdlStateBase, make([]byte, processLibdlStateSize)); err != nil {
		return fmt.Errorf("map bounded dlerror storage: %w", err)
	}
	runtime := &processLibdlRuntime{process: process}
	for symbol, definition := range builtin.Exports {
		if definition.Address == 0 {
			continue
		}
		name := symbol.Name
		switch name {
		case "dlopen":
			cpu.Imports[definition.Address] = runtime.dlopen
		case "dlsym":
			cpu.Imports[definition.Address] = runtime.dlsym
		case "dlclose":
			cpu.Imports[definition.Address] = runtime.dlclose
		case "dlerror":
			cpu.Imports[definition.Address] = runtime.dlerror
		case "android_get_application_target_sdk_version":
			cpu.Imports[definition.Address] = func(cpu *CPU) error {
				cpu.X[0] = uint64(process.linkOptions.TargetSDKVersion)
				return nil
			}
		}
	}
	return nil
}

func (r *processLibdlRuntime) dlopen(cpu *CPU) error {
	process := r.processForCPU(cpu)
	flags := cpu.X[1]
	if cpu.X[0] == 0 {
		cpu.X[0] = process.Main.Base
		return nil
	}
	name, err := readGuestCString(cpu.Memory, cpu.X[0], processMaxPathBytes)
	if err != nil || name == "" {
		if err == nil {
			err = fmt.Errorf("empty library name")
		}
		r.setError(process, "dlopen: "+err.Error())
		cpu.X[0] = 0
		return nil
	}
	request, err := processDlopenRootRequest(process, r.objects(process), cpu.X[30], name)
	if err == nil {
		err = process.linkOptions.SystemProfile.checkAccess(request.RequesterSONAME, request.Needed)
	}
	if err != nil {
		r.setError(process, "dlopen: "+err.Error())
		cpu.X[0] = 0
		return nil
	}
	object := r.findObject(process, name)
	if object == nil {
		if flags&processRTLDNoLoad != 0 {
			r.setError(process, fmt.Sprintf("dlopen(%q, RTLD_NOLOAD): object is not loaded", name))
			cpu.X[0] = 0
			return nil
		}
		handle, loadErr := r.load(process, cpu, name, flags)
		if loadErr != nil {
			var initializerErr *processDlopenInitializerError
			if errors.As(loadErr, &initializerErr) {
				return loadErr
			}
			r.setError(process, "dlopen: "+loadErr.Error())
			cpu.X[0] = 0
			return nil
		}
		cpu.X[0] = handle
		return nil
	}
	if flags&processRTLDGlobal != 0 {
		r.promote(process, object.soname)
	}
	cpu.X[0] = object.handle
	return nil
}

func (r *processLibdlRuntime) dlsym(cpu *CPU) error {
	process := r.processForCPU(cpu)
	name, err := readGuestCString(cpu.Memory, cpu.X[1], processMaxStringBytes)
	if err != nil || name == "" {
		if err == nil {
			err = fmt.Errorf("empty symbol name")
		}
		r.setError(process, "dlsym: "+err.Error())
		cpu.X[0] = 0
		return nil
	}
	handle := cpu.X[0]
	objects := r.objects(process)
	requester := "<app>"
	for _, object := range objects {
		if processLibdlObjectContains(object, cpu.X[30]) {
			requester = object.soname
			break
		}
	}
	start := 0
	if handle == processRTLDNext || handle == processRTLDDefault {
		globalObjects := processLibdlGlobalObjects(objects)
		objects = globalObjects
	}
	if handle == processRTLDNext {
		caller := cpu.X[30]
		found := -1
		for index, object := range objects {
			if processLibdlObjectContains(object, caller) {
				found = index
				break
			}
		}
		if found < 0 {
			r.setError(process, "dlsym(RTLD_NEXT): caller is outside the global ELF scope")
			cpu.X[0] = 0
			return nil
		}
		start = found + 1
	} else if handle != processRTLDDefault {
		found := -1
		for index, object := range objects {
			if object.handle == handle {
				found = index
				break
			}
		}
		if found < 0 {
			r.setError(process, fmt.Sprintf("dlsym: invalid handle %#x", handle))
			cpu.X[0] = 0
			return nil
		}
		for _, object := range processLibdlHandleScope(objects, objects[found]) {
			if process.linkOptions.SystemProfile.checkAccess(requester, object.soname) != nil {
				continue
			}
			if address := processLibdlObjectSymbol(object, name); address != 0 {
				cpu.X[0] = address
				return nil
			}
		}
		r.setError(process, fmt.Sprintf("dlsym: symbol %q is not defined by %q or its dependencies", name, objects[found].soname))
		cpu.X[0] = 0
		return nil
	}
	for _, object := range objects[start:] {
		if process.linkOptions.SystemProfile.checkAccess(requester, object.soname) != nil {
			continue
		}
		if address := processLibdlObjectSymbol(object, name); address != 0 {
			cpu.X[0] = address
			return nil
		}
	}
	r.setError(process, fmt.Sprintf("dlsym: symbol %q is not in the lookup scope", name))
	cpu.X[0] = 0
	return nil
}

func (r *processLibdlRuntime) dlclose(cpu *CPU) error {
	process := r.processForCPU(cpu)
	handle := cpu.X[0]
	for _, object := range r.objects(process) {
		if object.handle == handle {
			// Objects in the process's DT_NEEDED graph are pinned for the process lifetime.
			cpu.X[0] = 0
			return nil
		}
	}
	r.setError(process, fmt.Sprintf("dlclose: invalid handle %#x", handle))
	cpu.X[0] = math.MaxUint64
	return nil
}

func (r *processLibdlRuntime) dlerror(cpu *CPU) error {
	process := r.processForCPU(cpu)
	if process.dlopenError == "" {
		cpu.X[0] = 0
		return nil
	}
	if err := writeCString(cpu.Memory, processLibdlStateBase, process.dlopenError); err != nil {
		return err
	}
	cpu.X[0] = processLibdlStateBase
	process.dlopenError = ""
	return nil
}

func (r *processLibdlRuntime) setError(process *LinkedProcess, message string) {
	if len(message) > processLibdlErrorLimit {
		message = message[:processLibdlErrorLimit]
	}
	process.dlopenError = message
}

func (r *processLibdlRuntime) findObject(process *LinkedProcess, name string) *processLibdlObject {
	name = path.Base(name)
	for _, object := range r.objects(process) {
		if object.soname == name {
			return &object
		}
	}
	return nil
}

func (r *processLibdlRuntime) processForCPU(cpu *CPU) *LinkedProcess {
	if cpu != nil && cpu.linkedProcess != nil {
		return cpu.linkedProcess
	}
	return r.process
}

func (r *processLibdlRuntime) objects(process *LinkedProcess) []processLibdlObject {
	objects := make([]processLibdlObject, 0, len(process.Libraries)+len(process.BuiltinLibraries)+1)
	seen := make(map[string]bool, len(process.Libraries)+len(process.BuiltinLibraries))
	global := make(map[string]bool, len(process.scopeSONAMEs)+len(process.preloadSONAMEs)+1)
	for _, soname := range process.scopeSONAMEs {
		global[soname] = true
	}
	for _, soname := range process.preloadSONAMEs {
		global[soname] = true
	}
	global["<main>"] = true
	allLibrariesGlobal := !process.scopeSONAMEsInitialized
	appendImage := func(image *Image) {
		if image == nil || seen[image.SONAME] {
			return
		}
		objects = append(objects, processLibdlObject{handle: image.Base, image: image, soname: image.SONAME,
			global: allLibrariesGlobal || global[image.SONAME]})
		seen[image.SONAME] = true
	}
	appendBuiltin := func(builtin *ProcessBuiltinLibrary) {
		if builtin == nil || seen[builtin.SONAME] {
			return
		}
		handle := processBuiltinLibraryHandle(builtin)
		if handle == 0 {
			return
		}
		objects = append(objects, processLibdlObject{handle: handle, builtin: builtin, soname: builtin.SONAME,
			global: allLibrariesGlobal || global[builtin.SONAME]})
		seen[builtin.SONAME] = true
	}
	for _, soname := range process.preloadSONAMEs {
		for _, image := range process.Libraries {
			if image != nil && image.SONAME == soname {
				appendImage(image)
				break
			}
		}
	}
	if process.Main != nil {
		objects = append(objects, processLibdlObject{handle: process.Main.Base, image: process.Main, soname: "<main>", global: true})
		seen["<main>"] = true
	}
	if len(process.scopeSONAMEs) != 0 {
		for _, soname := range process.scopeSONAMEs {
			if seen[soname] {
				continue
			}
			for _, image := range process.Libraries {
				if image != nil && image.SONAME == soname {
					appendImage(image)
					break
				}
			}
			for index := range process.BuiltinLibraries {
				builtin := &process.BuiltinLibraries[index]
				if builtin.SONAME == soname {
					appendBuiltin(builtin)
					break
				}
			}
		}
	}
	for _, image := range process.Libraries {
		appendImage(image)
	}
	for index := range process.BuiltinLibraries {
		appendBuiltin(&process.BuiltinLibraries[index])
	}
	return objects
}

func processLibdlGlobalObjects(objects []processLibdlObject) []processLibdlObject {
	global := make([]processLibdlObject, 0, len(objects))
	for _, object := range objects {
		if object.global {
			global = append(global, object)
		}
	}
	return global
}

func processLibdlHandleScope(objects []processLibdlObject, root processLibdlObject) []processLibdlObject {
	bySONAME := make(map[string]processLibdlObject, len(objects))
	for _, object := range objects {
		bySONAME[object.soname] = object
	}
	ordered := make([]processLibdlObject, 0, len(objects))
	seen := make(map[string]bool, len(objects))
	var visit func(processLibdlObject)
	visit = func(object processLibdlObject) {
		if seen[object.soname] {
			return
		}
		seen[object.soname] = true
		ordered = append(ordered, object)
		if object.image == nil {
			return
		}
		for _, dependency := range object.image.Needed {
			if child, exists := bySONAME[dependency]; exists {
				visit(child)
			}
		}
	}
	visit(root)
	return ordered
}

func processBuiltinLibraryHandle(builtin *ProcessBuiltinLibrary) uint64 {
	if builtin == nil || len(builtin.Exports) == 0 {
		return 0
	}
	addresses := make([]uint64, 0, len(builtin.Exports))
	for _, definition := range builtin.Exports {
		if definition.Address != 0 {
			addresses = append(addresses, definition.Address)
		}
	}
	if len(addresses) == 0 {
		return 0
	}
	sort.Slice(addresses, func(i, j int) bool { return addresses[i] < addresses[j] })
	return addresses[0]
}

func processLibdlObjectContains(object processLibdlObject, address uint64) bool {
	if object.image != nil {
		start := object.image.Base + object.image.MinVAddr
		return address >= start && address-start < object.image.MaxVAddr-object.image.MinVAddr
	}
	return false
}

func processLibdlObjectSymbol(object processLibdlObject, name string) uint64 {
	if object.builtin != nil {
		var address uint64
		for symbol, definition := range object.builtin.Exports {
			if symbol.Name == name && definition.Address != 0 &&
				(definition.Binding == elf.STB_GLOBAL || definition.Binding == elf.STB_WEAK) {
				if address == 0 || definition.Binding == elf.STB_GLOBAL {
					address = definition.Address
				}
			}
		}
		return address
	}
	if object.image == nil {
		return 0
	}
	type candidate struct {
		version    SymbolVersion
		definition DynamicSymbol
	}
	candidates := make([]candidate, 0, 1)
	for version, definition := range object.image.DynamicSymbols {
		if version.Name == name && definition.Address != 0 &&
			(definition.Binding == elf.STB_GLOBAL || definition.Binding == elf.STB_WEAK) &&
			(definition.Visibility == elf.STV_DEFAULT || definition.Visibility == elf.STV_PROTECTED) {
			candidates = append(candidates, candidate{version: version, definition: definition})
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		left, right := candidates[i], candidates[j]
		if left.version.Hidden != right.version.Hidden {
			return !left.version.Hidden
		}
		if (left.version.Version == "") != (right.version.Version == "") {
			return left.version.Version == ""
		}
		if left.definition.Binding != right.definition.Binding {
			return left.definition.Binding == elf.STB_GLOBAL
		}
		return left.version.Index < right.version.Index
	})
	if len(candidates) == 0 {
		return 0
	}
	return candidates[0].definition.Address
}
