package nativearm64

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestGuestHeapIsBoundedAndReusesDeletedArrayBuffers(t *testing.T) {
	r, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	ptr, err := r.allocate(probeHeapSize + 1)
	if err != nil || ptr != probeHeap {
		t.Fatalf("heap growth allocation=(%#x,%v), want (%#x,nil)", ptr, err, probeHeap)
	}
	if r.heapLimit <= probeHeap+probeHeapSize {
		t.Fatalf("guest heap did not grow past its initial mapping: limit=%#x", r.heapLimit)
	}
	remaining := maxGuestHeapSize - (r.heapNext - probeHeap)
	if _, err := r.allocate(remaining); err != nil {
		t.Fatalf("allocation to the process heap limit: %v", err)
	}
	if r.heapLimit != probeHeap+maxGuestHeapSize {
		t.Fatalf("grown heap limit=%#x, want %#x", r.heapLimit, probeHeap+maxGuestHeapSize)
	}
	if _, err := r.allocate(1); err == nil || !strings.Contains(err.Error(), "heap exhausted") {
		t.Fatalf("allocation past process heap limit error=%v", err)
	}

	r, err = NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	ref := r.NewFloatArray(make([]float32, 16))
	buf, err := r.allocate(80)
	if err != nil {
		t.Fatal(err)
	}
	r.arrayData[ref] = buf
	r.DeleteFloatArray(ref)
	if _, exists := r.arrays[ref]; exists {
		t.Fatal("deleted JNI local array remains rooted")
	}
	if _, exists := r.arrayData[ref]; exists {
		t.Fatal("deleted JNI local array still has a pinned buffer")
	}
	if reused := r.NewFloatArray(make([]float32, 16)); reused != ref {
		t.Fatalf("array handle=%#x, want reused %#x", reused, ref)
	}
	reused, err := r.allocate(80)
	if err != nil || reused != buf {
		t.Fatalf("released array buffer=(%#x,%v), want reused %#x", reused, err, buf)
	}
	ref2 := r.NewFloatArray(make([]float32, 16))
	r.arrayData[ref2] = reused
	r.DeleteFloatArray(ref2)
	if again, err := r.allocate(80); err != nil || again != buf {
		t.Fatalf("re-released array buffer=(%#x,%v), want reused %#x", again, err, buf)
	}
}

func TestGuestRejectsELFWhenAggregateImageBudgetIsFull(t *testing.T) {
	path := os.Getenv("APKC_NATIVE_ELF_FIXTURE")
	if path == "" {
		t.Skip("set APKC_NATIVE_ELF_FIXTURE to exercise the aggregate image budget")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	r, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	r.imageBytes = maxGuestImageMemory
	regionsBefore, nextBaseBefore := len(r.memory.regions), r.nextBase
	if _, err := r.LoadELF(data); err == nil || !strings.Contains(err.Error(), "memory budget") {
		t.Fatalf("ELF load over aggregate image budget error=%v", err)
	}
	if len(r.memory.regions) != regionsBefore || r.nextBase != nextBaseBefore {
		t.Fatalf("rejected ELF was mapped or advanced base: regions=%d/%d base=%#x/%#x",
			len(r.memory.regions), regionsBefore, r.nextBase, nextBaseBefore)
	}
}

func TestLoadLibraryCachesFailureAndDoesNotRetryAValidReplacement(t *testing.T) {
	path := os.Getenv("APKC_NATIVE_ELF_FIXTURE")
	if path == "" {
		t.Skip("set APKC_NATIVE_ELF_FIXTURE to verify failed-library retry behavior")
	}
	valid, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	r, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	_, _, firstErr := r.LoadLibrary("libbroken.so", []byte("not an ELF"))
	if firstErr == nil {
		t.Fatal("invalid ELF unexpectedly loaded")
	}
	regionsBefore, nextBaseBefore, imageBytesBefore := len(r.memory.regions), r.nextBase, r.imageBytes
	_, _, secondErr := r.LoadLibrary("libbroken.so", valid)
	if secondErr == nil || secondErr.Error() != firstErr.Error() {
		t.Fatalf("retry result=%v, want cached error %v", secondErr, firstErr)
	}
	if len(r.memory.regions) != regionsBefore || r.nextBase != nextBaseBefore || r.imageBytes != imageBytesBefore {
		t.Fatalf("failed library retry changed guest state: regions=%d/%d base=%#x/%#x bytes=%d/%d",
			len(r.memory.regions), regionsBefore, r.nextBase, nextBaseBefore, r.imageBytes, imageBytesBefore)
	}
}

func TestGuestHeapRejectsOverflowAndUnsupportedImports(t *testing.T) {
	r, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.allocate(math.MaxUint64); err == nil || !strings.Contains(err.Error(), "overflows") {
		t.Fatalf("overflow allocation error=%v", err)
	}
	for _, name := range []string{"malloc", "JNIEnv.RegisterNatives", "__cxa_finalize", "__android_log_print",
		"dlopen", "dlsym", "dlclose", "dlerror"} {
		if !supportedGuestImport(name) {
			t.Errorf("implemented import %q was rejected", name)
		}
	}
	for _, name := range []string{"JNIEnv.slot42"} {
		if supportedGuestImport(name) {
			t.Errorf("unsupported import %q was accepted", name)
		}
	}
}

func TestLoadLibraryRejectsUnsupportedJNIVersions(t *testing.T) {
	for _, version := range []uint32{0, 0xffffffff, 0x00010003, 0x00020000} {
		if err := validaVersionJNI(version); err == nil {
			t.Errorf("accepted JNI version %#08x", version)
		}
	}
	for _, version := range []uint32{0x00010001, 0x00010002, 0x00010004, 0x00010006, 0x00010008} {
		if err := validaVersionJNI(version); err != nil {
			t.Errorf("rejected JNI version %#08x: %v", version, err)
		}
	}
}
