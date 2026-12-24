package nativearm64

import (
	"math"
	"os"
	"testing"
)

func TestGoARM64RuntimeExecutesAndroidXJNIOnLoadAndConic(t *testing.T) {
	path := os.Getenv("APKC_NATIVE_ELF_FIXTURE")
	if path == "" {
		t.Skip("set APKC_NATIVE_ELF_FIXTURE to the real AndroidX ARM64 .so")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	_, version, err := runtime.LoadLibrary("libandroidx.graphics.path.so", data)
	if err != nil {
		t.Fatal(err)
	}
	onLoadSteps := runtime.InstructionCount()
	if version != 0x00010006 {
		t.Fatalf("JNI_OnLoad returned %#x, want JNI_VERSION_1_6", version)
	}
	if onLoadSteps != 114 {
		t.Fatalf("JNI_OnLoad executed %d guest instructions, want the reference trace's 114", onLoadSteps)
	}
	wanted := map[string]bool{
		"createInternalPathIterator": true, "destroyInternalPathIterator": true,
		"internalPathIteratorHasNext": true, "internalPathIteratorRawSize": true,
		"internalPathIteratorNext": true, "internalPathIteratorPeek": true,
		"internalPathIteratorSize": true, "internalConicToQuadratics": true,
	}
	entries := map[string]uint64{}
	methods := runtime.RegisteredMethods()
	for _, registration := range methods {
		if wanted[registration.Name] {
			delete(wanted, registration.Name)
			entries[registration.Name] = registration.Entry
		}
	}
	if len(wanted) != 0 {
		t.Fatalf("JNI_OnLoad missed native registrations: %v (captured %d)", wanted, len(methods))
	}

	class := runtime.ClassRef("androidx/graphics/path/ConicConverter")
	source := runtime.NewFloatArray([]float32{0, 0, 1, 2, 3, 0})
	output := runtime.NewFloatArray(make([]float32, 64))
	result, err := runtime.Call(entries["internalConicToQuadratics"],
		[]uint64{runtime.JNIEnvHandle(), class, source, 3, output}, []float32{0.25, 0.5})
	if err != nil {
		t.Fatal(err)
	}
	if result != 2 {
		t.Fatalf("internalConicToQuadratics returned %d, want 2", result)
	}
	actual := runtime.FloatArray(output)
	want := []float32{2, 3, 1.6, 2.4, 0.8, 1.2}
	for i, expected := range want {
		if got := actual[i]; math.Abs(float64(got-expected)) > 1e-5 {
			t.Fatalf("output[%d]=%g, want %g; all=%v steps=%d", i, got, expected, actual[:len(want)], runtime.InstructionCount())
		}
	}
	t.Logf("Go CPU: JNI_OnLoad executed %d instructions and registered %d methods; conic returned %d with output %v after %d instructions", onLoadSteps, len(methods), result, actual[:len(want)], runtime.InstructionCount())
}

func TestGoARM64RuntimeExecutesAndroidXImageWithoutSectionHeaders(t *testing.T) {
	path := os.Getenv("APKC_NATIVE_ELF_FIXTURE")
	if path == "" {
		t.Skip("set APKC_NATIVE_ELF_FIXTURE to the real AndroidX ARM64 .so")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = withoutELFSectionHeaders(data)
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	_, version, err := runtime.LoadLibrary("libandroidx.graphics.path.so", data)
	if err != nil {
		t.Fatalf("load real AndroidX DSO without section headers: %v", err)
	}
	if version != 0x00010006 {
		t.Fatalf("sectionless JNI_OnLoad returned %#x, want JNI_VERSION_1_6", version)
	}
	var entry uint64
	for _, registration := range runtime.RegisteredMethods() {
		if registration.Name == "internalConicToQuadratics" {
			entry = registration.Entry
			break
		}
	}
	if entry == 0 {
		t.Fatal("sectionless JNI_OnLoad did not register internalConicToQuadratics")
	}
	class := runtime.ClassRef("androidx/graphics/path/ConicConverter")
	source := runtime.NewFloatArray([]float32{0, 0, 1, 2, 3, 0})
	output := runtime.NewFloatArray(make([]float32, 64))
	result, err := runtime.Call(entry,
		[]uint64{runtime.JNIEnvHandle(), class, source, 3, output}, []float32{0.25, 0.5})
	if err != nil {
		t.Fatal(err)
	}
	actual := runtime.FloatArray(output)
	want := []float32{2, 3, 1.6, 2.4, 0.8, 1.2}
	if result != 2 {
		t.Fatalf("sectionless conic conversion returned %d, want 2", result)
	}
	for i, expected := range want {
		if math.Abs(float64(actual[i]-expected)) > 1e-5 {
			t.Fatalf("sectionless output[%d]=%g, want %g; output=%v", i, actual[i], expected, actual[:len(want)])
		}
	}
	t.Logf("sectionless AndroidX DSO: JNI_OnLoad=%#x, conic result=%d, output=%v", version, result, actual[:len(want)])
}

func BenchmarkGoARM64ConicCall(b *testing.B) {
	path := os.Getenv("APKC_NATIVE_ELF_FIXTURE")
	if path == "" {
		b.Skip("set APKC_NATIVE_ELF_FIXTURE to the real AndroidX ARM64 .so")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	runtime, err := NewGuest(34)
	if err != nil {
		b.Fatal(err)
	}
	_, _, err = runtime.LoadLibrary("libandroidx.graphics.path.so", data)
	if err != nil {
		b.Fatal(err)
	}
	var entry uint64
	for _, registration := range runtime.RegisteredMethods() {
		if registration.Name == "internalConicToQuadratics" {
			entry = registration.Entry
			break
		}
	}
	class := runtime.ClassRef("androidx/graphics/path/ConicConverter")
	source, output := runtime.NewFloatArray([]float32{0, 0, 1, 2, 3, 0}), runtime.NewFloatArray(make([]float32, 64))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := runtime.Call(entry, []uint64{runtime.JNIEnvHandle(), class, source, 3, output}, []float32{0.25, 0.5}); err != nil {
			b.Fatal(err)
		}
	}
}
