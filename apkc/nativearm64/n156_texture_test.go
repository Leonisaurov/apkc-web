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
