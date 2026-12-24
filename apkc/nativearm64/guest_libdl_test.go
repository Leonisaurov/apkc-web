package nativearm64

import (
	"encoding/binary"
	"math"
	"os"
	"strings"
	"testing"
)

func TestGuestLibdlLoadsAPKGraphRunsConstructorsAndResolvesHandles(t *testing.T) {
	const (
		rootName   = "libguest_bootstrap.so"
		pluginName = "libdynamic.so"
		dependency = "libdependency.so"
	)
	root := minimalDlopenSharedObject(rootName, "", 1, 0)
	plugin := minimalDlopenSharedObject(pluginName, dependency, 42, 99)
	dependencyData := minimalDlopenSharedObject(dependency, "", 7, 77)
	guest, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	var requests []string
	resolver := func(name string) ([]byte, error) {
		requests = append(requests, name)
		switch name {
		case pluginName:
			return plugin, nil
		case dependency:
			return dependencyData, nil
		default:
			return nil, os.ErrNotExist
		}
	}
	if _, _, err := guest.LoadLibraryWithResolver(rootName, root, resolver); err != nil {
		t.Fatalf("load JNI root: %v", err)
	}
	pluginString, err := guest.allocate(128)
	if err != nil {
		t.Fatal(err)
	}
	symbolString, err := guest.allocate(128)
	if err != nil {
		t.Fatal(err)
	}
	for address, value := range map[uint64]string{
		pluginString: pluginName, symbolString: "dso_answer",
	} {
		if err := writeCString(guest.memory, address, value); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := guest.Call(guest.stub("dlopen"), []uint64{pluginString, guestRTLDLazy | guestRTLDNoLoad}, nil); err != nil {
		t.Fatal(err)
	}
	if got := guest.cpu.X[0]; got != 0 {
		t.Fatalf("RTLD_NOLOAD absent DSO=%#x; want NULL", got)
	}
	if message := readGuestDlerror(t, guest); !strings.Contains(message, "RTLD_NOLOAD") || !strings.Contains(message, pluginName) {
		t.Fatalf("RTLD_NOLOAD dlerror=%q", message)
	}

	handle, err := guest.Call(guest.stub("dlopen"), []uint64{pluginString, guestRTLDNow}, nil)
	if err != nil || handle == 0 {
		t.Fatalf("dlopen APK plugin handle=%#x err=%v", handle, err)
	}
	if !equalStrings(requests, []string{pluginName, dependency}) {
		needed, _ := neededLibraries(plugin)
		t.Fatalf("APK resolver requests=%v; plugin DT_NEEDED=%v loaded=%v; want dependency graph once",
			requests, needed, guest.libraryNeeded)
	}
	pluginImage, dependencyImage := guest.loaded[pluginName], guest.loaded[dependency]
	if pluginImage == nil || dependencyImage == nil || guest.jniLoaded[pluginName] {
		t.Fatalf("dlopen state plugin=%p dependency=%p JNI_OnLoad=%v; dlopen must not run JNI_OnLoad", pluginImage, dependencyImage, guest.jniLoaded[pluginName])
	}
	for name, want := range map[string]uint64{pluginName: 99, dependency: 77} {
		image := guest.loaded[name]
		got, readErr := guest.memory.ReadUint(image.Base+0x5f0, 8)
		if readErr != nil || got != want {
			t.Fatalf("%s constructor marker=%d err=%v; want %d", name, got, readErr, want)
		}
	}
	answer, err := guest.Call(guest.stub("dlsym"), []uint64{handle, symbolString}, nil)
	if err != nil || answer != handle+0x100 {
		t.Fatalf("dlsym(handle, dso_answer)=%#x err=%v; want %#x", answer, err, handle+0x100)
	}
	if got, err := guest.Call(answer, nil, nil); err != nil || got != 42 {
		t.Fatalf("execute dlsym result=%d err=%v; want 42", got, err)
	}
	if err := writeCString(guest.memory, symbolString, "dependency_answer"); err != nil {
		t.Fatal(err)
	}
	dependencySymbol, err := guest.Call(guest.stub("dlsym"), []uint64{handle, symbolString}, nil)
	if err != nil || dependencySymbol != dependencyImage.Base+0x140 {
		t.Fatalf("dlsym dependency symbol=%#x err=%v; want %#x", dependencySymbol, err, dependencyImage.Base+0x140)
	}
	if got, err := guest.Call(guest.stub("dlsym"), []uint64{0, symbolString}, nil); err != nil || got != 0 {
		t.Fatalf("RTLD_LOCAL symbol leaked into RTLD_DEFAULT at %#x err=%v", got, err)
	}
	if message := readGuestDlerror(t, guest); !strings.Contains(message, "dependency_answer") {
		t.Fatalf("missing global dlsym dlerror=%q", message)
	}
	if again, err := guest.Call(guest.stub("dlerror"), nil, nil); err != nil || again != 0 {
		t.Fatalf("dlerror was not cleared after read: %#x err=%v", again, err)
	}

	if got, err := guest.Call(guest.stub("dlopen"), []uint64{pluginString, guestRTLDNow | guestRTLDNoLoad | guestRTLDGlobal}, nil); err != nil || got != handle {
		t.Fatalf("RTLD_NOLOAD promotion=%#x err=%v; want same handle %#x", got, err, handle)
	}
	if got, err := guest.Call(guest.stub("dlsym"), []uint64{0, symbolString}, nil); err != nil || got == 0 {
		t.Fatalf("RTLD_GLOBAL symbol lookup=%#x err=%v", got, err)
	}
	if got, err := guest.Call(guest.stub("dlopen"), []uint64{pluginString, guestRTLDNow | guestRTLDNoLoad}, nil); err != nil || got != handle {
		t.Fatalf("repeated RTLD_NOLOAD=%#x err=%v; want same handle %#x", got, err, handle)
	}
	for index := 0; index < 3; index++ {
		if got, err := guest.Call(guest.stub("dlclose"), []uint64{handle}, nil); err != nil || got != 0 {
			t.Fatalf("dlclose reference %d=%#x err=%v; want 0", index+1, got, err)
		}
		if index < 2 && !guest.memory.Covers(handle, uint64(len(pluginImage.Memory))) {
			t.Fatalf("dlclose unmapped DSO with %d references remaining", 2-index)
		}
	}
	if guest.memory.Covers(handle, uint64(len(pluginImage.Memory))) {
		t.Fatal("dlclose kept a dynamically loaded DSO mapped after its last reference")
	}
	if _, ok := guest.LoadedImage(pluginName); ok {
		t.Fatal("dlclose kept the dynamically loaded plugin in the guest image registry")
	}
	if _, ok := guest.LoadedImage(dependency); ok {
		t.Fatal("dlclose kept the unreferenced dependency in the guest image registry")
	}
	rootImage, rootLoaded := guest.LoadedImage(rootName)
	if !rootLoaded || !guest.memory.Covers(rootImage.Base+rootImage.MinVAddr, uint64(len(rootImage.Memory))) {
		t.Fatal("dlclose removed the JNI-loaded root library, which must stay pinned")
	}
	if got, err := guest.Call(guest.stub("dlsym"), []uint64{0, symbolString}, nil); err != nil || got != 0 {
		t.Fatalf("RTLD_DEFAULT found an unloaded plugin symbol at %#x err=%v", got, err)
	}
}

func TestGuestDlcloseRunsDTFiniAndReleasesLastDynamicReference(t *testing.T) {
	const libraryName = "libfini.so"
	data := minimalDlopenSharedObjectWithFini(libraryName, "", 42, 77)
	guest, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	guest.libraryResolver = func(name string) ([]byte, error) {
		if name != libraryName {
			t.Fatalf("unexpected APK library request %q", name)
		}
		return data, nil
	}
	nameAddress, err := guest.allocate(64)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeCString(guest.memory, nameAddress, libraryName); err != nil {
		t.Fatal(err)
	}
	var handle uint64
	for index := 0; index < 2; index++ {
		got, callErr := guest.Call(guest.stub("dlopen"), []uint64{nameAddress, guestRTLDNow}, nil)
		if callErr != nil || got == 0 {
			t.Fatalf("dlopen reference %d handle=%#x err=%v", index+1, got, callErr)
		}
		if index == 0 {
			handle = got
		} else if got != handle {
			t.Fatalf("repeated dlopen handle=%#x; want %#x", got, handle)
		}
	}
	image, ok := guest.LoadedImage(libraryName)
	if !ok {
		t.Fatal("dlopen did not retain the mapped DSO")
	}
	if got, err := guest.memory.ReadUint(handle+0x5f0, 8); err != nil || got != 77 {
		t.Fatalf("DT_INIT marker=%d err=%v; want 77", got, err)
	}
	if got, err := guest.memory.ReadUint(handle+0x5e8, 8); err != nil || got != 0 {
		t.Fatalf("DT_FINI marker before dlclose=%d err=%v; want 0", got, err)
	}
	if got, err := guest.memory.ReadUint(handle+0x5d8, 8); err != nil || got != 0 {
		t.Fatalf("DT_FINI_ARRAY marker before dlclose=%d err=%v; want 0", got, err)
	}
	if got, err := guest.Call(guest.stub("dlclose"), []uint64{handle}, nil); err != nil || got != 0 {
		t.Fatalf("first dlclose=%#x err=%v; want 0", got, err)
	}
	if !guest.memory.Covers(handle, uint64(len(image.Memory))) {
		t.Fatal("first dlclose unmapped a DSO that still has one reference")
	}
	if got, err := guest.memory.ReadUint(handle+0x5e8, 8); err != nil || got != 0 {
		t.Fatalf("DT_FINI ran before the last reference closed: marker=%d err=%v", got, err)
	}
	if got, err := guest.memory.ReadUint(handle+0x5d8, 8); err != nil || got != 0 {
		t.Fatalf("DT_FINI_ARRAY ran before the last reference closed: marker=%d err=%v", got, err)
	}
	if got, err := guest.Call(guest.stub("dlclose"), []uint64{handle}, nil); err != nil || got != 0 {
		message := ""
		if err == nil && got == math.MaxUint64 {
			message = readGuestDlerror(t, guest)
		}
		t.Fatalf("last dlclose=%#x err=%v dlerror=%q; want 0", got, err, message)
	}
	var finiMarker [8]byte
	if err := image.Read(handle+0x5e8, finiMarker[:]); err != nil {
		t.Fatalf("read image after unload: %v", err)
	}
	if got := binary.LittleEndian.Uint64(finiMarker[:]); got != 22 {
		t.Fatalf("DT_FINI marker=%d; want 22", got)
	}
	var finiArrayMarker [8]byte
	if err := image.Read(handle+0x5d8, finiArrayMarker[:]); err != nil {
		t.Fatalf("read DT_FINI_ARRAY marker after unload: %v", err)
	}
	if got := binary.LittleEndian.Uint64(finiArrayMarker[:]); got != 1 {
		t.Fatalf("DT_FINI_ARRAY marker=%d; want reverse order result 1", got)
	}
	if guest.memory.Covers(handle, uint64(len(image.Memory))) {
		t.Fatal("last dlclose did not unmap the DSO")
	}
	if _, ok := guest.LoadedImage(libraryName); ok {
		t.Fatal("last dlclose did not remove the DSO from the loader registry")
	}
	if got, err := guest.Call(guest.stub("dlclose"), []uint64{handle}, nil); err != nil || got != math.MaxUint64 {
		t.Fatalf("double dlclose=%#x err=%v; want -1", got, err)
	}
	if message := readGuestDlerror(t, guest); !strings.Contains(message, "invalid handle") {
		t.Fatalf("double dlclose error=%q; want a closed-handle diagnostic", message)
	}
	nodeleteHandle, err := guest.Call(guest.stub("dlopen"), []uint64{nameAddress, guestRTLDNow | guestRTLDNoDelete}, nil)
	if err != nil || nodeleteHandle == 0 {
		t.Fatalf("RTLD_NODELETE dlopen handle=%#x err=%v", nodeleteHandle, err)
	}
	nodeleteImage, ok := guest.LoadedImage(libraryName)
	if !ok {
		t.Fatal("RTLD_NODELETE DSO was not mapped")
	}
	if got, err := guest.Call(guest.stub("dlclose"), []uint64{nodeleteHandle}, nil); err != nil || got != 0 {
		t.Fatalf("RTLD_NODELETE dlclose=%#x err=%v; want 0", got, err)
	}
	if !guest.memory.Covers(nodeleteHandle, uint64(len(nodeleteImage.Memory))) {
		t.Fatal("RTLD_NODELETE DSO was unmapped after dlclose")
	}
	if got, err := guest.memory.ReadUint(nodeleteHandle+0x5e8, 8); err != nil || got != 0 {
		t.Fatalf("RTLD_NODELETE ran DT_FINI: marker=%d err=%v", got, err)
	}
}

func TestGuestLibdlRejectsBadFlagsAndDoesNotResolveSystemLibraryFromAPK(t *testing.T) {
	guest, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	nameAddress, err := guest.allocate(64)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeCString(guest.memory, nameAddress, "libc.so"); err != nil {
		t.Fatal(err)
	}
	guest.libraryResolver = func(name string) ([]byte, error) {
		t.Fatalf("system library %q must not be resolved from the application APK", name)
		return nil, nil
	}
	var dlerrorHeapAfterFirstRead uint64
	for index, flags := range []uint64{0, guestRTLDLazy | guestRTLDNow, 0x80000000, guestRTLDNow} {
		if _, err := guest.Call(guest.stub("dlopen"), []uint64{nameAddress, flags}, nil); err != nil {
			t.Fatalf("dlopen flags %#x returned a CPU error: %v", flags, err)
		}
		if guest.cpu.X[0] != 0 {
			t.Fatalf("dlopen libc.so with flags %#x returned %#x", flags, guest.cpu.X[0])
		}
		pointer, err := guest.Call(guest.stub("dlerror"), nil, nil)
		if err != nil || pointer == 0 {
			t.Fatalf("dlopen flags %#x did not set dlerror: %#x err=%v", flags, pointer, err)
		}
		message, readErr := readCStringLimit(guest.memory, pointer, guestDLerrorLimit)
		if readErr != nil {
			t.Fatalf("read dlopen error for flags %#x: %v", flags, readErr)
		}
		want := "RTLD_LAZY or RTLD_NOW"
		if flags == 0x80000000 {
			want = "unsupported flags"
		} else if flags == guestRTLDNow {
			want = "absent from the JNI guest profile"
		}
		if !strings.Contains(message, want) {
			t.Fatalf("dlopen flags %#x error=%q; want %q", flags, message, want)
		}
		if index == 0 {
			dlerrorHeapAfterFirstRead = guest.heapNext
		} else if guest.heapNext != dlerrorHeapAfterFirstRead {
			t.Fatalf("repeated dlerror allocated more memory: heap=%#x then %#x", dlerrorHeapAfterFirstRead, guest.heapNext)
		}
	}
	if guestRTLDNext != math.MaxUint64 {
		t.Fatalf("RTLD_NEXT=%#x; want all-bits-one", guestRTLDNext)
	}
}

func readGuestDlerror(t *testing.T, guest *Guest) string {
	t.Helper()
	pointer, err := guest.Call(guest.stub("dlerror"), nil, nil)
	if err != nil || pointer == 0 {
		t.Fatalf("dlerror pointer=%#x err=%v", pointer, err)
	}
	message, err := readCStringLimit(guest.memory, pointer, guestDLerrorLimit)
	if err != nil {
		t.Fatalf("read dlerror at %#x: %v", pointer, err)
	}
	return message
}
