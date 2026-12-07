package nativearm64

import (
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
	if got, err := guest.Call(guest.stub("dlclose"), []uint64{handle}, nil); err != nil || got != 0 {
		t.Fatalf("dlclose=%#x err=%v; want 0", got, err)
	}
	if !guest.memory.Covers(handle, uint64(len(pluginImage.Memory))) {
		t.Fatal("dlclose unmapped a library with potentially retained JNI pointers")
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
