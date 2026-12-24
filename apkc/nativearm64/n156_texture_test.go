package nativearm64

import "testing"

func TestN156TextureTransferBounds(t *testing.T) {
	for _, v := range []struct {
		w, h, d      int32
		format, kind uint32
		align        int32
		want         uint64
	}{{3, 2, 1, 0x1907, 0x1401, 4, 21}, {3, 2, 2, 0x1907, 0x1401, 4, 45}, {3, 2, 1, 0x1902, 0x1403, 8, 14}, {1, 1, 1, 0x1908, 0x1406, 4, 16}, {0, 3, 2, 0x1908, 0x1401, 4, 0}} {
		n, e := textureByteCount(v.w, v.h, v.d, v.format, v.kind, v.align)
		if e != nil || n != v.want {
			t.Fatal(v, n, e)
		}
	}
	for _, v := range []struct {
		w, h, d int32
		f, k    uint32
		a       int32
	}{{-1, 1, 1, 0x1908, 0x1401, 4}, {4096, 4096, 2048, 0x1908, 0x1401, 4}, {1, 1, 1, 0xffff, 0x1401, 4}, {1, 1, 1, 0x1908, 0xffff, 4}, {1, 1, 1, 0x1908, 0x1401, 3}} {
		if _, e := textureByteCount(v.w, v.h, v.d, v.f, v.k, v.a); e == nil {
			t.Fatal("invalid layout accepted", v)
		}
	}
}

func TestN156PackedTextureBounds(t *testing.T) {
	for _, v := range []struct {
		format, kind uint32
		bytes        uint64
	}{
		{0x1908, 0x8368, 4}, {0x8d99, 0x8368, 4}, {0x1907, 0x8c3b, 4}, {0x1907, 0x8c3e, 4},
		{0x1907, 0x8363, 2}, {0x1908, 0x8033, 2}, {0x1908, 0x8034, 2}, {0x84f9, 0x84fa, 4},
	} {
		bpp, elem, e := textureElement(v.format, v.kind)
		if e != nil || bpp != v.bytes || elem != v.bytes {
			t.Fatal(v, bpp, elem, e)
		}
		for _, a := range []int32{1, 2, 4, 8} {
			row := uint64(3) * v.bytes
			stride := (row + uint64(a) - 1) &^ (uint64(a) - 1)
			n, e := textureByteCount(3, 2, 2, v.format, v.kind, a)
			if e != nil || n != 3*stride+row {
				t.Fatal(v, a, n, e)
			}
		}
	}
	for _, v := range [][2]uint32{{0x1907, 0x8368}, {0x1908, 0x8c3b}, {0x1908, 0x8c3e}, {0x1908, 0x8363}, {0x1907, 0x8033}, {0x8d99, 0x8034}, {0x1902, 0x84fa}, {0x84f9, 0x1405}} {
		if _, _, e := textureElement(v[0], v[1]); e == nil {
			t.Fatal("invalid packed pair accepted", v)
		}
	}
	if n, e := textureByteCount(360, 640, 1, 0x1908, 0x8368, 4); e != nil || n != 921600 {
		t.Fatal("original Godot allocation", n, e)
	}
}

func TestN156LegacyTextureBounds(t *testing.T) {
	for _, f := range []struct {
		format uint32
		bpp    uint64
	}{{0x1906, 1}, {0x1909, 1}, {0x190a, 2}} {
		for _, a := range []int32{1, 2, 4, 8} {
			row := 3 * f.bpp
			stride := (row + uint64(a) - 1) &^ (uint64(a) - 1)
			n, e := textureByteCount(3, 2, 1, f.format, 0x1401, a)
			if e != nil || n != stride+row {
				t.Fatal(f, a, n, e)
			}
		}
		for _, k := range []uint32{0x8363, 0x8033, 0x8034, 0x8368} {
			if _, _, e := textureElement(f.format, k); e == nil {
				t.Fatal("legacy format accepted packed type", f, k)
			}
		}
	}
	if n, e := textureByteCount(256, 256, 1, 0x190a, 0x1401, 4); e != nil || n != 131072 {
		t.Fatal("Godot texture", n, e)
	}
}
