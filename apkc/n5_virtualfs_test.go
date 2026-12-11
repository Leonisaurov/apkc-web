package main

import (
	"errors"
	"io/fs"
	"testing"
)

func TestN5ROMReadlink(t *testing.T) {
	const base = "/data/data/com.termux"
	const dir = base + "/files/usr/bin"
	m := maquinaDeStubs()
	m.apkPackage = "com.termux"
	m.rom = &romDalvik{almacen: "/storage/emulated/0", arbol: make(map[string]*romNodo)}
	for _, p := range []string{"/data", "/data/data", base, base + "/files", base + "/files/usr", dir} {
		m.rom.pone(p, true, "")
	}
	m.rom.pone(dir+"/regular", false, "file")
	f := filesystemVirtualDalvik{maquina: m}
	if err := f.Symlink("missing", dir+"/dangling"); err != nil {
		t.Fatal(err)
	}
	if got, err := f.Readlink(dir + "/dangling"); err != nil || got != "missing" {
		t.Fatalf("dangling: %q %v", got, err)
	}
	for p, want := range map[string]error{dir + "/regular": fs.ErrInvalid, dir + "/absent": fs.ErrNotExist, "/data/data/com.other/files/link": fs.ErrPermission, "relative": fs.ErrInvalid} {
		if _, err := f.Readlink(p); !errors.Is(err, want) {
			t.Errorf("%s: %v want %v", p, err, want)
		}
	}
}
