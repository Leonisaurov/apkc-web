package nativearm64

import (
	"math"
	"testing"
)

type nativeObjectFixture struct{ value int }

func TestGuestObjectReferencesPreserveIdentityAndClass(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	mark := runtime.BeginLocalRefFrame()
	first, other := &nativeObjectFixture{value: 1}, &nativeObjectFixture{value: 1}
	firstRef, err := runtime.NewObjectRef(first, "fixture/NativeBridge")
	if err != nil {
		t.Fatal(err)
	}
	secondRef, err := runtime.NewObjectRef(first, "fixture/NativeBridge")
	if err != nil {
		t.Fatal(err)
	}
	otherRef, err := runtime.NewObjectRef(other, "fixture/NativeBridge")
	if err != nil {
		t.Fatal(err)
	}
	if !runtime.IsSameObject(firstRef, secondRef) || runtime.IsSameObject(firstRef, otherRef) {
		t.Fatal("IsSameObject compared local handle values instead of host object identity")
	}
	if !runtime.IsSameObject(0, 0) || runtime.IsSameObject(0, firstRef) {
		t.Fatal("IsSameObject mishandled null references")
	}
	alias, err := runtime.NewLocalRef(firstRef)
	if err != nil {
		t.Fatal(err)
	}
	if alias == firstRef || !runtime.IsSameObject(firstRef, alias) {
		t.Fatalf("NewLocalRef=%#x does not alias original %#x", alias, firstRef)
	}
	classRef, err := runtime.GetObjectClass(firstRef)
	if err != nil {
		t.Fatal(err)
	}
	if classRef == 0 || runtime.classes[classRef] != "fixture/NativeBridge" {
		t.Fatalf("GetObjectClass returned %#x (%q)", classRef, runtime.classes[classRef])
	}
	classAlias, err := runtime.NewLocalRef(classRef)
	if err != nil {
		t.Fatal(err)
	}
	if !runtime.IsSameObject(classRef, classAlias) {
		t.Fatal("NewLocalRef did not preserve class-object identity")
	}
	runtime.DeleteLocalRef(alias)
	if runtime.IsSameObject(firstRef, alias) {
		t.Fatal("DeleteLocalRef left the object handle live")
	}
	runtime.DeleteLocalRef(classAlias)
	if _, ok := runtime.classes[classAlias]; ok {
		t.Fatal("DeleteLocalRef left a local jclass alias live")
	}
	runtime.EndLocalRefFrame(mark)
	if _, ok := runtime.ObjectRef(firstRef); ok {
		t.Fatal("local object references survived their JNI call frame")
	}
	if runtime.ClassRef("fixture/NativeBridge") != classRef {
		t.Fatal("closing an object frame removed the interned runtime class handle")
	}
	newMark := runtime.BeginLocalRefFrame()
	newRef, err := runtime.NewObjectRef(other, "fixture/NativeBridge")
	if err != nil {
		t.Fatal(err)
	}
	if newRef == firstRef || runtime.IsSameObject(newRef, firstRef) {
		t.Fatal("a stale local handle was reused for another object")
	}
	runtime.EndLocalRefFrame(newMark)
}

func TestGuestJNIObjectImportsUseTheInstalledTable(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	mark := runtime.BeginLocalRefFrame()
	object := &nativeObjectFixture{}
	first, err := runtime.NewObjectRef(object, "fixture/NativeBridge")
	if err != nil {
		t.Fatal(err)
	}
	second, err := runtime.NewObjectRef(object, "fixture/NativeBridge")
	if err != nil {
		t.Fatal(err)
	}
	c := runtime.cpu
	c.X[0], c.X[1], c.X[2] = probeJNIEnv, first, second
	if err := runtime.callImport(c, "JNIEnv.IsSameObject"); err != nil || c.X[0] != 1 {
		t.Fatalf("IsSameObject import returned %#x, err=%v", c.X[0], err)
	}
	c.X[0], c.X[1] = probeJNIEnv, first
	if err := runtime.callImport(c, "JNIEnv.NewLocalRef"); err != nil {
		t.Fatal(err)
	}
	alias := c.X[0]
	if alias == 0 || !runtime.IsSameObject(first, alias) {
		t.Fatalf("NewLocalRef import returned %#x", alias)
	}
	c.X[0], c.X[1] = probeJNIEnv, first
	if err := runtime.callImport(c, "JNIEnv.GetObjectClass"); err != nil {
		t.Fatal(err)
	}
	classRef := c.X[0]
	if classRef != runtime.ClassRef("fixture/NativeBridge") {
		t.Fatalf("GetObjectClass import returned %#x", classRef)
	}
	c.X[0], c.X[1] = probeJNIEnv, alias
	if err := runtime.callImport(c, "JNIEnv.DeleteLocalRef"); err != nil {
		t.Fatal(err)
	}
	if runtime.IsSameObject(first, alias) {
		t.Fatal("DeleteLocalRef import left its handle live")
	}
	runtime.EndLocalRefFrame(mark)
}

func TestGuestObjectLocalReferenceLimitIsBounded(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	mark := runtime.BeginLocalRefFrame()
	for i := 0; i < maxGuestLocalRefs; i++ {
		if _, err := runtime.NewObjectRef(&nativeObjectFixture{value: i}, "fixture/Object"); err != nil {
			t.Fatalf("reference %d failed before limit: %v", i, err)
		}
	}
	if _, err := runtime.NewObjectRef(&nativeObjectFixture{}, "fixture/Object"); err == nil {
		t.Fatal("local jobject table grew beyond its configured bound")
	}
	runtime.EndLocalRefFrame(mark)
}

func TestGuestDeletedLocalReferencesReleaseLiveLimitWithoutGrowingFrame(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	mark := runtime.BeginLocalRefFrame()
	for i := 0; i < maxGuestLocalRefs*2; i++ {
		ref, err := runtime.NewObjectRef(&nativeObjectFixture{value: i}, "fixture/Object")
		if err != nil {
			t.Fatalf("reference %d failed after its predecessor was deleted: %v", i, err)
		}
		runtime.DeleteLocalRef(ref)
	}
	if live := len(runtime.localRefLive); live != 0 {
		t.Fatalf("deleted references still count toward the live limit: %d", live)
	}
	if frameRefs := len(runtime.localRefFrames[mark]); frameRefs != 0 {
		t.Fatalf("deleted references accumulated in the local frame: %d", frameRefs)
	}
	runtime.EndLocalRefFrame(mark)
}

func TestGuestNestedLocalReferenceFramesPreserveParentAndDeleteOuterHandle(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	outer := runtime.BeginLocalRefFrame()
	outerRef, err := runtime.NewObjectRef(&nativeObjectFixture{value: 1}, "fixture/Outer")
	if err != nil {
		t.Fatal(err)
	}
	parentRef, err := runtime.NewObjectRef(&nativeObjectFixture{value: 3}, "fixture/Outer")
	if err != nil {
		t.Fatal(err)
	}
	inner := runtime.BeginLocalRefFrame()
	innerRef, err := runtime.NewObjectRef(&nativeObjectFixture{value: 2}, "fixture/Inner")
	if err != nil {
		t.Fatal(err)
	}
	runtime.DeleteLocalRef(outerRef)
	runtime.EndLocalRefFrame(inner)
	if _, ok := runtime.ObjectRef(innerRef); ok {
		t.Fatal("ending the inner frame left its object live")
	}
	if _, ok := runtime.ObjectRef(parentRef); !ok {
		t.Fatal("ending the inner frame invalidated a parent-frame object")
	}
	runtime.EndLocalRefFrame(outer)
	if _, ok := runtime.ObjectRef(parentRef); ok {
		t.Fatal("ending the parent frame left its object live")
	}
}

func TestGuestFloatArrayImportsRejectOtherObjectArrayKinds(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	mark := runtime.BeginLocalRefFrame()
	array, err := runtime.NewObjectRef(&nativeObjectFixture{}, "[I")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"JNIEnv.GetArrayLength", "JNIEnv.GetFloatArrayElements"} {
		runtime.cpu.X[0], runtime.cpu.X[1] = probeJNIEnv, array
		if err := runtime.callImport(runtime.cpu, name); err == nil {
			t.Errorf("%s returned a fabricated float[] result for [I", name)
		}
	}
	runtime.EndLocalRefFrame(mark)
}

func TestGuestDeleteLocalRefInvalidatesFloatArrayJNIUse(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	ref := runtime.NewFloatArray([]float32{1.25})
	runtime.cpu.X[0], runtime.cpu.X[1] = probeJNIEnv, ref
	if err := runtime.callImport(runtime.cpu, "JNIEnv.DeleteLocalRef"); err != nil {
		t.Fatal(err)
	}
	if values := runtime.FloatArray(ref); len(values) != 1 || values[0] != 1.25 {
		t.Fatalf("host copy-back lost array contents after DeleteLocalRef: %v", values)
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = probeJNIEnv, ref
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetArrayLength"); err == nil {
		t.Fatal("GetArrayLength accepted a deleted float[] local reference")
	}
}

func TestGuestNewLocalRefSharesFloatArrayIdentityAndContents(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	identity := &nativeObjectFixture{value: 3}
	array := runtime.NewFloatArray([]float32{1.25, 2.5})
	if err := runtime.BindObjectRef(array, identity, "[F"); err != nil {
		t.Fatal(err)
	}
	mark := runtime.BeginLocalRefFrame()
	alias, err := runtime.NewLocalRef(array)
	if err != nil {
		t.Fatal(err)
	}
	if !runtime.IsSameObject(array, alias) {
		t.Fatal("NewLocalRef produced a different float[] identity")
	}
	if got, ok := runtime.ObjectRef(alias); !ok || got != identity {
		t.Fatalf("array alias identity=(%v,%t), want %p", got, ok, identity)
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = probeJNIEnv, alias
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetArrayLength"); err != nil || runtime.cpu.X[0] != 2 {
		t.Fatalf("GetArrayLength(alias)=%d, err=%v", runtime.cpu.X[0], err)
	}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2] = probeJNIEnv, alias, 0
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetFloatArrayElements"); err != nil {
		t.Fatal(err)
	}
	data := runtime.cpu.X[0]
	if err := runtime.memory.WriteUint(data, 4, uint64(math.Float32bits(4.25))); err != nil {
		t.Fatal(err)
	}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] = probeJNIEnv, alias, data, 0
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ReleaseFloatArrayElements"); err != nil {
		t.Fatal(err)
	}
	if values := runtime.FloatArray(array); len(values) != 2 || values[0] != 4.25 {
		t.Fatalf("release through alias did not update original: %v", values)
	}
	if err := runtime.SetFloatArray(array, []float32{8, 9}); err != nil {
		t.Fatal(err)
	}
	if values := runtime.FloatArray(alias); len(values) != 2 || values[0] != 8 || values[1] != 9 {
		t.Fatalf("host update through original was not visible through alias: %v", values)
	}
	runtime.DeleteLocalRef(alias)
	runtime.cpu.X[0], runtime.cpu.X[1] = probeJNIEnv, alias
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetArrayLength"); err == nil {
		t.Fatal("GetArrayLength accepted a deleted array alias")
	}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2] = probeJNIEnv, alias, 0
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetFloatArrayElements"); err == nil {
		t.Fatal("GetFloatArrayElements accepted a deleted array alias")
	}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] = probeJNIEnv, alias, 0, 0
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ReleaseFloatArrayElements"); err == nil {
		t.Fatal("ReleaseFloatArrayElements accepted a deleted array alias")
	}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3], runtime.cpu.X[4] = probeJNIEnv, alias, 0, 0, probeHeap
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetFloatArrayRegion"); err == nil {
		t.Fatal("GetFloatArrayRegion accepted a deleted array alias")
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = probeJNIEnv, array
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetArrayLength"); err != nil || runtime.cpu.X[0] != 2 {
		t.Fatalf("deleting an alias invalidated the original array: length=%d err=%v", runtime.cpu.X[0], err)
	}
	runtime.EndLocalRefFrame(mark)
	runtime.DeleteFloatArray(array)
}

func TestGuestDeleteFloatArrayAliasDoesNotRecycleLiveFrameHandle(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	array := runtime.NewFloatArray([]float32{1})
	mark := runtime.BeginLocalRefFrame()
	alias, err := runtime.NewLocalRef(array)
	if err != nil {
		t.Fatal(err)
	}
	runtime.DeleteFloatArray(alias)
	newArray := runtime.NewFloatArray([]float32{2})
	runtime.EndLocalRefFrame(mark)
	if values := runtime.FloatArray(newArray); len(values) != 1 || values[0] != 2 {
		t.Fatalf("closing the alias frame deleted a later array that reused the alias: %v", values)
	}
	runtime.DeleteFloatArray(newArray)
	runtime.DeleteFloatArray(array)
}

func BenchmarkGuestIsSameObject(b *testing.B) {
	runtime, err := NewGuest(34)
	if err != nil {
		b.Fatal(err)
	}
	mark := runtime.BeginLocalRefFrame()
	object := &nativeObjectFixture{}
	first, err := runtime.NewObjectRef(object, "fixture/NativeBridge")
	if err != nil {
		b.Fatal(err)
	}
	alias, err := runtime.NewLocalRef(first)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !runtime.IsSameObject(first, alias) {
			b.Fatal("same object handles compared unequal")
		}
	}
	b.StopTimer()
	runtime.EndLocalRefFrame(mark)
}
