package main

import (
	"strings"
	"testing"
)

func TestConnectivity34RechazaNivelAjeno(t *testing.T) {
	if _, err := loadConnectivity34Public(nil, t.TempDir(), 35); err == nil || !strings.Contains(err.Error(), "API 34") {
		t.Fatalf("error de nivel: %v", err)
	}
}
