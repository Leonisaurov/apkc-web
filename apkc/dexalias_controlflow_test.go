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
