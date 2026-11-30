package main

// Lectura hostil: entradas arbitrarias de un ZIP llegan a readDex (preview.go, previewestado.go)
// con la promesa de devolver error, no de tumbar la pestaña. En wasm int tiene 32 bits, así que un
// offset con el bit alto a uno se vuelve negativo al convertirlo y salta un guard como
// off+4 > len(raw); lo mismo pasa con un índice de tabla fuera de rango. Estas pruebas fijan que
// esos ficheros se rechazan con error y sin pánico.

import (
	"encoding/binary"
	"strings"
	"testing"
)

// dexMinimoHostil construye un dex de 0x90 bytes que readDex acepta sin error: una cadena
// "Lfoo;", un tipo, un proto sin parámetros y un map_list vacío. Cada prueba muta una copia para
// convertirlo en hostil, de modo que el fallo quede aislado en un solo campo de la cabecera o de
// una tabla, y no dependa del fixture grande de d8.
func dexMinimoHostil(t *testing.T) []byte {
	t.Helper()
	b := make([]byte, 0x90)
	copy(b[0:4], "dex\n")
	copy(b[4:7], "035")
	put32 := func(off int, v uint32) { binary.LittleEndian.PutUint32(b[off:], v) }
	put32(dexFileSizeAt, uint32(len(b)))
	put32(dexHeaderSizeAt, dexHeaderSize)
	put32(dexEndianAt, dexEndianTag)
	put32(dexMapOffAt, 0x8c)
	// las siete parejas de la cabecera: tamaño y offset desde 56
	put32(dexStringIdsOff+0, 1) // string_ids: una entrada en 0x70
	put32(dexStringIdsOff+4, 0x70)
	put32(dexStringIdsOff+8, 1) // type_ids: una entrada en 0x74
	put32(dexStringIdsOff+12, 0x74)
	put32(dexStringIdsOff+16, 1) // proto_ids: una entrada en 0x78
	put32(dexStringIdsOff+20, 0x78)
	put32(dexStringIdsOff+24, 0) // field_ids, vacía
	put32(dexStringIdsOff+28, 0x84)
	put32(dexStringIdsOff+32, 0) // method_ids, vacía
	put32(dexStringIdsOff+36, 0x84)
	put32(dexStringIdsOff+40, 0) // class_defs, vacía
	put32(dexStringIdsOff+44, 0x84)
	put32(dexStringIdsOff+48, 8) // data: 8 bytes desde 0x84
	put32(dexStringIdsOff+52, 0x84)
	// las tablas
	put32(0x70, 0x84) // string_ids[0] apunta al string_data_item
	put32(0x74, 0)    // type_ids[0] nombra la cadena 0
	put32(0x78, 0)    // proto shorty_idx
	put32(0x7c, 0)    // proto return_type_idx
	put32(0x80, 0)    // proto params_off
	// string_data_item: cuenta utf-16 5, "Lfoo;" y terminador
	b[0x84] = 5
	copy(b[0x85:0x8a], "Lfoo;")
	b[0x8a] = 0
	// map_list vacía en 0x8c
	put32(0x8c, 0)
	if _, err := readDex(b); err != nil {
		t.Fatalf("the minimal dex is not a valid baseline: %v", err)
	}
	return b
}

// errorHostil exige que readDex devuelva error y no pánico. El pánico se convierte en fallo
// explícito del test: la prueba no puede confundir "se rechazó" con "se cayó".
func errorHostil(t *testing.T, b []byte) error {
	t.Helper()
	var err error
	panico := false
	func() {
		defer func() {
			if r := recover(); r != nil {
				panico = true
				t.Errorf("readDex panicked instead of returning an error: %v", r)
			}
		}()
		_, err = readDex(b)
	}()
	if panico {
		t.FailNow()
	}
	if err == nil {
		t.Fatal("readDex accepted a hostile dex")
	}
	return err
}

func TestDexHostilMapOffsetAlto(t *testing.T) {
	b := dexMinimoHostil(t)
	binary.LittleEndian.PutUint32(b[dexMapOffAt:], 0x80000000)
	if err := errorHostil(t, b); !strings.Contains(err.Error(), "map_list") {
		t.Errorf("the refusal %q does not name the map_list offset", err)
	}
}

func TestDexHostilTablaFueraDeFichero(t *testing.T) {
	b := dexMinimoHostil(t)
	binary.LittleEndian.PutUint32(b[dexStringIdsOff+4:], 0x80000000)
	if err := errorHostil(t, b); !strings.Contains(err.Error(), "string_ids") {
		t.Errorf("the refusal %q does not name the table that ran past the file", err)
	}
}

func TestDexHostilTablaConTamanoDesbordado(t *testing.T) {
	b := dexMinimoHostil(t)
	binary.LittleEndian.PutUint32(b[dexStringIdsOff:], 0xffffffff)
	if err := errorHostil(t, b); !strings.Contains(err.Error(), "string_ids") {
		t.Errorf("the refusal %q does not name the table whose count overflows", err)
	}
}

func TestDexHostilIndiceTipoFueraDeRango(t *testing.T) {
	b := dexMinimoHostil(t)
	binary.LittleEndian.PutUint32(b[0x7c:], 0xffffffff) // return_type_idx del proto
	if err := errorHostil(t, b); !strings.Contains(err.Error(), "return type") {
		t.Errorf("the refusal %q does not name the out-of-range type index", err)
	}
}

func TestDexHostilIndiceCadenaFueraDeRango(t *testing.T) {
	b := dexMinimoHostil(t)
	binary.LittleEndian.PutUint32(b[0x74:], 0xffffffff) // type_ids[0] -> cadena inexistente
	if err := errorHostil(t, b); !strings.Contains(err.Error(), "string index") {
		t.Errorf("the refusal %q does not name the out-of-range string index", err)
	}
}

func TestDexHostilUlebFueraDeFichero(t *testing.T) {
	b := dexMinimoHostil(t)
	binary.LittleEndian.PutUint32(b[0x70:], 0x80000000) // string_ids[0] -> offset alto
	if err := errorHostil(t, b); !strings.Contains(err.Error(), "uleb128") {
		t.Errorf("the refusal %q does not name the uleb128 that ran past the file", err)
	}
}
