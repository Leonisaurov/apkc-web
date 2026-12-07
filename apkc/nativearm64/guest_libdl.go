package nativearm64

import (
	"fmt"
	"math"
	"path"
	"strings"
)

const (
	guestRTLDLazy         = uint64(1)
	guestRTLDNow          = uint64(2)
	guestRTLDNoLoad       = uint64(4)
	guestRTLDGlobal       = uint64(0x100)
	guestRTLDNoDelete     = uint64(0x1000)
	guestRTLDNext         = uint64(math.MaxUint64)
	guestDLOpenMainHandle = uint64(1)
	guestDLerrorLimit     = 2048
	guestMaxLibraries     = 128
)

func (r *Guest) guestDlopen(cpu *CPU) error {
	flags := cpu.X[1]
	if flags & ^(guestRTLDLazy|guestRTLDNow|guestRTLDNoLoad|guestRTLDGlobal|guestRTLDNoDelete) != 0 {
		return r.dlopenFailure(cpu, fmt.Errorf("dlopen received unsupported flags %#x", flags))
	}
	mode := flags & (guestRTLDLazy | guestRTLDNow)
	if mode != guestRTLDLazy && mode != guestRTLDNow {
		return r.dlopenFailure(cpu, fmt.Errorf("dlopen requires exactly one of RTLD_LAZY or RTLD_NOW"))
	}
	if cpu.X[0] == 0 {
		cpu.X[0] = guestDLOpenMainHandle
		return nil
	}
	name, err := readCStringLimit(cpu.Memory, cpu.X[0], 4096)
	if err != nil {
		return r.dlopenFailure(cpu, fmt.Errorf("read library name: %w", err))
	}
	if name == "" {
		return r.dlopenFailure(cpu, fmt.Errorf("library name is empty"))
	}
	for _, component := range strings.Split(name, "/") {
		if component == ".." {
			return r.dlopenFailure(cpu, fmt.Errorf("library path %q escapes the APK library directory", name))
		}
	}
	name = path.Base(name)
	if name == "." || name == "/" || name == ".." || !strings.HasSuffix(name, ".so") {
		return r.dlopenFailure(cpu, fmt.Errorf("invalid Android library name %q", name))
	}
	image := r.loaded[name]
	if image == nil {
		if flags&guestRTLDNoLoad != 0 {
			return r.dlopenFailure(cpu, fmt.Errorf("dlopen(%q, RTLD_NOLOAD): object is not loaded", name))
		}
		if isGuestSystemLibrary(name) && (r.systemProfile == nil || !r.systemProfile.HasLibrary(name)) {
			return r.dlopenFailure(cpu, fmt.Errorf("Android system library %q is absent from the JNI guest profile", name))
		}
		if !isGuestSystemLibrary(name) && r.libraryResolver == nil {
			return r.dlopenFailure(cpu, fmt.Errorf("no APK library resolver is available for %q", name))
		}
		data, err := r.resolveLibraryData(name)
		if err != nil {
			return r.dlopenFailure(cpu, fmt.Errorf("resolve APK library %q: %w", name, err))
		}
		if len(data) == 0 {
			return r.dlopenFailure(cpu, fmt.Errorf("APK resolver returned empty bytes for %q", name))
		}
		image, _, err = r.loadLibraryResolved(name, data, r.resolveLibraryData, false, true)
		if err != nil {
			return r.dlopenFailure(cpu, err)
		}
	}
	if flags&guestRTLDGlobal != 0 {
		for _, library := range r.libraryScope(name) {
			if !containsGuestLibrary(r.globalLibraries, library) {
				r.globalLibraries = append(r.globalLibraries, library)
			}
		}
	}
	if r.dlopenReferences[name] != math.MaxUint32 {
		r.dlopenReferences[name]++
	}
	cpu.X[0] = image.Base
	return nil
}

func (r *Guest) guestDlsym(cpu *CPU) error {
	name, err := readCStringLimit(cpu.Memory, cpu.X[1], guestDLerrorLimit)
	if err != nil || name == "" {
		if err == nil {
			err = fmt.Errorf("symbol name is empty")
		}
		return r.dlopenFailure(cpu, fmt.Errorf("dlsym: %w", err))
	}
	handle := cpu.X[0]
	var scope []string
	switch handle {
	case 0, guestDLOpenMainHandle:
		scope = append(scope, r.globalLibraries...)
	case guestRTLDNext:
		caller := cpu.X[30]
		start := -1
		for index, library := range r.globalLibraries {
			image := r.loaded[library]
			if image != nil && caller >= image.Base+image.MinVAddr && caller < image.Base+image.MaxVAddr {
				start = index + 1
				break
			}
		}
		if start < 0 {
			return r.dlopenFailure(cpu, fmt.Errorf("dlsym(RTLD_NEXT): caller %#x is outside the global ELF scope", caller))
		}
		scope = append(scope, r.globalLibraries[start:]...)
	default:
		root := r.libraryNameForHandle(handle)
		if root == "" {
			return r.dlopenFailure(cpu, fmt.Errorf("dlsym: invalid handle %#x", handle))
		}
		scope = r.libraryScope(root)
	}
	for _, library := range scope {
		if image := r.loaded[library]; image != nil {
			if address := image.ExportedSymbols[name]; address != 0 {
				cpu.X[0] = address
				return nil
			}
		}
	}
	return r.dlopenFailure(cpu, fmt.Errorf("dlsym: symbol %q is not in the lookup scope", name))
}

func (r *Guest) guestDlclose(cpu *CPU) error {
	name := r.libraryNameForHandle(cpu.X[0])
	if name == "" {
		return r.dlopenFailure(cpu, fmt.Errorf("dlclose: invalid handle %#x", cpu.X[0]))
	}
	if references := r.dlopenReferences[name]; references > 1 {
		r.dlopenReferences[name] = references - 1
	} else {
		delete(r.dlopenReferences, name)
	}
	// Mappings stay pinned because JNI may retain function pointers after dlclose.
	cpu.X[0] = 0
	return nil
}

func (r *Guest) guestDlerror(cpu *CPU) error {
	if r.dlopenError == "" {
		cpu.X[0] = 0
		return nil
	}
	message := r.dlopenError
	r.dlopenError = ""
	if r.dlopenErrorStorage == 0 {
		address, err := r.allocate(uint64(guestDLerrorLimit + 1))
		if err != nil {
			return fmt.Errorf("allocate dlerror storage: %w", err)
		}
		r.dlopenErrorStorage = address
	}
	if err := writeCString(r.memory, r.dlopenErrorStorage, message); err != nil {
		return fmt.Errorf("write dlerror string: %w", err)
	}
	cpu.X[0] = r.dlopenErrorStorage
	return nil
}

func (r *Guest) dlopenFailure(cpu *CPU, err error) error {
	message := err.Error()
	if len(message) > guestDLerrorLimit {
		message = message[:guestDLerrorLimit]
	}
	r.dlopenError = message
	cpu.X[0] = 0
	return nil
}

func (r *Guest) libraryNameForHandle(handle uint64) string {
	for name, image := range r.loaded {
		if image != nil && image.Base == handle {
			return name
		}
	}
	return ""
}

func (r *Guest) libraryScope(root string) []string {
	var scope []string
	seen := make(map[string]bool)
	var visit func(string)
	visit = func(name string) {
		if seen[name] || r.loaded[name] == nil {
			return
		}
		seen[name] = true
		scope = append(scope, name)
		for _, dependency := range r.libraryNeeded[name] {
			visit(dependency)
		}
	}
	visit(root)
	return scope
}

func containsGuestLibrary(libraries []string, name string) bool {
	for _, library := range libraries {
		if library == name {
			return true
		}
	}
	return false
}

func (r *Guest) callNestedInitializer(entry uint64, library, kind string) error {
	if r.cpu == nil {
		return fmt.Errorf("guest CPU is unavailable for %s in %q", kind, library)
	}
	outer := cpuSnapshot(r.cpu)
	if outer.steps >= outer.maxSteps {
		return fmt.Errorf("AArch64 instruction limit %d exhausted before %s in %q", outer.maxSteps, kind, library)
	}
	remaining := outer.maxSteps - outer.steps
	r.cpu.MaxSteps = remaining
	// JNI callbacks and the calling native frame use the upper half of the reserved guest stack.
	// Constructors invoked by dlopen use a bounded lower-half stack so nested CPU execution cannot
	// overwrite the suspended caller's saved registers or locals.
	nestedStackTop := probeStack + 512*1024 - 0x100
	_, err := r.cpu.Call(entry, probeStop, nestedStackTop, nil, nil)
	used := r.cpu.Steps
	restoreCPUSnapshot(r.cpu, outer)
	r.cpu.Steps = outer.steps + used
	if err != nil {
		return fmt.Errorf("run %s for dynamically loaded %q at %#x: %w", kind, library, entry, err)
	}
	return nil
}
