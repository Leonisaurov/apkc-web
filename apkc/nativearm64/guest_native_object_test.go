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

func TestGuestGlobalReferencesOutliveLocalFrames(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	mark := runtime.BeginLocalRefFrame()
	identity := &nativeObjectFixture{value: 4}
	local, err := runtime.NewObjectRef(identity, "fixture/NativeBridge")
	if err != nil {
		t.Fatal(err)
	}
	global, err := runtime.NewGlobalRef(local)
	if err != nil {
		t.Fatal(err)
	}
	if global == local || !runtime.IsSameObject(local, global) {
		t.Fatalf("global ref %#x did not alias local ref %#x", global, local)
	}
	runtime.DeleteLocalRef(global)
	if _, ok := runtime.ObjectRef(global); !ok {
		t.Fatal("DeleteLocalRef incorrectly deleted a global reference")
	}
	runtime.EndLocalRefFrame(mark)
	if _, ok := runtime.ObjectRef(local); ok {
		t.Fatal("local source survived its frame")
	}
	resolved, ok := runtime.ObjectRef(global)
	if !ok || resolved != identity {
		t.Fatalf("global reference lost identity across frame: %#v, %v", resolved, ok)
	}
	localAlias, err := runtime.NewLocalRef(global)
	if err != nil || !runtime.IsSameObject(global, localAlias) {
		t.Fatalf("NewLocalRef from global=%#x error=%v", localAlias, err)
	}
	runtime.DeleteGlobalRef(global)
	if _, ok := runtime.ObjectRef(global); ok {
		t.Fatal("DeleteGlobalRef left the global handle live")
	}
	if _, ok := runtime.ObjectRef(localAlias); !ok {
		t.Fatal("deleting the global handle invalidated its local alias")
	}
	runtime.DeleteLocalRef(localAlias)
	array := runtime.NewFloatArray([]float32{1, 2, 3})
	globalArray, err := runtime.NewGlobalRef(array)
	if err != nil {
		t.Fatal(err)
	}
	runtime.DeleteFloatArray(array)
	if values := runtime.FloatArray(globalArray); len(values) != 3 || values[0] != 1 || values[2] != 3 {
		t.Fatalf("global float[] did not survive source disposal: %v", values)
	}
	runtime.DeleteGlobalRef(globalArray)
}

func TestGuestGetMethodIDReturnsStableOpaqueHandle(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	classRef := runtime.EnsureClassRef("android/graphics/Bitmap")
	methodAddress, err := runtime.allocate(32)
	if err != nil {
		t.Fatal(err)
	}
	signatureAddress := methodAddress + 16
	if err := writeCString(runtime.memory, methodAddress, "getWidth"); err != nil {
		t.Fatal(err)
	}
	if err := writeCString(runtime.memory, signatureAddress, "()I"); err != nil {
		t.Fatal(err)
	}
	c := runtime.cpu
	c.X[0], c.X[1], c.X[2], c.X[3] = probeJNIEnv, classRef, methodAddress, signatureAddress
	if err := runtime.callImport(c, "JNIEnv.GetMethodID"); err != nil {
		t.Fatal(err)
	}
	first := c.X[0]
	if first == 0 || runtime.jniMethodIDs[first] != (jniMethodID{class: "android/graphics/Bitmap", name: "getWidth", signature: "()I", static: false}) {
		t.Fatalf("GetMethodID returned %#x, details=%+v", first, runtime.jniMethodIDs[first])
	}
	c.X[0], c.X[1], c.X[2], c.X[3] = probeJNIEnv, classRef, methodAddress, signatureAddress
	if err := runtime.callImport(c, "JNIEnv.GetMethodID"); err != nil || c.X[0] != first {
		t.Fatalf("repeated GetMethodID=%#x error=%v, want stable %#x", c.X[0], err, first)
	}
	c.X[0], c.X[1], c.X[2], c.X[3] = probeJNIEnv, classRef, methodAddress, signatureAddress
	if err := runtime.callImport(c, "JNIEnv.GetStaticMethodID"); err != nil {
		t.Fatal(err)
	}
	static := c.X[0]
	if static == 0 || static == first || !runtime.jniMethodIDs[static].static {
		t.Fatalf("GetStaticMethodID returned %#x, details=%+v", static, runtime.jniMethodIDs[static])
	}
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
	c.X[0], c.X[1] = probeJNIEnv, first
	if err := runtime.callImport(c, "JNIEnv.NewGlobalRef"); err != nil {
		t.Fatal(err)
	}
	global := c.X[0]
	if global == 0 || global == first || !runtime.IsSameObject(global, first) {
		t.Fatalf("NewGlobalRef import returned %#x", global)
	}
	c.X[0], c.X[1] = probeJNIEnv, global
	if err := runtime.callImport(c, "JNIEnv.DeleteGlobalRef"); err != nil {
		t.Fatal(err)
	}
	if _, ok := runtime.ObjectRef(global); ok {
		t.Fatal("DeleteGlobalRef import left its handle live")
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

func TestGuestPthreadSpecificKeysHaveBoundedSingleThreadState(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	keyAddress, err := runtime.allocate(4)
	if err != nil {
		t.Fatal(err)
	}
	if result, err := runtime.Call(runtime.stub("pthread_key_create"), []uint64{keyAddress, 0}, nil); err != nil || result != 0 {
		t.Fatalf("pthread_key_create result=%d error=%v", result, err)
	}
	keyValue, err := runtime.memory.ReadUint(keyAddress, 4)
	if err != nil {
		t.Fatal(err)
	}
	key := uint32(keyValue)
	if key == 0 {
		t.Fatal("pthread_key_create returned the reserved key zero")
	}
	const value = uint64(0x12345678)
	if result, err := runtime.Call(runtime.stub("pthread_setspecific"), []uint64{uint64(key), value}, nil); err != nil || result != 0 {
		t.Fatalf("pthread_setspecific result=%d error=%v", result, err)
	}
	if result, err := runtime.Call(runtime.stub("pthread_getspecific"), []uint64{uint64(key)}, nil); err != nil || result != value {
		t.Fatalf("pthread_getspecific result=%#x error=%v, want %#x", result, err, value)
	}
	if result, err := runtime.Call(runtime.stub("pthread_key_delete"), []uint64{uint64(key)}, nil); err != nil || result != 0 {
		t.Fatalf("pthread_key_delete result=%d error=%v", result, err)
	}
	if result, err := runtime.Call(runtime.stub("pthread_setspecific"), []uint64{uint64(key), value}, nil); err != nil || result != 22 {
		t.Fatalf("pthread_setspecific on deleted key result=%d error=%v, want EINVAL", result, err)
	}
	if result, err := runtime.Call(runtime.stub("pthread_key_create"), []uint64{keyAddress, 0}, nil); err != nil || result != 0 {
		t.Fatalf("pthread_key_create after delete result=%d error=%v", result, err)
	}
	reused, err := runtime.memory.ReadUint(keyAddress, 4)
	if err != nil || uint32(reused) != key {
		t.Fatalf("pthread key reuse=%d error=%v, want %d", reused, err, key)
	}
	if result, err := runtime.Call(runtime.stub("pthread_getspecific"), []uint64{uint64(key)}, nil); err != nil || result != 0 {
		t.Fatalf("reused pthread key retained prior value %#x, error=%v", result, err)
	}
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
