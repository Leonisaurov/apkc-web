package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func proyectaBackupPublico(a *api, dir string, level int) error {
	if level != 27 && level != 28 {
		return fmt.Errorf("helpers históricos solo API27/28")
	}
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-legacy-backup.sha256", level))
	if err != nil {
		return err
	}
	if err = verificaFuentes(dir, string(man)); err != nil {
		return err
	}
	source, err := os.ReadFile(filepath.Join(dir, "FileBackupHelperBase.java"))
	if err != nil {
		return err
	}
	s := string(source)
	if !strings.Contains(s, "\npackage android.app.backup;") || !strings.Contains(s, "Licensed under the Apache License") ||
		strings.Count(s, "\n    public void writeNewStateDescription(ParcelFileDescriptor fd) {") != 1 {
		return fmt.Errorf("declaración de supertipo inesperada")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "backup-public-oracle.txt"))
	if err != nil {
		return err
	}
	p, err := leeAPI(strings.NewReader(string(raw)))
	if err != nil {
		return err
	}
	for _, name := range []string{"FileBackupHelper", "SharedPreferencesBackupHelper"} {
		data, err := os.ReadFile(filepath.Join(dir, name+".java"))
		if err != nil {
			return err
		}
		text := string(data)
		if !strings.Contains(text, "\npackage android.app.backup;") || !strings.Contains(text, "Licensed under the Apache License") ||
			!strings.Contains(text, "\npublic class "+name+" extends FileBackupHelperBase implements BackupHelper {") ||
			strings.Contains(text, "\n    public void writeNewStateDescription(") {
			return fmt.Errorf("herencia de %s no demostrada", name)
		}
		key := "android.app.backup." + name
		d, oracle := a.clases[key], p.clases[key]
		if d == nil || oracle == nil || d.interno != oracle.interno {
			return fmt.Errorf("helper público ausente")
		}
		m := &apiMetodo{nombre: "writeNewStateDescription", desc: "(Landroid/os/ParcelFileDescriptor;)V", access: 1}
		count := 0
		for _, o := range oracle.metodos {
			if o.nombre == m.nombre && o.desc == m.desc && o.access == m.access {
				count++
			}
		}
		if count != 1 {
			return fmt.Errorf("firma no concordante")
		}
		for _, o := range d.metodos {
			if o.nombre == m.nombre {
				return fmt.Errorf("firma ya presente")
			}
		}
		d.metodos = append(d.metodos, m)
	}
	return nil
}
