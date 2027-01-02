package main

import (
	"strings"
	"testing"
)

func TestPermissionsByIdentity(t *testing.T) {
	r, e := newRegistry(t.TempDir(), "/bin/false")
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	a := appRecord{Paquete: "test.package", SHA256: strings.Repeat("a", 64)}
	p := "android.permission.READ_EXTERNAL_STORAGE"
	if e = r.storePermissions(a, []string{p}, []string{p}); e != nil {
		t.Fatal(e)
	}
	got, e := r.permissionDecision(a)
	if e != nil || len(got) != 1 || got[0] != p {
		t.Fatal(got, e)
	}
	a.SHA256 = strings.Repeat("b", 64)
	got, e = r.permissionDecision(a)
	if e != nil || len(got) != 0 {
		t.Fatal(got, e)
	}
	if r.storePermissions(a, []string{"android.permission.CAMERA"}, []string{p}) == nil {
		t.Fatal("concedió permiso no declarado")
	}
	if validGranted([]string{p, p}, []string{p}) {
		t.Fatal("duplicados")
	}
}
