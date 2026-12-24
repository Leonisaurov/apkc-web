package main

import "testing"

// Las tuplas de estos tests salieron de los APK reales medidos en §354 y se copiaron byte a byte.
// El guion de extracción vive fuera del repo, en ~/.cache/apkc-web/apps-reales-fase-a/extraer.py.

// F-Droid, classes.dex: L_COROUTINE/CoroutineDebuggingKt; tiene un solo campo estático y su
// encoded_array_item es `01 37 0b 7e`: tamaño 1, VALUE_STRING con dos bytes de índice. Los bytes
// little-endian `0b 7e` dan 32267, que es la cadena "_COROUTINE" del string_ids de ese dex.
func TestValoresEstaticosRealesFDroid(t *testing.T) {
	raw := []byte{0x01, 0x37, 0x0b, 0x7e}
	if got := anchoValor(raw[1]); got != 2 {
		t.Fatalf("anchoValor(0x37) = %d, quería 2", got)
	}
	valores, err := (&dexFile{raw: raw}).valoresEstaticos(0)
	if err != nil {
		t.Fatalf("valoresEstaticos: %v", err)
	}
	if len(valores) != 1 {
		t.Fatalf("%d valores, quería 1", len(valores))
	}
	if valores[0].valueType != valueString || valores[0].value != 32267 {
		t.Fatalf("valor #0 = (tipo %#x, valor %d), quería (0x17, 32267)",
			valores[0].valueType, valores[0].value)
	}
}

// NewPipe, classes.dex: Landroidx/compose/foundation/layout/SpacerKt; declara 8 campos
// estáticos y su encoded_array_item es `04 1e 1e 1e 04 0f`: 4 valores (tres null y un int 15).
func TestValoresEstaticosRealesNewPipe(t *testing.T) {
	raw := []byte{0x04, 0x1e, 0x1e, 0x1e, 0x04, 0x0f}
	valores, err := (&dexFile{raw: raw}).valoresEstaticos(0)
	if err != nil {
		t.Fatalf("valoresEstaticos: %v", err)
	}
	if len(valores) != 4 {
		t.Fatalf("%d valores, quería 4", len(valores))
	}
	quiero := []struct {
		tipo  byte
		valor uint64
	}{{valueNull, 0}, {valueNull, 0}, {valueNull, 0}, {valueInt, 15}}
	for i, q := range quiero {
		if valores[i].valueType != q.tipo || valores[i].value != q.valor {
			t.Errorf("valor #%d = (tipo %#x, valor %d), quería (%#x, %d)",
				i, valores[i].valueType, valores[i].value, q.tipo, q.valor)
		}
	}
	completos, err := completaValoresEstaticos(valores, 8)
	if err != nil {
		t.Fatalf("completaValoresEstaticos: %v", err)
	}
	if len(completos) != 8 {
		t.Fatalf("%d campos tras completar, quería 8", len(completos))
	}
	for i := 4; i < 8; i++ {
		if completos[i].valueType != valueNull {
			t.Errorf("campo #%d = %#x, quería VALUE_NULL", i, completos[i].valueType)
		}
	}
	if _, err := completaValoresEstaticos(valores, 3); err == nil {
		t.Error("sobrar valores no se rechazó")
	}
}

// AppCompat's MODE_NIGHT_UNSPECIFIED is VALUE_INT -100 encoded in one byte (`0x9c`).
// Keep that width so the interpreter can sign-extend it instead of seeing decimal 156.
func TestValorEnteroEstaticoConservaAnchoCodificado(t *testing.T) {
	raw := []byte{0x01, 0x04, 0x9c}
	valores, err := (&dexFile{raw: raw}).valoresEstaticos(0)
	if err != nil {
		t.Fatalf("valoresEstaticos: %v", err)
	}
	if len(valores) != 1 || valores[0].valueType != valueInt ||
		valores[0].value != 0x9c || valores[0].valueWidth != 1 {
		t.Fatalf("valor = %+v, want VALUE_INT payload 0x9c with width 1", valores)
	}
	if got := valorCodificado(valores[0].valueType, valores[0].value, valores[0].valueWidth); got != int32(-100) {
		t.Fatalf("decoded value = %v, want -100", got)
	}
}

func TestValorBooleanoEstaticoLeeValueArg(t *testing.T) {
	valores, err := (&dexFile{raw: []byte{0x01, 0x3f}}).valoresEstaticos(0)
	if err != nil {
		t.Fatalf("valoresEstaticos: %v", err)
	}
	if len(valores) != 1 || valores[0].valueType != valueBool || valores[0].value != 1 {
		t.Fatalf("valor = %+v, want VALUE_BOOLEAN=true from value_arg=1", valores)
	}
	if got := valorCodificado(valores[0].valueType, valores[0].value, valores[0].valueWidth); got != true {
		t.Fatalf("decoded value = %v, want true", got)
	}
	if _, err := (&dexFile{raw: []byte{0x01, 0x5f}}).valoresEstaticos(0); err == nil {
		t.Fatal("VALUE_BOOLEAN value_arg=2 was accepted")
	}
}

// Un array anidado se recorre de golpe: sin saltar sus dos valores, el lector confundiría el
// VALUE_STRING que viene detrás con el contenido del array.
func TestValoresEstaticosRealesArrayAnidado(t *testing.T) {
	raw := []byte{0x01, 0x1c, 0x02, 0x04, 0x07, 0x17, 0x05}
	if anchoValor(raw[1]) != anchoVariable {
		t.Fatal("VALUE_ARRAY no se marcó como de anchura variable")
	}
	valores, err := (&dexFile{raw: raw}).valoresEstaticos(0)
	if err != nil {
		t.Fatalf("valoresEstaticos: %v", err)
	}
	if len(valores) != 1 || valores[0].valueType != valueArray {
		t.Fatalf("leyó %d valores, quería un VALUE_ARRAY", len(valores))
	}
}
