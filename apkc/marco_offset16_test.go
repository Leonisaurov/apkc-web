package main

import (
	"encoding/binary"
	"os"
	"reflect"
	"testing"
)

// Integración opt-in con un SDK instalado localmente. No se versiona ningún artefacto del SDK.
func TestMarcoAndroidJarConOffsets16(t *testing.T) {
	f := os.Getenv("APKC_TEST_OFFSET16_JAR")
	if f == "" {
		t.Skip("requiere un android.jar local con FLAG_OFFSET16")
	}
	m, err := marcoDelAndroidJar(f)
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]uint32{
		"attr/layout_width": 0x010100f4, "attr/text": 0x0101014f,
		"style/TextAppearance.Large": 0x01030042, "style/Theme.DeviceDefault.Light": 0x0103012b,
		"color/white": 0x0106000b,
	} {
		if got := m.ids[k]; got != want {
			t.Errorf("%s = %#08x, want %#08x", k, got, want)
		}
	}
	if got := m.valores["gravity"]["center"].datos; got != 0x11 {
		t.Errorf("gravity/center = %#x, want 0x11", got)
	}
}

func bloqueMarcoDenso(flags byte) []byte {
	// Tres IDs: posición cero se refiere al segundo valor, posición uno está
	// ausente, posición dos se refiere al primero. Los IDs no siguen el orden
	// de los valores ni el orden de las claves. El arreglo de 16 bits es impar.
	hs := 24
	inicio := hs + 12
	if flags == 2 {
		inicio = hs + 8
	}
	b := make([]byte, inicio+32)
	b[8], b[9] = 1, flags
	binary.LittleEndian.PutUint32(b[12:], 3)
	binary.LittleEndian.PutUint32(b[16:], uint32(inicio))
	binary.LittleEndian.PutUint32(b[20:], 4)
	if flags == 2 {
		binary.LittleEndian.PutUint16(b[hs:], 4)
		binary.LittleEndian.PutUint16(b[hs+2:], 0xffff)
	} else {
		binary.LittleEndian.PutUint32(b[hs:], 16)
		binary.LittleEndian.PutUint32(b[hs+4:], 0xffffffff)
	}
	for i := range 2 {
		o := inicio + i*16
		binary.LittleEndian.PutUint16(b[o:], 8)
		binary.LittleEndian.PutUint32(b[o+4:], uint32(i))
		binary.LittleEndian.PutUint16(b[o+8:], 8)
	}
	return b
}

func TestMarcoOffsets16ConservaIdYHuecos(t *testing.T) {
	claves := []string{"primero", "segundo"}
	want := map[string]uint32{"string/segundo": 0x01010000, "string/primero": 0x01010002}
	for _, flag := range []byte{0, 2} {
		b := bloqueMarcoDenso(flag)
		if flag == 2 {
			// Segunda entrada en representación compacta: el dato no es
			// un índice del pool, aunque ocupe los mismos cuatro bytes.
			binary.LittleEndian.PutUint16(b[48:], 1)
			binary.LittleEndian.PutUint16(b[50:], 0x0308)
			binary.LittleEndian.PutUint32(b[52:], 0xfffffffe)
		}
		// El chunk empieza en 64, pero entriesStart y cada offset son relativos.
		a := append(make([]byte, 64), b...)
		m := marcoRecursos{tipos: []string{"string"}, ids: map[string]uint32{}, porId: map[uint32]string{}}
		if err := m.leeBloque(a, 64, 24, len(b), claves); err != nil {
			t.Fatalf("flags %#x: %v", flag, err)
		}
		if !reflect.DeepEqual(m.ids, want) || m.porId[0x01010001] != "" {
			t.Fatalf("flags %#x: IDs %v, want %v with hole", flag, m.ids, want)
		}
	}
}

func TestMarcoOffsets16RechazaBloquesInvalidos(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		cambia func([]byte)
	}{
		{"sparse", func(b []byte) { b[9] = 1 }},
		{"ambos flags", func(b []byte) { b[9] = 3 }},
		{"flag no reconocido", func(b []byte) { b[9] = 0x80 }},
		{"IDs excedidos", func(b []byte) { binary.LittleEndian.PutUint32(b[12:], 65537) }},
		{"tabla pisa entradas", func(b []byte) { binary.LittleEndian.PutUint32(b[12:], 5) }},
		{"inicio enorme", func(b []byte) { binary.LittleEndian.PutUint32(b[16:], 0xfffffffc) }},
		{"inicio no alineado", func(b []byte) { binary.LittleEndian.PutUint32(b[16:], 33) }},
		{"offset cae fuera", func(b []byte) { binary.LittleEndian.PutUint16(b[24:], 0xfffe) }},
		{"valor incompleto", func(b []byte) { binary.LittleEndian.PutUint16(b[24:], 7) }},
		{"compacta y compleja", func(b []byte) { binary.LittleEndian.PutUint16(b[50:], 0x0309) }},
		{"clave fuera del pool", func(b []byte) { binary.LittleEndian.PutUint32(b[52:], 15) }},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			b := bloqueMarcoDenso(2)
			caso.cambia(b)
			m := marcoRecursos{tipos: []string{"string"}, ids: map[string]uint32{}, porId: map[uint32]string{}}
			if err := m.leeBloque(b, 0, 24, len(b), []string{"primero", "segundo"}); err == nil {
				t.Fatalf("se aceptó %s", caso.nombre)
			}
		})
	}
}
