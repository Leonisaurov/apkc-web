//go:build !js

package main

import (
	"crypto/rand"
	"crypto/rsa"
)

func generarClaveDebugRSA() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, 2048)
}
