package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const nfcAOSP28Revision = "6549309f6c473b792ec62d1aebadec62bcf07827"

var nfcLeaves28 = [...]string{
	"IsoDep", "MifareClassic", "MifareUltralight", "Ndef", "NdefFormatable",
	"NfcA", "NfcB", "NfcBarcode", "NfcF", "NfcV",
}

func hasExactAPIInterface(c *apiClase, expected string) bool {
	for _, name := range c.interfaces {
		if name == expected {
			return true
		}
	}
	return false
}

// Doclava hides BasicTagTechnology. The ten concrete public leaves need its
// public JVM declarations in a compile-only JAR that omits the hidden parent.
// Verify pinned Apache framework sources, not declarations from the SDK oracle.
func loadNFCInherited28(a *api, directory string, level int) error {
	if level != 28 {
		return fmt.Errorf("la proyección pública NFC está fijada solo para API 28")
	}
	manifest, err := aospFijado.ReadFile("aosp/28-nfc-inherited.sha256")
	if err != nil {
		return err
	}
	if err := verificaFuentes(directory, string(manifest)); err != nil {
		return err
	}
	base, err := os.ReadFile(filepath.Join(directory, "BasicTagTechnology.java"))
	if err != nil {
		return err
	}
	if strings.Count(string(base), "abstract class BasicTagTechnology implements TagTechnology") != 1 {
		return fmt.Errorf("la clase NFC interna no coincide")
	}
	for _, decl := range []string{"public Tag getTag()", "public boolean isConnected()", "public void connect() throws IOException", "public void close() throws IOException"} {
		if strings.Count(string(base), decl) != 1 {
			return fmt.Errorf("declaración NFC pública inesperada: %s", decl)
		}
	}
	all := make([]*apiClase, 0, len(nfcLeaves28))
	const pkg = "android.nfc.tech."
	const intf = "android/nfc/tech/TagTechnology"
	if a.clases[pkg+"BasicTagTechnology"] != nil {
		return fmt.Errorf("la clase NFC interna no debe emitirse")
	}
	type member struct {
		name, desc string
		io         bool
	}
	methods := []member{{"getTag", "()Landroid/nfc/Tag;", false}, {"isConnected", "()Z", false},
		{"connect", "()V", true}, {"close", "()V", true}}
	for _, leaf := range nfcLeaves28 {
		decl, err := os.ReadFile(filepath.Join(directory, leaf+".java"))
		if err != nil {
			return err
		}
		src := string(decl)
		c := a.clases[pkg+leaf]
		if strings.Count(src, "public final class "+leaf+" extends BasicTagTechnology") != 1 ||
			c == nil || c.esInterfaz || c.access&0x11 != 0x11 || !hasExactAPIInterface(c, intf) {
			return fmt.Errorf("declaración NFC concreta inesperada: %s", leaf)
		}
		for _, m := range methods {
			for _, existing := range c.metodos {
				if existing.nombre == m.name && existing.desc == m.desc {
					return fmt.Errorf("miembro NFC ya declarado: %s.%s", leaf, m.name)
				}
			}
		}
		all = append(all, c)
	}
	// Validate all sources/classes above before mutating the public catalog.
	for _, c := range all {
		for _, m := range methods {
			entry := &apiMetodo{nombre: m.name, desc: m.desc, access: 1}
			if m.io {
				entry.exceptions = []string{"java/io/IOException"}
			}
			c.metodos = append(c.metodos, entry)
		}
	}
	return nil
}
