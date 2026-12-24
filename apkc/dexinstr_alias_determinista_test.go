package main

import "testing"

func TestDexDesalojaAliasAlMenorCanonicoUtilizable(t *testing.T) {
	for repeticion := 0; repeticion < 64; repeticion++ {
		for _, caso := range []struct {
			nombre            string
			ocupado, esperado int
		}{{"ambos libres", -1, 23}, {"menor ocupado", 23, 38}} {
			p := traduce{
				base: 20, locales: 20, m: classMethod{ArgCount: 2},
				renom:    map[int]int{0: 4, 5: 4, 11: 9},
				fijos:    map[int]bool{4: true, 9: true},
				kindFijo: map[int]byte{4: opMueve, 9: opMueve},
			}
			if caso.ocupado >= 0 {
				p.push(caso.ocupado)
			}
			if !p.liberaRegistro(jvmInstr{name: "i2f"}, 4) || p.err != nil {
				t.Fatalf("%s: no se desalojó el local: %v", caso.nombre, p.err)
			}
			if len(p.w) != 2 || p.w[0] != unidad22v(opMueveFrom16, caso.esperado) || p.w[1] != 4 {
				t.Fatalf("%s: movimiento %04x a %d esperado", caso.nombre, p.w, caso.esperado)
			}
			if p.renom[0] != caso.esperado || p.renom[5] != caso.esperado ||
				p.renom[11] != 9 || p.fijos[4] || len(p.libres) != 1 || p.libres[0] != 4 {
				t.Fatalf("%s: alias movidos incorrectamente", caso.nombre)
			}
		}
	}
}
