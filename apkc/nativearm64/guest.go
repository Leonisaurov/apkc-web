package nativearm64

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

const (
	probeStubBase              = uint64(0x20000000)
	probeStop                  = uint64(0x21000000)
	probeVM                    = uint64(0x22000000)
	probeJNIEnv                = uint64(0x22001000)
	probeVMTable               = uint64(0x22002000)
	probeJNITable              = uint64(0x22003000)
	probeRefs                  = uint64(0x22010000)
	probeStack                 = uint64(0x23000000)
	probeHeap                  = uint64(0x24000000)
	probeTLS                   = uint64(0x25000000)
	probeMethodIDBase          = uint64(0x26000000)
	probeHeapSize              = uint64(1 << 20)
	maxGuestImageMemory uint64 = 128 << 20
	maxGuestLocalRefs          = 4096
	maxGuestGlobalRefs         = 4096
	maxGuestPthreadKeys uint32 = 1024
)

// NativeMethod is a native function resolved through RegisterNatives or a Java_* ELF export.
type NativeMethod struct {
	Class, Name, Signature string
	Entry                  uint64
	Symbol, Library        string
}

type loadedNativeSymbol struct {
	Entry   uint64
	Library string
}

type guestObjectRef struct {
	identity any
	class    string
}

type nativeMethodKey struct {
	Class, Name, Signature    string
	FirstSymbol, SecondSymbol string
}

type jniMethodKey struct {
	class, name, signature string
	static                 bool
}
type jniMethodID struct {
	class, name, signature string
	static                 bool
}

// GuestLibraryResolver returns bytes for one APK-packaged DSO. Missing system libraries should
// wrap fs.ErrNotExist so the guest can distinguish them from unavailable packaged dependencies.
type GuestLibraryResolver func(name string) ([]byte, error)

// Guest is a bounded Go-only ARM64 process with a small JNI/Bionic host surface. It is an execution
// layer for native DSO work; callers still need to adapt their Java object model to JNI handles.
type Guest struct {
	image             *Image
	imageBytes        uint64
	loaded            map[string]*Image
	loadErrors        map[string]error
	loadVersions      map[string]uint32
	jniLoaded         map[string]bool
	initDone          map[string]bool
	libraryNeeded     map[string][]string
	pthreadKeys       map[uint32]uint64
	pthreadValues     map[uint32]uint64
	nextPthreadKey    uint32
	freePthreadKeys   []uint32
	nativeSymbols     map[string][]loadedNativeSymbol
	nativeMethodCache map[nativeMethodKey]NativeMethod
	jniMethodIDs      map[uint64]jniMethodID
	jniMethodByKey    map[jniMethodKey]uint64
	nextBase          uint64
	memory            *Memory
	cpu               *CPU
	stubs             map[string]uint64
	classes           map[uint64]string
	classRefs         map[string]uint64
	objectRefs        map[uint64]guestObjectRef
	globalRefs        map[uint64]bool
	deletedArrayRefs  map[uint64]bool
	arrayRoots        map[uint64]uint64
	localRefFrames    [][]uint64
	localRefPositions map[uint64]localRefPosition
	localRefLive      map[uint64]bool
	arrays            map[uint64][]float32
	arrayData         map[uint64]uint64
	registered        []NativeMethod
	nextRef           uint64
	freeRefs          []uint64
	heapNext          uint64
	heapLimit         uint64
	freeHeap          []heapBlock
	heapAllocs        map[uint64]uint64
	api               int
}

type heapBlock struct{ base, size uint64 }

type localRefPosition struct{ frame, index int }

// NewGuest creates a fresh process with a deterministic API level, stack, TLS, heap, and JNI tables.
func NewGuest(api int) (*Guest, error) {
	r := &Guest{
		stubs:   map[string]uint64{},
		classes: map[uint64]string{}, classRefs: map[string]uint64{}, objectRefs: map[uint64]guestObjectRef{}, globalRefs: map[uint64]bool{},
		deletedArrayRefs: map[uint64]bool{},
		arrayRoots:       map[uint64]uint64{}, localRefFrames: [][]uint64{{}},
		localRefPositions: map[uint64]localRefPosition{}, localRefLive: map[uint64]bool{},
		arrays: map[uint64][]float32{}, arrayData: map[uint64]uint64{},
		loaded: map[string]*Image{}, loadErrors: map[string]error{}, loadVersions: map[string]uint32{},
		jniLoaded: map[string]bool{}, initDone: map[string]bool{}, libraryNeeded: map[string][]string{},
		pthreadKeys: map[uint32]uint64{}, pthreadValues: map[uint32]uint64{}, nextPthreadKey: 1,
		nativeSymbols: map[string][]loadedNativeSymbol{}, nativeMethodCache: map[nativeMethodKey]NativeMethod{},
		jniMethodIDs: map[uint64]jniMethodID{}, jniMethodByKey: map[jniMethodKey]uint64{},
		nextRef:  probeRefs,
		heapNext: probeHeap, heapLimit: probeHeap + probeHeapSize, heapAllocs: map[uint64]uint64{}, nextBase: imageBase, api: api,
	}
	r.memory = NewMemory()
	for _, mapSpec := range []struct {
		base uint64
		size int
	}{
		{probeStubBase, 1 << 20}, {probeStop, 4096}, {probeVM, 1 << 18},
		{probeStack, 1 << 20}, {probeHeap, int(probeHeapSize)}, {probeTLS, 4096},
	} {
		if err := r.memory.Map(mapSpec.base, make([]byte, mapSpec.size)); err != nil {
			return nil, err
		}
	}
	r.cpu = NewCPU(r.memory)
	r.cpu.TLS = probeTLS
	if err := r.installJNITables(); err != nil {
		return nil, err
	}
	if err := r.memory.WriteUint(probeTLS+0x28, 8, 0x7a11c0ffee55aa33); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Guest) stub(name string) uint64 {
	if addr := r.stubs[name]; addr != 0 {
		return addr
	}
	addr := probeStubBase + uint64(len(r.stubs))*4
	r.stubs[name] = addr
	if r.cpu != nil {
		r.registerImport(name, addr)
	}
	return addr
}

// LoadELF maps an ELF shared object without calling its constructors or JNI_OnLoad.
func (r *Guest) LoadELF(data []byte) (*Image, error) {
	img, err := LoadAt(data, r.nextBase, func(name string) (uint64, bool) {
		if !resolvableGuestImport(name) {
			return 0, false
		}
		return r.stub(name), true
	})
	if err != nil {
		return nil, err
	}
	if uint64(len(img.Memory)) > maxGuestImageMemory-r.imageBytes {
		return nil, fmt.Errorf("guest ELF memory budget exceeded: requested %d bytes, %d remain",
			len(img.Memory), maxGuestImageMemory-r.imageBytes)
	}
	if err := r.memory.Map(img.Base+img.MinVAddr, img.Memory); err != nil {
		return nil, err
	}
	r.image = img
	r.imageBytes += uint64(len(img.Memory))
	r.nextBase = alignUp(img.Base+img.MaxVAddr+0x10000, pageSize)
	return img, nil
}

func supportedGuestImport(name string) bool {
	switch name {
	case "JavaVM.GetEnv", "JNIEnv.GetVersion", "JNIEnv.FindClass", "JNIEnv.IsSameObject",
		"JNIEnv.NewLocalRef", "JNIEnv.GetObjectClass", "JNIEnv.DeleteLocalRef",
		"JNIEnv.NewGlobalRef", "JNIEnv.DeleteGlobalRef",
		"JNIEnv.GetMethodID", "JNIEnv.GetStaticMethodID",
		"JNIEnv.GetFieldID", "JNIEnv.RegisterNatives", "JNIEnv.GetArrayLength",
		"JNIEnv.GetFloatArrayElements", "JNIEnv.GetPrimitiveArrayCritical",
		"JNIEnv.ReleaseFloatArrayElements", "JNIEnv.ReleasePrimitiveArrayCritical",
		"JNIEnv.GetFloatArrayRegion", "JNIEnv.SetFloatArrayRegion",
		"pthread_getspecific", "pthread_key_create", "pthread_key_delete", "pthread_setspecific",
		"__system_property_get", "atoi", "malloc", "free", "__cxa_atexit",
		"__cxa_finalize", "__stack_chk_fail":
		return true
	default:
		return false
	}
}

// deferredGuestImport binds a known Bionic API to a guest trap. Linkers resolve an ELF import
// before knowing whether an app calls it; keeping these imports bindable lets unrelated methods
// run, while callImport reports the exact unsupported API if execution reaches the trap.
func deferredGuestImport(name string) bool {
	switch name {
	case "AndroidBitmap_getInfo", "AndroidBitmap_lockPixels", "AndroidBitmap_unlockPixels",
		"__android_log_print", "__google_potentially_blocking_region_begin",
		"__google_potentially_blocking_region_end", "__sF", "abort", "calloc", "dl_iterate_phdr",
		"fputc", "fputs", "fwrite", "memcmp", "memcpy", "memmove", "memset", "pthread_cond_destroy",
		"pthread_cond_init", "pthread_cond_signal", "pthread_cond_wait", "pthread_create",
		"pthread_join",
		"pthread_mutex_destroy", "pthread_mutex_init", "pthread_mutex_lock", "pthread_mutex_unlock",
		"pthread_once", "pthread_setspecific", "realloc", "sprintf", "strerror", "strcmp", "strlen",
		"strncmp", "syscall", "vsnprintf", "write":
		return true
	default:
		return false
	}
}

func resolvableGuestImport(name string) bool {
	return supportedGuestImport(name) || deferredGuestImport(name)
}

// LoadLibrary loads one root DSO and its APK-packaged dependencies, runs constructors, then calls
// JNI_OnLoad for the requested library. Repeated loads return the already loaded image and version.
func (r *Guest) LoadLibrary(name string, data []byte) (*Image, uint32, error) {
	return r.LoadLibraryWithResolver(name, data, nil)
}

// LoadLibraryWithResolver loads APK-packaged DT_NEEDED dependencies before their consumers and
// resolves ELF imports only from that dependency graph or the guest's explicit Go imports.
func (r *Guest) LoadLibraryWithResolver(name string, data []byte, resolveLibrary GuestLibraryResolver) (*Image, uint32, error) {
	return r.loadLibraryResolved(name, data, resolveLibrary)
}

type pendingGuestLibrary struct {
	name   string
	data   []byte
	needed []string
	image  *Image
}

func (r *Guest) loadLibraryResolved(name string, data []byte, resolveLibrary GuestLibraryResolver) (*Image, uint32, error) {
	if err := r.loadErrors[name]; err != nil {
		return nil, 0, err
	}
	if image := r.loaded[name]; image != nil {
		if !r.initDone[name] {
			return nil, 0, fmt.Errorf("library %s is already mapped but its constructors are still running", name)
		}
		version, err := r.finishJNILoad(name, image)
		if err != nil {
			return nil, 0, err
		}
		return image, version, nil
	}
	failed := func(err error) (*Image, uint32, error) {
		r.loadErrors[name] = err
		return nil, 0, err
	}

	order := make([]*pendingGuestLibrary, 0, 4)
	pending := map[string]*pendingGuestLibrary{}
	visiting := map[string]bool{}
	var visit func(string, []byte) error
	visit = func(library string, bytes []byte) error {
		if r.loaded[library] != nil || pending[library] != nil {
			return nil
		}
		if visiting[library] {
			return fmt.Errorf("DT_NEEDED dependency cycle reaches %s", library)
		}
		visiting[library] = true
		needed, err := neededLibraries(bytes)
		if err != nil {
			return fmt.Errorf("%s: %w", library, err)
		}
		for _, dependency := range needed {
			if r.loaded[dependency] != nil || pending[dependency] != nil {
				continue
			}
			if err := r.loadErrors[dependency]; err != nil {
				return fmt.Errorf("dependency %s previously failed: %w", dependency, err)
			}
			if resolveLibrary == nil {
				if isGuestSystemLibrary(dependency) {
					continue
				}
				return fmt.Errorf("%s needs packaged library %s but no resolver is available", library, dependency)
			}
			dependencyBytes, resolveErr := resolveLibrary(dependency)
			if resolveErr != nil {
				if errors.Is(resolveErr, fs.ErrNotExist) && isGuestSystemLibrary(dependency) {
					continue
				}
				if errors.Is(resolveErr, fs.ErrNotExist) {
					return fmt.Errorf("%s needs missing APK library %s: %w", library, dependency, resolveErr)
				}
				return fmt.Errorf("resolve %s needed by %s: %w", dependency, library, resolveErr)
			}
			if len(dependencyBytes) == 0 {
				return fmt.Errorf("resolver returned empty bytes for dependency %s", dependency)
			}
			if err := visit(dependency, dependencyBytes); err != nil {
				return err
			}
		}
		delete(visiting, library)
		item := &pendingGuestLibrary{name: library, data: bytes, needed: needed}
		pending[library] = item
		order = append(order, item)
		return nil
	}
	if err := visit(name, data); err != nil {
		return failed(err)
	}
	if len(order) == 0 {
		return failed(fmt.Errorf("library %s was not staged", name))
	}

	base := r.nextBase
	var stagedBytes uint64
	for _, library := range order {
		var resolveErr error
		image, err := LoadAt(library.data, base, func(symbol string) (uint64, bool) {
			address, ok, linkErr := r.resolveLibraryImport(library, symbol, pending)
			if linkErr != nil {
				resolveErr = linkErr
				return 0, false
			}
			return address, ok
		})
		if err != nil {
			if resolveErr != nil {
				err = resolveErr
			}
			return failed(fmt.Errorf("link %s: %w", library.name, err))
		}
		if r.imageBytes > maxGuestImageMemory || stagedBytes > maxGuestImageMemory-r.imageBytes ||
			uint64(len(image.Memory)) > maxGuestImageMemory-r.imageBytes-stagedBytes {
			return failed(fmt.Errorf("guest ELF memory budget exceeded while staging %s", library.name))
		}
		library.image = image
		stagedBytes += uint64(len(image.Memory))
		base = alignUp(image.Base+image.MaxVAddr+0x10000, pageSize)
	}
	for _, library := range order {
		if err := r.memory.checkMap(library.image.Base+library.image.MinVAddr, len(library.image.Memory)); err != nil {
			return failed(fmt.Errorf("map %s: %w", library.name, err))
		}
	}
	for _, library := range order {
		if err := r.memory.Map(library.image.Base+library.image.MinVAddr, library.image.Memory); err != nil {
			return failed(fmt.Errorf("map %s: %w", library.name, err))
		}
	}
	r.imageBytes += stagedBytes
	r.nextBase = base
	for _, library := range order {
		r.loaded[library.name] = library.image
		r.libraryNeeded[library.name] = append([]string(nil), library.needed...)
		r.loadVersions[library.name] = 0
		r.jniLoaded[library.name] = false
		r.image = library.image
		r.indexNativeSymbols(library.name, library.image)
	}
	for _, library := range order {
		if err := r.runInitArray(library.data, library.image); err != nil {
			wrapped := fmt.Errorf("constructors de %s: %w", library.name, err)
			r.loadErrors[library.name] = wrapped
			return failed(wrapped)
		}
		r.initDone[library.name] = true
	}
	version, err := r.finishJNILoad(name, r.loaded[name])
	if err != nil {
		return nil, 0, err
	}
	return r.loaded[name], version, nil
}

func neededLibraries(data []byte) ([]string, error) {
	file, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("read ELF dynamic dependencies: %w", err)
	}
	needed, err := file.DynString(elf.DT_NEEDED)
	if err != nil {
		return nil, fmt.Errorf("read DT_NEEDED: %w", err)
	}
	result := make([]string, 0, len(needed))
	seen := map[string]bool{}
	for _, dependency := range needed {
		if dependency == "" || strings.ContainsAny(dependency, "/\\") || dependency == "." || dependency == ".." {
			return nil, fmt.Errorf("invalid DT_NEEDED library name %q", dependency)
		}
		if !seen[dependency] {
			result = append(result, dependency)
			seen[dependency] = true
		}
	}
	return result, nil
}

func isGuestSystemLibrary(name string) bool {
	switch name {
	case "libc.so", "libm.so", "libdl.so", "liblog.so", "libandroid.so", "libz.so", "libstdc++.so",
		"libEGL.so", "libGLESv1_CM.so", "libGLESv2.so", "libGLESv3.so", "libOpenSLES.so",
		"libjnigraphics.so", "libvulkan.so", "libmediandk.so", "libnativewindow.so":
		return true
	default:
		return false
	}
}

func (r *Guest) resolveLibraryImport(current *pendingGuestLibrary, symbol string, pending map[string]*pendingGuestLibrary) (uint64, bool, error) {
	var matches []uint64
	seenLibraries := map[string]bool{}
	var visit func(string)
	visit = func(name string) {
		if seenLibraries[name] {
			return
		}
		seenLibraries[name] = true
		image := r.loaded[name]
		dependencies := r.libraryNeeded[name]
		if library := pending[name]; library != nil {
			image = library.image
			dependencies = library.needed
		}
		if image == nil {
			return
		}
		if address := image.ExportedSymbols[symbol]; address != 0 {
			found := false
			for _, existing := range matches {
				if existing == address {
					found = true
					break
				}
			}
			if !found {
				matches = append(matches, address)
			}
		}
		for _, dependency := range dependencies {
			visit(dependency)
		}
	}
	for _, dependency := range current.needed {
		visit(dependency)
	}
	if len(matches) > 1 {
		return 0, false, fmt.Errorf("ambiguous ELF import %q for %s resolves from multiple DT_NEEDED libraries", symbol, current.name)
	}
	if len(matches) == 1 {
		return matches[0], true, nil
	}
	if resolvableGuestImport(symbol) {
		return r.stub(symbol), true, nil
	}
	return 0, false, nil
}

func (r *Guest) finishJNILoad(name string, image *Image) (uint32, error) {
	if r.jniLoaded[name] {
		return r.loadVersions[name], nil
	}
	registeredBefore := len(r.registered)
	version := uint32(0)
	if entry := image.ExportedSymbols["JNI_OnLoad"]; entry != 0 {
		value, err := r.Call(entry, []uint64{probeVM, 0}, nil)
		if err == nil {
			version = uint32(value)
			err = validaVersionJNI(version)
		}
		if err != nil {
			err = fmt.Errorf("JNI_OnLoad de %s: %w", name, err)
			if len(r.registered) > registeredBefore {
				r.registered = r.registered[:registeredBefore]
			}
			r.loadErrors[name] = err
			return 0, err
		}
	}
	r.loadVersions[name] = version
	r.jniLoaded[name] = true
	return version, nil
}

func (r *Guest) indexNativeSymbols(library string, image *Image) {
	if image == nil {
		return
	}
	// A later DSO may add a collision or a better long JNI name. Drop prior resolutions before
	// publishing this image's symbols; successful lookups are constant-time between loads.
	r.nativeMethodCache = map[nativeMethodKey]NativeMethod{}
	for symbol, entry := range image.ExportedSymbols {
		if entry == 0 || !strings.HasPrefix(symbol, "Java_") {
			continue
		}
		owners := append(r.nativeSymbols[symbol], loadedNativeSymbol{Entry: entry, Library: library})
		sort.Slice(owners, func(i, j int) bool { return owners[i].Library < owners[j].Library })
		r.nativeSymbols[symbol] = owners
	}
}

func validaVersionJNI(version uint32) error {
	switch version {
	case 0x00010001, 0x00010002, 0x00010004, 0x00010006, 0x00010008:
		return nil
	default:
		return fmt.Errorf("devolvió una versión JNI no compatible %#08x", version)
	}
}

func (r *Guest) runInitArray(data []byte, img *Image) error {
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return err
	}
	if init, err := f.DynValue(elf.DT_INIT); err == nil && len(init) > 0 && init[0] != 0 {
		if _, err := r.Call(img.Base+init[0], nil, nil); err != nil {
			return fmt.Errorf("DT_INIT at %#x: %w", img.Base+init[0], err)
		}
	}
	arrayAddr, arraySize := uint64(0), uint64(0)
	if addr, err := f.DynValue(elf.DT_INIT_ARRAY); err == nil && len(addr) > 0 {
		arrayAddr = img.Base + addr[0]
		if size, err := f.DynValue(elf.DT_INIT_ARRAYSZ); err == nil && len(size) > 0 {
			arraySize = size[0]
		}
	}
	if arrayAddr == 0 {
		for _, section := range f.Sections {
			if section.Name == ".init_array" {
				arrayAddr, arraySize = img.Base+section.Addr, section.Size
				break
			}
		}
	}
	if arraySize > maxImageSpan {
		return fmt.Errorf("init array size %d exceeds limit", arraySize)
	}
	for offset := uint64(0); offset+8 <= arraySize; offset += 8 {
		entry, err := r.memory.ReadUint(arrayAddr+offset, 8)
		if err != nil {
			return err
		}
		if entry != 0 && entry != math.MaxUint64 {
			if _, err := r.Call(entry, nil, nil); err != nil {
				return fmt.Errorf(".init_array at %#x: %w", entry, err)
			}
		}
	}
	return nil
}

func (r *Guest) installJNITables() error {
	vmGetEnv := r.stub("JavaVM.GetEnv")
	if err := r.memory.WriteUint(probeVMTable+6*8, 8, vmGetEnv); err != nil {
		return err
	}
	if err := r.memory.WriteUint(probeVM, 8, probeVMTable); err != nil {
		return err
	}
	known := map[int]string{
		4: "JNIEnv.GetVersion", 6: "JNIEnv.FindClass", 21: "JNIEnv.NewGlobalRef", 22: "JNIEnv.DeleteGlobalRef",
		23: "JNIEnv.DeleteLocalRef",
		24: "JNIEnv.IsSameObject", 25: "JNIEnv.NewLocalRef", 31: "JNIEnv.GetObjectClass",
		33: "JNIEnv.GetMethodID", 113: "JNIEnv.GetStaticMethodID",
		94: "JNIEnv.GetFieldID", 171: "JNIEnv.GetArrayLength", 189: "JNIEnv.GetFloatArrayElements",
		197: "JNIEnv.ReleaseFloatArrayElements", 205: "JNIEnv.GetFloatArrayRegion",
		213: "JNIEnv.SetFloatArrayRegion", 215: "JNIEnv.RegisterNatives",
		222: "JNIEnv.GetPrimitiveArrayCritical", 223: "JNIEnv.ReleasePrimitiveArrayCritical",
	}
	for i := 0; i < 233; i++ {
		name := known[i]
		if name == "" {
			name = fmt.Sprintf("JNIEnv.slot%d", i)
		}
		if err := r.memory.WriteUint(probeJNITable+uint64(i*8), 8, r.stub(name)); err != nil {
			return err
		}
	}
	if err := r.memory.WriteUint(probeJNIEnv, 8, probeJNITable); err != nil {
		return err
	}
	for name, addr := range r.stubs {
		r.registerImport(name, addr)
	}
	return nil
}

func (r *Guest) registerImport(name string, addr uint64) {
	if r.cpu == nil {
		return
	}
	r.cpu.Imports[addr] = func(c *CPU) error { return r.callImport(c, name) }
}

func (r *Guest) callImport(c *CPU, name string) error {
	x0, x1, x2, x3, x4 := c.X[0], c.X[1], c.X[2], c.X[3], c.X[4]
	switch name {
	case "JavaVM.GetEnv":
		if err := c.Memory.WriteUint(x1, 8, probeJNIEnv); err != nil {
			return err
		}
		c.X[0] = 0
	case "JNIEnv.GetVersion":
		c.X[0] = 0x00010006
	case "JNIEnv.FindClass":
		class, err := readCString(c.Memory, x1)
		if err != nil {
			return err
		}
		c.X[0] = r.EnsureClassRef(class)
	case "JNIEnv.IsSameObject":
		if r.IsSameObject(x1, x2) {
			c.X[0] = 1
		} else {
			c.X[0] = 0
		}
	case "JNIEnv.NewLocalRef":
		ref, err := r.NewLocalRef(x1)
		if err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.GetObjectClass":
		ref, err := r.GetObjectClass(x1)
		if err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.GetMethodID":
		id, err := r.jniMethodIDFromCall(c, x1, x2, x3, false)
		if err != nil {
			return err
		}
		c.X[0] = id
	case "JNIEnv.GetStaticMethodID":
		id, err := r.jniMethodIDFromCall(c, x1, x2, x3, true)
		if err != nil {
			return err
		}
		c.X[0] = id
	case "JNIEnv.DeleteLocalRef":
		r.DeleteLocalRef(x1)
	case "JNIEnv.NewGlobalRef":
		ref, err := r.NewGlobalRef(x1)
		if err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.DeleteGlobalRef":
		r.DeleteGlobalRef(x1)
	case "__cxa_finalize":
	case "free":
		if x0 != 0 {
			r.release(x0)
		}
	case "JNIEnv.GetFieldID":
		c.X[0] = 0x22020000
	case "JNIEnv.RegisterNatives":
		class := r.classes[x1]
		count := int(x3)
		if count < 0 || count > 4096 {
			return fmt.Errorf("invalid RegisterNatives count %d", count)
		}
		for i := 0; i < count; i++ {
			row := x2 + uint64(i*24)
			namePtr, err := c.Memory.ReadUint(row, 8)
			if err != nil {
				return err
			}
			sigPtr, err := c.Memory.ReadUint(row+8, 8)
			if err != nil {
				return err
			}
			entry, err := c.Memory.ReadUint(row+16, 8)
			if err != nil {
				return err
			}
			method, err := readCString(c.Memory, namePtr)
			if err != nil {
				return err
			}
			sig, err := readCString(c.Memory, sigPtr)
			if err != nil {
				return err
			}
			r.registered = append(r.registered, NativeMethod{Class: class, Name: method, Signature: sig, Entry: entry})
		}
		c.X[0] = 0
	case "JNIEnv.GetArrayLength":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI GetArrayLength used a deleted local array reference %#x", x1)
		}
		values, ok := r.arrays[x1]
		if !ok {
			if object, known := r.objectRefs[x1]; known {
				return fmt.Errorf("JNI GetArrayLength currently supports only float[], got %s", object.class)
			}
			return fmt.Errorf("JNI GetArrayLength received unknown array reference %#x", x1)
		}
		c.X[0] = uint64(len(values))
	case "JNIEnv.GetFloatArrayElements", "JNIEnv.GetPrimitiveArrayCritical":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI GetFloatArrayElements used a deleted local array reference %#x", x1)
		}
		values, ok := r.arrays[x1]
		if !ok {
			if object, known := r.objectRefs[x1]; known && object.class != "[F" {
				return fmt.Errorf("JNI GetFloatArrayElements expects float[], got %s", object.class)
			}
			if x1 != 0 {
				return fmt.Errorf("JNI GetFloatArrayElements received unknown array reference %#x", x1)
			}
			c.X[0] = 0
			return nil
		}
		ptr := r.arrayData[r.arrayRoots[x1]]
		if ptr == 0 {
			allocated, err := r.allocate(uint64(len(values)*4 + 16))
			if err != nil {
				return err
			}
			ptr = allocated
			r.arrayData[r.arrayRoots[x1]] = ptr
		}
		if err := r.writeFloatArray(ptr, values); err != nil {
			return err
		}
		if x2 != 0 {
			if err := c.Memory.WriteUint(x2, 1, 1); err != nil {
				return err
			}
		}
		c.X[0] = ptr
	case "JNIEnv.ReleaseFloatArrayElements", "JNIEnv.ReleasePrimitiveArrayCritical":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI ReleaseFloatArrayElements used a deleted local array reference %#x", x1)
		}
		values, ok := r.arrays[x1]
		if !ok && x1 != 0 {
			return fmt.Errorf("JNI ReleaseFloatArrayElements received unknown array reference %#x", x1)
		}
		if ok && x3 != 2 {
			ptr := r.arrayData[r.arrayRoots[x1]]
			if ptr == 0 {
				return fmt.Errorf("release without GetFloatArrayElements")
			}
			updated, err := r.readFloatArray(ptr, len(values))
			if err != nil {
				return err
			}
			copy(values, updated)
		}
	case "JNIEnv.GetFloatArrayRegion", "JNIEnv.SetFloatArrayRegion":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI float array region used a deleted local reference %#x", x1)
		}
		values, ok := r.arrays[x1]
		start, count := int(x2), int(x3)
		if !ok || start < 0 || count < 0 || start+count > len(values) {
			return fmt.Errorf("float array region out of bounds: start=%d length=%d", start, count)
		}
		if name == "JNIEnv.GetFloatArrayRegion" {
			return r.writeFloatArray(x4, values[start:start+count])
		}
		updated, err := r.readFloatArray(x4, count)
		if err != nil {
			return err
		}
		copy(values[start:start+count], updated)
	case "__system_property_get":
		key, err := readCString(c.Memory, x0)
		if err != nil {
			return err
		}
		value := ""
		if strings.Contains(strings.ToLower(key), "sdk") {
			value = strconv.Itoa(r.api)
		}
		if err := writeCString(c.Memory, x1, value); err != nil {
			return err
		}
		c.X[0] = uint64(len(value))
	case "atoi":
		value, err := readCString(c.Memory, x0)
		if err != nil {
			return err
		}
		n, _ := strconv.Atoi(strings.TrimSpace(value))
		c.X[0] = uint64(uint32(n))
	case "malloc":
		size := x0
		if size < 16 {
			size = 16
		}
		ptr, err := r.allocate(size)
		if err != nil {
			return err
		}
		c.X[0] = ptr
	case "__cxa_atexit":
		c.X[0] = 0
	case "pthread_key_create":
		var key uint32
		if count := len(r.freePthreadKeys); count > 0 {
			key = r.freePthreadKeys[count-1]
			r.freePthreadKeys = r.freePthreadKeys[:count-1]
		} else if r.nextPthreadKey == 0 || r.nextPthreadKey > maxGuestPthreadKeys {
			c.X[0] = 11 // EAGAIN: the bounded guest key table is exhausted.
			break
		} else {
			key = r.nextPthreadKey
			r.nextPthreadKey++
		}
		if err := c.Memory.WriteUint(x0, 4, uint64(key)); err != nil {
			return fmt.Errorf("pthread_key_create output: %w", err)
		}
		r.pthreadKeys[key] = x1
		c.X[0] = 0
	case "pthread_getspecific":
		key := uint32(x0)
		if _, ok := r.pthreadKeys[key]; !ok {
			c.X[0] = 0
			break
		}
		c.X[0] = r.pthreadValues[key]
	case "pthread_setspecific":
		key := uint32(x0)
		if _, ok := r.pthreadKeys[key]; !ok {
			c.X[0] = 22 // EINVAL
			break
		}
		r.pthreadValues[key] = x1
		c.X[0] = 0
	case "pthread_key_delete":
		key := uint32(x0)
		if _, ok := r.pthreadKeys[key]; !ok {
			c.X[0] = 22 // EINVAL
			break
		}
		delete(r.pthreadKeys, key)
		delete(r.pthreadValues, key)
		r.freePthreadKeys = append(r.freePthreadKeys, key)
		c.X[0] = 0
	case "__stack_chk_fail":
		return fmt.Errorf("guest stack protector rejected the call")
	default:
		if strings.HasPrefix(name, "JNIEnv.slot") {
			return fmt.Errorf("unimplemented JNI function %s", name)
		}
		return fmt.Errorf("unimplemented guest import %q", name)
	}
	return nil
}

func (r *Guest) allocate(size uint64) (uint64, error) {
	if size > math.MaxUint64-15 {
		return 0, fmt.Errorf("guest heap allocation size overflows: %d", size)
	}
	size = (size + 15) &^ 15
	for i, block := range r.freeHeap {
		if block.size < size {
			continue
		}
		ptr := block.base
		if block.size == size {
			r.freeHeap = append(r.freeHeap[:i], r.freeHeap[i+1:]...)
		} else {
			r.freeHeap[i].base += size
			r.freeHeap[i].size -= size
		}
		r.heapAllocs[ptr] = size
		return ptr, nil
	}
	if r.heapNext > math.MaxUint64-15 {
		return 0, fmt.Errorf("guest heap pointer overflows")
	}
	ptr := (r.heapNext + 15) &^ 15
	if ptr > r.heapLimit || size > r.heapLimit-ptr {
		return 0, fmt.Errorf("guest heap exhausted: requested %d bytes, %d remain", size, r.heapLimit-minU64(ptr, r.heapLimit))
	}
	r.heapNext = ptr + size
	r.heapAllocs[ptr] = size
	return ptr, nil
}

func (r *Guest) release(ptr uint64) {
	size := r.heapAllocs[ptr]
	if size == 0 {
		return
	}
	delete(r.heapAllocs, ptr)
	r.freeHeap = append(r.freeHeap, heapBlock{base: ptr, size: size})
	r.coalesceFreeHeap()
}

// DeleteFloatArray ends a JNI local reference and returns any pinned element buffer to the
// bounded guest heap. The next local array can reuse both its opaque handle and buffer.
func (r *Guest) DeleteFloatArray(ref uint64) {
	if root := r.arrayRoots[ref]; root != 0 && root != ref {
		r.DeleteLocalRef(ref)
		return
	}
	_, ok := r.arrays[ref]
	if !ok {
		return
	}
	if ptr := r.arrayData[ref]; ptr != 0 {
		r.release(ptr)
		delete(r.arrayData, ref)
	}
	for alias, root := range r.arrayRoots {
		if root == ref {
			if r.globalRefs[alias] {
				r.arrayRoots[alias] = alias
				continue
			}
			delete(r.arrays, alias)
			delete(r.objectRefs, alias)
			delete(r.arrayRoots, alias)
			delete(r.arrayData, alias)
		}
	}
	delete(r.arrays, ref)
	delete(r.objectRefs, ref)
	delete(r.deletedArrayRefs, ref)
	delete(r.arrayRoots, ref)
	r.freeRefs = append(r.freeRefs, ref)
}

func (r *Guest) coalesceFreeHeap() {
	for i := 1; i < len(r.freeHeap); i++ {
		for j := i; j > 0 && r.freeHeap[j].base < r.freeHeap[j-1].base; j-- {
			r.freeHeap[j], r.freeHeap[j-1] = r.freeHeap[j-1], r.freeHeap[j]
		}
	}
	merged := r.freeHeap[:0]
	for _, block := range r.freeHeap {
		if n := len(merged); n != 0 && merged[n-1].base+merged[n-1].size == block.base {
			merged[n-1].size += block.size
		} else {
			merged = append(merged, block)
		}
	}
	r.freeHeap = merged
}

func minU64(a, b uint64) uint64 {
	if a < b {
		return a
	}
	return b
}

func (r *Guest) writeFloatArray(addr uint64, values []float32) error {
	data := make([]byte, len(values)*4)
	for i, value := range values {
		binary.LittleEndian.PutUint32(data[i*4:], math.Float32bits(value))
	}
	return r.memory.Write(addr, data)
}

func (r *Guest) readFloatArray(addr uint64, count int) ([]float32, error) {
	data := make([]byte, count*4)
	if err := r.memory.Read(addr, data); err != nil {
		return nil, err
	}
	values := make([]float32, count)
	for i := range values {
		values[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[i*4:]))
	}
	return values, nil
}

func readCString(m *Memory, addr uint64) (string, error) {
	data := make([]byte, 0, 128)
	for i := 0; i < 4096; i++ {
		v, err := m.ReadUint(addr+uint64(i), 1)
		if err != nil {
			return "", err
		}
		if v == 0 {
			return string(data), nil
		}
		data = append(data, byte(v))
	}
	return "", fmt.Errorf("unterminated guest string at %#x", addr)
}

func writeCString(m *Memory, addr uint64, s string) error { return m.Write(addr, append([]byte(s), 0)) }

func (r *Guest) newFloatArray(values []float32) uint64 {
	var ref uint64
	if len(r.freeRefs) != 0 {
		ref = r.freeRefs[len(r.freeRefs)-1]
		r.freeRefs = r.freeRefs[:len(r.freeRefs)-1]
	} else {
		ref = r.nextRef
		r.nextRef += 0x100
	}
	r.arrays[ref] = append([]float32(nil), values...)
	r.arrayRoots[ref] = ref
	delete(r.deletedArrayRefs, ref)
	r.objectRefs[ref] = guestObjectRef{identity: ref, class: "[F"}
	return ref
}

func (r *Guest) call(entry uint64, args []uint64, floats []float32) (uint64, error) {
	v, err := r.cpu.Call(entry, probeStop, probeStack+0x100000-0x100, args, floats)
	if err != nil {
		return 0, fmt.Errorf("%w (pc=%#x x0=%#x sp=%#x)", err, r.cpu.PC, r.cpu.X[0], r.cpu.SP)
	}
	return v, nil
}

func (r *Guest) callFloat32(entry uint64, args []uint64, floats []float32) (float32, error) {
	v, err := r.cpu.CallFloat32(entry, probeStop, probeStack+0x100000-0x100, args, floats)
	if err != nil {
		return 0, fmt.Errorf("%w (pc=%#x x0=%#x sp=%#x)", err, r.cpu.PC, r.cpu.X[0], r.cpu.SP)
	}
	return v, nil
}

// Call executes an ELF entry using AAPCS64 integer and scalar-float argument registers.
func (r *Guest) Call(entry uint64, args []uint64, floats []float32) (uint64, error) {
	return r.call(entry, args, floats)
}

// CallFloat32 invokes guest code that returns its scalar result in s0.
func (r *Guest) CallFloat32(entry uint64, args []uint64, floats []float32) (float32, error) {
	return r.callFloat32(entry, args, floats)
}

// Image returns the most recently loaded ELF image.
func (r *Guest) Image() *Image { return r.image }

// RegisteredMethods returns a copy of the methods recorded by JNI RegisterNatives.
func (r *Guest) RegisteredMethods() []NativeMethod {
	return append([]NativeMethod(nil), r.registered...)
}

func (r *Guest) jniMethodIDFromCall(c *CPU, classRef, nameAddress, signatureAddress uint64, static bool) (uint64, error) {
	class := r.classes[classRef]
	if class == "" {
		return 0, fmt.Errorf("JNI GetMethodID received unknown class reference %#x", classRef)
	}
	name, err := readCString(c.Memory, nameAddress)
	if err != nil {
		return 0, fmt.Errorf("JNI GetMethodID method name: %w", err)
	}
	signature, err := readCString(c.Memory, signatureAddress)
	if err != nil {
		return 0, fmt.Errorf("JNI GetMethodID signature: %w", err)
	}
	if name == "" || signature == "" {
		return 0, fmt.Errorf("JNI GetMethodID received an empty name or signature")
	}
	return r.methodID(class, name, signature, static)
}

func (r *Guest) methodID(class, name, signature string, static bool) (uint64, error) {
	key := jniMethodKey{class: class, name: name, signature: signature, static: static}
	if id := r.jniMethodByKey[key]; id != 0 {
		return id, nil
	}
	if len(r.jniMethodIDs) >= 4096 {
		return 0, fmt.Errorf("JNI method ID limit exceeded (4096)")
	}
	id := probeMethodIDBase + uint64(len(r.jniMethodIDs))*0x10
	r.jniMethodIDs[id] = jniMethodID{class: class, name: name, signature: signature, static: static}
	r.jniMethodByKey[key] = id
	return id, nil
}

// RegisteredMethod looks up one exact RegisterNatives tuple.
func (r *Guest) RegisteredMethod(class, name, signature string) (NativeMethod, bool) {
	for _, method := range r.registered {
		if method.Class == class && method.Name == name && method.Signature == signature {
			return method, true
		}
	}
	return NativeMethod{}, false
}

// ResolveJavaNativeMethod prefers an exact RegisterNatives entry, then searches indexed JNI
// symbols in candidate order. More than one DSO exporting the selected name is rejected because
// this guest does not yet model Android class-loader namespaces.
func (r *Guest) ResolveJavaNativeMethod(class, name, signature string, candidates []string) (NativeMethod, bool, error) {
	if method, ok := r.RegisteredMethod(class, name, signature); ok {
		return method, true, nil
	}
	key := nativeMethodKey{Class: class, Name: name, Signature: signature}
	if len(candidates) > 0 {
		key.FirstSymbol = candidates[0]
	}
	if len(candidates) > 1 {
		key.SecondSymbol = candidates[1]
	}
	cacheable := len(candidates) <= 2
	if method, ok := r.nativeMethodCache[key]; cacheable && ok {
		return method, true, nil
	}
	for _, symbol := range candidates {
		if symbol == "" {
			continue
		}
		owners := r.nativeSymbols[symbol]
		if len(owners) > 1 {
			libraries := make([]string, len(owners))
			for i := range owners {
				libraries[i] = owners[i].Library
			}
			return NativeMethod{}, false, fmt.Errorf("JNI symbol %q is ambiguous across loaded DSOs: %s",
				symbol, strings.Join(libraries, ", "))
		}
		if len(owners) == 1 {
			method := NativeMethod{Class: class, Name: name, Signature: signature,
				Entry: owners[0].Entry, Symbol: symbol, Library: owners[0].Library}
			if cacheable {
				r.nativeMethodCache[key] = method
			}
			return method, true, nil
		}
	}
	return NativeMethod{}, false, nil
}

// ClassRef returns the JNI class handle recorded by FindClass, or zero when the class was not found.
func (r *Guest) ClassRef(name string) uint64 { return r.classRefs[name] }

// EnsureClassRef returns the existing JNI class handle or creates one for a class resolved by the
// DEX runtime. JNI symbol lookup does not require the DSO to call FindClass from JNI_OnLoad first.
func (r *Guest) EnsureClassRef(name string) uint64 {
	if ref := r.classRefs[name]; ref != 0 {
		return ref
	}
	ref := r.nextRef
	r.nextRef += 8
	r.classRefs[name], r.classes[ref] = ref, name
	return ref
}

// BeginLocalRefFrame marks the start of one native call's local JNI references.
func (r *Guest) BeginLocalRefFrame() int {
	mark := len(r.localRefFrames)
	r.localRefFrames = append(r.localRefFrames, nil)
	return mark
}

// EndLocalRefFrame invalidates references created since mark without reusing their handle values.
func (r *Guest) EndLocalRefFrame(mark int) {
	if mark < 1 || mark >= len(r.localRefFrames) {
		return
	}
	for frame := len(r.localRefFrames) - 1; frame >= mark; frame-- {
		refs := append([]uint64(nil), r.localRefFrames[frame]...)
		for i := len(refs) - 1; i >= 0; i-- {
			r.DeleteLocalRef(refs[i])
		}
	}
	r.localRefFrames = r.localRefFrames[:mark]
}

// NewObjectRef creates a bounded local jobject for one host object identity. Host values must be
// non-nil pointers; this keeps identity comparisons safe and prevents equal scalar values from
// masquerading as the same Java object.
func (r *Guest) NewObjectRef(identity any, class string) (uint64, error) {
	if identity == nil {
		return 0, nil
	}
	typeOf := reflect.TypeOf(identity)
	value := reflect.ValueOf(identity)
	if typeOf == nil || typeOf.Kind() != reflect.Pointer || value.IsNil() {
		return 0, fmt.Errorf("JNI object identity must be a non-nil host pointer, got %T", identity)
	}
	if class == "" {
		return 0, fmt.Errorf("JNI object reference has no runtime class")
	}
	ref, err := r.newLocalRefID()
	if err != nil {
		return 0, err
	}
	r.objectRefs[ref] = guestObjectRef{identity: identity, class: class}
	return ref, nil
}

// BindObjectRef attaches the host object identity to an existing JNI float-array reference so
// IsSameObject, GetObjectClass, and object-return marshaling use the same Java array identity.
func (r *Guest) BindObjectRef(ref uint64, identity any, class string) error {
	if _, ok := r.arrays[ref]; !ok {
		return fmt.Errorf("unknown guest JNI array reference %#x", ref)
	}
	typeOf := reflect.TypeOf(identity)
	value := reflect.ValueOf(identity)
	if typeOf == nil || typeOf.Kind() != reflect.Pointer || value.IsNil() {
		return fmt.Errorf("JNI array identity must be a non-nil host pointer, got %T", identity)
	}
	if class == "" {
		return fmt.Errorf("JNI array reference has no runtime class")
	}
	r.objectRefs[ref] = guestObjectRef{identity: identity, class: class}
	return nil
}

// ObjectRef resolves a live JNI object handle to its original host identity.
func (r *Guest) ObjectRef(ref uint64) (any, bool) {
	object, ok := r.objectRefs[ref]
	if !ok {
		return nil, false
	}
	if _, isArray := r.arrays[ref]; isArray && object.identity == ref {
		return nil, false
	}
	if _, isArray := r.arrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if identity, ok := object.identity.(uint64); ok && identity == root {
			return nil, false
		}
	}
	return object.identity, true
}

// IsSameObject compares the underlying Java identity rather than the opaque local handle.
func (r *Guest) IsSameObject(first, second uint64) bool {
	if first == 0 || second == 0 {
		return first == second
	}
	firstObject, firstIsObject := r.objectRefs[first]
	secondObject, secondIsObject := r.objectRefs[second]
	if firstIsObject || secondIsObject {
		if !firstIsObject || !secondIsObject {
			return false
		}
		return sameGuestIdentity(firstObject.identity, secondObject.identity)
	}
	firstClass, firstIsClass := r.classes[first]
	secondClass, secondIsClass := r.classes[second]
	return firstIsClass && secondIsClass && firstClass == secondClass
}

// NewLocalRef creates another local handle to a live object or class reference.
func (r *Guest) NewLocalRef(ref uint64) (uint64, error) {
	if ref == 0 {
		return 0, nil
	}
	if r.deletedArrayRefs[ref] {
		return 0, fmt.Errorf("JNI NewLocalRef received deleted array reference %#x", ref)
	}
	if values, isArray := r.arrays[ref]; isArray {
		local, err := r.newLocalRefID()
		if err != nil {
			return 0, err
		}
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.arrays[local] = values
		r.arrayRoots[local] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[local] = object
		} else {
			r.objectRefs[local] = guestObjectRef{identity: ref, class: "[F"}
		}
		return local, nil
	}
	if object, ok := r.objectRefs[ref]; ok {
		local, err := r.newLocalRefID()
		if err != nil {
			return 0, err
		}
		r.objectRefs[local] = object
		return local, nil
	}
	if class, ok := r.classes[ref]; ok {
		local, err := r.newLocalRefID()
		if err != nil {
			return 0, err
		}
		r.classes[local] = class
		return local, nil
	}
	return 0, fmt.Errorf("JNI NewLocalRef received unknown reference %#x", ref)
}

// NewGlobalRef creates a bounded object handle that survives native local-reference frames.
func (r *Guest) NewGlobalRef(ref uint64) (uint64, error) {
	if ref == 0 {
		return 0, nil
	}
	if r.deletedArrayRefs[ref] {
		return 0, fmt.Errorf("JNI NewGlobalRef received deleted array reference %#x", ref)
	}
	_, isArray := r.arrays[ref]
	_, isObject := r.objectRefs[ref]
	_, isClass := r.classes[ref]
	if !isArray && !isObject && !isClass {
		return 0, fmt.Errorf("JNI NewGlobalRef received unknown reference %#x", ref)
	}
	if len(r.globalRefs) >= maxGuestGlobalRefs {
		return 0, fmt.Errorf("JNI global reference limit exceeded (%d)", maxGuestGlobalRefs)
	}
	global, err := r.newGlobalRefID()
	if err != nil {
		return 0, err
	}
	if values, isArray := r.arrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.arrays[global] = values
		r.arrayRoots[global] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[global] = object
		} else {
			r.objectRefs[global] = guestObjectRef{identity: ref, class: "[F"}
		}
	} else if object, ok := r.objectRefs[ref]; ok {
		r.objectRefs[global] = object
	} else if class, ok := r.classes[ref]; ok {
		r.classes[global] = class
	}
	r.globalRefs[global] = true
	return global, nil
}

func (r *Guest) newGlobalRefID() (uint64, error) {
	if r.nextRef > ^uint64(0)-0x100 {
		return 0, fmt.Errorf("JNI reference handle space exhausted")
	}
	ref := r.nextRef
	r.nextRef += 0x100
	return ref, nil
}

// GetObjectClass returns the class handle for a live object. A jclass is itself an instance of
// java.lang.Class and therefore maps to the stable Class class handle.
func (r *Guest) GetObjectClass(ref uint64) (uint64, error) {
	if ref == 0 {
		return 0, fmt.Errorf("JNI GetObjectClass received null")
	}
	if object, ok := r.objectRefs[ref]; ok {
		return r.EnsureClassRef(object.class), nil
	}
	if _, ok := r.classes[ref]; ok {
		return r.EnsureClassRef("java/lang/Class"), nil
	}
	return 0, fmt.Errorf("JNI GetObjectClass received unknown reference %#x", ref)
}

// DeleteLocalRef invalidates a local object/class handle; interned jclass handles stay alive.
func (r *Guest) DeleteLocalRef(ref uint64) {
	if ref == 0 {
		return
	}
	if r.globalRefs[ref] {
		return
	}
	_, wasLocal := r.localRefLive[ref]
	delete(r.localRefLive, ref)
	if position, ok := r.localRefPositions[ref]; ok {
		refs := r.localRefFrames[position.frame]
		last := len(refs) - 1
		if position.index != last {
			moved := refs[last]
			refs[position.index] = moved
			r.localRefPositions[moved] = localRefPosition{frame: position.frame, index: position.index}
		}
		r.localRefFrames[position.frame] = refs[:last]
		delete(r.localRefPositions, ref)
	}
	if _, isArray := r.arrays[ref]; isArray {
		delete(r.objectRefs, ref)
		if wasLocal {
			delete(r.arrays, ref)
			delete(r.arrayRoots, ref)
			delete(r.arrayData, ref)
		} else {
			r.deletedArrayRefs[ref] = true
		}
		return
	}
	delete(r.objectRefs, ref)
	if class, ok := r.classes[ref]; ok && r.classRefs[class] != ref {
		delete(r.classes, ref)
	}
}

// DeleteGlobalRef releases a global alias while leaving its source local reference untouched.
func (r *Guest) DeleteGlobalRef(ref uint64) {
	if ref == 0 || !r.globalRefs[ref] {
		return
	}
	delete(r.globalRefs, ref)
	if _, isArray := r.arrays[ref]; isArray {
		if ptr := r.arrayData[ref]; ptr != 0 {
			r.release(ptr)
		}
		delete(r.arrays, ref)
		delete(r.arrayRoots, ref)
		delete(r.arrayData, ref)
		delete(r.objectRefs, ref)
		return
	}
	delete(r.objectRefs, ref)
	if class, ok := r.classes[ref]; ok && r.classRefs[class] != ref {
		delete(r.classes, ref)
	}
}

func (r *Guest) newLocalRefID() (uint64, error) {
	if len(r.localRefLive) >= maxGuestLocalRefs {
		return 0, fmt.Errorf("JNI local reference limit exceeded (%d)", maxGuestLocalRefs)
	}
	if r.nextRef > ^uint64(0)-0x100 {
		return 0, fmt.Errorf("JNI reference handle space exhausted")
	}
	ref := r.nextRef
	r.nextRef += 0x100
	if len(r.localRefFrames) == 0 {
		r.localRefFrames = [][]uint64{{}}
	}
	frame := len(r.localRefFrames) - 1
	r.localRefPositions[ref] = localRefPosition{frame: frame, index: len(r.localRefFrames[frame])}
	r.localRefFrames[frame] = append(r.localRefFrames[frame], ref)
	r.localRefLive[ref] = true
	return ref, nil
}

func sameGuestIdentity(first, second any) bool {
	typeOf := reflect.TypeOf(first)
	return typeOf != nil && typeOf == reflect.TypeOf(second) && typeOf.Comparable() && first == second
}

// NewFloatArray creates a guest JNI float-array handle for a host-provided value slice.
func (r *Guest) NewFloatArray(values []float32) uint64 { return r.newFloatArray(values) }

// FloatArray returns a copy of a guest float array, or nil if the handle is not a float array.
func (r *Guest) FloatArray(ref uint64) []float32 { return append([]float32(nil), r.arrays[ref]...) }

// SetFloatArray updates an existing guest float-array handle and its pinned guest-memory copy.
func (r *Guest) SetFloatArray(ref uint64, values []float32) error {
	if _, ok := r.arrays[ref]; !ok {
		return fmt.Errorf("unknown guest float-array reference %#x", ref)
	}
	copyValues := append([]float32(nil), values...)
	root := r.arrayRoots[ref]
	if root == 0 {
		root = ref
	}
	for alias, aliasRoot := range r.arrayRoots {
		if aliasRoot == root {
			r.arrays[alias] = copyValues
		}
	}
	if ptr := r.arrayData[root]; ptr != 0 {
		return r.writeFloatArray(ptr, copyValues)
	}
	return nil
}

// JavaVMHandle is the guest pointer passed to JNI_OnLoad.
func (r *Guest) JavaVMHandle() uint64 { return probeVM }

// JNIEnvHandle is the guest pointer supplied to registered native methods.
func (r *Guest) JNIEnvHandle() uint64 { return probeJNIEnv }

// InstructionCount reports how many guest instructions the most recent Call executed.
func (r *Guest) InstructionCount() uint64 { return r.cpu.Steps }
