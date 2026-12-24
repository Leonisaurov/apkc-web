package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func proyectaKeySetPublico(a *api, dir string, level int) error {
	if level != 27 && level != 28 {
		return fmt.Errorf("KeySet solo fijado para API27/28")
	}
	manifest, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-legacy-keyset.sha256", level))
	if err != nil {
		return err
	}
	if err = verificaFuentes(dir, string(manifest)); err != nil {
		return err
	}
	source, err := os.ReadFile(filepath.Join(dir, "ConcurrentHashMap.java"))
	if err != nil {
		return err
	}
	s := string(source)
	if !strings.Contains(s, "\npackage java.util.concurrent;\n") || !strings.Contains(s, "Classpath") {
		return fmt.Errorf("fuente KeySet inesperada")
	}
	_, parent, ok := strings.Cut(s, "\n    abstract static class CollectionView<K,V,E>\n")
	if !ok {
		return fmt.Errorf("CollectionView fuente ausente")
	}
	parent, leaf, ok := strings.Cut(parent, "\n    public static class KeySetView<K,V> extends CollectionView<K,V,K>\n")
	if !ok {
		return fmt.Errorf("KeySetView no hereda de CollectionView")
	}
	if strings.Count(parent, "\n        public ConcurrentHashMap<K,V> getMap() {") != 1 ||
		strings.Contains(leaf, "\n        public ConcurrentHashMap<K,V> getMap() {") {
		return fmt.Errorf("origen de getMap no demostrado")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "keyset-public-oracle.txt"))
	if err != nil {
		return err
	}
	pub, err := leeAPI(strings.NewReader(string(raw)))
	if err != nil {
		return err
	}
	key := "java.util.concurrent.ConcurrentHashMap.KeySetView"
	dst, p := a.clases[key], pub.clases[key]
	if dst == nil || p == nil || dst.interno != p.interno {
		return fmt.Errorf("KeySetView público ausente")
	}
	// Use the source declaration's erased public type; the hidden superclass
	// exists in API27 but has no method declarations, and is absent in API28.
	// Only project the missing getMap; all nine other oracle differences were
	// demonstrated accessible via inheritance by javac with the actual JAR.
	method := &apiMetodo{nombre: "getMap", desc: "()Ljava/util/concurrent/ConcurrentHashMap;", access: 1}
	matches := 0
	for _, m := range p.metodos {
		if m.nombre == method.nombre && m.desc == method.desc && m.access == method.access {
			matches++
		}
	}
	if matches != 1 {
		return fmt.Errorf("getMap fuente no coincide con API pública")
	}
	for _, m := range dst.metodos {
		if m.nombre == method.nombre {
			return fmt.Errorf("getMap ya declarado")
		}
	}
	dst.metodos = append(dst.metodos, method)
	return nil
}
