package nativearm64

import (
	"bytes"
	"testing"
)

func TestN4APS2LegacyPadding(t *testing.T) {
	valid := append([]byte("APS2"), 1, 0, 1, 3, 8, 1)
	expected, err := decodeAndroidAPS2(valid)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{0, 1, 3267, 4095, 16383} {
		input := append(append([]byte(nil), valid...), make([]byte, n)...)
		got, err := decodeAndroidAPS2(input)
		if err != nil || !bytes.Equal(got, expected) {
			t.Fatalf("padding %d: %x %v", n, got, err)
		}
	}
	for _, n := range []int{1, 3267, 16383} {
		input := append(append([]byte(nil), valid...), make([]byte, n)...)
		input[len(input)-1] = 1
		if _, err := decodeAndroidAPS2(input); err == nil {
			t.Fatalf("accepted nonzero padding %d", n)
		}
	}
	if _, err := decodeAndroidAPS2(append(valid, make([]byte, 16384)...)); err == nil {
		t.Fatal("accepted oversized padding")
	}
}
