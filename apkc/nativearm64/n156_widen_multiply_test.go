package nativearm64

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"testing"
)

func TestN156SIMDWidenMultiply(t *testing.T) {
	cases := []struct {
		name string
		word uint32
		want string
	}{
		{"smlal v0.8h,v1.8b,v2.8b", 0x0e228020, "00ff7f0080400100feff0000ffff003f"},
		{"smlal v0.4s,v1.4h,v2.4h", 0x0e628020, "00fd0000803d0300fe000000ff807f3f"},
		{"smlal v0.2d,v1.2s,v2.2s", 0x0ea28020, "00fd7ffb42400300fe00007f807f803f"},
		{"smlal2 v0.8h,v1.16b,v2.16b", 0x4e228020, "fdfeffff00807f000000000000000000"},
		{"smlal2 v0.4s,v1.8h,v2.8h", 0x4e628020, "fd00000000803f000000000000000000"},
		{"smlal2 v0.2d,v1.4s,v2.4s", 0x4ea28020, "fd008080ff7f3f000000000000000000"},
		{"umlal v0.8h,v1.8b,v2.8b", 0x2e228020, "00fc7f7f80bf0100feff00feffff003f"},
		{"umlal v0.4s,v1.4h,v2.4h", 0x2e628020, "00fdfd80803d0300fe00fffeff807f3f"},
		{"umlal v0.2d,v1.2s,v2.2s", 0x2ea28020, "00fd7ffb42400300fe00007f807f803f"},
		{"umlal2 v0.8h,v1.16b,v2.16b", 0x6e228020, "fdffffff00807f7f00fd00fe00fe00fe"},
		{"umlal2 v0.4s,v1.8h,v2.8h", 0x6e628020, "fd0000000080bf7f0000fdff0000feff"},
		{"umlal2 v0.2d,v1.4s,v2.4s", 0x6ea28020, "fd008080ff81bf7f00000000fdffffff"},
		{"smlsl v0.8h,v1.8b,v2.8b", 0x0e22a020, "fcfe7fff80bffdfffefffefffffffec0"},
		{"smlsl v0.4s,v1.4h,v2.4h", 0x0e62a020, "fc00ffff80c2fbfffefeffffff7e80c0"},
		{"smlsl v0.2d,v1.2s,v2.2s", 0x0ea2a020, "fc008004bfbffbfffefeff807f807fc0"},
		{"smlsl2 v0.8h,v1.16b,v2.16b", 0x4e22a020, "fffeffff00807ffffcfffefffefffeff"},
		{"smlsl2 v0.4s,v1.8h,v2.8h", 0x4e62a020, "fffcffff0080bffffcfffffffeffffff"},
		{"smlsl2 v0.2d,v1.4s,v2.4s", 0x4ea2a020, "fffc7f7f0280bffffcffffffffffffff"},
		{"umlsl v0.8h,v1.8b,v2.8b", 0x2e22a020, "fc017f808040fdfffefffe01fffffec0"},
		{"umlsl v0.4s,v1.4h,v2.4h", 0x2e62a020, "fc00027f80c2fbfffefe0001ff7e80c0"},
		{"umlsl v0.2d,v1.2s,v2.2s", 0x2ea2a020, "fc008004bfbffbfffefeff807f807fc0"},
		{"umlsl2 v0.8h,v1.16b,v2.16b", 0x6e22a020, "fffdffff00807f80fc02fe01fe01fe01"},
		{"umlsl2 v0.4s,v1.8h,v2.8h", 0x6e62a020, "fffcffff00803f80fcff0200feff0100"},
		{"umlsl2 v0.2d,v1.4s,v2.4s", 0x6ea2a020, "fffc7f7f027e3f80fcffffff02000000"},
		{"smull v0.8h,v1.8b,v2.8b", 0x0e22c020, "0200800080c00200000001000000013f"},
		{"smull v0.4s,v1.4h,v2.4h", 0x0e62c020, "02fe000080bd03000001000000817f3f"},
		{"smull v0.2d,v1.2s,v2.2s", 0x0ea2c020, "02fe7ffb41c003000001007f807f803f"},
		{"smull2 v0.8h,v1.16b,v2.16b", 0x4e22c020, "ffff0000000080000200010001000100"},
		{"smull2 v0.4s,v1.8h,v2.8h", 0x4e62c020, "ff010000000040000200000001000000"},
		{"smull2 v0.2d,v1.4s,v2.4s", 0x4ea2c020, "ff018080feff3f000200000000000000"},
		{"umull v0.8h,v1.8b,v2.8b", 0x2e22c020, "02fd807f803f0200000001fe0000013f"},
		{"umull v0.4s,v1.4h,v2.4h", 0x2e62c020, "02fefd8080bd03000001fffe00817f3f"},
		{"umull v0.2d,v1.2s,v2.2s", 0x2ea2c020, "02fe7ffb41c003000001007f807f803f"},
		{"umull2 v0.8h,v1.16b,v2.16b", 0x6e22c020, "ff0000000000807f02fd01fe01fe01fe"},
		{"umull2 v0.4s,v1.8h,v2.8h", 0x6e62c020, "ff0100000000c07f0200fdff0100feff"},
		{"umull2 v0.2d,v1.4s,v2.4s", 0x6ea2c020, "ff018080fe01c07f02000000fdffffff"},
		{"umlal v24.4s,v26.4h,v0.4h", 0x2e608358, "00fdfd80803d0300fe00fffeff807f3f"},
		{"umlal2 v0.8h,v1.16b,v1.16b", 0x6e218020, "fffc00000080ff3ffffd00fe00fe00fe"},
		{"smlal v0.4s,v0.4h,v2.4h", 0x0e628000, "017f800180bc0380010180fffe807f3f"},
		{"umlal2 v0.2d,v1.4s,v0.4s", 0x6ea08020, "fd010183fd01c1fe01020080fcffffff"}}
	var got []byte
	vec := func(s string) Vector {
		b, e := hex.DecodeString(s)
		if e != nil {
			t.Fatal(e)
		}
		var v Vector
		copy(v[:], b)
		return v
	}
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
			rd, rn, rm := tc.word&31, (tc.word>>5)&31, (tc.word>>16)&31
			c.V[rd] = vec("fefeffff0080fffffeffffffffffffff")
			c.V[rn] = vec("ff807f0100ffff7f010080fffeffffff")
			c.V[rm] = vec("feff8002ffff007fff010080ffffffff")
			before := c.V
			if e := c.step(); e != nil {
				t.Fatal(e)
			}
			if c.V[rd] != vec(tc.want) {
				t.Fatalf("got %x want %s", c.V[rd], tc.want)
			}
			for i, v := range before {
				if uint32(i) != rd && c.V[i] != v {
					t.Fatalf("source/other register %d corrupted", i)
				}
			}
			got = append(got, c.V[rd][:]...)
		})
	}
	if path := os.Getenv("APKC_N156_WIDEN_ORACLE"); path != "" {
		want, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("QEMU mismatch got %x want %x", got, want)
		}
		t.Logf("QEMU exact match %d bytes", len(got))
	}
	t.Logf("%d widening instruction cases", len(cases))
}
func TestN156SIMDWidenReserved(t *testing.T) {
	c := NewCPU(NewMemory())
	c.V[0][0] = 42
	before := c.V
	ok, e := c.execSIMDWidenMultiply(0x2ee28020, 0, 1, 2)
	if !ok || e == nil || c.V != before {
		t.Fatal("reserved arrangement accepted or corrupted state", ok, e)
	}
}
