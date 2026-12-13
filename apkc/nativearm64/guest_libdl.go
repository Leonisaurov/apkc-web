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

func (r *Guest) guestDlopen(cpu *CPU) error { return r.guestDlopenFrom(cpu, cpu.X[30]) }
func (r *Guest) guestCallerLibrary(caller uint64) string {
	for soname, object := range r.loaded {
		if caller >= object.Base+object.MinVAddr && caller < object.Base+object.MaxVAddr {
			return soname
		}
	}
	return "<app>"
}
func (r *Guest) guestDlopenFrom(cpu *CPU, caller uint64) error {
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
	requester := r.guestCallerLibrary(caller)
	if err := r.systemProfile.checkAccess(requester, name); err != nil {
		return r.dlopenFailure(cpu, err)
	}
	image := r.loaded[name]
	if image == nil {
		if flags&guestRTLDNoLoad != 0 {
			return r.dlopenFailure(cpu, fmt.Errorf("dlopen(%q, RTLD_NOLOAD): object is not loaded", name))
		}
		if isGuestSystemLibrary(name) && (r.systemProfile == nil || !r.systemProfile.HasLibrary(name)) {
			return r.dlopenFailure(cpu, fmt.Errorf("Android system library %q is absent from the JNI guest profile", name))
		}
		if !isGuestSystemLibrary(name) && !r.systemProfile.HasLibrary(name) && r.libraryResolver == nil {
			return r.dlopenFailure(cpu, fmt.Errorf("no APK library resolver is available for %q", name))
		}
		data, handled, err := r.systemProfile.resolveDependency(requester, name)
		if !handled {
			data, err = r.resolveLibraryData(name)
		}
		if err != nil {
			return r.dlopenFailure(cpu, fmt.Errorf("resolve APK library %q: %w", name, err))
		}
		if len(data) == 0 {
			return r.dlopenFailure(cpu, fmt.Errorf("APK resolver returned empty bytes for %q", name))
		}
		if err := r.systemProfile.rejectAlias(name, data); err != nil {
			return r.dlopenFailure(cpu, err)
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
	scope := r.libraryScope(name)
	for _, library := range scope {
		if r.dlopenReferences[library] != math.MaxUint32 {
			r.dlopenReferences[library]++
		}
	}
	if flags&guestRTLDNoDelete != 0 {
		for _, library := range scope {
			r.pinnedLibraries[library] = true
		}
	}
	cpu.X[0] = image.Base
	return nil
}

func (r *Guest) guestDlsym(cpu *CPU) error { return r.guestDlsymFrom(cpu, cpu.X[30]) }
func (r *Guest) guestDlsymFrom(cpu *CPU, caller uint64) error {
	requester := r.guestCallerLibrary(caller)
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
		if r.systemProfile.checkAccess(requester, library) != nil {
			continue
		}
		if image := r.loaded[library]; image != nil {
			if address := image.ExportedSymbols[name]; address != 0 {
				if r.audioUnavailableImport(ImportRequirement{Name:name, Library:library}, nil) {
					address = r.stub("audio-unavailable:slCreateEngine")
				} else if r.renderBridge && renderImport(name) && renderLibrary(name, library) {
					address = r.stub(name)
				} else if d, ok := ResolveDynamicImport(ImportRequirement{Name: name}, image); ok && r.unavailableRenderExport(name, library, d.Type) {
					address = r.renderUnavailableStub(name, library)
				}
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
		return r.dlcloseFailure(cpu, fmt.Errorf("dlclose: invalid handle %#x", cpu.X[0]))
	}
	if r.dlopenReferences[name] == 0 {
		return r.dlcloseFailure(cpu, fmt.Errorf("dlclose: handle %#x has no open references", cpu.X[0]))
	}
	scope := r.libraryScope(name)
	for _, library := range scope {
		if references := r.dlopenReferences[library]; references > 1 {
			r.dlopenReferences[library] = references - 1
		} else {
			delete(r.dlopenReferences, library)
		}
	}
	for _, library := range scope {
		if r.dlopenReferences[library] != 0 || r.pinnedLibraries[library] || isGuestSystemLibrary(library) || r.systemProfile.HasLibrary(library) {
			continue
		}
		if !r.finiDone[library] {
			if err := r.runFiniArrayNested(library); err != nil {
				for _, restore := range scope {
					if r.dlopenReferences[restore] != math.MaxUint32 {
						r.dlopenReferences[restore]++
					}
				}
				return r.dlcloseFailure(cpu, err)
			}
			r.finiDone[library] = true
		}
	}
	for _, library := range scope {
		if r.dlopenReferences[library] != 0 || r.pinnedLibraries[library] || isGuestSystemLibrary(library) || r.systemProfile.HasLibrary(library) {
			continue
		}
		if err := r.unloadLibrary(library); err != nil {
			for _, restore := range scope {
				if r.loaded[restore] != nil && r.dlopenReferences[restore] != math.MaxUint32 {
					r.dlopenReferences[restore]++
				}
			}
			return r.dlcloseFailure(cpu, err)
		}
	}
	cpu.X[0] = 0
	return nil
}

func (r *Guest) runFiniArrayNested(name string) error {
	metadata, ok := r.libraryInitializers[name]
	if !ok {
		return fmt.Errorf("finalizer metadata for %q is missing", name)
	}
	progress, ok := r.finiProgress[name]
	if !ok {
		progress.arrayRemaining = metadata.FiniArraySize
		r.finiProgress[name] = progress
	}
	for progress.arrayRemaining > 0 {
		offset := progress.arrayRemaining
		entry, err := r.memory.ReadUint(metadata.FiniArray+offset-8, 8)
		if err != nil {
			return fmt.Errorf("read %q DT_FINI_ARRAY[%d]: %w", name, (offset-8)/8, err)
		}
		if entry != 0 && entry != math.MaxUint64 {
			if err := r.callNestedInitializer(entry, name, fmt.Sprintf("DT_FINI_ARRAY[%d]", (offset-8)/8)); err != nil {
				return err
			}
		}
		progress.arrayRemaining -= 8
		r.finiProgress[name] = progress
	}
	if metadata.Fini != 0 && !progress.dtFiniDone {
		if err := r.callNestedInitializer(metadata.Fini, name, "DT_FINI"); err != nil {
			return err
		}
		progress.dtFiniDone = true
		r.finiProgress[name] = progress
	}
	delete(r.finiProgress, name)
	return nil
}

func (r *Guest) unloadLibrary(name string) error {
	image := r.loaded[name]
	if image == nil {
		return nil
	}
	if err := r.memory.Unmap(image.Base+image.MinVAddr, uint64(len(image.Memory))); err != nil {
		return fmt.Errorf("unmap %q after dlclose: %w", name, err)
	}
	r.releaseEmutlsImage(image)
	r.releaseNativeTLSImage(image)
	delete(r.loaded, name)
	delete(r.libraryNeeded, name)
	delete(r.libraryInitializers, name)
	delete(r.loadVersions, name)
	delete(r.jniLoaded, name)
	delete(r.initDone, name)
	delete(r.dlopenReferences, name)
	delete(r.finiDone, name)
	delete(r.finiProgress, name)
	delete(r.pinnedLibraries, name)
	r.imageBytes -= uint64(len(image.Memory))
	r.globalLibraries = filterGuestLibrary(r.globalLibraries, name)
	r.libraryOrder = filterGuestLibrary(r.libraryOrder, name)
	r.unindexNativeSymbols(name)
	r.nativeMethodCache = map[nativeMethodKey]NativeMethod{}
	if r.image == image {
		r.image = nil
		if len(r.libraryOrder) > 0 {
			r.image = r.loaded[r.libraryOrder[len(r.libraryOrder)-1]]
		}
	}
	return nil
}

func filterGuestLibrary(libraries []string, removed string) []string {
	filtered := libraries[:0]
	for _, library := range libraries {
		if library != removed {
			filtered = append(filtered, library)
		}
	}
	return filtered
}

func (r *Guest) dlcloseFailure(cpu *CPU, err error) error {
	message := err.Error()
	if len(message) > guestDLerrorLimit {
		message = message[:guestDLerrorLimit]
	}
	r.dlopenError = message
	cpu.X[0] = math.MaxUint64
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

func (r *Guest) pinLibraryScope(root string) {
	for _, library := range r.libraryScope(root) {
		r.pinnedLibraries[library] = true
	}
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
