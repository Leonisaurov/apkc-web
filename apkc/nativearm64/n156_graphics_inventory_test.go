package nativearm64

import (
	"bytes"
	"debug/elf"
	"sort"
	"strings"
	"testing"
)

// Route inventory is derived from the actual APK, not a promised compatibility
// percentage. Entries routed to partial adapters may still fail for some enums.
func TestN156OriginalGraphicsInventory(t *testing.T) {
	lib := loadN156OriginalGodot(t)
	f, e := elf.NewFile(bytes.NewReader(lib))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	symbols, e := f.ImportedSymbols()
	if e != nil {
		t.Fatal(e)
	}
	seen := map[string]bool{}
	for _, s := range symbols {
		if strings.HasPrefix(s.Name, "gl") && len(s.Name) > 2 && s.Name[2] >= 'A' && s.Name[2] <= 'Z' {
			seen[s.Name] = true
		}
	}
	if len(seen) != 122 {
		t.Fatal("unexpected original GLES import inventory", len(seen))
	}
	var routed, unrouted []string
	for name := range seen {
		if renderImport(name) {
			routed = append(routed, name)
		} else {
			unrouted = append(unrouted, name)
		}
	}
	sort.Strings(routed)
	sort.Strings(unrouted)
	t.Logf("Original direct GLES imports=%d routed=%d unrouted=%d (static routing, not full compatibility)", len(seen), len(routed), len(unrouted))
	t.Logf("ROUTED:\n%s", strings.Join(routed, "\n"))
	t.Logf("UNROUTED:\n%s", strings.Join(unrouted, "\n"))
}
