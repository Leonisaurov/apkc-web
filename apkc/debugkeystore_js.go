//go:build js && wasm

package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"fmt"
	"syscall/js"
)

// Await a browser-native operation without blocking the worker's event loop.
// The private key is never posted to the page or exposed to guest code.
func esperarCryptoDebug(promesa js.Value) (js.Value, error) {
	type resultado struct {
		valor js.Value
		err   error
	}
	ch := make(chan resultado, 1)
	ok := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 {
			ch <- resultado{err: fmt.Errorf("Web Crypto devolvió una respuesta vacía")}
		} else {
			ch <- resultado{valor: args[0]}
		}
		return nil
	})
	no := js.FuncOf(func(_ js.Value, _ []js.Value) any {
		// Never include key material or an externally supplied exception in logs.
		ch <- resultado{err: fmt.Errorf("Web Crypto rechazó la generación o exportación de clave")}
		return nil
	})
	defer ok.Release()
	defer no.Release()
	promesa.Call("then", ok, no)
	r := <-ch
	return r.valor, r.err
}

// Use baseline Web Crypto RSA only for a NEW debug keystore in the trusted
// WASM worker. The key is extractable because JKS requires PKCS#8, not because
// it is shared outside the worker. Native and release use the same Go path.
func generarClaveDebugRSA() (clave *rsa.PrivateKey, err error) {
	defer func() {
		if recover() != nil {
			clave, err = nil, fmt.Errorf("no se pudo completar Web Crypto para la clave de depuración")
		}
	}()
	crypto := js.Global().Get("crypto")
	if crypto.IsUndefined() || crypto.IsNull() {
		return rsa.GenerateKey(rand.Reader, 2048)
	}
	subtle := crypto.Get("subtle")
	if subtle.IsUndefined() || subtle.IsNull() || subtle.Get("generateKey").Type() != js.TypeFunction ||
		subtle.Get("exportKey").Type() != js.TypeFunction {
		return rsa.GenerateKey(rand.Reader, 2048)
	}
	LogI("debug-keystore", "generating RSA 2048 with browser Web Crypto")
	e := js.Global().Get("Uint8Array").New(3)
	js.CopyBytesToJS(e, []byte{1, 0, 1})
	pair, err := esperarCryptoDebug(subtle.Call("generateKey", map[string]any{
		"name": "RSASSA-PKCS1-v1_5", "modulusLength": 2048,
		"publicExponent": e, "hash": "SHA-256",
	}, true, []any{"sign", "verify"}))
	if err != nil {
		return nil, err
	}
	key := pair.Get("privateKey")
	buffer, err := esperarCryptoDebug(subtle.Call("exportKey", "pkcs8", key))
	if err != nil {
		return nil, err
	}
	view := js.Global().Get("Uint8Array").New(buffer)
	n := view.Get("byteLength").Int()
	// A 2048-bit PKCS#8 RSA key is a small bounded DER object.
	if n <= 0 || n > 16*1024 {
		view.Call("fill", 0)
		return nil, fmt.Errorf("PKCS#8 de depuración tiene longitud inválida")
	}
	der := make([]byte, n)
	defer clear(der)
	copiados := js.CopyBytesToGo(der, view)
	view.Call("fill", 0)
	if copiados != n {
		return nil, fmt.Errorf("PKCS#8 de depuración incompleto")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, fmt.Errorf("PKCS#8 de depuración inválido")
	}
	rsaKey, ok := parsed.(*rsa.PrivateKey)
	if !ok || rsaKey.N.BitLen() != 2048 || rsaKey.E != 65537 || rsaKey.Validate() != nil {
		return nil, fmt.Errorf("la clave de depuración no cumple RSA 2048 e=65537")
	}
	LogI("debug-keystore", "RSA 2048 generated with browser Web Crypto")
	return rsaKey, nil
}
