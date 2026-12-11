package nativearm64

import (
	"encoding/binary"
	"math"
	"testing"
)

// Independent compact stream construction: values are signed LEB128.
func n5Packed(values ...int64) []byte {
	b := []byte("APS2")
	for _, v := range values {
		for {
			c := byte(v & 127)
			v >>= 7
			done := v == 0 && c&64 == 0 || v == -1 && c&64 != 0
			if !done {
				c |= 128
			}
			b = append(b, c)
			if done {
				break
			}
		}
	}
	return b
}
func TestN5APS2GroupedAddend(t *testing.T) {
	// 3 entries share one group delta +64; 2 individually encoded addends
	// build on it; a no-addend group resets state; next grouped delta is -16.
	stream := n5Packed(7, 0, 3, 15, 8, 1027, 64, 2, 11, 8, 1027, 4, -8, 1, 3, 8, 1027, 1, 15, 8, 1027, -16)
	decoded, e := decodeAndroidAPS2(stream)
	if e != nil {
		t.Fatal(e)
	}
	want := []int64{64, 64, 64, 68, 60, 0, -16}
	if len(decoded) != len(want)*24 {
		t.Fatalf("length %d", len(decoded))
	}
	for i, w := range want {
		p := decoded[i*24:]
		if int64(binary.LittleEndian.Uint64(p[16:])) != w || binary.LittleEndian.Uint64(p) != uint64((i+1)*8) || binary.LittleEndian.Uint64(p[8:]) != 1027 {
			t.Fatalf("reloc %d: %x want addend %d", i, p[:24], w)
		}
	}
	t.Logf("7 relocation addends %v", want)
	// The second grouped delta overflows; repeating a MaxInt64 addend is legal.
	if _, e = decodeAndroidAPS2(n5Packed(2, 0, 2, 15, 8, 1027, math.MaxInt64)); e != nil {
		t.Fatal(e)
	}
	if _, e = decodeAndroidAPS2(n5Packed(2, 0, 1, 15, 8, 1027, math.MaxInt64, 1, 15, 8, 1027, 1)); e == nil {
		t.Fatal("group addend overflow accepted")
	}
}
