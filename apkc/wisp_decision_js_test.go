//go:build js && wasm

package main

// El global que recibe la página debe entregar el token como string. Un uint64
// cruzaría el límite convertido a float64 (syscall/js/js.go:184-185) y perdería
// un bit por encima de 2^53. Esta prueba corre dentro del wasm real, con el
// registro de `init()` ya instalado, y comprueba el tipo que ve JavaScript.

import (
	"syscall/js"
	"testing"
)

func TestDecisionTokenGlobalEsStringJS(t *testing.T) {
	registro := js.Global().Get("apkcWispDecision")
	if registro.IsUndefined() {
		t.Fatal("el wasm no registró apkcWispDecision")
	}
	token := registro.Get("autorizar").Invoke(map[string]any{"relay": RelaysWISP()[0]})
	if token.Type() != js.TypeString {
		t.Fatalf("autorizar devolvió tipo %v, se esperaba string", token.Type())
	}
	t.Logf("token del global wasm=%q tipo=%v", token.String(), token.Type())
}
