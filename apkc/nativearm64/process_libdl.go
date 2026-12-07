package nativearm64

import (
	"debug/elf"
	"fmt"
	"math"
	"path"
	"sort"
)

const (
	processLibdlErrorLimit = 2048
	processRTLDDefault     = uint64(0)
	processRTLDNext        = math.MaxUint64
)

type processLibdlRuntime struct {
	process *LinkedProcess
	memory  *Memory
	error   string
}

type processLibdlObject struct {
	handle  uint64
	soname  string
	image   *Image
	builtin *ProcessBuiltinLibrary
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
	if err := process.Memory.Map(processLibdlStateBase, make([]byte, processLibdlStateSize)); err != nil {
		return fmt.Errorf("map bounded dlerror storage: %w", err)
	}
	runtime := &processLibdlRuntime{process: process, memory: process.Memory}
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
	flags := cpu.X[1]
	if cpu.X[0] == 0 {
		cpu.X[0] = r.process.Main.Base
		return nil
	}
	name, err := readGuestCString(r.memory, cpu.X[0], processMaxPathBytes)
	if err != nil || name == "" {
		if err == nil {
			err = fmt.Errorf("empty library name")
		}
		r.setError("dlopen: " + err.Error())
		cpu.X[0] = 0
		return nil
	}
	object := r.findObject(name)
	if object == nil {
		message := fmt.Sprintf("dlopen(%q): object is not in the prelinked ELF graph", name)
		if flags&4 != 0 {
			message = fmt.Sprintf("dlopen(%q, RTLD_NOLOAD): object is not loaded", name)
		}
		r.setError(message)
		cpu.X[0] = 0
		return nil
	}
	cpu.X[0] = object.handle
	return nil
}

func (r *processLibdlRuntime) dlsym(cpu *CPU) error {
	name, err := readGuestCString(r.memory, cpu.X[1], processMaxStringBytes)
	if err != nil || name == "" {
		if err == nil {
			err = fmt.Errorf("empty symbol name")
		}
		r.setError("dlsym: " + err.Error())
		cpu.X[0] = 0
		return nil
	}
	handle := cpu.X[0]
	objects := r.objects()
	start := 0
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
			r.setError("dlsym(RTLD_NEXT): caller is outside the loaded ELF graph")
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
			r.setError(fmt.Sprintf("dlsym: invalid handle %#x", handle))
			cpu.X[0] = 0
			return nil
		}
		address := processLibdlObjectSymbol(objects[found], name)
		if address == 0 {
			r.setError(fmt.Sprintf("dlsym: symbol %q is not defined by %q", name, objects[found].soname))
		}
		cpu.X[0] = address
		return nil
	}
	for _, object := range objects[start:] {
		if address := processLibdlObjectSymbol(object, name); address != 0 {
			cpu.X[0] = address
			return nil
		}
	}
	r.setError(fmt.Sprintf("dlsym: symbol %q is not in the lookup scope", name))
	cpu.X[0] = 0
	return nil
}

func (r *processLibdlRuntime) dlclose(cpu *CPU) error {
	handle := cpu.X[0]
	for _, object := range r.objects() {
		if object.handle == handle {
			// Objects in the process's DT_NEEDED graph are pinned for the process lifetime.
			cpu.X[0] = 0
			return nil
		}
	}
	r.setError(fmt.Sprintf("dlclose: invalid handle %#x", handle))
	cpu.X[0] = math.MaxUint64
	return nil
}

func (r *processLibdlRuntime) dlerror(cpu *CPU) error {
	if r.error == "" {
		cpu.X[0] = 0
		return nil
	}
	if err := writeCString(r.memory, processLibdlStateBase, r.error); err != nil {
		return err
	}
	cpu.X[0] = processLibdlStateBase
	r.error = ""
	return nil
}

func (r *processLibdlRuntime) setError(message string) {
	if len(message) > processLibdlErrorLimit {
		message = message[:processLibdlErrorLimit]
	}
	r.error = message
}

func (r *processLibdlRuntime) findObject(name string) *processLibdlObject {
	name = path.Base(name)
	for _, object := range r.objects() {
		if object.soname == name {
			return &object
		}
	}
	return nil
}

func (r *processLibdlRuntime) objects() []processLibdlObject {
	objects := make([]processLibdlObject, 0, len(r.process.Libraries)+len(r.process.BuiltinLibraries)+1)
	seen := make(map[string]bool, len(r.process.Libraries)+len(r.process.BuiltinLibraries))
	appendImage := func(image *Image) {
		if image == nil || seen[image.SONAME] {
			return
		}
		objects = append(objects, processLibdlObject{handle: image.Base, image: image, soname: image.SONAME})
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
		objects = append(objects, processLibdlObject{handle: handle, builtin: builtin, soname: builtin.SONAME})
		seen[builtin.SONAME] = true
	}
	for _, soname := range r.process.preloadSONAMEs {
		for _, image := range r.process.Libraries {
			if image != nil && image.SONAME == soname {
				appendImage(image)
				break
			}
		}
	}
	if r.process.Main != nil {
		objects = append(objects, processLibdlObject{handle: r.process.Main.Base, image: r.process.Main, soname: "<main>"})
		seen["<main>"] = true
	}
	if len(r.process.scopeSONAMEs) != 0 {
		for _, soname := range r.process.scopeSONAMEs {
			if seen[soname] {
				continue
			}
			for _, image := range r.process.Libraries {
				if image != nil && image.SONAME == soname {
					appendImage(image)
					break
				}
			}
			for index := range r.process.BuiltinLibraries {
				builtin := &r.process.BuiltinLibraries[index]
				if builtin.SONAME == soname {
					appendBuiltin(builtin)
					break
				}
			}
		}
	}
	for _, image := range r.process.Libraries {
		appendImage(image)
	}
	for index := range r.process.BuiltinLibraries {
		appendBuiltin(&r.process.BuiltinLibraries[index])
	}
	return objects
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
