import pathlib
p=pathlib.Path("engine/apkc/nativearm64/cpu.go")
s=p.read_text()
a='''func vectorElementSize(w uint32) int {
	switch (w >> 30) & 3 {
	case 0:
		if (w>>22)&3 >= 2 {
			return 16
		}
		return 4
	case 1:
		return 8
	case 2:
		return 4
	case 3:
		return 8
	default:
		return 0
	}
}'''
b='''func vectorElementSize(w uint32) int {
	size := (w >> 30) & 3
	// SIMD scalar loads/stores use size for B/H/S/D; opc[1]
	// selects Q only when size=00. Other combinations are reserved.
	if w&(1<<23) != 0 {
		if size != 0 { return 0 }
		return 16
	}
	return 1 << size
}'''
assert s.count(a)==1
s=s.replace(a,b)
a="elem != 4 && elem != 8 && elem != 16"
assert s.count(a)==3
p.write_text(s.replace(a,"elem != 1 && elem != 2 && elem != 4 && elem != 8 && elem != 16"))
