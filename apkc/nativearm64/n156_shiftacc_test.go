package nativearm64

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"testing"
)

func TestN156SIMDShiftAccumulate(t *testing.T) {
	cases := []struct {
		name string
		word uint32
		want string
	}{
		{"usra v0.8b,v1.8b,#1", 0x2f0f1420, "7d3fbfff7f7f7f3d0000000000000000"},
		{"usra v0.8b,v1.8b,#8", 0x2f081420, "feff80ff7f0000fe0000000000000000"},
		{"usra v0.16b,v1.16b,#1", 0x6f0f1420, "7d3fbfff7f7f7f3dfefdbffffe7f7e7d"},
		{"usra v0.16b,v1.16b,#8", 0x6f081420, "feff80ff7f0000fefefd7f807f00fffe"},
		{"usra v0.4h,v1.4h,#1", 0x2f1f1420, "7d403f00ff7fff3d0000000000000000"},
		{"usra v0.4h,v1.4h,#16", 0x2f101420, "feff80ff7f0000fe0000000000000000"},
		{"usra v0.8h,v1.8h,#1", 0x6f1f1420, "7d403f00ff7fff3dfefd3f007e80fe7e"},
		{"usra v0.8h,v1.8h,#16", 0x6f101420, "feff80ff7f0000fefefd7f807f00fffe"},
		{"usra v0.2s,v1.2s,#1", 0x2f3f1420, "7dc04000ffffff3d0000000000000000"},
		{"usra v0.2s,v1.2s,#32", 0x2f201420, "feff80ff7f0000fe0000000000000000"},
		{"usra v0.4s,v1.4s,#1", 0x6f3f1420, "7dc04000ffffff3dfefd3f007e00ff7e"},
		{"usra v0.4s,v1.4s,#32", 0x6f201420, "feff80ff7f0000fefefd7f807f00fffe"},
		{"usra v0.2d,v1.2d,#1", 0x6f7f1420, "7dc040000000003efefd3f007f00ff7e"},
		{"usra v0.2d,v1.2d,#64", 0x6f401420, "feff80ff7f0000fefefd7f807f00fffe"},
		{"usra d0,d1,#1", 0x7f7f1420, "7dc040000000003e0000000000000000"},
		{"usra d0,d1,#64", 0x7f401420, "feff80ff7f0000fe0000000000000000"},
		{"ssra v0.8b,v1.8b,#1", 0x0f0f1420, "fdbfbfff7fffff3d0000000000000000"},
		{"ssra v0.8b,v1.8b,#8", 0x0f081420, "fdfe80ff7ffffffe0000000000000000"},
		{"ssra v0.16b,v1.16b,#1", 0x4f0f1420, "fdbfbfff7fffff3dfefd3f7f7efffefd"},
		{"ssra v0.16b,v1.16b,#8", 0x4f081420, "fdfe80ff7ffffffefefd7e7f7efffefd"},
		{"ssra v0.4h,v1.4h,#1", 0x0f1f1420, "7dc03f00ffffff3d0000000000000000"},
		{"ssra v0.4h,v1.4h,#16", 0x0f101420, "fdff80ff7e0000fe0000000000000000"},
		{"ssra v0.8h,v1.8h,#1", 0x4f1f1420, "7dc03f00ffffff3dfefd3f807e00fefe"},
		{"ssra v0.8h,v1.8h,#16", 0x4f101420, "fdff80ff7e0000fefefd7e807e00fefe"},
		{"ssra v0.2s,v1.2s,#1", 0x0f3f1420, "7dc04000ffffff3d0000000000000000"},
		{"ssra v0.2s,v1.2s,#32", 0x0f201420, "feff80ff7f0000fe0000000000000000"},
		{"ssra v0.4s,v1.4s,#1", 0x4f3f1420, "7dc04000ffffff3dfefd3f807e00fffe"},
		{"ssra v0.4s,v1.4s,#32", 0x4f201420, "feff80ff7f0000fefdfd7f807e00fffe"},
		{"ssra v0.2d,v1.2d,#1", 0x4f7f1420, "7dc040000000003efefd3f007f00fffe"},
		{"ssra v0.2d,v1.2d,#64", 0x4f401420, "feff80ff7f0000fefdfd7f807f00fffe"},
		{"ssra d0,d1,#1", 0x5f7f1420, "7dc040000000003e0000000000000000"},
		{"ssra d0,d1,#64", 0x5f401420, "feff80ff7f0000fe0000000000000000"},
		{"usra v18.4s,v17.4s,#6", 0x6f3a1632, "01fe86ff7b000000fefd7d847e00ff02"},
		{"ssra v4.8h,v4.8h,#7", 0x4f191484, "00808101fefefe8001007ffffdfffeff"},
		{"usra d2,d2,#64", 0x7f401442, "ff807f0100ffff7f0000000000000000"},
	}
	var all []byte
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMemory()
			var code [4]byte
			binary.LittleEndian.PutUint32(code[:], tc.word)
			if e := m.Map(0x1000, code[:]); e != nil {
				t.Fatal(e)
			}
			c := NewCPU(m)
			c.PC = 0x1000
			rd, rn := tc.word&31, (tc.word>>5)&31
			v := func(s string) Vector {
				b, e := hex.DecodeString(s)
				if e != nil {
					t.Fatal(e)
				}
				var v Vector
				copy(v[:], b)
				return v
			}
			c.V[rd] = v("feff80ff7f0000fefefd7f807f00fffe")
			c.V[rn] = v("ff807f0100ffff7f010080fffeffffff")
			before := c.V
			c.N, c.C = true, true
			if e := c.step(); e != nil {
				t.Fatal(e)
			}
			if c.V[rd] != v(tc.want) {
				t.Fatalf("got %x want %s", c.V[rd], tc.want)
			}
			for i, v := range before {
				if uint32(i) != rd && c.V[i] != v {
					t.Fatalf("source %d changed", i)
				}
			}
			if !c.N || !c.C || c.Z || c.VFlag {
				t.Fatal("flags changed")
			}
			all = append(all, c.V[rd][:]...)
		})
	}
	if path := os.Getenv("APKC_N156_SHIFTACC_ORACLE"); path != "" {
		want, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(all, want) {
			t.Fatalf("QEMU mismatch %x != %x", all, want)
		}
		t.Logf("QEMU exact match %d bytes", len(want))
	}
	t.Logf("%d shift accumulate cases", len(cases))
}
func TestN156SIMDShiftAccumulateReserved(t *testing.T) {
	c := NewCPU(NewMemory())
	c.V[0][0] = 17
	before := c.V
	for _, w := range []uint32{0x2f001420, 0x2f401420, 0x7f201420} {
		ok, e := c.execSIMDInteger(w, 0, 1, 0)
		if !ok || e == nil || c.V != before {
			t.Fatal(w, ok, e)
		}
	}
}
