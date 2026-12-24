package nativearm64

import (
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

type nativeObjectFixture struct {
	value  int
	fields map[string]any
}

type nativeConstructedFixture struct{ value int32 }

type nativeTypedObjectFixture struct{ class string }

func (o *nativeTypedObjectFixture) JNIObjectField() (any, string, error) {
	return o, o.class, nil
}

func (o *nativeConstructedFixture) JNIObjectField() (any, string, error) {
	return o, "fixture/Created", nil
}

func (o *nativeObjectFixture) JNIObjectField() (any, string, error) {
	return o, "fixture/Payload", nil
}

type nativeStaticFieldFixture struct{ fields map[string]any }

type nativeFailingStaticFieldFixture struct {
	nativeStaticFieldFixture
	err   error
	reads int
}

func (f *nativeFailingStaticFieldFixture) InitializeJNIStaticField(owner, name, signature string) error {
	return f.err
}

func (f *nativeFailingStaticFieldFixture) GetJNIStaticField(owner, name, signature string) (any, bool, error) {
	f.reads++
	return f.nativeStaticFieldFixture.GetJNIStaticField(owner, name, signature)
}

type nativeJNIExceptionFixture struct {
	class   string
	message string
	object  any
}

func (e *nativeJNIExceptionFixture) Error() string { return e.class + ": " + e.message }

func (e *nativeJNIExceptionFixture) JNIExceptionDetails() (class, message string) {
	return e.class, e.message
}

func (e *nativeJNIExceptionFixture) JNIExceptionObject() any { return e.object }

type nativeObjectArrayFixture struct{ values []any }

func (a *nativeObjectArrayFixture) JNIObjectField() (any, string, error) {
	return a, "[Ljava/lang/Object;", nil
}

func (a *nativeObjectArrayFixture) JNIArrayLength() (int, error) { return len(a.values), nil }

func (a *nativeObjectArrayFixture) GetJNIObjectArrayElement(index int) (any, bool, error) {
	if index < 0 || index >= len(a.values) {
		return nil, false, fmt.Errorf("index %d outside length %d", index, len(a.values))
	}
	return a.values[index], true, nil
}

func (a *nativeObjectArrayFixture) SetJNIObjectArrayElement(index int, value any) error {
	if index < 0 || index >= len(a.values) {
		return fmt.Errorf("index %d outside length %d", index, len(a.values))
	}
	a.values[index] = value
	return nil
}

func (f *nativeStaticFieldFixture) GetJNIStaticField(owner, name, signature string) (any, bool, error) {
	value, ok := f.fields[owner+"."+name]
	return value, ok, nil
}

func (f *nativeStaticFieldFixture) SetJNIStaticField(owner, name, signature string, value any) error {
	if f.fields == nil {
		f.fields = map[string]any{}
	}
	f.fields[owner+"."+name] = value
	return nil
}

func (o *nativeObjectFixture) GetJNIField(owner, name, signature string) (any, bool, error) {
	value, ok := o.fields[owner+"."+name]
	return value, ok, nil
}

func (o *nativeObjectFixture) SetJNIField(owner, name, signature string, value any) error {
	if o.fields == nil {
		o.fields = map[string]any{}
	}
	o.fields[owner+"."+name] = value
	return nil
}

func TestGuestJNIFieldIDsAndIntLongFieldAccess(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}

	allocCString := func(value string) uint64 {
		t.Helper()
		data := append([]byte(value), 0)
		pointer, allocErr := runtime.allocate(uint64(len(data)))
		if allocErr != nil {
			t.Fatal(allocErr)
		}
		if writeErr := runtime.memory.Write(pointer, data); writeErr != nil {
			t.Fatal(writeErr)
		}
		return pointer
	}
	table, err := runtime.memory.ReadUint(runtime.JNIEnvHandle(), 8)
	if err != nil {
		t.Fatal(err)
	}
	call := func(slot int, name string, args ...uint64) uint64 {
		t.Helper()
		function, readErr := runtime.memory.ReadUint(table+uint64(slot*8), 8)
		if readErr != nil {
			t.Fatalf("JNIEnv slot %d: %v", slot, readErr)
		}
		result, callErr := runtime.Call(function, args, nil)
		if callErr != nil {
			t.Fatalf("%s: %v", name, callErr)
		}
		return result
	}

	classRef := runtime.EnsureClassRef("fixture/NativeBridge")
	fieldName, fieldType := allocCString("count"), allocCString("I")
	env := runtime.JNIEnvHandle()
	fieldID := call(94, "JNIEnv.GetFieldID", env, classRef, fieldName, fieldType)
	if fieldID == 0 || call(94, "JNIEnv.GetFieldID", env, classRef, fieldName, fieldType) != fieldID {
		t.Fatalf("GetFieldID was not stable: %#x", fieldID)
	}
	otherID := call(94, "JNIEnv.GetFieldID", env, classRef, allocCString("other"), allocCString("Ljava/lang/Object;"))
	if otherID == fieldID {
		t.Fatalf("different fields share JNI ID %#x", fieldID)
	}
	longFieldID := call(94, "JNIEnv.GetFieldID", env, classRef, allocCString("ticks"), allocCString("J"))
	if longFieldID == 0 || longFieldID == fieldID || longFieldID == otherID {
		t.Fatalf("long field received invalid or aliased JNI ID %#x", longFieldID)
	}
	objectFieldID := call(94, "JNIEnv.GetFieldID", env, classRef,
		allocCString("payload"), allocCString("Lfixture/Payload;"))
	arrayFieldID := call(94, "JNIEnv.GetFieldID", env, classRef,
		allocCString("items"), allocCString("[Ljava/lang/Object;"))
	if objectFieldID == 0 || objectFieldID == fieldID || objectFieldID == longFieldID {
		t.Fatalf("object field received invalid or aliased JNI ID %#x", objectFieldID)
	}
	staticIntID := call(144, "JNIEnv.GetStaticFieldID", env, classRef,
		allocCString("staticCount"), allocCString("I"))
	staticLongID := call(144, "JNIEnv.GetStaticFieldID", env, classRef,
		allocCString("staticTicks"), allocCString("J"))
	staticObjectID := call(144, "JNIEnv.GetStaticFieldID", env, classRef,
		allocCString("staticPayload"), allocCString("Lfixture/Payload;"))
	staticArrayID := call(144, "JNIEnv.GetStaticFieldID", env, classRef,
		allocCString("staticItems"), allocCString("[Ljava/lang/Object;"))
	if staticIntID == 0 || staticIntID == fieldID || staticLongID == longFieldID || staticObjectID == objectFieldID ||
		staticIntID == staticLongID || staticIntID == staticObjectID || staticLongID == staticObjectID ||
		staticArrayID == 0 || staticArrayID == arrayFieldID || staticArrayID == staticObjectID {
		t.Fatalf("static field IDs were missing or aliased instance fields: int=%#x long=%#x object=%#x",
			staticIntID, staticLongID, staticObjectID)
	}
	if again := call(144, "JNIEnv.GetStaticFieldID", env, classRef,
		allocCString("staticCount"), allocCString("I")); again != staticIntID {
		t.Fatalf("GetStaticFieldID was not stable: first=%#x again=%#x", staticIntID, again)
	}
	peer := &nativeObjectFixture{value: 73}
	staticArray := &nativeObjectArrayFixture{values: []any{peer, nil}}
	staticFields := &nativeStaticFieldFixture{fields: map[string]any{
		"Lfixture/NativeBridge;.staticCount":   int32(7),
		"Lfixture/NativeBridge;.staticTicks":   int64(1 << 40),
		"Lfixture/NativeBridge;.staticPayload": peer,
		"Lfixture/NativeBridge;.staticItems":   staticArray,
	}}
	runtime.SetStaticFieldAccess(staticFields)
	arrayPeer := &nativeObjectFixture{value: 74}
	array := &nativeObjectArrayFixture{values: []any{arrayPeer, nil}}

	object := &nativeObjectFixture{fields: map[string]any{
		"Lfixture/NativeBridge;.count":   int32(37),
		"Lfixture/NativeBridge;.ticks":   int64(1 << 40),
		"Lfixture/NativeBridge;.payload": peer,
		"Lfixture/NativeBridge;.items":   array,
	}}
	objectRef, err := runtime.NewObjectRef(object, "fixture/NativeBridge")
	if err != nil {
		t.Fatal(err)
	}
	if got := call(100, "JNIEnv.GetIntField", env, objectRef, fieldID); got != 37 {
		t.Fatalf("GetIntField=%d, want 37", got)
	}
	call(109, "JNIEnv.SetIntField", env, objectRef, fieldID, 42)
	if got := object.fields["Lfixture/NativeBridge;.count"]; got != int32(42) {
		t.Fatalf("SetIntField stored %T %#v, want int32(42)", got, got)
	}
	if got := call(100, "JNIEnv.GetIntField", env, objectRef, fieldID); got != 42 {
		t.Fatalf("GetIntField after set=%d, want 42", got)
	}
	arrayRef := call(95, "JNIEnv.GetObjectField", env, objectRef, arrayFieldID)
	if arrayRef == 0 || call(171, "JNIEnv.GetArrayLength", env, arrayRef) != 2 {
		t.Fatalf("GetObjectField/GetArrayLength did not expose DEX array: ref=%#x", arrayRef)
	}
	arrayPeerRef, err := runtime.NewObjectRef(arrayPeer, "fixture/Payload")
	if err != nil {
		t.Fatal(err)
	}
	arrayElementRef := call(173, "JNIEnv.GetObjectArrayElement", env, arrayRef, 0)
	if arrayElementRef == 0 || call(24, "JNIEnv.IsSameObject", env, arrayElementRef, arrayPeerRef) != 1 {
		t.Fatalf("GetObjectArrayElement did not preserve element identity: ref=%#x", arrayElementRef)
	}
	arrayReplacement := &nativeObjectFixture{value: 93}
	arrayReplacementRef, err := runtime.NewObjectRef(arrayReplacement, "fixture/Payload")
	if err != nil {
		t.Fatal(err)
	}
	call(174, "JNIEnv.SetObjectArrayElement", env, arrayRef, 1, arrayReplacementRef)
	if got := array.values[1]; got != arrayReplacement {
		t.Fatalf("SetObjectArrayElement stored %T %#v, want replacement identity %p", got, got, arrayReplacement)
	}
	arrayElementRef = call(173, "JNIEnv.GetObjectArrayElement", env, arrayRef, 1)
	if arrayElementRef == 0 || call(24, "JNIEnv.IsSameObject", env, arrayElementRef, arrayReplacementRef) != 1 {
		t.Fatalf("GetObjectArrayElement after set did not preserve identity: ref=%#x", arrayElementRef)
	}
	call(174, "JNIEnv.SetObjectArrayElement", env, arrayRef, 1, 0)
	if got := call(173, "JNIEnv.GetObjectArrayElement", env, arrayRef, 1); got != 0 {
		t.Fatalf("null SetObjectArrayElement left a live reference %#x", got)
	}
	if got := call(101, "JNIEnv.GetLongField", env, objectRef, longFieldID); got != uint64(1<<40) {
		t.Fatalf("GetLongField=%d, want %d", got, uint64(1<<40))
	}
	longValue := int64(-0x123456789)
	call(110, "JNIEnv.SetLongField", env, objectRef, longFieldID, uint64(longValue))
	if got := object.fields["Lfixture/NativeBridge;.ticks"]; got != longValue {
		t.Fatalf("SetLongField stored %T %#v, want int64(%d)", got, got, longValue)
	}
	if got := call(101, "JNIEnv.GetLongField", env, objectRef, longFieldID); got != uint64(longValue) {
		t.Fatalf("GetLongField after set=%#x, want %#x", got, uint64(longValue))
	}
	peerRef, err := runtime.NewObjectRef(peer, "fixture/Payload")
	if err != nil {
		t.Fatal(err)
	}
	fieldRef := call(95, "JNIEnv.GetObjectField", env, objectRef, objectFieldID)
	if fieldRef == 0 || call(24, "JNIEnv.IsSameObject", env, fieldRef, peerRef) != 1 {
		t.Fatalf("GetObjectField did not preserve field identity: ref=%#x", fieldRef)
	}
	replacement := &nativeObjectFixture{value: 91}
	replacementRef, err := runtime.NewObjectRef(replacement, "fixture/Payload")
	if err != nil {
		t.Fatal(err)
	}
	call(104, "JNIEnv.SetObjectField", env, objectRef, objectFieldID, replacementRef)
	if got := object.fields["Lfixture/NativeBridge;.payload"]; got != replacement {
		t.Fatalf("SetObjectField stored %T %#v, want original payload identity %p", got, got, replacement)
	}
	fieldRef = call(95, "JNIEnv.GetObjectField", env, objectRef, objectFieldID)
	if fieldRef == 0 || call(24, "JNIEnv.IsSameObject", env, fieldRef, replacementRef) != 1 {
		t.Fatalf("GetObjectField after set did not preserve identity: ref=%#x", fieldRef)
	}
	call(104, "JNIEnv.SetObjectField", env, objectRef, objectFieldID, 0)
	if got := call(95, "JNIEnv.GetObjectField", env, objectRef, objectFieldID); got != 0 {
		t.Fatalf("null SetObjectField left a live value %#x", got)
	}
	if got := call(150, "JNIEnv.GetStaticIntField", env, classRef, staticIntID); got != 7 {
		t.Fatalf("GetStaticIntField=%d, want 7", got)
	}
	call(159, "JNIEnv.SetStaticIntField", env, classRef, staticIntID, 51)
	if got := staticFields.fields["Lfixture/NativeBridge;.staticCount"]; got != int32(51) {
		t.Fatalf("SetStaticIntField stored %T %#v, want int32(51)", got, got)
	}
	if got := call(150, "JNIEnv.GetStaticIntField", env, classRef, staticIntID); got != 51 {
		t.Fatalf("GetStaticIntField after set=%d, want 51", got)
	}
	if got := call(151, "JNIEnv.GetStaticLongField", env, classRef, staticLongID); got != uint64(1<<40) {
		t.Fatalf("GetStaticLongField=%#x, want %#x", got, uint64(1<<40))
	}
	call(160, "JNIEnv.SetStaticLongField", env, classRef, staticLongID, uint64(longValue))
	if got := staticFields.fields["Lfixture/NativeBridge;.staticTicks"]; got != longValue {
		t.Fatalf("SetStaticLongField stored %T %#v, want int64(%d)", got, got, longValue)
	}
	if got := call(151, "JNIEnv.GetStaticLongField", env, classRef, staticLongID); got != uint64(longValue) {
		t.Fatalf("GetStaticLongField after set=%#x, want %#x", got, uint64(longValue))
	}
	staticPeerRef, err := runtime.NewObjectRef(peer, "fixture/Payload")
	if err != nil {
		t.Fatal(err)
	}
	staticFieldRef := call(145, "JNIEnv.GetStaticObjectField", env, classRef, staticObjectID)
	if staticFieldRef == 0 || call(24, "JNIEnv.IsSameObject", env, staticFieldRef, staticPeerRef) != 1 {
		t.Fatalf("GetStaticObjectField did not preserve identity: ref=%#x", staticFieldRef)
	}
	staticReplacement := &nativeObjectFixture{value: 92}
	staticReplacementRef, err := runtime.NewObjectRef(staticReplacement, "fixture/Payload")
	if err != nil {
		t.Fatal(err)
	}
	call(154, "JNIEnv.SetStaticObjectField", env, classRef, staticObjectID, staticReplacementRef)
	if got := staticFields.fields["Lfixture/NativeBridge;.staticPayload"]; got != staticReplacement {
		t.Fatalf("SetStaticObjectField stored %T %#v, want replacement identity %p", got, got, staticReplacement)
	}
	staticFieldRef = call(145, "JNIEnv.GetStaticObjectField", env, classRef, staticObjectID)
	if staticFieldRef == 0 || call(24, "JNIEnv.IsSameObject", env, staticFieldRef, staticReplacementRef) != 1 {
		t.Fatalf("GetStaticObjectField after set did not preserve identity: ref=%#x", staticFieldRef)
	}
	call(154, "JNIEnv.SetStaticObjectField", env, classRef, staticObjectID, 0)
	if got := call(145, "JNIEnv.GetStaticObjectField", env, classRef, staticObjectID); got != 0 {
		t.Fatalf("null SetStaticObjectField left a live value %#x", got)
	}
	staticArrayRef := call(145, "JNIEnv.GetStaticObjectField", env, classRef, staticArrayID)
	if staticArrayRef == 0 || call(171, "JNIEnv.GetArrayLength", env, staticArrayRef) != 2 {
		t.Fatalf("GetStaticObjectField/GetArrayLength did not expose DEX array: ref=%#x", staticArrayRef)
	}
	staticArrayElementRef := call(173, "JNIEnv.GetObjectArrayElement", env, staticArrayRef, 0)
	if staticArrayElementRef == 0 || call(24, "JNIEnv.IsSameObject", env, staticArrayElementRef, staticPeerRef) != 1 {
		t.Fatalf("static GetObjectArrayElement did not preserve element identity: ref=%#x", staticArrayElementRef)
	}
	call(174, "JNIEnv.SetObjectArrayElement", env, staticArrayRef, 1, staticPeerRef)
	if got := staticArray.values[1]; got != peer {
		t.Fatalf("static SetObjectArrayElement stored %T %#v, want payload identity %p", got, got, peer)
	}
	if _, err := runtime.Call(runtime.stub("JNIEnv.GetIntField"), []uint64{env, objectRef, staticIntID}, nil); err == nil {
		t.Fatal("GetIntField accepted a static field ID")
	}
	if _, err := runtime.Call(runtime.stub("JNIEnv.GetStaticIntField"), []uint64{env, classRef, fieldID}, nil); err == nil {
		t.Fatal("GetStaticIntField accepted an instance field ID")
	}
	if _, err := runtime.Call(runtime.stub("JNIEnv.GetIntField"), []uint64{env, objectRef, otherID}, nil); err == nil {
		t.Fatal("GetIntField accepted a non-int field ID")
	}
	if _, err := runtime.Call(runtime.stub("JNIEnv.GetLongField"), []uint64{env, objectRef, fieldID}, nil); err == nil {
		t.Fatal("GetLongField accepted a non-long field ID")
	}
}

func TestGuestJNIStaticInitializationFailureBecomesPendingJavaException(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	const (
		className = "fixture/FailedStatic"
		fieldID   = uint64(0x5151)
	)
	exceptionObject := &struct{ marker string }{marker: "original throwable"}
	fixture := &nativeFailingStaticFieldFixture{
		nativeStaticFieldFixture: nativeStaticFieldFixture{fields: map[string]any{className + ".value": int32(17)}},
		err:                      &nativeJNIExceptionFixture{class: "java/lang/ExceptionInInitializerError", message: "bad <clinit>", object: exceptionObject},
	}
	runtime.SetStaticFieldAccess(fixture)
	classRef := runtime.EnsureClassRef(className)
	runtime.jniFieldIDs[fieldID] = jniFieldID{class: className, name: "value", signature: "I", static: true}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2] = runtime.JNIEnvHandle(), classRef, fieldID
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetStaticIntField"); err != nil {
		t.Fatalf("GetStaticIntField returned a host error instead of pending JNI state: %v", err)
	}
	if runtime.cpu.X[0] != 0 {
		t.Fatalf("failed static access returned %#x, want the JNI zero value", runtime.cpu.X[0])
	}
	class, message, pending := runtime.PendingException()
	if !pending || class != "java/lang/ExceptionInInitializerError" || message != "bad <clinit>" {
		t.Fatalf("pending=(%q,%q,%t), want ExceptionInInitializerError", class, message, pending)
	}
	if runtime.PendingExceptionObject() != exceptionObject {
		t.Fatal("the JNI pending exception lost the original throwable object")
	}
	if fixture.reads != 0 {
		t.Fatalf("failed initialization still read the field value %d times", fixture.reads)
	}
	runtime.cpu.X[0] = runtime.JNIEnvHandle()
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ExceptionCheck"); err != nil || runtime.cpu.X[0] != 1 {
		t.Fatalf("ExceptionCheck=(%d,%v), want pending", runtime.cpu.X[0], err)
	}
	runtime.cpu.X[0] = runtime.JNIEnvHandle()
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ExceptionClear"); err != nil {
		t.Fatal(err)
	}
	if _, _, pending := runtime.PendingException(); pending {
		t.Fatal("ExceptionClear did not clear the initializer failure")
	}
}

func TestGuestJNIPrimitiveFieldConversionsAndSlots(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	table, err := runtime.memory.ReadUint(runtime.JNIEnvHandle(), 8)
	if err != nil {
		t.Fatal(err)
	}
	allocCString := func(value string) uint64 {
		t.Helper()
		data := append([]byte(value), 0)
		pointer, allocErr := runtime.allocate(uint64(len(data)))
		if allocErr != nil {
			t.Fatal(allocErr)
		}
		if writeErr := runtime.memory.Write(pointer, data); writeErr != nil {
			t.Fatal(writeErr)
		}
		return pointer
	}
	call := func(slot int, args ...uint64) uint64 {
		t.Helper()
		function, readErr := runtime.memory.ReadUint(table+uint64(slot*8), 8)
		if readErr != nil || function == 0 {
			t.Fatalf("JNIEnv slot %d is missing: function=%#x error=%v", slot, function, readErr)
		}
		value, callErr := runtime.Call(function, args, nil)
		if callErr != nil {
			t.Fatalf("JNIEnv slot %d: %v", slot, callErr)
		}
		return value
	}
	classRef := runtime.EnsureClassRef("fixture/PrimitiveFields")
	env := runtime.JNIEnvHandle()
	type primitiveCase struct {
		signature string
		getSlot   int
		setSlot   int
		staticGet int
		staticSet int
		initial   any
		setInt    uint64
		setFloat  float32
		setDouble float64
		want      any
	}
	cases := []primitiveCase{
		{signature: "Z", getSlot: 96, setSlot: 105, staticGet: 146, staticSet: 155, initial: int32(2), setInt: 0xff, want: int32(1)},
		{signature: "B", getSlot: 97, setSlot: 106, staticGet: 147, staticSet: 156, initial: int32(0x180), setInt: 0x1ff, want: int32(-1)},
		{signature: "C", getSlot: 98, setSlot: 107, staticGet: 148, staticSet: 157, initial: int32(0x10041), setInt: 0x12345, want: int32(0x2345)},
		{signature: "S", getSlot: 99, setSlot: 108, staticGet: 149, staticSet: 158, initial: int32(0x18001), setInt: 0x18001, want: int32(-32767)},
		{signature: "F", getSlot: 102, setSlot: 111, staticGet: 152, staticSet: 161, initial: float32(1.25), setFloat: -0.75, want: float32(-0.75)},
		{signature: "D", getSlot: 103, setSlot: 112, staticGet: 153, staticSet: 162, initial: float64(-3.5), setDouble: 123.125, want: float64(123.125)},
	}
	objectFields := &nativeObjectFixture{fields: map[string]any{}}
	staticFields := &nativeStaticFieldFixture{fields: map[string]any{}}
	runtime.SetStaticFieldAccess(staticFields)
	objectRef, err := runtime.NewObjectRef(objectFields, "fixture/PrimitiveFields")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.signature, func(t *testing.T) {
			name := "instance" + tc.signature
			staticName := "static" + tc.signature
			fieldID := call(94, env, classRef, allocCString(name), allocCString(tc.signature))
			staticID := call(144, env, classRef, allocCString(staticName), allocCString(tc.signature))
			if fieldID == 0 || staticID == 0 || fieldID == staticID {
				t.Fatalf("field IDs invalid or aliased: instance=%#x static=%#x", fieldID, staticID)
			}
			objectFields.fields["Lfixture/PrimitiveFields;."+name] = tc.initial
			staticFields.fields["Lfixture/PrimitiveFields;."+staticName] = tc.initial
			if tc.signature == "F" || tc.signature == "D" {
				checkFloat := func(slot int, receiver, id uint64, want any) {
					t.Helper()
					call(slot, env, receiver, id)
					if tc.signature == "F" {
						got := math.Float32frombits(binary.LittleEndian.Uint32(runtime.cpu.V[0][:4]))
						if got != want.(float32) {
							t.Fatalf("Get*FloatField=%v, want %v", got, want)
						}
					} else {
						got := math.Float64frombits(binary.LittleEndian.Uint64(runtime.cpu.V[0][:8]))
						if got != want.(float64) {
							t.Fatalf("Get*DoubleField=%v, want %v", got, want)
						}
					}
				}
				checkFloat(tc.getSlot, objectRef, fieldID, tc.initial)
				checkFloat(tc.staticGet, classRef, staticID, tc.initial)
				if tc.signature == "F" {
					function, readErr := runtime.memory.ReadUint(table+uint64(tc.setSlot*8), 8)
					if readErr != nil {
						t.Fatal(readErr)
					}
					if _, callErr := runtime.Call(function, []uint64{env, objectRef, fieldID}, []float32{tc.setFloat}); callErr != nil {
						t.Fatalf("SetFloatField: %v", callErr)
					}
					function, readErr = runtime.memory.ReadUint(table+uint64(tc.staticSet*8), 8)
					if readErr != nil {
						t.Fatal(readErr)
					}
					if _, callErr := runtime.Call(function, []uint64{env, classRef, staticID}, []float32{tc.setFloat}); callErr != nil {
						t.Fatalf("SetStaticFloatField: %v", callErr)
					}
					if objectFields.fields["Lfixture/PrimitiveFields;."+name] != tc.setFloat || staticFields.fields["Lfixture/PrimitiveFields;."+staticName] != tc.setFloat {
						t.Fatal("float setter did not store the IEEE-754 value")
					}
					checkFloat(tc.getSlot, objectRef, fieldID, tc.want)
					checkFloat(tc.staticGet, classRef, staticID, tc.want)
				} else {
					for _, target := range []struct {
						slot  int
						ref   uint64
						id    uint64
						name  string
						field string
					}{
						{slot: tc.setSlot, ref: objectRef, id: fieldID, name: name, field: "JNIEnv.SetDoubleField"},
						{slot: tc.staticSet, ref: classRef, id: staticID, name: staticName, field: "JNIEnv.SetStaticDoubleField"},
					} {
						function, readErr := runtime.memory.ReadUint(table+uint64(target.slot*8), 8)
						if readErr != nil {
							t.Fatal(readErr)
						}
						if function != runtime.stub(target.field) {
							t.Fatalf("JNIEnv slot %d points to %s at %#x, want %#x", target.slot, target.field, function, runtime.stub(target.field))
						}
						// The double value is passed in d0; invoking the installed import preserves the AArch64 ABI register.
						runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] = env, target.ref, target.id, 0
						binary.LittleEndian.PutUint64(runtime.cpu.V[0][:8], math.Float64bits(tc.setDouble))
						if callImport := runtime.cpu.Imports[function]; callImport == nil {
							t.Fatalf("JNIEnv slot %d has no import handler", target.slot)
						} else if callErr := callImport(runtime.cpu); callErr != nil {
							t.Fatalf("SetDoubleField: %v", callErr)
						}
						fields := objectFields.fields
						if target.ref == classRef {
							fields = staticFields.fields
						}
						if got := fields["Lfixture/PrimitiveFields;."+target.name]; got != tc.setDouble {
							t.Fatalf("%s stored %T %v", target.field, got, got)
						}
					}
					checkFloat(tc.getSlot, objectRef, fieldID, tc.want)
					checkFloat(tc.staticGet, classRef, staticID, tc.want)
				}
				return
			}
			staticGot := call(tc.staticGet, env, classRef, staticID)
			if tc.signature == "Z" {
				if call(tc.getSlot, env, objectRef, fieldID) != 1 || staticGot != 1 {
					t.Fatalf("boolean reads must canonicalize nonzero to JNI_TRUE: instance=%d static=%d", call(tc.getSlot, env, objectRef, fieldID), staticGot)
				}
			} else {
				wantInitial := int32(0)
				switch tc.signature {
				case "B":
					wantInitial = -128
				case "C":
					wantInitial = 65
				case "S":
					wantInitial = -32767
				}
				if got := int32(uint32(call(tc.getSlot, env, objectRef, fieldID))); got != wantInitial {
					t.Fatalf("Get%sField=%d, want %d", tc.signature, got, wantInitial)
				}
				if got := int32(uint32(staticGot)); got != wantInitial {
					t.Fatalf("GetStatic%sField=%d, want %d", tc.signature, got, wantInitial)
				}
			}
			call(tc.setSlot, env, objectRef, fieldID, tc.setInt)
			call(tc.staticSet, env, classRef, staticID, tc.setInt)
			if objectFields.fields["Lfixture/PrimitiveFields;."+name] != tc.want || staticFields.fields["Lfixture/PrimitiveFields;."+staticName] != tc.want {
				t.Fatalf("narrow setter values: instance=%#v static=%#v want=%#v", objectFields.fields["Lfixture/PrimitiveFields;."+name], staticFields.fields["Lfixture/PrimitiveFields;."+staticName], tc.want)
			}
			if got := int32(uint32(call(tc.getSlot, env, objectRef, fieldID))); got != tc.want.(int32) {
				t.Fatalf("Get%sField after set=%d, want %d", tc.signature, got, tc.want)
			}
			if got := int32(uint32(call(tc.staticGet, env, classRef, staticID))); got != tc.want.(int32) {
				t.Fatalf("GetStatic%sField after set=%d, want %d", tc.signature, got, tc.want)
			}
		})
	}
}

func TestGuestJNIIntArrayElementsRegionsAndCritical(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	table, err := runtime.memory.ReadUint(runtime.JNIEnvHandle(), 8)
	if err != nil {
		t.Fatal(err)
	}
	call := func(slot int, args ...uint64) uint64 {
		t.Helper()
		function, readErr := runtime.memory.ReadUint(table+uint64(slot*8), 8)
		if readErr != nil || function == 0 {
			t.Fatalf("JNIEnv slot %d missing: function=%#x error=%v", slot, function, readErr)
		}
		value, callErr := runtime.Call(function, args, nil)
		if callErr != nil {
			t.Fatalf("JNIEnv slot %d: %v", slot, callErr)
		}
		return value
	}
	env := runtime.JNIEnvHandle()
	array := call(179, env, 3)
	if err := runtime.SetIntArray(array, []int32{1, -2, 3}); err != nil {
		t.Fatal(err)
	}
	if got := call(171, env, array); got != 3 {
		t.Fatalf("GetArrayLength(int[])=%d, want 3", got)
	}
	copyFlag, err := runtime.allocate(1)
	if err != nil {
		t.Fatal(err)
	}
	ptr := call(187, env, array, copyFlag)
	if ptr == 0 {
		t.Fatal("GetIntArrayElements returned a null pointer")
	}
	if got, err := runtime.memory.ReadUint(copyFlag, 1); err != nil || got != 1 {
		t.Fatalf("GetIntArrayElements isCopy=%d, error=%v, want 1", got, err)
	}
	if got, err := runtime.memory.ReadUint(ptr+4, 4); err != nil || int32(uint32(got)) != -2 {
		t.Fatalf("int[] pinned data[1]=%d, error=%v, want -2", int32(uint32(got)), err)
	}
	if err := runtime.memory.WriteUint(ptr+4, 4, 17); err != nil {
		t.Fatal(err)
	}
	call(195, env, array, ptr, 0)
	if got := runtime.IntArray(array)[1]; got != 17 {
		t.Fatalf("ReleaseIntArrayElements did not commit: %d", got)
	}
	region, err := runtime.allocate(8)
	if err != nil {
		t.Fatal(err)
	}
	call(203, env, array, 0, 2, region)
	first, err := runtime.memory.ReadUint(region, 4)
	if err != nil || int32(uint32(first)) != 1 {
		t.Fatalf("GetIntArrayRegion[0]=%d error=%v", int32(uint32(first)), err)
	}
	second, err := runtime.memory.ReadUint(region+4, 4)
	if err != nil || int32(uint32(second)) != 17 {
		t.Fatalf("GetIntArrayRegion[1]=%d error=%v", int32(uint32(second)), err)
	}
	if err := runtime.memory.WriteUint(region, 4, 21); err != nil {
		t.Fatal(err)
	}
	if err := runtime.memory.WriteUint(region+4, 4, 22); err != nil {
		t.Fatal(err)
	}
	call(211, env, array, 1, 2, region)
	if got := runtime.IntArray(array); !reflect.DeepEqual(got, []int32{1, 21, 22}) {
		t.Fatalf("SetIntArrayRegion=%v, want [1 21 22]", got)
	}
	ptr = call(187, env, array, copyFlag)
	if err := runtime.memory.WriteUint(ptr+4, 4, 99); err != nil {
		t.Fatal(err)
	}
	call(195, env, array, ptr, 2) // JNI_ABORT discards the copied changes.
	if got := runtime.IntArray(array); !reflect.DeepEqual(got, []int32{1, 21, 22}) {
		t.Fatalf("JNI_ABORT changed int[]: %v", got)
	}
	ptr = call(187, env, array, copyFlag)
	if err := runtime.memory.WriteUint(ptr+4, 4, 23); err != nil {
		t.Fatal(err)
	}
	call(195, env, array, ptr, 1) // JNI_COMMIT copies changes and leaves the buffer usable.
	if got := runtime.IntArray(array); got[1] != 23 {
		t.Fatalf("JNI_COMMIT did not copy back: %v", got)
	}
	call(195, env, array, ptr, 0) // The matching release completes the pinned-buffer lifetime.
	critical := call(222, env, array, copyFlag)
	if critical == 0 {
		t.Fatal("GetPrimitiveArrayCritical(int[]) returned null")
	}
	if err := runtime.memory.WriteUint(critical, 4, 31); err != nil {
		t.Fatal(err)
	}
	call(223, env, array, critical, 0)
	if got := runtime.IntArray(array)[0]; got != 31 {
		t.Fatalf("ReleasePrimitiveArrayCritical did not commit: %v", runtime.IntArray(array))
	}
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetIntArrayRegion"); err == nil {
		t.Fatal("GetIntArrayRegion accepted an out-of-range region")
	}
	byteArray, err := runtime.NewByteArray([]byte{1})
	if err != nil {
		t.Fatal(err)
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = env, byteArray
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetIntArrayElements"); err == nil {
		t.Fatal("GetIntArrayElements accepted byte[]")
	}
}

func TestGuestJNILongArrayElementsRegionsAndCritical(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	table, err := runtime.memory.ReadUint(runtime.JNIEnvHandle(), 8)
	if err != nil {
		t.Fatal(err)
	}
	call := func(slot int, args ...uint64) uint64 {
		t.Helper()
		function, readErr := runtime.memory.ReadUint(table+uint64(slot*8), 8)
		if readErr != nil || function == 0 {
			t.Fatalf("JNIEnv slot %d missing: function=%#x error=%v", slot, function, readErr)
		}
		value, callErr := runtime.Call(function, args, nil)
		if callErr != nil {
			t.Fatalf("JNIEnv slot %d: %v", slot, callErr)
		}
		return value
	}
	env := runtime.JNIEnvHandle()
	array := call(180, env, 3)
	runtime.cpu.X[0], runtime.cpu.X[1] = env, uint64(uint32(0xffffffff))
	if err := runtime.callImport(runtime.cpu, "JNIEnv.NewLongArray"); err == nil {
		t.Fatal("NewLongArray accepted a negative jint length")
	}
	initial := []int64{1, 1<<40 + 5, -2}
	if err := runtime.SetLongArray(array, initial); err != nil {
		t.Fatal(err)
	}
	if got := call(171, env, array); got != uint64(len(initial)) {
		t.Fatalf("GetArrayLength(long[])=%d, want %d", got, len(initial))
	}
	copyFlag, err := runtime.allocate(1)
	if err != nil {
		t.Fatal(err)
	}
	ptr := call(188, env, array, copyFlag)
	if ptr == 0 {
		t.Fatal("GetLongArrayElements returned a null pointer")
	}
	if got, err := runtime.memory.ReadUint(ptr+8, 8); err != nil || int64(got) != initial[1] {
		t.Fatalf("long[] pinned data[1]=%d error=%v, want %d", int64(got), err, initial[1])
	}
	if err := runtime.memory.WriteUint(ptr, 8, 77); err != nil {
		t.Fatal(err)
	}
	call(196, env, array, ptr, 2)
	if got := runtime.LongArray(array)[0]; got != initial[0] {
		t.Fatalf("JNI_ABORT changed long[]: got %d, want %d", got, initial[0])
	}
	ptr = call(188, env, array, copyFlag)
	updated := int64(1<<44 + 9)
	if err := runtime.memory.WriteUint(ptr+8, 8, uint64(updated)); err != nil {
		t.Fatal(err)
	}
	call(196, env, array, ptr, 1)
	if got := runtime.LongArray(array)[1]; got != updated {
		t.Fatalf("ReleaseLongArrayElements/JNI_COMMIT=%d, want %d", got, updated)
	}
	call(196, env, array, ptr, 0)
	region, err := runtime.allocate(16)
	if err != nil {
		t.Fatal(err)
	}
	call(204, env, array, 0, 2, region)
	first, err := runtime.memory.ReadUint(region, 8)
	if err != nil || int64(first) != initial[0] {
		t.Fatalf("GetLongArrayRegion[0]=%d error=%v", int64(first), err)
	}
	second, err := runtime.memory.ReadUint(region+8, 8)
	if err != nil || int64(second) != updated {
		t.Fatalf("GetLongArrayRegion[1]=%d error=%v, want %d", int64(second), err, updated)
	}
	regionValue := int64(-1 << 50)
	if err := runtime.memory.WriteUint(region, 8, uint64(regionValue)); err != nil {
		t.Fatal(err)
	}
	call(212, env, array, 2, 1, region)
	if got := runtime.LongArray(array)[2]; got != regionValue {
		t.Fatalf("SetLongArrayRegion[2]=%d, want %d", got, regionValue)
	}
	critical := call(222, env, array, copyFlag)
	if critical == 0 {
		t.Fatal("GetPrimitiveArrayCritical(long[]) returned a null pointer")
	}
	criticalValue := int64(1<<48 + 17)
	if err := runtime.memory.WriteUint(critical, 8, uint64(criticalValue)); err != nil {
		t.Fatal(err)
	}
	call(223, env, array, critical, 0)
	if got := runtime.LongArray(array)[0]; got != criticalValue {
		t.Fatalf("ReleasePrimitiveArrayCritical(long[])=%d, want %d", got, criticalValue)
	}
	local, err := runtime.NewLocalRef(array)
	if err != nil {
		t.Fatal(err)
	}
	global, err := runtime.NewGlobalRef(local)
	if err != nil {
		t.Fatal(err)
	}
	runtime.DeleteLocalRef(local)
	if got := call(171, env, global); got != uint64(len(initial)) {
		t.Fatalf("global long[] length=%d, want %d", got, len(initial))
	}
	runtime.DeleteGlobalRef(global)
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3], runtime.cpu.X[4] = env, array, 2, 2, region
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetLongArrayRegion"); err == nil {
		t.Fatal("GetLongArrayRegion accepted an out-of-range region")
	}
	byteArray, err := runtime.NewByteArray([]byte{1})
	if err != nil {
		t.Fatal(err)
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = env, byteArray
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetLongArrayElements"); err == nil {
		t.Fatal("GetLongArrayElements accepted byte[]")
	}
}

func TestGuestJNIBooleanArrayElementsRegionsAndCritical(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	table, err := runtime.memory.ReadUint(runtime.JNIEnvHandle(), 8)
	if err != nil {
		t.Fatal(err)
	}
	call := func(slot int, args ...uint64) uint64 {
		t.Helper()
		function, readErr := runtime.memory.ReadUint(table+uint64(slot*8), 8)
		if readErr != nil || function == 0 {
			t.Fatalf("JNIEnv slot %d missing: function=%#x error=%v", slot, function, readErr)
		}
		value, callErr := runtime.Call(function, args, nil)
		if callErr != nil {
			t.Fatalf("JNIEnv slot %d: %v", slot, callErr)
		}
		return value
	}
	env := runtime.JNIEnvHandle()
	array := call(175, env, 3)
	if err := runtime.SetBooleanArray(array, []byte{0, 7, 0}); err != nil {
		t.Fatal(err)
	}
	if got := runtime.BooleanArray(array); !reflect.DeepEqual(got, []byte{0, 1, 0}) {
		t.Fatalf("New/SetBooleanArray did not normalize to JNI_FALSE/TRUE: %v", got)
	}
	if got := call(171, env, array); got != 3 {
		t.Fatalf("GetArrayLength(boolean[])=%d, want 3", got)
	}
	copyFlag, err := runtime.allocate(1)
	if err != nil {
		t.Fatal(err)
	}
	ptr := call(183, env, array, copyFlag)
	if ptr == 0 {
		t.Fatal("GetBooleanArrayElements returned a null pointer")
	}
	if got, err := runtime.memory.ReadUint(ptr+1, 1); err != nil || got != 1 {
		t.Fatalf("boolean[] pinned data[1]=%d error=%v, want JNI_TRUE", got, err)
	}
	if err := runtime.memory.WriteUint(ptr, 1, 0); err != nil {
		t.Fatal(err)
	}
	call(191, env, array, ptr, 2)
	if got := runtime.BooleanArray(array); !reflect.DeepEqual(got, []byte{0, 1, 0}) {
		t.Fatalf("JNI_ABORT changed boolean[]: %v", got)
	}
	ptr = call(183, env, array, copyFlag)
	if err := runtime.memory.WriteUint(ptr, 1, 0xff); err != nil {
		t.Fatal(err)
	}
	call(191, env, array, ptr, 1)
	if got := runtime.BooleanArray(array); !reflect.DeepEqual(got, []byte{1, 1, 0}) {
		t.Fatalf("JNI_COMMIT did not normalize/copy boolean[]: %v", got)
	}
	call(191, env, array, ptr, 0)
	region, err := runtime.allocate(2)
	if err != nil {
		t.Fatal(err)
	}
	call(199, env, array, 0, 2, region)
	first, err := runtime.memory.ReadUint(region, 1)
	second, secondErr := runtime.memory.ReadUint(region+1, 1)
	if err != nil || secondErr != nil || first != 1 || second != 1 {
		t.Fatalf("GetBooleanArrayRegion=[%d,%d], errors=%v/%v", first, second, err, secondErr)
	}
	if err := runtime.memory.WriteUint(region, 1, 0xff); err != nil {
		t.Fatal(err)
	}
	if err := runtime.memory.WriteUint(region+1, 1, 0); err != nil {
		t.Fatal(err)
	}
	call(207, env, array, 1, 2, region)
	if got := runtime.BooleanArray(array); !reflect.DeepEqual(got, []byte{1, 1, 0}) {
		t.Fatalf("SetBooleanArrayRegion did not normalize values: %v", got)
	}
	critical := call(222, env, array, copyFlag)
	if err := runtime.memory.WriteUint(critical+2, 1, 0xff); err != nil {
		t.Fatal(err)
	}
	call(223, env, array, critical, 0)
	if got := runtime.BooleanArray(array); !reflect.DeepEqual(got, []byte{1, 1, 1}) {
		t.Fatalf("ReleasePrimitiveArrayCritical(boolean[])=%v", got)
	}
	local, err := runtime.NewLocalRef(array)
	if err != nil {
		t.Fatal(err)
	}
	global, err := runtime.NewGlobalRef(local)
	if err != nil {
		t.Fatal(err)
	}
	runtime.DeleteLocalRef(local)
	if got := call(171, env, global); got != 3 {
		t.Fatalf("global boolean[] length=%d, want 3", got)
	}
	runtime.DeleteGlobalRef(global)
	byteArray, err := runtime.NewByteArray([]byte{1})
	if err != nil {
		t.Fatal(err)
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = env, byteArray
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetBooleanArrayElements"); err == nil {
		t.Fatal("GetBooleanArrayElements accepted byte[]")
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = env, array
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetByteArrayElements"); err == nil {
		t.Fatal("GetByteArrayElements accepted boolean[]")
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = env, uint64(uint32(0xffffffff))
	if err := runtime.callImport(runtime.cpu, "JNIEnv.NewBooleanArray"); err == nil {
		t.Fatal("NewBooleanArray accepted a negative jint length")
	}
}

func TestGuestJNICharShortArrayElementsRegionsAndCritical(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	table, err := runtime.memory.ReadUint(runtime.JNIEnvHandle(), 8)
	if err != nil {
		t.Fatal(err)
	}
	call := func(slot int, args ...uint64) uint64 {
		t.Helper()
		function, readErr := runtime.memory.ReadUint(table+uint64(slot*8), 8)
		if readErr != nil || function == 0 {
			t.Fatalf("JNIEnv slot %d missing: function=%#x error=%v", slot, function, readErr)
		}
		value, callErr := runtime.Call(function, args, nil)
		if callErr != nil {
			t.Fatalf("JNIEnv slot %d: %v", slot, callErr)
		}
		return value
	}
	env := runtime.JNIEnvHandle()
	rawShort := func(value int16) uint64 { return uint64(uint16(value)) }
	chars := call(177, env, 4)
	shorts := call(178, env, 4)
	if err := runtime.SetCharArray(chars, []uint16{1, 65530, 3, 4}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.SetShortArray(shorts, []int16{-3, 32760, -32760, 4}); err != nil {
		t.Fatal(err)
	}
	if got := call(171, env, chars); got != 4 {
		t.Fatalf("GetArrayLength(char[])=%d, want 4", got)
	}
	if got := call(171, env, shorts); got != 4 {
		t.Fatalf("GetArrayLength(short[])=%d, want 4", got)
	}
	copyFlag, err := runtime.allocate(1)
	if err != nil {
		t.Fatal(err)
	}
	ptr := call(185, env, chars, copyFlag)
	if got, err := runtime.memory.ReadUint(ptr+2, 2); err != nil || got != 65530 {
		t.Fatalf("char[] pinned high-bit element=%d error=%v, want 65530", got, err)
	}
	if err := runtime.memory.WriteUint(ptr, 2, 999); err != nil {
		t.Fatal(err)
	}
	call(193, env, chars, ptr, 2) // JNI_ABORT leaves the host char[] untouched.
	if got := runtime.CharArray(chars)[0]; got != 1 {
		t.Fatalf("JNI_ABORT changed char[] element to %d", got)
	}
	ptr = call(185, env, chars, copyFlag)
	if err := runtime.memory.WriteUint(ptr+4, 2, 7); err != nil {
		t.Fatal(err)
	}
	call(193, env, chars, ptr, 1) // JNI_COMMIT copies but keeps the elements buffer active.
	if got := runtime.CharArray(chars)[2]; got != 7 {
		t.Fatalf("JNI_COMMIT char[] element=%d, want 7", got)
	}
	call(193, env, chars, ptr, 0)
	ptr = call(186, env, shorts, copyFlag)
	if got, err := runtime.memory.ReadUint(ptr+4, 2); err != nil || int16(got) != -32760 {
		t.Fatalf("short[] pinned signed element=%d error=%v, want -32760", int16(got), err)
	}
	if err := runtime.memory.WriteUint(ptr, 2, 123); err != nil {
		t.Fatal(err)
	}
	call(194, env, shorts, ptr, 2)
	if got := runtime.ShortArray(shorts)[0]; got != -3 {
		t.Fatalf("JNI_ABORT changed short[] element to %d", got)
	}
	ptr = call(186, env, shorts, copyFlag)
	if err := runtime.memory.WriteUint(ptr+2, 2, rawShort(-32123)); err != nil {
		t.Fatal(err)
	}
	call(194, env, shorts, ptr, 1)
	if got := runtime.ShortArray(shorts)[1]; got != -32123 {
		t.Fatalf("JNI_COMMIT short[] element=%d, want -32123", got)
	}
	call(194, env, shorts, ptr, 0)

	region, err := runtime.allocate(8)
	if err != nil {
		t.Fatal(err)
	}
	call(201, env, chars, 1, 2, region)
	if got, err := runtime.memory.ReadUint(region, 2); err != nil || got != 65530 {
		t.Fatalf("GetCharArrayRegion[0]=%d error=%v, want 65530", got, err)
	}
	if err := runtime.memory.WriteUint(region, 2, 50000); err != nil {
		t.Fatal(err)
	}
	call(209, env, chars, 0, 1, region)
	if got := runtime.CharArray(chars)[0]; got != 50000 {
		t.Fatalf("SetCharArrayRegion[0]=%d, want 50000", got)
	}
	call(202, env, shorts, 0, 2, region)
	if got, err := runtime.memory.ReadUint(region, 2); err != nil || int16(got) != -3 {
		t.Fatalf("GetShortArrayRegion[0]=%d error=%v, want -3", int16(got), err)
	}
	if err := runtime.memory.WriteUint(region, 2, rawShort(-30000)); err != nil {
		t.Fatal(err)
	}
	call(210, env, shorts, 3, 1, region)
	if got := runtime.ShortArray(shorts)[3]; got != -30000 {
		t.Fatalf("SetShortArrayRegion[3]=%d, want -30000", got)
	}

	critical := call(222, env, chars, copyFlag)
	if err := runtime.memory.WriteUint(critical+2, 2, 42); err != nil {
		t.Fatal(err)
	}
	call(223, env, chars, critical, 0)
	if got := runtime.CharArray(chars)[1]; got != 42 {
		t.Fatalf("ReleasePrimitiveArrayCritical(char[])=%d, want 42", got)
	}
	critical = call(222, env, shorts, copyFlag)
	if err := runtime.memory.WriteUint(critical+6, 2, rawShort(-77)); err != nil {
		t.Fatal(err)
	}
	call(223, env, shorts, critical, 0)
	if got := runtime.ShortArray(shorts)[3]; got != -77 {
		t.Fatalf("ReleasePrimitiveArrayCritical(short[])=%d, want -77", got)
	}

	local, err := runtime.NewLocalRef(chars)
	if err != nil {
		t.Fatal(err)
	}
	global, err := runtime.NewGlobalRef(local)
	if err != nil {
		t.Fatal(err)
	}
	runtime.DeleteLocalRef(local)
	if got := call(171, env, global); got != 4 {
		t.Fatalf("global char[] length=%d, want 4", got)
	}
	if class, classErr := runtime.GetObjectClass(global); classErr != nil || class != runtime.ClassRef("[C") {
		t.Fatalf("global char[] class handle=%#x want %#x error=%v", class, runtime.ClassRef("[C"), classErr)
	}
	runtime.DeleteGlobalRef(global)
	shortLocal, err := runtime.NewLocalRef(shorts)
	if err != nil {
		t.Fatal(err)
	}
	shortGlobal, err := runtime.NewGlobalRef(shortLocal)
	if err != nil {
		t.Fatal(err)
	}
	runtime.DeleteLocalRef(shortLocal)
	if got := call(171, env, shortGlobal); got != 4 {
		t.Fatalf("global short[] length=%d, want 4", got)
	}
	if class, classErr := runtime.GetObjectClass(shortGlobal); classErr != nil || class != runtime.ClassRef("[S") {
		t.Fatalf("global short[] class handle=%#x want %#x error=%v", class, runtime.ClassRef("[S"), classErr)
	}
	runtime.DeleteGlobalRef(shortGlobal)

	runtime.cpu.X[0], runtime.cpu.X[1] = env, uint64(uint32(0xffffffff))
	if err := runtime.callImport(runtime.cpu, "JNIEnv.NewCharArray"); err == nil {
		t.Fatal("NewCharArray accepted a negative jint length")
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = env, uint64(uint32(0xffffffff))
	if err := runtime.callImport(runtime.cpu, "JNIEnv.NewShortArray"); err == nil {
		t.Fatal("NewShortArray accepted a negative jint length")
	}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3], runtime.cpu.X[4] = env, chars, 3, 2, region
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetCharArrayRegion"); err == nil {
		t.Fatal("GetCharArrayRegion accepted an out-of-range region")
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = env, shorts
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetCharArrayElements"); err == nil {
		t.Fatal("GetCharArrayElements accepted short[]")
	}
}

func TestGuestJNIDoubleArrayElementsRegionsCriticalAndReferences(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	table, err := runtime.memory.ReadUint(runtime.JNIEnvHandle(), 8)
	if err != nil {
		t.Fatal(err)
	}
	call := func(slot int, args ...uint64) uint64 {
		t.Helper()
		function, readErr := runtime.memory.ReadUint(table+uint64(slot*8), 8)
		if readErr != nil || function == 0 {
			t.Fatalf("JNIEnv slot %d missing: function=%#x error=%v", slot, function, readErr)
		}
		value, callErr := runtime.Call(function, args, nil)
		if callErr != nil {
			t.Fatalf("JNIEnv slot %d: %v", slot, callErr)
		}
		return value
	}
	env := runtime.JNIEnvHandle()
	array := call(182, env, 4)
	if err := runtime.SetDoubleArray(array, []float64{1.25, 4.0, -8.5, math.Inf(1)}); err != nil {
		t.Fatal(err)
	}
	if got := call(171, env, array); got != 4 {
		t.Fatalf("GetArrayLength(double[])=%d, want 4", got)
	}
	copyFlag, err := runtime.allocate(1)
	if err != nil {
		t.Fatal(err)
	}
	ptr := call(190, env, array, copyFlag)
	if got, err := runtime.memory.ReadUint(ptr+8, 8); err != nil || got != math.Float64bits(4.0) {
		t.Fatalf("double[] pinned element bits=%#x error=%v, want %#x", got, err, math.Float64bits(4.0))
	}
	if err := runtime.memory.WriteUint(ptr, 8, math.Float64bits(77.0)); err != nil {
		t.Fatal(err)
	}
	call(198, env, array, ptr, 2) // JNI_ABORT must discard edits.
	if got := runtime.DoubleArray(array)[0]; got != 1.25 {
		t.Fatalf("JNI_ABORT changed double[] element to %v", got)
	}
	ptr = call(190, env, array, copyFlag)
	if err := runtime.memory.WriteUint(ptr+8, 8, math.Float64bits(12.5)); err != nil {
		t.Fatal(err)
	}
	call(198, env, array, ptr, 1) // JNI_COMMIT copies but leaves the buffer active.
	if got := runtime.DoubleArray(array)[1]; got != 12.5 {
		t.Fatalf("JNI_COMMIT double[] element=%v, want 12.5", got)
	}
	call(198, env, array, ptr, 0)

	region, err := runtime.allocate(16)
	if err != nil {
		t.Fatal(err)
	}
	call(206, env, array, 1, 2, region)
	if got, err := runtime.memory.ReadUint(region, 8); err != nil || got != math.Float64bits(12.5) {
		t.Fatalf("GetDoubleArrayRegion bits=%#x error=%v", got, err)
	}
	if err := runtime.memory.WriteUint(region+8, 8, math.Float64bits(-19.75)); err != nil {
		t.Fatal(err)
	}
	call(214, env, array, 2, 1, region+8)
	if got := runtime.DoubleArray(array)[2]; got != -19.75 {
		t.Fatalf("SetDoubleArrayRegion value=%v, want -19.75", got)
	}

	critical := call(222, env, array, copyFlag)
	if err := runtime.memory.WriteUint(critical+24, 8, math.Float64bits(99.0)); err != nil {
		t.Fatal(err)
	}
	call(223, env, array, critical, 0)
	if got := runtime.DoubleArray(array)[3]; got != 99.0 {
		t.Fatalf("ReleasePrimitiveArrayCritical(double[])=%v, want 99", got)
	}

	local, err := runtime.NewLocalRef(array)
	if err != nil {
		t.Fatal(err)
	}
	global, err := runtime.NewGlobalRef(local)
	if err != nil {
		t.Fatal(err)
	}
	runtime.DeleteLocalRef(local)
	if got := call(171, env, global); got != 4 {
		t.Fatalf("global double[] length=%d, want 4", got)
	}
	if class, classErr := runtime.GetObjectClass(global); classErr != nil || class != runtime.ClassRef("[D") {
		t.Fatalf("global double[] class handle=%#x want %#x error=%v", class, runtime.ClassRef("[D"), classErr)
	}
	if err := runtime.SetDoubleArray(global, []float64{2, 3, 4, 5}); err != nil {
		t.Fatal(err)
	}
	if got := runtime.DoubleArray(array); !reflect.DeepEqual(got, []float64{2, 3, 4, 5}) {
		t.Fatalf("global alias update=%v, want [2 3 4 5]", got)
	}
	if got, err := runtime.memory.ReadUint(critical, 8); err != nil || got != math.Float64bits(2) {
		t.Fatalf("SetDoubleArray did not update the pinned buffer: bits=%#x error=%v", got, err)
	}
	runtime.DeleteGlobalRef(global)
	if got := runtime.DoubleArray(array); !reflect.DeepEqual(got, []float64{2, 3, 4, 5}) {
		t.Fatalf("DeleteGlobalRef removed its source array: %v", got)
	}

	runtime.cpu.X[0], runtime.cpu.X[1] = env, uint64(uint32(0xffffffff))
	if err := runtime.callImport(runtime.cpu, "JNIEnv.NewDoubleArray"); err == nil {
		t.Fatal("NewDoubleArray accepted a negative jint length")
	}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3], runtime.cpu.X[4] = env, array, 3, 2, region
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetDoubleArrayRegion"); err == nil {
		t.Fatal("GetDoubleArrayRegion accepted an out-of-range region")
	}

	shortArray, err := runtime.NewShortArray([]int16{7})
	if err != nil {
		t.Fatal(err)
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = env, shortArray
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetDoubleArrayElements"); err == nil {
		t.Fatal("GetDoubleArrayElements accepted short[]")
	}
	runtime.DeleteDoubleArray(array)
	if _, live := runtime.doubleArrays[array]; live {
		t.Fatalf("DeleteDoubleArray left handle %#x live", array)
	}
}

func TestGuestJNINewPrimitiveArraysSnapshotWithDalvikDescriptors(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	table, err := runtime.memory.ReadUint(runtime.JNIEnvHandle(), 8)
	if err != nil {
		t.Fatal(err)
	}
	call := func(slot int, args ...uint64) uint64 {
		t.Helper()
		function, readErr := runtime.memory.ReadUint(table+uint64(slot*8), 8)
		if readErr != nil || function == 0 {
			t.Fatalf("JNIEnv slot %d missing: function=%#x error=%v", slot, function, readErr)
		}
		value, callErr := runtime.Call(function, args, nil)
		if callErr != nil {
			t.Fatalf("JNIEnv slot %d: %v", slot, callErr)
		}
		return value
	}
	env := runtime.JNIEnvHandle()
	frame := runtime.BeginLocalRefFrame()
	refs := []uint64{
		call(175, env, 2), call(176, env, 2), call(177, env, 2), call(178, env, 2),
		call(179, env, 2), call(180, env, 2), call(181, env, 2), call(182, env, 2),
	}
	if err := runtime.SetBooleanArray(refs[0], []byte{0, 5}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.SetByteArray(refs[1], []byte{0xff, 0x7f}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.SetCharArray(refs[2], []uint16{0, 65535}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.SetShortArray(refs[3], []int16{-1, 32767}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.SetIntArray(refs[4], []int32{-3, 4}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.SetLongArray(refs[5], []int64{-5, 1 << 40}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.SetFloatArray(refs[6], []float32{1.25, -3.5}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.SetDoubleArray(refs[7], []float64{2.5, -7.25}); err != nil {
		t.Fatal(err)
	}
	want := []struct {
		descriptor string
		values     []any
	}{
		{"[Z", []any{int32(0), int32(1)}},
		{"[B", []any{int32(-1), int32(127)}},
		{"[C", []any{int32(0), int32(65535)}},
		{"[S", []any{int32(-1), int32(32767)}},
		{"[I", []any{int32(-3), int32(4)}},
		{"[J", []any{int64(-5), int64(1 << 40)}},
		{"[F", []any{float32(1.25), float32(-3.5)}},
		{"[D", []any{float64(2.5), float64(-7.25)}},
	}
	for i, ref := range refs {
		descriptor, values, ok := runtime.PrimitiveArray(ref)
		if !ok || descriptor != want[i].descriptor || !reflect.DeepEqual(values, want[i].values) {
			t.Errorf("PrimitiveArray(%#x)=(%q,%#v,%t), want (%q,%#v,true)",
				ref, descriptor, values, ok, want[i].descriptor, want[i].values)
		}
	}
	if descriptor, values, ok := runtime.PrimitiveArray(0); ok || descriptor != "" || values != nil {
		t.Fatalf("PrimitiveArray(null)=(%q,%#v,%t), want empty false", descriptor, values, ok)
	}
	runtime.EndLocalRefFrame(frame)
	for _, ref := range refs {
		if _, _, ok := runtime.PrimitiveArray(ref); ok {
			t.Errorf("EndLocalRefFrame left JNI-created array %#x live", ref)
		}
	}
}

func TestGuestJNINewObjectArrayPreservesTypeElementsAndLocalLifetime(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	table, err := runtime.memory.ReadUint(runtime.JNIEnvHandle(), 8)
	if err != nil {
		t.Fatal(err)
	}
	call := func(slot int, args ...uint64) uint64 {
		t.Helper()
		function, readErr := runtime.memory.ReadUint(table+uint64(slot*8), 8)
		if readErr != nil || function == 0 {
			t.Fatalf("JNIEnv slot %d missing: function=%#x error=%v", slot, function, readErr)
		}
		value, callErr := runtime.Call(function, args, nil)
		if callErr != nil {
			t.Fatalf("JNIEnv slot %d: %v", slot, callErr)
		}
		return value
	}
	frame := runtime.BeginLocalRefFrame()
	value, err := runtime.NewStringRef("shared")
	if err != nil {
		t.Fatal(err)
	}
	class := runtime.EnsureClassRef("java/lang/String")
	array := call(172, runtime.JNIEnvHandle(), 2, class, value)
	descriptor, values, ok := runtime.ObjectArray(array)
	if !ok || descriptor != "[Ljava/lang/String;" || len(values) != 2 || values[0] != values[1] {
		t.Fatalf("ObjectArray=(%q,%#v,%t), want String[2] with a shared element identity", descriptor, values, ok)
	}
	if got := call(171, runtime.JNIEnvHandle(), array); got != 2 {
		t.Fatalf("GetArrayLength(NewObjectArray)=%d, want 2", got)
	}
	first := call(173, runtime.JNIEnvHandle(), array, 0)
	second := call(173, runtime.JNIEnvHandle(), array, 1)
	if !runtime.IsSameObject(first, second) || !runtime.IsSameObject(first, value) {
		t.Fatalf("NewObjectArray elements lost JNI identity: first=%#x second=%#x initial=%#x", first, second, value)
	}
	call(174, runtime.JNIEnvHandle(), array, 1, 0)
	_, values, ok = runtime.ObjectArray(array)
	if !ok || len(values) != 2 || values[0] == nil || values[1] != nil ||
		call(173, runtime.JNIEnvHandle(), array, 1) != 0 {
		t.Fatalf("SetObjectArrayElement(null) did not update the native-created array: %#v", values)
	}
	if got := call(172, runtime.JNIEnvHandle(), 0, class, 0); got == 0 {
		t.Fatal("NewObjectArray returned null for a valid empty array")
	}

	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
		runtime.JNIEnvHandle(), uint64(uint32(0xffffffff)), class, 0
	if err := runtime.callImport(runtime.cpu, "JNIEnv.NewObjectArray"); err == nil {
		t.Fatal("NewObjectArray accepted a negative jint length")
	}
	other := runtime.EnsureClassRef("example/NotString")
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
		runtime.JNIEnvHandle(), 1, other, value
	if err := runtime.callImport(runtime.cpu, "JNIEnv.NewObjectArray"); err != nil || runtime.cpu.X[0] != 0 {
		t.Fatalf("NewObjectArray incompatible initial value=(%#x, %v), want null and pending exception", runtime.cpu.X[0], err)
	}
	if className, _, pending := runtime.PendingException(); !pending || className != "java/lang/ArrayStoreException" {
		t.Fatalf("NewObjectArray pending exception=(%q, %t), want ArrayStoreException", className, pending)
	}
	runtime.ClearPendingException()
	runtime.EndLocalRefFrame(frame)
	if _, _, ok := runtime.ObjectArray(array); ok {
		t.Fatalf("EndLocalRefFrame left NewObjectArray reference %#x live", array)
	}
}

func TestGuestJNIGetObjectArrayElementMaterializesDEXStrings(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	table, err := runtime.memory.ReadUint(runtime.JNIEnvHandle(), 8)
	if err != nil {
		t.Fatal(err)
	}
	function, err := runtime.memory.ReadUint(table+uint64(173*8), 8)
	if err != nil || function == 0 {
		t.Fatalf("JNIEnv.GetObjectArrayElement entry=%#x error=%v", function, err)
	}
	array := &nativeObjectArrayFixture{values: []any{"termux", "terminal 🦦"}}
	arrayRef, err := runtime.NewObjectRef(array, "[Ljava/lang/String;")
	if err != nil {
		t.Fatal(err)
	}
	frame := runtime.BeginLocalRefFrame()
	defer runtime.EndLocalRefFrame(frame)
	get := func(index uint64) uint64 {
		t.Helper()
		value, callErr := runtime.Call(function, []uint64{runtime.JNIEnvHandle(), arrayRef, index}, nil)
		if callErr != nil {
			t.Fatalf("GetObjectArrayElement(%d): %v", index, callErr)
		}
		return value
	}
	first := get(0)
	identity, ok := runtime.ObjectRef(first)
	javaString, isString := identity.(*GuestString)
	if !ok || !isString || javaString.String() != "termux" || runtime.objectRefs[first].class != "java/lang/String" {
		t.Fatalf("first String[] element: identity=%T %#v class=%q", identity, identity, runtime.objectRefs[first].class)
	}
	if _, ok := array.values[0].(*GuestString); !ok {
		t.Fatalf("String[] did not retain Java object identity after JNI access: %T %#v", array.values[0], array.values[0])
	}
	firstAgain := get(0)
	if !runtime.IsSameObject(first, firstAgain) {
		t.Fatalf("re-reading a DEX String[] element changed Java identity: %#x != %#x", first, firstAgain)
	}
	second := get(1)
	identity, ok = runtime.ObjectRef(second)
	javaString, isString = identity.(*GuestString)
	if !ok || !isString || javaString.String() != "terminal 🦦" {
		t.Fatalf("UTF-16 String[] element: identity=%T %#v", identity, identity)
	}
}

func TestGuestJNIObjectArrayChecksRuntimeAssignability(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	runtime.SetReferenceAssignability(func(target, source string) (bool, bool) {
		if target == "Lfixture/Base;" && source == "Lfixture/Child;" {
			return true, true
		}
		if target == "Lfixture/Marker;" && source == "Lfixture/Child;" {
			return true, true
		}
		return false, true
	})
	frame := runtime.BeginLocalRefFrame()
	defer runtime.EndLocalRefFrame(frame)
	callNew := func(length int, component, initial uint64) (uint64, error) {
		t.Helper()
		runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
			runtime.JNIEnvHandle(), uint64(length), component, initial
		if err := runtime.callImport(runtime.cpu, "JNIEnv.NewObjectArray"); err != nil {
			return 0, err
		}
		return runtime.cpu.X[0], nil
	}
	child := &nativeObjectFixture{value: 7}
	childRef, err := runtime.NewObjectRef(child, "fixture/Child")
	if err != nil {
		t.Fatal(err)
	}
	baseArray, err := callNew(1, runtime.EnsureClassRef("fixture/Base"), childRef)
	if err != nil {
		t.Fatalf("NewObjectArray rejected subtype initial value: %v", err)
	}
	_, values, ok := runtime.ObjectArray(baseArray)
	if !ok || len(values) != 1 || values[0] != child {
		t.Fatalf("base array lost subtype value: %#v, %t", values, ok)
	}
	markerArray, err := callNew(1, runtime.EnsureClassRef("fixture/Marker"), childRef)
	if err != nil {
		t.Fatalf("NewObjectArray rejected implemented interface initial value: %v", err)
	}
	if _, _, ok := runtime.ObjectArray(markerArray); !ok {
		t.Fatal("interface array was not created")
	}

	unrelated, err := runtime.NewObjectRef(&nativeObjectFixture{value: 8}, "fixture/Other")
	if err != nil {
		t.Fatal(err)
	}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
		runtime.JNIEnvHandle(), baseArray, 0, unrelated
	if err := runtime.callImport(runtime.cpu, "JNIEnv.SetObjectArrayElement"); err != nil {
		t.Fatalf("SetObjectArrayElement returned a hard error instead of pending exception: %v", err)
	}
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ExceptionCheck"); err != nil || runtime.cpu.X[0] != 1 {
		t.Fatalf("ExceptionCheck=(%d, %v), want pending", runtime.cpu.X[0], err)
	}
	runtime.cpu.X[0] = runtime.JNIEnvHandle()
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ExceptionOccurred"); err != nil {
		t.Fatal(err)
	}
	if got := runtime.objectRefs[runtime.cpu.X[0]].class; got != "java/lang/ArrayStoreException" {
		t.Fatalf("ExceptionOccurred class=%q, want ArrayStoreException", got)
	}
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ExceptionClear"); err != nil {
		t.Fatal(err)
	}
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ExceptionCheck"); err != nil || runtime.cpu.X[0] != 0 {
		t.Fatalf("ExceptionClear left pending state: result=%d error=%v", runtime.cpu.X[0], err)
	}
	_, values, ok = runtime.ObjectArray(baseArray)
	if !ok || values[0] != child {
		t.Fatalf("failed incompatible store mutated the array: %#v", values)
	}

	element := func(array uint64) uint64 {
		t.Helper()
		runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2] = runtime.JNIEnvHandle(), array, 0
		if err := runtime.callImport(runtime.cpu, "JNIEnv.GetObjectArrayElement"); err != nil {
			t.Fatal(err)
		}
		return runtime.cpu.X[0]
	}
	if got := runtime.objectRefs[element(baseArray)].class; got != "fixture/Child" {
		t.Fatalf("GetObjectArrayElement lost runtime subtype: %q", got)
	}

	stringArray, err := callNew(1, runtime.EnsureClassRef("java/lang/String"), 0)
	if err != nil {
		t.Fatal(err)
	}
	stringMatrix, err := callNew(1, runtime.EnsureClassRef("[Ljava/lang/String;"), stringArray)
	if err != nil {
		t.Fatalf("NewObjectArray rejected covariant String[][] value: %v", err)
	}
	objectMatrix, err := callNew(1, runtime.EnsureClassRef("[Ljava/lang/Object;"), stringMatrix)
	if err != nil {
		t.Fatalf("NewObjectArray rejected String[][] for Object[][]: %v", err)
	}
	if got := runtime.objectRefs[element(objectMatrix)].class; got != "[[Ljava/lang/String;" {
		t.Fatalf("nested array element runtime class=%q, want [[Ljava/lang/String;", got)
	}
}

func TestGuestJNIExceptionPendingCanBeObservedClearedAndThrown(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	frame := runtime.BeginLocalRefFrame()
	defer runtime.EndLocalRefFrame(frame)
	messageAddress := probeHeap + 0x100
	if err := runtime.memory.Write(messageAddress, []byte("bad element\x00")); err != nil {
		t.Fatal(err)
	}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2] =
		runtime.JNIEnvHandle(), runtime.EnsureClassRef("java/lang/IllegalArgumentException"), messageAddress
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ThrowNew"); err != nil {
		t.Fatal(err)
	}
	if class, message, pending := runtime.PendingException(); !pending || class != "java/lang/IllegalArgumentException" || message != "bad element" {
		t.Fatalf("ThrowNew pending=(%q,%q,%t)", class, message, pending)
	}
	runtime.cpu.X[0] = runtime.JNIEnvHandle()
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ExceptionCheck"); err != nil || runtime.cpu.X[0] != 1 {
		t.Fatalf("ExceptionCheck after ThrowNew=(%d,%v), want pending", runtime.cpu.X[0], err)
	}
	runtime.cpu.X[0] = runtime.JNIEnvHandle()
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ExceptionOccurred"); err != nil {
		t.Fatal(err)
	}
	if got := runtime.objectRefs[runtime.cpu.X[0]].class; got != "java/lang/IllegalArgumentException" {
		t.Fatalf("ExceptionOccurred returned class %q", got)
	}
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ExceptionClear"); err != nil {
		t.Fatal(err)
	}
	if _, _, pending := runtime.PendingException(); pending {
		t.Fatal("ExceptionClear left the pending exception set")
	}

	throwable, err := runtime.NewObjectRef(&nativeObjectFixture{}, "java/lang/IllegalStateException")
	if err != nil {
		t.Fatal(err)
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = runtime.JNIEnvHandle(), throwable
	if err := runtime.callImport(runtime.cpu, "JNIEnv.Throw"); err != nil {
		t.Fatal(err)
	}
	if class, _, pending := runtime.PendingException(); !pending || class != "java/lang/IllegalStateException" {
		t.Fatalf("Throw pending=(%q,%t), want IllegalStateException", class, pending)
	}
}

func TestGuestJNIPendingExceptionAllowsOnlyRecoveryCalls(t *testing.T) {
	for _, name := range []string{
		"JNIEnv.DeleteGlobalRef", "JNIEnv.DeleteLocalRef",
		"JNIEnv.ExceptionCheck", "JNIEnv.ExceptionClear", "JNIEnv.ExceptionOccurred",
		"JNIEnv.ReleasePrimitiveArrayCritical",
		"JNIEnv.ReleaseStringChars", "JNIEnv.ReleaseStringCritical", "JNIEnv.ReleaseStringUTFChars",
		"JNIEnv.ReleaseBooleanArrayElements", "JNIEnv.ReleaseByteArrayElements", "JNIEnv.ReleaseCharArrayElements",
		"JNIEnv.ReleaseShortArrayElements", "JNIEnv.ReleaseIntArrayElements", "JNIEnv.ReleaseLongArrayElements",
		"JNIEnv.ReleaseFloatArrayElements", "JNIEnv.ReleaseDoubleArrayElements",
	} {
		if !jniAllowedWhileExceptionPending(name) {
			t.Errorf("recovery call %s was not allowed", name)
		}
	}
	for _, name := range []string{
		"JNIEnv.GetVersion", "JNIEnv.FindClass", "JNIEnv.NewLocalRef", "JNIEnv.Throw", "JNIEnv.ThrowNew",
		"JNIEnv.GetObjectField", "JNIEnv.CallIntMethodA", "JNIEnv.GetIntArrayRegion", "JNIEnv.SetIntArrayRegion",
	} {
		if jniAllowedWhileExceptionPending(name) {
			t.Errorf("ordinary JNI call %s was allowed", name)
		}
	}

	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	local, err := runtime.NewObjectRef(&nativeObjectFixture{value: 9}, "fixture/Reference")
	if err != nil {
		t.Fatal(err)
	}
	global, err := runtime.NewGlobalRef(local)
	if err != nil {
		t.Fatal(err)
	}
	runtime.SetPendingException("java/lang/IllegalStateException", "constructor failed")

	runtime.cpu.X[0], runtime.cpu.X[1] = runtime.JNIEnvHandle(), 0
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetVersion"); err == nil || !strings.Contains(err.Error(), "called while java/lang/IllegalStateException is pending") {
		t.Fatalf("GetVersion with a pending exception returned %v, want a pending-exception policy error", err)
	}
	if class, message, pending := runtime.PendingException(); !pending || class != "java/lang/IllegalStateException" || message != "constructor failed" {
		t.Fatalf("rejected call changed pending exception=(%q,%q,%t)", class, message, pending)
	}

	runtime.cpu.X[0] = runtime.JNIEnvHandle()
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ExceptionCheck"); err != nil || runtime.cpu.X[0] != 1 {
		t.Fatalf("ExceptionCheck with a pending exception=(%d,%v), want 1", runtime.cpu.X[0], err)
	}
	runtime.cpu.X[0] = runtime.JNIEnvHandle()
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ExceptionOccurred"); err != nil {
		t.Fatal(err)
	}
	exceptionRef := runtime.cpu.X[0]
	if identity, ok := runtime.ObjectRef(exceptionRef); !ok || identity == nil {
		t.Fatalf("ExceptionOccurred returned invalid local reference %#x", exceptionRef)
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = runtime.JNIEnvHandle(), exceptionRef
	if err := runtime.callImport(runtime.cpu, "JNIEnv.DeleteLocalRef"); err != nil {
		t.Fatal(err)
	}
	if _, ok := runtime.ObjectRef(exceptionRef); ok {
		t.Fatalf("DeleteLocalRef kept ExceptionOccurred result %#x alive", exceptionRef)
	}
	runtime.cpu.X[0], runtime.cpu.X[1] = runtime.JNIEnvHandle(), global
	if err := runtime.callImport(runtime.cpu, "JNIEnv.DeleteGlobalRef"); err != nil {
		t.Fatal(err)
	}
	if runtime.globalRefs[global] {
		t.Fatalf("DeleteGlobalRef kept global handle %#x alive", global)
	}
	runtime.cpu.X[0] = runtime.JNIEnvHandle()
	if err := runtime.callImport(runtime.cpu, "JNIEnv.ExceptionClear"); err != nil {
		t.Fatal(err)
	}
	runtime.cpu.X[0] = runtime.JNIEnvHandle()
	if err := runtime.callImport(runtime.cpu, "JNIEnv.GetVersion"); err != nil || runtime.cpu.X[0] != 0x00010006 {
		t.Fatalf("GetVersion after ExceptionClear=(%#x,%v), want JNI 1.6", runtime.cpu.X[0], err)
	}
}

func TestGuestJNIInstanceMethodAUsesHostInvoker(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	receiver := &nativeObjectFixture{value: 7}
	receiverRef, err := runtime.NewObjectRef(receiver, "fixture/Callback")
	if err != nil {
		t.Fatal(err)
	}
	writeMethod, err := runtime.methodID("fixture/Callback", "write", "(I)V", false)
	if err != nil {
		t.Fatal(err)
	}
	readMethod, err := runtime.methodID("fixture/Callback", "read", "()I", false)
	if err != nil {
		t.Fatal(err)
	}
	var got any
	runtime.SetInstanceMethodInvoker(func(owner, name, signature string, actualReceiver any, args []any) (any, error) {
		if owner != "fixture/Callback" || actualReceiver != receiver {
			t.Fatalf("host callback owner=%q receiver=%T(%p), want fixture receiver %p", owner, actualReceiver, actualReceiver, receiver)
		}
		switch name {
		case "write":
			if signature != "(I)V" || len(args) != 1 || args[0] != int32(42) {
				t.Fatalf("write callback signature=%q args=%#v", signature, args)
			}
			got = args[0]
			return nil, nil
		case "read":
			if signature != "()I" || len(args) != 0 {
				t.Fatalf("read callback signature=%q args=%#v", signature, args)
			}
			return int32(73), nil
		default:
			t.Fatalf("unexpected callback %s%s", name, signature)
			return nil, nil
		}
	})
	valuesAddress := probeHeap + 0x400
	if err := runtime.memory.WriteUint(valuesAddress, 8, 42); err != nil {
		t.Fatal(err)
	}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
		runtime.JNIEnvHandle(), receiverRef, writeMethod, valuesAddress
	if err := runtime.callImport(runtime.cpu, "JNIEnv.CallVoidMethodA"); err != nil {
		t.Fatal(err)
	}
	if got != int32(42) {
		t.Fatalf("void callback stored argument %#v, want int32(42)", got)
	}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
		runtime.JNIEnvHandle(), receiverRef, readMethod, 0
	if err := runtime.callImport(runtime.cpu, "JNIEnv.CallIntMethodA"); err != nil {
		t.Fatal(err)
	}
	if runtime.cpu.X[0] != 73 {
		t.Fatalf("CallIntMethodA returned %d, want 73", runtime.cpu.X[0])
	}
}

func TestGuestJNIObjectMethodAReturnsHostIdentity(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	receiver := &nativeObjectFixture{value: 7}
	receiverRef, err := runtime.NewObjectRef(receiver, "fixture/Callback")
	if err != nil {
		t.Fatal(err)
	}
	method, err := runtime.methodID("fixture/Callback", "echoPayload", "(Ljava/lang/Object;)Lfixture/Payload;", false)
	if err != nil {
		t.Fatal(err)
	}
	argument := &nativeObjectFixture{value: 23}
	argumentRef, err := runtime.NewObjectRef(argument, "fixture/Payload")
	if err != nil {
		t.Fatal(err)
	}
	runtime.SetInstanceMethodInvoker(func(owner, name, signature string, actualReceiver any, args []any) (any, error) {
		if owner != "fixture/Callback" || name != "echoPayload" || signature != "(Ljava/lang/Object;)Lfixture/Payload;" ||
			actualReceiver != receiver || len(args) != 1 || args[0] != argument {
			t.Fatalf("host object callback=(%q,%q,%q,%T,%#v)", owner, name, signature, actualReceiver, args)
		}
		return args[0], nil
	})
	const argumentAddress = probeHeap + 0x400
	if err := runtime.memory.WriteUint(argumentAddress, 8, argumentRef); err != nil {
		t.Fatal(err)
	}
	for _, variant := range []string{"JNIEnv.CallObjectMethodA", "JNIEnv.CallObjectMethod", "JNIEnv.CallObjectMethodV"} {
		frame := runtime.BeginLocalRefFrame()
		argumentPointer := argumentAddress
		switch variant {
		case "JNIEnv.CallObjectMethod":
			argumentPointer = argumentRef
		case "JNIEnv.CallObjectMethodV":
			const (
				vaList = probeHeap + 0x500
				grBase = probeHeap + 0x600
				stack  = probeHeap + 0x700
			)
			for offset, pointer := range map[uint64]uint64{
				0: stack, 8: grBase + 8, 16: grBase + 8,
			} {
				if err := runtime.memory.WriteUint(vaList+offset, 8, pointer); err != nil {
					t.Fatal(err)
				}
			}
			if err := runtime.memory.WriteUint(vaList+24, 4, 0xfffffff8); err != nil {
				t.Fatal(err)
			}
			if err := runtime.memory.WriteUint(vaList+28, 4, 0); err != nil {
				t.Fatal(err)
			}
			if err := runtime.memory.WriteUint(grBase, 8, argumentRef); err != nil {
				t.Fatal(err)
			}
			argumentPointer = vaList
		}
		runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
			runtime.JNIEnvHandle(), receiverRef, method, argumentPointer
		if err := runtime.callImport(runtime.cpu, variant); err != nil {
			t.Fatalf("%s: %v", variant, err)
		}
		resultRef := runtime.cpu.X[0]
		if resultRef == 0 {
			t.Fatalf("%s returned null for a non-null object", variant)
		}
		if got, ok := runtime.ObjectRef(resultRef); !ok || got != argument {
			t.Fatalf("%s identity=(%T,%v), want returned object %p", variant, got, ok, argument)
		}
		if class := runtime.objectRefs[resultRef].class; class != "fixture/Payload" {
			t.Fatalf("%s class=%q, want fixture/Payload", variant, class)
		}
		runtime.EndLocalRefFrame(frame)
		if _, ok := runtime.ObjectRef(resultRef); ok {
			t.Fatalf("%s result remained live after its local-reference frame", variant)
		}
	}
}

func TestGuestJNINewObjectACallsDEXConstructorAndUsesLocalReference(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	classRef := runtime.EnsureClassRef("fixture/Created")
	method, err := runtime.methodID("fixture/Created", "<init>", "(I)V", false)
	if err != nil {
		t.Fatal(err)
	}
	const valuesAddress = probeHeap + 0x400
	if err := runtime.memory.WriteUint(valuesAddress, 8, 73); err != nil {
		t.Fatal(err)
	}
	created := &nativeConstructedFixture{value: 73}
	calls := 0
	runtime.SetConstructorInvoker(func(owner, signature string, args []any) (any, error) {
		calls++
		if owner != "fixture/Created" || signature != "(I)V" || len(args) != 1 || args[0] != int32(73) {
			t.Fatalf("constructor callback=(%q,%q,%#v), want fixture/Created (I)V with int32(73)", owner, signature, args)
		}
		return created, nil
	})
	mark := runtime.BeginLocalRefFrame()
	c := runtime.cpu
	c.X[0], c.X[1], c.X[2], c.X[3] = probeJNIEnv, classRef, method, valuesAddress
	if err := runtime.callImport(c, "JNIEnv.NewObjectA"); err != nil {
		t.Fatal(err)
	}
	ref := c.X[0]
	identity, ok := runtime.ObjectRef(ref)
	if !ok || identity != created || calls != 1 {
		t.Fatalf("NewObjectA ref=%#x identity=%#v calls=%d, want constructed object and one callback", ref, identity, calls)
	}
	runtime.EndLocalRefFrame(mark)
	if _, ok := runtime.ObjectRef(ref); ok {
		t.Fatalf("NewObjectA local reference %#x survived its native frame", ref)
	}

	staticMethod, err := runtime.methodID("fixture/Created", "<init>", "(I)V", true)
	if err != nil {
		t.Fatal(err)
	}
	c.X[0], c.X[1], c.X[2], c.X[3] = probeJNIEnv, classRef, staticMethod, valuesAddress
	if err := runtime.callImport(c, "JNIEnv.NewObjectA"); err == nil {
		t.Fatal("NewObjectA accepted a static method ID")
	}

	wrongClass := runtime.EnsureClassRef("fixture/Other")
	c.X[0], c.X[1], c.X[2], c.X[3] = probeJNIEnv, wrongClass, method, valuesAddress
	if err := runtime.callImport(c, "JNIEnv.NewObjectA"); err == nil {
		t.Fatal("NewObjectA accepted a jclass that differs from the constructor owner")
	}
	if calls != 1 {
		t.Fatalf("invalid NewObjectA calls reached constructor host %d times, want 1", calls)
	}

	runtime.SetConstructorInvoker(func(owner, signature string, args []any) (any, error) {
		runtime.SetPendingException("java/lang/IllegalArgumentException", "constructor rejected value")
		return nil, nil
	})
	mark = runtime.BeginLocalRefFrame()
	c.X[0], c.X[1], c.X[2], c.X[3] = probeJNIEnv, classRef, method, valuesAddress
	if err := runtime.callImport(c, "JNIEnv.NewObjectA"); err != nil || c.X[0] != 0 {
		t.Fatalf("NewObjectA exception result=(%#x,%v), want null without a host error", c.X[0], err)
	}
	if className, message, pending := runtime.PendingException(); !pending || className != "java/lang/IllegalArgumentException" || message != "constructor rejected value" {
		t.Fatalf("NewObjectA pending exception=(%q,%q,%t)", className, message, pending)
	}
	runtime.ClearPendingException()
	runtime.EndLocalRefFrame(mark)
}

func TestGuestJNINewObjectVariadicFormsDecodeConstructorArguments(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	classRef := runtime.EnsureClassRef("fixture/Created")
	method, err := runtime.methodID("fixture/Created", "<init>", "(I)V", false)
	if err != nil {
		t.Fatal(err)
	}
	const (
		jvalues = probeHeap + 0x400
		vaList  = probeHeap + 0x500
		grBase  = probeHeap + 0x600
		vrBase  = probeHeap + 0x700
		stack   = probeHeap + 0x800
	)
	if err := runtime.memory.WriteUint(jvalues, 8, 73); err != nil {
		t.Fatal(err)
	}
	for offset, value := range map[uint64]uint64{0: stack, 8: grBase + 8, 16: vrBase + 128} {
		if err := runtime.memory.WriteUint(vaList+offset, 8, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := runtime.memory.WriteUint(vaList+24, 4, 0xfffffff8); err != nil {
		t.Fatal(err)
	}
	if err := runtime.memory.WriteUint(vaList+28, 4, 0xffffff80); err != nil {
		t.Fatal(err)
	}
	if err := runtime.memory.WriteUint(grBase, 8, 73); err != nil {
		t.Fatal(err)
	}
	created := &nativeConstructedFixture{value: 73}
	calls := 0
	runtime.SetConstructorInvoker(func(owner, signature string, args []any) (any, error) {
		calls++
		if owner != "fixture/Created" || signature != "(I)V" || !reflect.DeepEqual(args, []any{int32(73)}) {
			t.Fatalf("constructor callback=(%q,%q,%#v)", owner, signature, args)
		}
		return created, nil
	})
	for _, variant := range []string{"JNIEnv.NewObject", "JNIEnv.NewObjectV", "JNIEnv.NewObjectA"} {
		t.Run(variant, func(t *testing.T) {
			mark := runtime.BeginLocalRefFrame()
			argument := uint64(73)
			switch variant {
			case "JNIEnv.NewObjectV":
				argument = vaList
			case "JNIEnv.NewObjectA":
				argument = jvalues
			}
			runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
				probeJNIEnv, classRef, method, argument
			if err := runtime.callImport(runtime.cpu, variant); err != nil {
				t.Fatalf("%s: %v", variant, err)
			}
			ref := runtime.cpu.X[0]
			if identity, ok := runtime.ObjectRef(ref); !ok || identity != created {
				t.Fatalf("%s returned ref=%#x identity=%#v, want constructor object %p", variant, ref, identity, created)
			}
			runtime.EndLocalRefFrame(mark)
			if _, ok := runtime.ObjectRef(ref); ok {
				t.Fatalf("%s result ref %#x survived its native frame", variant, ref)
			}
		})
	}
	if calls != 3 {
		t.Fatalf("constructor host called %d times, want 3 variants", calls)
	}
}

func TestGuestJNIObjectCallbackReturnMustBeAssignableToDescriptor(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	runtime.SetReferenceAssignability(func(target, source string) (bool, bool) {
		switch {
		case target == "Lfixture/Base;" && source == "Lfixture/Child;":
			return true, true
		case target == "Lfixture/Base;" && source == "Lfixture/Other;":
			return false, true
		default:
			return false, false
		}
	})
	receiver := &nativeTypedObjectFixture{class: "fixture/Receiver"}
	receiverRef, err := runtime.NewObjectRef(receiver, receiver.class)
	if err != nil {
		t.Fatal(err)
	}
	instanceMethod, err := runtime.methodID(receiver.class, "child", "()Lfixture/Base;", false)
	if err != nil {
		t.Fatal(err)
	}
	staticOwner := "fixture/StaticCallback"
	staticClass := runtime.EnsureClassRef(staticOwner)
	staticMethod, err := runtime.methodID(staticOwner, "child", "()Lfixture/Base;", true)
	if err != nil {
		t.Fatal(err)
	}
	child := &nativeTypedObjectFixture{class: "fixture/Child"}
	other := &nativeTypedObjectFixture{class: "fixture/Other"}
	returned := any(child)
	runtime.SetInstanceMethodInvoker(func(owner, name, signature string, actualReceiver any, args []any) (any, error) {
		if owner != receiver.class || name != "child" || signature != "()Lfixture/Base;" || actualReceiver != receiver || len(args) != 0 {
			t.Fatalf("instance callback=(%q,%q,%q,%T,%#v)", owner, name, signature, actualReceiver, args)
		}
		return returned, nil
	})
	runtime.SetStaticMethodInvoker(func(owner, name, signature string, args []any) (any, error) {
		if owner != staticOwner || name != "child" || signature != "()Lfixture/Base;" || len(args) != 0 {
			t.Fatalf("static callback=(%q,%q,%q,%#v)", owner, name, signature, args)
		}
		return returned, nil
	})

	call := func(variant string, methodID uint64, classRef, objectRef uint64) (uint64, error) {
		t.Helper()
		runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
			runtime.JNIEnvHandle(), objectRef, methodID, 0
		if strings.Contains(variant, "Static") {
			runtime.cpu.X[1] = classRef
		}
		if err := runtime.callImport(runtime.cpu, variant); err != nil {
			return 0, err
		}
		return runtime.cpu.X[0], nil
	}
	for _, test := range []struct {
		name     string
		variant  string
		method   uint64
		class    uint64
		receiver uint64
	}{
		{name: "instance", variant: "JNIEnv.CallObjectMethodA", method: instanceMethod, receiver: receiverRef},
		{name: "static", variant: "JNIEnv.CallStaticObjectMethodA", method: staticMethod, class: staticClass},
	} {
		t.Run(test.name+" accepts covariant subtype", func(t *testing.T) {
			returned = child
			ref, err := call(test.variant, test.method, test.class, test.receiver)
			if err != nil {
				t.Fatal(err)
			}
			if got := runtime.objectRefs[ref].class; got != "fixture/Child" {
				t.Fatalf("returned runtime class=%q, want fixture/Child", got)
			}
		})
		t.Run(test.name+" rejects incompatible class without leaking a local ref", func(t *testing.T) {
			returned = other
			before := len(runtime.localRefLive)
			_, err := call(test.variant, test.method, test.class, test.receiver)
			if err == nil || !strings.Contains(err.Error(), "not assignable") {
				t.Fatalf("incompatible object return error=%v, want assignability failure", err)
			}
			if got := len(runtime.localRefLive); got != before {
				t.Fatalf("failed object return leaked local ref: before=%d after=%d", before, got)
			}
		})
		t.Run(test.name+" fails closed when hierarchy is unknown", func(t *testing.T) {
			returned = child
			runtime.SetReferenceAssignability(func(string, string) (bool, bool) { return false, false })
			before := len(runtime.localRefLive)
			_, err := call(test.variant, test.method, test.class, test.receiver)
			if err == nil || !strings.Contains(err.Error(), "cannot verify") {
				t.Fatalf("unknown hierarchy error=%v, want explicit uncertainty", err)
			}
			if got := len(runtime.localRefLive); got != before {
				t.Fatalf("uncertain object return leaked local ref: before=%d after=%d", before, got)
			}
			runtime.SetReferenceAssignability(func(target, source string) (bool, bool) {
				if target == "Lfixture/Base;" && source == "Lfixture/Child;" {
					return true, true
				}
				if target == "Lfixture/Base;" && source == "Lfixture/Other;" {
					return false, true
				}
				return false, false
			})
		})
		t.Run(test.name+" allows null", func(t *testing.T) {
			returned = nil
			ref, err := call(test.variant, test.method, test.class, test.receiver)
			if err != nil || ref != 0 {
				t.Fatalf("null object return=(%#x,%v), want JNI null", ref, err)
			}
		})
	}
}

func TestGuestJNIInstancePrimitiveMethodVariantsReturnDEXValues(t *testing.T) {
	returnCases := []struct {
		name, descriptor    string
		slotIndex           int
		result              any
		wantInteger         uint64
		wantFloat           uint64
		floatingPointReturn bool
	}{
		{name: "Boolean", descriptor: "Z", slotIndex: 0, result: int32(0x101), wantInteger: 1},
		{name: "Byte", descriptor: "B", slotIndex: 1, result: int32(0x123480), wantInteger: 0xffffff80},
		{name: "Char", descriptor: "C", slotIndex: 2, result: int32(0x1234ffff), wantInteger: 65535},
		{name: "Short", descriptor: "S", slotIndex: 3, result: int32(0x12348001), wantInteger: 0xffff8001},
		{name: "Int", descriptor: "I", slotIndex: 4, result: int32(73), wantInteger: 73},
		{name: "Long", descriptor: "J", slotIndex: 5, result: int64(0x7123456789abcde), wantInteger: 0x7123456789abcde},
		{name: "Float", descriptor: "F", slotIndex: 6, result: int32(math.Float32bits(1.625)), wantFloat: uint64(math.Float32bits(1.625)), floatingPointReturn: true},
		{name: "Double", descriptor: "D", slotIndex: 7, result: int64(math.Float64bits(3.125)), wantFloat: math.Float64bits(3.125), floatingPointReturn: true},
		{name: "Void", descriptor: "V", slotIndex: 8, result: nil, wantInteger: 0},
	}
	for _, returnCase := range returnCases {
		for _, suffix := range []string{"", "V", "A"} {
			t.Run(returnCase.name+suffix, func(t *testing.T) {
				runtime, err := NewGuest(34)
				if err != nil {
					t.Fatal(err)
				}
				receiver := &nativeObjectFixture{value: 7}
				receiverRef, err := runtime.NewObjectRef(receiver, "fixture/Callback")
				if err != nil {
					t.Fatal(err)
				}
				methodName := "return" + returnCase.name
				method, err := runtime.methodID("fixture/Callback", methodName, "()"+returnCase.descriptor, false)
				if err != nil {
					t.Fatal(err)
				}
				runtime.SetInstanceMethodInvoker(func(owner, name, signature string, actualReceiver any, args []any) (any, error) {
					if owner != "fixture/Callback" || name != methodName || signature != "()"+returnCase.descriptor ||
						actualReceiver != receiver || len(args) != 0 {
						t.Fatalf("host callback=(%q,%q,%q,%T,%#v)", owner, name, signature, actualReceiver, args)
					}
					return returnCase.result, nil
				})
				argumentPointer := uint64(0)
				modeOffset := 0
				if suffix == "V" {
					const vaList = probeHeap + 0x500
					for offset, pointer := range map[uint64]uint64{
						0: probeHeap + 0x600, 8: probeHeap + 0x600, 16: probeHeap + 0x600,
					} {
						if err := runtime.memory.WriteUint(vaList+offset, 8, pointer); err != nil {
							t.Fatal(err)
						}
					}
					if err := runtime.memory.WriteUint(vaList+24, 4, 0); err != nil {
						t.Fatal(err)
					}
					if err := runtime.memory.WriteUint(vaList+28, 4, 0); err != nil {
						t.Fatal(err)
					}
					argumentPointer = vaList
					modeOffset = 1
				} else if suffix == "A" {
					modeOffset = 2
				}
				baseSlot := 37 + returnCase.slotIndex*3
				variant := "JNIEnv.Call" + returnCase.name + "Method" + suffix
				function, err := runtime.memory.ReadUint(probeJNITable+uint64(baseSlot+modeOffset)*8, 8)
				if err != nil {
					t.Fatal(err)
				}
				if function != runtime.stub(variant) {
					t.Fatalf("JNIEnv slot %d=%#x, want %s at %#x", baseSlot+modeOffset, function, variant, runtime.stub(variant))
				}
				runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
					runtime.JNIEnvHandle(), receiverRef, method, argumentPointer
				runtime.cpu.V[0] = Vector{}
				if call := runtime.cpu.Imports[function]; call == nil {
					t.Fatalf("JNIEnv slot %d has no import handler", baseSlot+modeOffset)
				} else if err := call(runtime.cpu); err != nil {
					t.Fatalf("%s: %v", variant, err)
				}
				if returnCase.floatingPointReturn {
					got := binary.LittleEndian.Uint64(runtime.cpu.V[0][:8])
					if got != returnCase.wantFloat {
						t.Fatalf("%s returned FP bits %#x, want %#x", variant, got, returnCase.wantFloat)
					}
				} else if runtime.cpu.X[0] != returnCase.wantInteger {
					t.Fatalf("%s returned %#x, want %#x", variant, runtime.cpu.X[0], returnCase.wantInteger)
				}
			})
		}
	}
}

func TestGuestJNIInstanceDoubleMethodVariantsDecodeArguments(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	receiver := &nativeObjectFixture{value: 7}
	receiverRef, err := runtime.NewObjectRef(receiver, "fixture/Callback")
	if err != nil {
		t.Fatal(err)
	}
	method, err := runtime.methodID("fixture/Callback", "sumMixed", "(FDI)D", false)
	if err != nil {
		t.Fatal(err)
	}
	runtime.SetInstanceMethodInvoker(func(owner, name, signature string, actualReceiver any, args []any) (any, error) {
		if owner != "fixture/Callback" || name != "sumMixed" || signature != "(FDI)D" || actualReceiver != receiver ||
			!reflect.DeepEqual(args, []any{float64(1.5), float64(2.5), int32(7)}) {
			t.Fatalf("instance mixed callback=(%q,%q,%q,%T,%#v)", owner, name, signature, actualReceiver, args)
		}
		return 10.75, nil
	})
	for _, variant := range []string{"JNIEnv.CallDoubleMethod", "JNIEnv.CallDoubleMethodV", "JNIEnv.CallDoubleMethodA"} {
		t.Run(variant, func(t *testing.T) {
			argumentPointer := uint64(0)
			switch variant {
			case "JNIEnv.CallDoubleMethod":
				runtime.cpu.V[0] = Vector{}
				runtime.cpu.V[1] = Vector{}
				binary.LittleEndian.PutUint64(runtime.cpu.V[0][:8], math.Float64bits(1.5))
				binary.LittleEndian.PutUint64(runtime.cpu.V[1][:8], math.Float64bits(2.5))
				runtime.cpu.X[3] = 7
			case "JNIEnv.CallDoubleMethodV":
				const (
					vaList = probeHeap + 0xb00
					grBase = probeHeap + 0xc00
					vrBase = probeHeap + 0xd00
					stack  = probeHeap + 0xe00
				)
				for offset, pointer := range map[uint64]uint64{0: stack, 8: grBase + 64, 16: vrBase + 128} {
					if err := runtime.memory.WriteUint(vaList+offset, 8, pointer); err != nil {
						t.Fatal(err)
					}
				}
				if err := runtime.memory.WriteUint(vaList+24, 4, 0xfffffff8); err != nil {
					t.Fatal(err)
				}
				if err := runtime.memory.WriteUint(vaList+28, 4, 0xffffff80); err != nil {
					t.Fatal(err)
				}
				for offset, value := range map[uint64]uint64{0: math.Float64bits(1.5), 16: math.Float64bits(2.5)} {
					if err := runtime.memory.WriteUint(vrBase+offset, 8, value); err != nil {
						t.Fatal(err)
					}
				}
				if err := runtime.memory.WriteUint(grBase+56, 8, 7); err != nil {
					t.Fatal(err)
				}
				argumentPointer = vaList
			case "JNIEnv.CallDoubleMethodA":
				const values = probeHeap + 0xf00
				for index, value := range []uint64{uint64(math.Float32bits(1.5)), math.Float64bits(2.5), 7} {
					if err := runtime.memory.WriteUint(values+uint64(index*8), 8, value); err != nil {
						t.Fatal(err)
					}
				}
				argumentPointer = values
			}
			runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2] = runtime.JNIEnvHandle(), receiverRef, method
			if variant != "JNIEnv.CallDoubleMethod" {
				runtime.cpu.X[3] = argumentPointer
			}
			if err := runtime.callImport(runtime.cpu, variant); err != nil {
				t.Fatal(err)
			}
			if got, want := binary.LittleEndian.Uint64(runtime.cpu.V[0][:8]), math.Float64bits(10.75); got != want {
				t.Fatalf("%s returned D0 %#x, want %#x", variant, got, want)
			}
		})
	}
}

func TestGuestJNIInstanceBooleanMethodANormalizesReturn(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	receiver := &nativeObjectFixture{value: 7}
	receiverRef, err := runtime.NewObjectRef(receiver, "fixture/Callback")
	if err != nil {
		t.Fatal(err)
	}
	method, err := runtime.methodID("fixture/Callback", "isPositive", "(I)Z", false)
	if err != nil {
		t.Fatal(err)
	}
	runtime.SetInstanceMethodInvoker(func(owner, name, signature string, actualReceiver any, args []any) (any, error) {
		if owner != "fixture/Callback" || name != "isPositive" || signature != "(I)Z" ||
			actualReceiver != receiver || len(args) != 1 {
			t.Fatalf("host boolean callback=(%q,%q,%q,%T,%#v)", owner, name, signature, actualReceiver, args)
		}
		value, ok := args[0].(int32)
		if !ok {
			t.Fatalf("isPositive argument has type %T, want int32", args[0])
		}
		if value > 0 {
			return int32(0x101), nil
		}
		return int32(0), nil
	})
	argumentAddress := probeHeap + 0x500
	call := func(argument uint64, want uint64) {
		t.Helper()
		if err := runtime.memory.WriteUint(argumentAddress, 8, argument); err != nil {
			t.Fatal(err)
		}
		runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
			runtime.JNIEnvHandle(), receiverRef, method, argumentAddress
		if err := runtime.callImport(runtime.cpu, "JNIEnv.CallBooleanMethodA"); err != nil {
			t.Fatal(err)
		}
		if got := runtime.cpu.X[0]; got != want {
			t.Fatalf("CallBooleanMethodA returned %d, want normalized %d", got, want)
		}
	}
	call(7, 1)
	call(0, 0)
}

func TestGuestJNIInstanceLongMethodAPreserves64Bits(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	receiver := &nativeObjectFixture{value: 7}
	receiverRef, err := runtime.NewObjectRef(receiver, "fixture/Callback")
	if err != nil {
		t.Fatal(err)
	}
	method, err := runtime.methodID("fixture/Callback", "addSeven", "(J)J", false)
	if err != nil {
		t.Fatal(err)
	}
	const argument int64 = 0x102030405060708
	const result int64 = 0x7123456789abcde
	runtime.SetInstanceMethodInvoker(func(owner, name, signature string, actualReceiver any, args []any) (any, error) {
		if owner != "fixture/Callback" || name != "addSeven" || signature != "(J)J" ||
			actualReceiver != receiver || len(args) != 1 || args[0] != argument {
			t.Fatalf("host long callback=(%q,%q,%q,%T,%#v), want jlong %#x", owner, name, signature, actualReceiver, args, argument)
		}
		return result, nil
	})
	argumentAddress := probeHeap + 0x600
	if err := runtime.memory.WriteUint(argumentAddress, 8, uint64(argument)); err != nil {
		t.Fatal(err)
	}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
		runtime.JNIEnvHandle(), receiverRef, method, argumentAddress
	if err := runtime.callImport(runtime.cpu, "JNIEnv.CallLongMethodA"); err != nil {
		t.Fatal(err)
	}
	if got := runtime.cpu.X[0]; got != uint64(result) {
		t.Fatalf("CallLongMethodA returned %#x, want all 64 bits %#x", got, uint64(result))
	}
}

func TestGuestJNIInstanceDoubleMethodAReturnsInD0(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	receiver := &nativeObjectFixture{value: 7}
	receiverRef, err := runtime.NewObjectRef(receiver, "fixture/Callback")
	if err != nil {
		t.Fatal(err)
	}
	method, err := runtime.methodID("fixture/Callback", "readCallbackDouble", "()D", false)
	if err != nil {
		t.Fatal(err)
	}
	const result = 3.125
	runtime.SetInstanceMethodInvoker(func(owner, name, signature string, actualReceiver any, args []any) (any, error) {
		if owner != "fixture/Callback" || name != "readCallbackDouble" || signature != "()D" ||
			actualReceiver != receiver || len(args) != 0 {
			t.Fatalf("host double callback=(%q,%q,%q,%T,%#v), want readCallbackDouble()D", owner, name, signature, actualReceiver, args)
		}
		return int64(math.Float64bits(result)), nil
	})
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
		runtime.JNIEnvHandle(), receiverRef, method, 0
	if err := runtime.callImport(runtime.cpu, "JNIEnv.CallDoubleMethodA"); err != nil {
		t.Fatal(err)
	}
	if got, want := binary.LittleEndian.Uint64(runtime.cpu.V[0][:8]), math.Float64bits(result); got != want {
		t.Fatalf("CallDoubleMethodA returned D0 bits %#x, want %#x", got, want)
	}
}

func TestGuestJNIInstanceFloatMethodAReturnsInS0(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	receiver := &nativeObjectFixture{value: 7}
	receiverRef, err := runtime.NewObjectRef(receiver, "fixture/Callback")
	if err != nil {
		t.Fatal(err)
	}
	method, err := runtime.methodID("fixture/Callback", "readCallbackFloat", "()F", false)
	if err != nil {
		t.Fatal(err)
	}
	const result float32 = 1.625
	runtime.SetInstanceMethodInvoker(func(owner, name, signature string, actualReceiver any, args []any) (any, error) {
		if owner != "fixture/Callback" || name != "readCallbackFloat" || signature != "()F" ||
			actualReceiver != receiver || len(args) != 0 {
			t.Fatalf("host float callback=(%q,%q,%q,%T,%#v), want readCallbackFloat()F", owner, name, signature, actualReceiver, args)
		}
		return int32(math.Float32bits(result)), nil
	})
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
		runtime.JNIEnvHandle(), receiverRef, method, 0
	if err := runtime.callImport(runtime.cpu, "JNIEnv.CallFloatMethodA"); err != nil {
		t.Fatal(err)
	}
	if got, want := binary.LittleEndian.Uint32(runtime.cpu.V[0][:4]), math.Float32bits(result); got != want {
		t.Fatalf("CallFloatMethodA returned S0 bits %#x, want %#x", got, want)
	}
}

func TestGuestJNINarrowMethodAReturnsNormalizeWidth(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	receiver := &nativeObjectFixture{value: 7}
	receiverRef, err := runtime.NewObjectRef(receiver, "fixture/Callback")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		variant, name, signature string
		result, want             int32
	}{
		{variant: "JNIEnv.CallByteMethodA", name: "readCallbackByte", signature: "()B", result: 0x123480, want: -128},
		{variant: "JNIEnv.CallCharMethodA", name: "readCallbackChar", signature: "()C", result: 0x1234ffff, want: 65535},
		{variant: "JNIEnv.CallShortMethodA", name: "readCallbackShort", signature: "()S", result: 0x12348001, want: -32767},
	} {
		t.Run(tc.variant, func(t *testing.T) {
			method, err := runtime.methodID("fixture/Callback", tc.name, tc.signature, false)
			if err != nil {
				t.Fatal(err)
			}
			runtime.SetInstanceMethodInvoker(func(owner, name, signature string, actualReceiver any, args []any) (any, error) {
				if owner != "fixture/Callback" || name != tc.name || signature != tc.signature ||
					actualReceiver != receiver || len(args) != 0 {
					t.Fatalf("host narrow callback=(%q,%q,%q,%T,%#v), want %s%s", owner, name, signature, actualReceiver, args, tc.name, tc.signature)
				}
				return tc.result, nil
			})
			runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
				runtime.JNIEnvHandle(), receiverRef, method, 0
			if err := runtime.callImport(runtime.cpu, tc.variant); err != nil {
				t.Fatal(err)
			}
			if got := int32(uint32(runtime.cpu.X[0])); got != tc.want {
				t.Fatalf("%s returned %d, want Java-width result %d", tc.variant, got, tc.want)
			}
		})
	}
}

func TestGuestJNIStaticIntMethodAReturnsDEXResult(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	classRef := runtime.EnsureClassRef("fixture/Callback")
	method, err := runtime.methodID("fixture/Callback", "sumStatic", "(II)I", true)
	if err != nil {
		t.Fatal(err)
	}
	const argumentAddress = probeHeap + 0x700
	if err := runtime.memory.WriteUint(argumentAddress, 8, 11); err != nil {
		t.Fatal(err)
	}
	if err := runtime.memory.WriteUint(argumentAddress+8, 8, 31); err != nil {
		t.Fatal(err)
	}
	runtime.SetStaticMethodInvoker(func(owner, name, signature string, args []any) (any, error) {
		if owner != "fixture/Callback" || name != "sumStatic" || signature != "(II)I" ||
			!reflect.DeepEqual(args, []any{int32(11), int32(31)}) {
			t.Fatalf("host static callback=(%q,%q,%q,%#v)", owner, name, signature, args)
		}
		return int32(args[0].(int32) + args[1].(int32)), nil
	})
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
		runtime.JNIEnvHandle(), classRef, method, argumentAddress
	if err := runtime.callImport(runtime.cpu, "JNIEnv.CallStaticIntMethodA"); err != nil {
		t.Fatal(err)
	}
	if got := runtime.cpu.X[0]; got != 42 {
		t.Fatalf("CallStaticIntMethodA returned %d, want 42", got)
	}
}

func TestGuestJNIStaticPrimitiveMethodVariantsUseABICallForms(t *testing.T) {
	t.Run("variadic registers separate integer and floating point banks", func(t *testing.T) {
		runtime, err := NewGuest(34)
		if err != nil {
			t.Fatal(err)
		}
		classRef := runtime.EnsureClassRef("fixture/StaticCallback")
		method, err := runtime.methodID("fixture/StaticCallback", "sumMixed", "(FDI)D", true)
		if err != nil {
			t.Fatal(err)
		}
		runtime.cpu.V[0] = Vector{}
		runtime.cpu.V[1] = Vector{}
		binary.LittleEndian.PutUint64(runtime.cpu.V[0][:8], math.Float64bits(1.25))
		binary.LittleEndian.PutUint64(runtime.cpu.V[1][:8], math.Float64bits(2.5))
		runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
			runtime.JNIEnvHandle(), classRef, method, 7
		runtime.SetStaticMethodInvoker(func(owner, name, signature string, args []any) (any, error) {
			if owner != "fixture/StaticCallback" || name != "sumMixed" || signature != "(FDI)D" ||
				!reflect.DeepEqual(args, []any{float64(1.25), float64(2.5), int32(7)}) {
				t.Fatalf("variadic static callback=(%q,%q,%q,%#v)", owner, name, signature, args)
			}
			return float64(10.75), nil
		})
		if err := runtime.callImport(runtime.cpu, "JNIEnv.CallStaticDoubleMethod"); err != nil {
			t.Fatal(err)
		}
		if got := binary.LittleEndian.Uint64(runtime.cpu.V[0][:8]); got != math.Float64bits(10.75) {
			t.Fatalf("CallStaticDoubleMethod returned %v, want 10.75", math.Float64frombits(got))
		}
	})

	t.Run("va_list register save areas and float promotion", func(t *testing.T) {
		runtime, err := NewGuest(34)
		if err != nil {
			t.Fatal(err)
		}
		classRef := runtime.EnsureClassRef("fixture/StaticCallback")
		method, err := runtime.methodID("fixture/StaticCallback", "sumMixed", "(FDI)D", true)
		if err != nil {
			t.Fatal(err)
		}
		const (
			vaList = probeHeap + 0xb00
			grBase = probeHeap + 0xc00
			vrBase = probeHeap + 0xd00
			stack  = probeHeap + 0xe00
		)
		for offset, value := range map[uint64]uint64{
			0: stack, 8: grBase + 64, 16: vrBase + 128,
		} {
			if err := runtime.memory.WriteUint(vaList+offset, 8, value); err != nil {
				t.Fatal(err)
			}
		}
		if err := runtime.memory.WriteUint(vaList+24, 4, 0xfffffff8); err != nil {
			t.Fatal(err)
		}
		if err := runtime.memory.WriteUint(vaList+28, 4, 0xffffff80); err != nil {
			t.Fatal(err)
		}
		if err := runtime.memory.WriteUint(vrBase, 8, math.Float64bits(1.25)); err != nil {
			t.Fatal(err)
		}
		if err := runtime.memory.WriteUint(vrBase+16, 8, math.Float64bits(2.5)); err != nil {
			t.Fatal(err)
		}
		if err := runtime.memory.WriteUint(grBase+56, 8, 7); err != nil {
			t.Fatal(err)
		}
		runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
			runtime.JNIEnvHandle(), classRef, method, vaList
		runtime.SetStaticMethodInvoker(func(_, _, _ string, args []any) (any, error) {
			if !reflect.DeepEqual(args, []any{float64(1.25), float64(2.5), int32(7)}) {
				t.Fatalf("va_list static callback arguments=%#v", args)
			}
			return float64(10.75), nil
		})
		if err := runtime.callImport(runtime.cpu, "JNIEnv.CallStaticDoubleMethodV"); err != nil {
			t.Fatal(err)
		}
		if got := binary.LittleEndian.Uint64(runtime.cpu.V[0][:8]); got != math.Float64bits(10.75) {
			t.Fatalf("CallStaticDoubleMethodV returned %v, want 10.75", math.Float64frombits(got))
		}
	})

	t.Run("A variant keeps raw jvalue float bits", func(t *testing.T) {
		runtime, err := NewGuest(34)
		if err != nil {
			t.Fatal(err)
		}
		classRef := runtime.EnsureClassRef("fixture/StaticCallback")
		method, err := runtime.methodID("fixture/StaticCallback", "incrementFloat", "(F)F", true)
		if err != nil {
			t.Fatal(err)
		}
		const argumentAddress = probeHeap + 0xf00
		if err := runtime.memory.WriteUint(argumentAddress, 8, uint64(math.Float32bits(1.5))); err != nil {
			t.Fatal(err)
		}
		runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
			runtime.JNIEnvHandle(), classRef, method, argumentAddress
		runtime.SetStaticMethodInvoker(func(_, _, _ string, args []any) (any, error) {
			if !reflect.DeepEqual(args, []any{float64(1.5)}) {
				t.Fatalf("A-variant static callback arguments=%#v", args)
			}
			return float64(3), nil
		})
		if err := runtime.callImport(runtime.cpu, "JNIEnv.CallStaticFloatMethodA"); err != nil {
			t.Fatal(err)
		}
		if got := binary.LittleEndian.Uint32(runtime.cpu.V[0][:4]); got != math.Float32bits(3) {
			t.Fatalf("CallStaticFloatMethodA returned %v, want 3", math.Float32frombits(got))
		}
	})
}

func TestGuestJNIStaticPrimitiveVariantsOccupyJNITriplets(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	for index, method := range []string{"Boolean", "Byte", "Char", "Short", "Int", "Long", "Float", "Double", "Void"} {
		for variantIndex, suffix := range []string{"", "V", "A"} {
			name := "JNIEnv.CallStatic" + method + "Method" + suffix
			slot := 117 + index*3 + variantIndex
			if !supportedGuestImport(name) {
				t.Errorf("JNI import %q was rejected", name)
				continue
			}
			got, err := runtime.memory.ReadUint(probeJNITable+uint64(slot*8), 8)
			if err != nil {
				t.Fatal(err)
			}
			if want := runtime.stubs[name]; want == 0 || got != want {
				t.Errorf("JNI slot %d=%#x, want %q stub %#x", slot, got, name, want)
			}
		}
	}
}

func TestGuestJNIStaticVariadicArgumentsSpillEachRegisterBankToStack(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	runtime.cpu.SP = probeHeap + 0x1200
	for index := 0; index < 5; index++ {
		runtime.cpu.X[index+3] = uint64(11 + index)
	}
	for index := 0; index < 8; index++ {
		runtime.cpu.V[index] = Vector{}
		binary.LittleEndian.PutUint64(runtime.cpu.V[index][:8], math.Float64bits(float64(index)+0.5))
	}
	if err := runtime.memory.WriteUint(runtime.cpu.SP, 8, 16); err != nil {
		t.Fatal(err)
	}
	if err := runtime.memory.WriteUint(runtime.cpu.SP+8, 8, math.Float64bits(9.5)); err != nil {
		t.Fatal(err)
	}
	if first, err := runtime.memory.ReadUint(runtime.cpu.SP, 8); err != nil || first != 16 {
		t.Fatalf("stack fixture at %#x=%#x, want 16: %v", runtime.cpu.SP, first, err)
	}
	kinds := []string{"I", "I", "I", "I", "I", "I", "F", "D", "D", "D", "D", "D", "D", "D", "F"}
	words, err := readJNIArgumentsFromVariadicRegisters(runtime.cpu, kinds)
	if err != nil {
		t.Fatal(err)
	}
	words = normalizeJNIVariadicArguments(kinds, words)
	want := []uint64{11, 12, 13, 14, 15, 16,
		uint64(math.Float32bits(0.5)), math.Float64bits(1.5), math.Float64bits(2.5),
		math.Float64bits(3.5), math.Float64bits(4.5), math.Float64bits(5.5),
		math.Float64bits(6.5), math.Float64bits(7.5), uint64(math.Float32bits(9.5))}
	if !reflect.DeepEqual(words, want) {
		t.Fatalf("variadic register and stack words=%x, want %x", words, want)
	}
}

func TestGuestJNIStaticObjectMethodAUsesDEXHostAndPreservesIdentity(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	classRef := runtime.EnsureClassRef("fixture/StaticCallback")
	method, err := runtime.methodID("fixture/StaticCallback", "echoStatic", "(Ljava/lang/Object;)Ljava/lang/Object;", true)
	if err != nil {
		t.Fatal(err)
	}
	value := &nativeObjectFixture{value: 91}
	argumentRef, err := runtime.NewObjectRef(value, "fixture/Payload")
	if err != nil {
		t.Fatal(err)
	}
	const argumentAddress = probeHeap + 0x900
	if err := runtime.memory.WriteUint(argumentAddress, 8, argumentRef); err != nil {
		t.Fatal(err)
	}
	calls := 0
	runtime.SetStaticMethodInvoker(func(owner, name, signature string, arguments []any) (any, error) {
		calls++
		if owner != "fixture/StaticCallback" || name != "echoStatic" ||
			signature != "(Ljava/lang/Object;)Ljava/lang/Object;" || len(arguments) != 1 || arguments[0] != value {
			t.Fatalf("host static callback=(%q,%q,%q,%#v)", owner, name, signature, arguments)
		}
		return arguments[0], nil
	})
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
		runtime.JNIEnvHandle(), classRef, method, argumentAddress
	if err := runtime.callImport(runtime.cpu, "JNIEnv.CallStaticObjectMethodA"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || !runtime.IsSameObject(runtime.cpu.X[0], argumentRef) {
		t.Fatalf("static object callback calls=%d ref=%#x, which should preserve original %#x identity", calls, runtime.cpu.X[0], argumentRef)
	}
	if ref := runtime.objectRefs[runtime.cpu.X[0]]; ref.class != "fixture/Payload" || ref.identity != value {
		t.Fatalf("returned reference=%#v, want same fixture/Payload object", ref)
	}
	for index, variant := range []string{"JNIEnv.CallStaticObjectMethod", "JNIEnv.CallStaticObjectMethodV"} {
		argumentPointer := argumentRef
		if variant == "JNIEnv.CallStaticObjectMethodV" {
			const (
				vaList = probeHeap + 0xa00
				grBase = probeHeap + 0xb00
				stack  = probeHeap + 0xc00
			)
			for offset, pointer := range map[uint64]uint64{
				0: stack, 8: grBase + 64, 16: grBase + 64,
			} {
				if err := runtime.memory.WriteUint(vaList+offset, 8, pointer); err != nil {
					t.Fatal(err)
				}
			}
			if err := runtime.memory.WriteUint(vaList+24, 4, 0xfffffff8); err != nil {
				t.Fatal(err)
			}
			if err := runtime.memory.WriteUint(vaList+28, 4, 0xffffff80); err != nil {
				t.Fatal(err)
			}
			if err := runtime.memory.WriteUint(grBase+56, 8, argumentRef); err != nil {
				t.Fatal(err)
			}
			argumentPointer = vaList
		}
		runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
			runtime.JNIEnvHandle(), classRef, method, argumentPointer
		if err := runtime.callImport(runtime.cpu, variant); err != nil {
			t.Fatalf("%s: %v", variant, err)
		}
		if calls != index+2 || !runtime.IsSameObject(runtime.cpu.X[0], argumentRef) {
			t.Fatalf("%s calls=%d ref=%#x, want identity %#x", variant, calls, runtime.cpu.X[0], argumentRef)
		}
	}

	nullMethod, err := runtime.methodID("fixture/StaticCallback", "nullStatic", "()Ljava/lang/Object;", true)
	if err != nil {
		t.Fatal(err)
	}
	runtime.SetStaticMethodInvoker(func(string, string, string, []any) (any, error) { return nil, nil })
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
		runtime.JNIEnvHandle(), classRef, nullMethod, 0
	if err := runtime.callImport(runtime.cpu, "JNIEnv.CallStaticObjectMethodA"); err != nil {
		t.Fatal(err)
	}
	if runtime.cpu.X[0] != 0 {
		t.Fatalf("null static object callback returned %#x, want JNI null", runtime.cpu.X[0])
	}
}

func TestGuestJNIStaticBitmapCreateBitmapStillUsesNativeBitmapModel(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	classRef := runtime.EnsureClassRef("android/graphics/Bitmap")
	method, err := runtime.methodID("android/graphics/Bitmap", "createBitmap",
		"(IILandroid/graphics/Bitmap$Config;)Landroid/graphics/Bitmap;", true)
	if err != nil {
		t.Fatal(err)
	}
	configRef, err := runtime.NewObjectRef(&nativeObjectFixture{}, "android/graphics/Bitmap$Config")
	if err != nil {
		t.Fatal(err)
	}
	const argumentAddress = probeHeap + 0xa00
	for index, value := range []uint64{3, 2, configRef} {
		if err := runtime.memory.WriteUint(argumentAddress+uint64(index*8), 8, value); err != nil {
			t.Fatal(err)
		}
	}
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
		runtime.JNIEnvHandle(), classRef, method, argumentAddress
	if err := runtime.callImport(runtime.cpu, "JNIEnv.CallStaticObjectMethodA"); err != nil {
		t.Fatal(err)
	}
	ref := runtime.cpu.X[0]
	if ref == 0 || runtime.objectRefs[ref].class != "android/graphics/Bitmap" {
		t.Fatalf("Bitmap.createBitmap returned ref=%#x metadata=%#v", ref, runtime.objectRefs[ref])
	}
	bitmap, ok := runtime.ObjectRef(ref)
	guestBitmap, isBitmap := bitmap.(*GuestBitmap)
	if !ok || !isBitmap || guestBitmap.Width != 3 || guestBitmap.Height != 2 {
		t.Fatalf("Bitmap.createBitmap returned %T %#v, want a 3x2 GuestBitmap", bitmap, bitmap)
	}
}

func TestGuestJNIStaticPrimitiveMethodAResults(t *testing.T) {
	intResult := func(value int32) uint64 { return uint64(uint32(value)) }
	longResult := func(value int64) uint64 { return uint64(value) }
	tests := []struct {
		name      string
		variant   string
		signature string
		result    any
		wantX0    uint64
		wantV0    []byte
	}{
		{name: "boolean normalized", variant: "JNIEnv.CallStaticBooleanMethodA", signature: "()Z", result: int32(-7), wantX0: 1},
		{name: "byte sign extended", variant: "JNIEnv.CallStaticByteMethodA", signature: "()B", result: int32(0xff80), wantX0: intResult(-128)},
		{name: "char zero extended", variant: "JNIEnv.CallStaticCharMethodA", signature: "()C", result: int32(-1), wantX0: 65535},
		{name: "short sign extended", variant: "JNIEnv.CallStaticShortMethodA", signature: "()S", result: int32(0x8001), wantX0: intResult(-32767)},
		{name: "int", variant: "JNIEnv.CallStaticIntMethodA", signature: "()I", result: int32(-42), wantX0: intResult(-42)},
		{name: "long", variant: "JNIEnv.CallStaticLongMethodA", signature: "()J", result: int64(-0x123456789), wantX0: longResult(-0x123456789)},
		{name: "float raw DEX bits", variant: "JNIEnv.CallStaticFloatMethodA", signature: "()F", result: int32(math.Float32bits(1.625)), wantV0: make([]byte, 4)},
		{name: "double raw DEX bits", variant: "JNIEnv.CallStaticDoubleMethodA", signature: "()D", result: int64(math.Float64bits(2.875)), wantV0: make([]byte, 8)},
		{name: "void", variant: "JNIEnv.CallStaticVoidMethodA", signature: "()V", result: nil, wantX0: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runtime, err := NewGuest(34)
			if err != nil {
				t.Fatal(err)
			}
			classRef := runtime.EnsureClassRef("fixture/StaticCallback")
			method, err := runtime.methodID("fixture/StaticCallback", tc.name, tc.signature, true)
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			runtime.SetStaticMethodInvoker(func(owner, name, signature string, args []any) (any, error) {
				calls++
				if owner != "fixture/StaticCallback" || name != tc.name || signature != tc.signature || len(args) != 0 {
					t.Fatalf("host static callback=(%q,%q,%q,%#v)", owner, name, signature, args)
				}
				return tc.result, nil
			})
			runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
				runtime.JNIEnvHandle(), classRef, method, 0
			for i := range runtime.cpu.V[0] {
				runtime.cpu.V[0][i] = 0xff
			}
			if err := runtime.callImport(runtime.cpu, tc.variant); err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Fatalf("static DEX host called %d times, want 1", calls)
			}
			if runtime.cpu.X[0] != tc.wantX0 {
				t.Fatalf("%s X0=%#x, want %#x", tc.variant, runtime.cpu.X[0], tc.wantX0)
			}
			if tc.wantV0 != nil {
				if tc.variant == "JNIEnv.CallStaticFloatMethodA" {
					binary.LittleEndian.PutUint32(tc.wantV0, math.Float32bits(1.625))
				} else {
					binary.LittleEndian.PutUint64(tc.wantV0, math.Float64bits(2.875))
				}
				if got := runtime.cpu.V[0][:len(tc.wantV0)]; !reflect.DeepEqual(got, tc.wantV0) {
					t.Fatalf("%s V0=%x, want %x", tc.variant, got, tc.wantV0)
				}
			}
		})
	}
}

func TestGuestJNIStaticMethodARejectsMismatchedReturnType(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	classRef := runtime.EnsureClassRef("fixture/StaticCallback")
	method, err := runtime.methodID("fixture/StaticCallback", "doubleResult", "()D", true)
	if err != nil {
		t.Fatal(err)
	}
	called := false
	runtime.SetStaticMethodInvoker(func(string, string, string, []any) (any, error) {
		called = true
		return float64(2.875), nil
	})
	runtime.cpu.X[0], runtime.cpu.X[1], runtime.cpu.X[2], runtime.cpu.X[3] =
		runtime.JNIEnvHandle(), classRef, method, 0
	if err := runtime.callImport(runtime.cpu, "JNIEnv.CallStaticIntMethodA"); err == nil {
		t.Fatal("CallStaticIntMethodA accepted a method with return descriptor D")
	}
	if called {
		t.Fatal("mismatched static callback reached the Java host")
	}
}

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

func TestGuestJNIStringFunctionsRoundTripModifiedUTF8AndUTF16(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	const text = "A\x00é😀"
	ref, err := runtime.NewStringRef(text)
	if err != nil {
		t.Fatal(err)
	}
	identity, ok := runtime.ObjectRef(ref)
	if !ok || identity.(*GuestString).String() != text {
		t.Fatalf("string identity=%T %#v", identity, identity)
	}

	call := func(name string, args ...uint64) uint64 {
		t.Helper()
		result, callErr := runtime.Call(runtime.stub(name), args, nil)
		if callErr != nil {
			t.Fatalf("%s: %v", name, callErr)
		}
		return result
	}
	args := []uint64{runtime.JNIEnvHandle(), ref}
	if got := call("JNIEnv.GetStringLength", args...); got != 5 {
		t.Fatalf("UTF-16 length=%d, want 5", got)
	}
	const modified = "\x41\xc0\x80\xc3\xa9\xed\xa0\xbd\xed\xb8\x80\x00"
	if got := call("JNIEnv.GetStringUTFLength", args...); got != uint64(len(modified)-1) {
		t.Fatalf("modified UTF-8 length=%d, want %d", got, len(modified)-1)
	}
	isCopy, err := runtime.allocate(1)
	if err != nil {
		t.Fatal(err)
	}
	utf8Pointer := call("JNIEnv.GetStringUTFChars", runtime.JNIEnvHandle(), ref, isCopy)
	if utf8Pointer == 0 {
		t.Fatal("GetStringUTFChars returned null")
	}
	utf8Bytes := make([]byte, len(modified))
	if err := runtime.memory.Read(utf8Pointer, utf8Bytes); err != nil || string(utf8Bytes) != modified {
		t.Fatalf("modified UTF-8 bytes=% x, error=%v", utf8Bytes, err)
	}
	if copied, err := runtime.memory.ReadUint(isCopy, 1); err != nil || copied != 1 {
		t.Fatalf("isCopy=%d, error=%v", copied, err)
	}
	if _, err := runtime.Call(runtime.stub("JNIEnv.ReleaseStringUTFChars"),
		[]uint64{runtime.JNIEnvHandle(), ref, utf8Pointer}, nil); err != nil {
		t.Fatalf("ReleaseStringUTFChars: %v", err)
	}

	utf16Pointer := call("JNIEnv.GetStringChars", runtime.JNIEnvHandle(), ref, isCopy)
	utf16Bytes := make([]byte, 10)
	if err := runtime.memory.Read(utf16Pointer, utf16Bytes); err != nil ||
		string(utf16Bytes) != "\x41\x00\x00\x00\xe9\x00\x3d\xd8\x00\xde" {
		t.Fatalf("UTF-16 bytes=% x, error=%v", utf16Bytes, err)
	}
	if _, err := runtime.Call(runtime.stub("JNIEnv.ReleaseStringChars"),
		[]uint64{runtime.JNIEnvHandle(), ref, utf16Pointer}, nil); err != nil {
		t.Fatalf("ReleaseStringChars: %v", err)
	}

	table, err := runtime.memory.ReadUint(runtime.JNIEnvHandle(), 8)
	if err != nil {
		t.Fatal(err)
	}
	criticalFunction, err := runtime.memory.ReadUint(table+224*8, 8)
	if err != nil {
		t.Fatal(err)
	}
	criticalPointer, err := runtime.Call(criticalFunction,
		[]uint64{runtime.JNIEnvHandle(), ref, isCopy}, nil)
	if err != nil || criticalPointer == 0 {
		t.Fatalf("GetStringCritical returned %#x, error=%v", criticalPointer, err)
	}
	if copied, err := runtime.memory.ReadUint(isCopy, 1); err != nil || copied != 1 {
		t.Fatalf("critical isCopy=%d, error=%v", copied, err)
	}
	criticalBytes := make([]byte, 10)
	if err := runtime.memory.Read(criticalPointer, criticalBytes); err != nil ||
		string(criticalBytes) != "\x41\x00\x00\x00\xe9\x00\x3d\xd8\x00\xde" {
		t.Fatalf("critical UTF-16 bytes=% x, error=%v", criticalBytes, err)
	}
	releaseCriticalFunction, err := runtime.memory.ReadUint(table+225*8, 8)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.Call(releaseCriticalFunction,
		[]uint64{runtime.JNIEnvHandle(), ref, criticalPointer}, nil); err != nil {
		t.Fatalf("ReleaseStringCritical: %v", err)
	}

	regionPointer, err := runtime.allocate(8)
	if err != nil {
		t.Fatal(err)
	}
	regionFunction, err := runtime.memory.ReadUint(table+220*8, 8)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.Call(regionFunction,
		[]uint64{runtime.JNIEnvHandle(), ref, 1, 4, regionPointer}, nil); err != nil {
		t.Fatalf("GetStringRegion: %v", err)
	}
	regionBytes := make([]byte, 8)
	if err := runtime.memory.Read(regionPointer, regionBytes); err != nil ||
		string(regionBytes) != "\x00\x00\xe9\x00\x3d\xd8\x00\xde" {
		t.Fatalf("UTF-16 region bytes=% x, error=%v", regionBytes, err)
	}

	utf8RegionPointer, err := runtime.allocate(10)
	if err != nil {
		t.Fatal(err)
	}
	utf8RegionFunction, err := runtime.memory.ReadUint(table+221*8, 8)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.Call(utf8RegionFunction,
		[]uint64{runtime.JNIEnvHandle(), ref, 1, 4, utf8RegionPointer}, nil); err != nil {
		t.Fatalf("GetStringUTFRegion: %v", err)
	}
	utf8RegionBytes := make([]byte, 10)
	if err := runtime.memory.Read(utf8RegionPointer, utf8RegionBytes); err != nil ||
		string(utf8RegionBytes) != "\xc0\x80\xc3\xa9\xed\xa0\xbd\xed\xb8\x80" {
		t.Fatalf("modified UTF-8 region bytes=% x, error=%v", utf8RegionBytes, err)
	}
	beforeRejectedRegion := append([]byte(nil), regionBytes...)
	if _, err := runtime.Call(regionFunction,
		[]uint64{runtime.JNIEnvHandle(), ref, 4, 2, regionPointer}, nil); err == nil {
		t.Fatal("GetStringRegion accepted a range beyond the string")
	}
	afterRejectedRegion := make([]byte, len(regionBytes))
	if err := runtime.memory.Read(regionPointer, afterRejectedRegion); err != nil ||
		string(afterRejectedRegion) != string(beforeRejectedRegion) {
		t.Fatalf("invalid region changed output: before=% x after=% x error=%v",
			beforeRejectedRegion, afterRejectedRegion, err)
	}

	input := "\x41\xc0\x80\xc3\xa9\xed\xa0\xbd\xed\xb8\x80\x00"
	inputPointer, err := runtime.allocate(uint64(len(input)))
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.memory.Write(inputPointer, []byte(input)); err != nil {
		t.Fatal(err)
	}
	newRef := call("JNIEnv.NewStringUTF", runtime.JNIEnvHandle(), inputPointer)
	newObject, ok := runtime.ObjectRef(newRef)
	if !ok || newObject.(*GuestString).String() != text {
		t.Fatalf("NewStringUTF returned %T %#v", newObject, newObject)
	}

	unitsPointer, err := runtime.allocate(10)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.memory.Write(unitsPointer, []byte("\x41\x00\x00\x00\xe9\x00\x3d\xd8\x00\xde")); err != nil {
		t.Fatal(err)
	}
	utf16Ref := call("JNIEnv.NewString", runtime.JNIEnvHandle(), unitsPointer, 5)
	utf16Object, ok := runtime.ObjectRef(utf16Ref)
	if !ok || utf16Object.(*GuestString).String() != text {
		t.Fatalf("NewString returned %T %#v", utf16Object, utf16Object)
	}

	malformed, err := runtime.allocate(3)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.memory.Write(malformed, []byte("\xc0\x81\x00")); err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.Call(runtime.stub("JNIEnv.NewStringUTF"),
		[]uint64{runtime.JNIEnvHandle(), malformed}, nil); err == nil {
		t.Fatal("NewStringUTF accepted a non-NUL overlong sequence")
	}
}

func TestGuestJNIStringReleaseUsesPinnedGuestPointer(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	pinnedRef, err := runtime.NewStringRef("pinned")
	if err != nil {
		t.Fatal(err)
	}
	otherRef, err := runtime.NewStringRef("other")
	if err != nil {
		t.Fatal(err)
	}
	pointer, err := runtime.Call(runtime.stub("JNIEnv.GetStringUTFChars"),
		[]uint64{runtime.JNIEnvHandle(), pinnedRef, 0}, nil)
	if err != nil || pointer == 0 {
		t.Fatalf("GetStringUTFChars returned %#x, err=%v", pointer, err)
	}
	if _, err := runtime.Call(runtime.stub("JNIEnv.ReleaseStringUTFChars"),
		[]uint64{runtime.JNIEnvHandle(), otherRef, pointer}, nil); err != nil {
		t.Fatalf("ReleaseStringUTFChars rejected a tracked guest pointer: %v", err)
	}
	if _, ok := runtime.stringBuffers[pointer]; ok {
		t.Fatalf("released guest pointer %#x remains pinned", pointer)
	}
	if err := runtime.releaseStringBuffer(otherRef, pointer); err == nil {
		t.Fatal("a duplicate release of an already freed guest pointer succeeded")
	}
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

func TestGuestByteArrayJNIElementsRegionsAndGlobalReference(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	identity := &nativeObjectFixture{value: 7}
	array, err := runtime.NewByteArray([]byte{0x80, 0xff, 0x01, 0x42})
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.BindObjectRef(array, identity, "[B"); err != nil {
		t.Fatal(err)
	}
	if length, err := runtime.Call(runtime.stub("JNIEnv.GetArrayLength"), []uint64{runtime.JNIEnvHandle(), array}, nil); err != nil || length != 4 {
		t.Fatalf("GetArrayLength=%d error=%v, want 4", length, err)
	}
	isCopy, err := runtime.allocate(1)
	if err != nil {
		t.Fatal(err)
	}
	data, err := runtime.Call(runtime.stub("JNIEnv.GetByteArrayElements"),
		[]uint64{runtime.JNIEnvHandle(), array, isCopy}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := runtime.memory.ReadUint(isCopy, 1); err != nil || got != 1 {
		t.Fatalf("GetByteArrayElements isCopy=%d error=%v, want 1", got, err)
	}
	if got := runtime.ByteArray(array); len(got) != 4 || got[0] != 0x80 || got[1] != 0xff {
		t.Fatalf("initial byte array=%v", got)
	}
	if err := runtime.memory.WriteUint(data+1, 1, 0x7e); err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.Call(runtime.stub("JNIEnv.ReleaseByteArrayElements"),
		[]uint64{runtime.JNIEnvHandle(), array, data, 0}, nil); err != nil {
		t.Fatal(err)
	}
	if got := runtime.ByteArray(array); got[1] != 0x7e {
		t.Fatalf("ReleaseByteArrayElements did not publish writes: %v", got)
	}
	region, err := runtime.allocate(2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.Call(runtime.stub("JNIEnv.GetByteArrayRegion"),
		[]uint64{runtime.JNIEnvHandle(), array, 1, 2, region}, nil); err != nil {
		t.Fatal(err)
	}
	if first, _ := runtime.memory.ReadUint(region, 1); first != 0x7e {
		t.Fatalf("GetByteArrayRegion first=%#x, want 0x7e", first)
	}
	if err := runtime.memory.Write(region, []byte{0x11, 0x22}); err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.Call(runtime.stub("JNIEnv.SetByteArrayRegion"),
		[]uint64{runtime.JNIEnvHandle(), array, 1, 2, region}, nil); err != nil {
		t.Fatal(err)
	}
	global, err := runtime.NewGlobalRef(array)
	if err != nil {
		t.Fatal(err)
	}
	runtime.DeleteByteArray(array)
	if got := runtime.ByteArray(global); len(got) != 4 || got[1] != 0x11 || got[2] != 0x22 {
		t.Fatalf("global byte array lost its contents after source release: %v", got)
	}
	resolved, ok := runtime.ObjectRef(global)
	if !ok || resolved != identity {
		t.Fatalf("global byte array identity=%v ok=%v, want original pointer", resolved, ok)
	}
	runtime.DeleteGlobalRef(global)
}

func TestGuestPthreadMutexModelsSingleThreadLocking(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	mutex, err := runtime.allocate(8)
	if err != nil {
		t.Fatal(err)
	}
	call := func(name string) uint64 {
		t.Helper()
		value, err := runtime.Call(runtime.stub(name), []uint64{mutex, 0, 0}, nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return value
	}
	if got := call("pthread_mutex_lock"); got != 0 {
		t.Fatalf("first lock result=%d, want 0", got)
	}
	if got := call("pthread_mutex_lock"); got != 16 {
		t.Fatalf("recursive lock result=%d, want EBUSY(16)", got)
	}
	if got := call("pthread_mutex_unlock"); got != 0 {
		t.Fatalf("unlock result=%d, want 0", got)
	}
	if got := call("pthread_mutex_unlock"); got != 1 {
		t.Fatalf("unlocked mutex result=%d, want EPERM(1)", got)
	}
	if got := call("pthread_mutex_destroy"); got != 0 {
		t.Fatalf("destroy result=%d, want 0", got)
	}
}

func TestGuestBitmapPixelAccessIsBounded(t *testing.T) {
	bitmap, err := newGuestBitmap(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !bitmap.SetRGBAAt(1, 1, 0x12, 0x34, 0x56, 0x78) {
		t.Fatal("SetRGBAAt rejected an in-bounds pixel")
	}
	if r, g, b, a, ok := bitmap.RGBAAt(1, 1); !ok || [4]byte{r, g, b, a} != [4]byte{0x12, 0x34, 0x56, 0x78} {
		t.Fatalf("RGBAAt=%#v ok=%v, want [12 34 56 78]", [4]byte{r, g, b, a}, ok)
	}
	if bitmap.SetRGBAAt(2, 1, 1, 2, 3, 4) {
		t.Fatal("SetRGBAAt accepted an out-of-bounds pixel")
	}
	if _, _, _, _, ok := bitmap.RGBAAt(1, 2); ok {
		t.Fatal("RGBAAt accepted an out-of-bounds pixel")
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
