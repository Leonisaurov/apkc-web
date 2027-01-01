package main

import "testing"

// El primer uso del registro alto estaba dentro del then. La antigua
// traducción guardaba su alias bajo globalmente y el else leía ese alias
// sin que se hubiese ejecutado la copia.
func TestAliasLocalAltoDominaAmbasRamas(t *testing.T) {
	for _, tc := range []struct {
		name, desc   string
		load, ret    byte
		alto, locals int
	}{
		{"entero", "(ZIIIIIIIIIIIIIIIII)I", 0x15, 0xac, 17, 18},
		{"referencia", "(ZIIIIIIIIIIIIIIIILjava/lang/Object;)Ljava/lang/Object;", 0x19, 0xb0, 17, 18},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := classMethod{Name: "rama", Desc: tc.desc, Access: accStatic, HasCode: true, MaxStack: 1, LocalCount: tc.locals, ArgCount: tc.locals,
				Code: []byte{0x1a, 0x99, 0, 6, tc.load, byte(tc.alto), tc.ret, tc.load, byte(tc.alto), tc.ret}}
			ci, e := newDexTables().codeItemDe(classFull{}, m)
			if e != nil {
				t.Fatal(e)
			}
			for _, flag := range []uint32{0, 1} {
				regs := make([]uint32, ci.registersSize)
				base := int(ci.registersSize) - int(ci.insSize)
				regs[base] = flag
				regs[base+tc.alto] = 12345
				r, ok := ejecutaDalvik(t, ci.insns, regs, tc.name)
				if !ok || regs[r] != 12345 {
					t.Fatalf("flag=%d valor=%d código=%04x", flag, regs[r], ci.insns)
				}
			}
		})
	}
}

// También se conserva el hueco alto cuando sólo una rama lo escribe. La rama
// opuesta debe devolver el argumento original, no un temporal sin definir.
func TestEscrituraLocalAltaConservaRamaOpuesta(t *testing.T) {
	m := classMethod{Name: "asigna", Desc: "(ZIIIIIIIIIIIIIIIII)I", Access: accStatic, HasCode: true, MaxStack: 1, LocalCount: 18, ArgCount: 18,
		Code: []byte{0x1a, 0x99, 0, 6, 0x1b, 0x36, 17, 0x15, 17, 0xac}}
	ci, e := newDexTables().codeItemDe(classFull{}, m)
	if e != nil {
		t.Fatal(e)
	}
	for _, flag := range []uint32{0, 1} {
		regs := make([]uint32, ci.registersSize)
		base := int(ci.registersSize) - int(ci.insSize)
		regs[base], regs[base+1], regs[base+17] = flag, 41, 12345
		r, ok := ejecutaDalvik(t, ci.insns, regs, "asigna")
		want := uint32(12345)
		if flag != 0 {
			want = 41
		}
		if !ok || regs[r] != want {
			t.Fatalf("flag=%d valor=%d esperado=%d código=%04x", flag, regs[r], want, ci.insns)
		}
	}
}
func TestParejaLocalAltaDominaAmbasRamas(t *testing.T) {
	m := classMethod{Name: "ancho", Desc: "(ZIIIIIIIIIIIIIIIIJ)J", Access: accStatic, HasCode: true, MaxStack: 2, LocalCount: 19, ArgCount: 19,
		Code: []byte{0x1a, 0x99, 0, 6, 0x16, 17, 0xad, 0x16, 17, 0xad}}
	ci, e := newDexTables().codeItemDe(classFull{}, m)
	if e != nil {
		t.Fatal(e)
	}
	for _, flag := range []uint32{0, 1} {
		regs := make([]uint32, ci.registersSize)
		base := int(ci.registersSize) - int(ci.insSize)
		regs[base], regs[base+17], regs[base+18] = flag, 0x12345678, 0xfedcba98
		r, ok := ejecutaDalvik(t, ci.insns, regs, "ancho")
		if !ok || regs[r] != 0x12345678 || regs[r+1] != 0xfedcba98 {
			t.Fatalf("flag=%d valores=%x/%x código=%04x", flag, regs[r], regs[r+1], ci.insns)
		}
	}
}
