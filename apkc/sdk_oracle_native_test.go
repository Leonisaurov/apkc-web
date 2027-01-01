//go:build !js

package main

import (
	"os/exec"
	"testing"
)

// El oráculo nativo conserva exactamente la invocación de la herramienta del SDK.
func ejecutarOraculoSDK(t *testing.T, herramienta string, combinar bool, args ...string) ([]byte, error) {
	t.Helper()
	cmd := exec.Command(herramienta, args...)
	if combinar {
		return cmd.CombinedOutput()
	}
	return cmd.Output()
}
