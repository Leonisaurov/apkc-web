// Copia del APK instalado y la última identidad abierta, análogas al launcher
// de Studio. La exportación se elige en el host y nunca expone el filesystem.
package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type lastAPK struct{ Package, SHA256 string }

func (r *registry) saveLast(pkg string) error {
	rec, e := r.findRecord(pkg)
	if e != nil {
		return e
	}
	b, e := json.Marshal(lastAPK{rec.Paquete, rec.SHA256})
	if e != nil {
		return e
	}
	return atomic(filepath.Join(r.root, "last-apk.json"), b)
}
func (r *registry) lastRecord() (appRecord, error) {
	var last lastAPK
	root, e := os.OpenRoot(r.root)
	if e != nil {
		return appRecord{}, e
	}
	defer root.Close()
	f, e := root.Open("last-apk.json")
	if e != nil {
		return appRecord{}, errors.New("No hay una última APK verificada")
	}
	defer f.Close()
	b, e := readBounded(f, 4096)
	if e != nil {
		return appRecord{}, e
	}
	if e = json.Unmarshal(b, &last); e != nil {
		return appRecord{}, e
	}
	a, e := r.findRecord(last.Package)
	if e != nil {
		return a, e
	}
	if a.SHA256 != last.SHA256 {
		return a, errors.New("La última APK cambió; elige su ficha")
	}
	return a, nil
}
func (a *frontend) openLast() {
	rec, e := a.reg.lastRecord()
	if e != nil {
		a.err(e)
		return
	}
	a.open(rec.Paquete)
}
func (a *frontend) exportInstalled() {
	if a.running == "" || a.saving {
		a.say("Abre la APK que deseas exportar")
		return
	}
	rec, e := a.reg.findRecord(a.running)
	if e != nil {
		a.err(e)
		return
	}
	a.saving = true
	path := pick(a.window, true, filepath.Base(rec.Nombre)+".apk")
	a.saving = false
	if path == "" {
		return
	}
	f, e := os.Open(a.reg.apk(rec))
	if e != nil {
		a.err(e)
		return
	}
	defer f.Close()
	b, e := readBounded(f, maxAPK)
	if e != nil {
		a.err(e)
		return
	}
	if len(b) != rec.Bytes || digest(b) != rec.SHA256 {
		a.err(errors.New("bytes instalados alterados"))
		return
	}
	if e = atomic(path, b); e != nil {
		a.err(e)
		return
	}
	a.say("Copia del APK guardada y SHA-256 verificado")
	trace(map[string]any{"apkExportadoHost": map[string]any{"paquete": rec.Paquete, "sha256": rec.SHA256, "bytes": rec.Bytes}})
}
