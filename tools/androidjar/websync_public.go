package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func proyectaWebSyncPublico(a *api, dir string, level int) error {
	if level != 27 && level != 28 {
		return fmt.Errorf("WebSync solo fijado para API27/28")
	}
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-legacy-websync.sha256", level))
	if err != nil {
		return err
	}
	if err = verificaFuentes(dir, string(man)); err != nil {
		return err
	}
	read := func(name string) (string, error) { b, e := os.ReadFile(filepath.Join(dir, name)); return string(b), e }
	src, err := read("WebSyncManager.java")
	if err != nil {
		return err
	}
	leaf, err := read("CookieSyncManager.java")
	if err != nil {
		return err
	}
	for _, s := range []string{src, leaf} {
		if !strings.Contains(s, "\npackage android.webkit;") || !strings.Contains(s, "Licensed under the Apache License") {
			return fmt.Errorf("fuente WebSync inesperada")
		}
	}
	if !strings.Contains(src, "\nabstract class WebSyncManager implements Runnable {") ||
		strings.Count(src, "\n    public void run() {") != 1 ||
		!strings.Contains(leaf, "\npublic final class CookieSyncManager extends WebSyncManager {") ||
		strings.Contains(leaf, "\n    public void run() {") {
		return fmt.Errorf("herencia WebSync no demostrada")
	}
	raw, err := read("websync-public-oracle.txt")
	if err != nil {
		return err
	}
	pub, err := leeAPI(strings.NewReader(raw))
	if err != nil {
		return err
	}
	key := "android.webkit.CookieSyncManager"
	d, p := a.clases[key], pub.clases[key]
	if d == nil || p == nil || d.interno != p.interno {
		return fmt.Errorf("CookieSyncManager público ausente")
	}
	m := &apiMetodo{nombre: "run", desc: "()V", access: 1}
	count := 0
	for _, o := range p.metodos {
		if o.nombre == m.nombre && o.desc == m.desc && o.access == m.access {
			count++
		}
	}
	if count != 1 {
		return fmt.Errorf("firma WebSync no concordante")
	}
	for _, o := range d.metodos {
		if o.nombre == m.nombre {
			return fmt.Errorf("firma ya presente")
		}
	}
	d.metodos = append(d.metodos, m)
	return nil
}
