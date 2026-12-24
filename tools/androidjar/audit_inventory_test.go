package main

// TestDumpSourceInventory is an opt-in, read-only diagnostic of the same
// parsed source model as leeFirmasOracle. It never invokes the JAR writer
// or emits an SDK. A caller must explicitly supply local source pins and a
// fresh JSON output path. Default unit tests skip the external inputs.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"sort"
	"testing"
)

type auditInventoryInput struct {
	Key, Path, SHA256 string
}
type auditInventoryMember struct {
	Kind, Name, Descriptor string
	Flags                  []uint16 // multiple source declarations may erase to same descriptor
}
type auditInventoryClass struct {
	Name       string
	Flags      uint16
	InnerFlags uint16
	Super      string
	Interfaces []string
	Members    []auditInventoryMember
}

func inventoryForAudit(a *api) []auditInventoryClass {
	classes := make([]auditInventoryClass, 0, len(a.clases))
	for _, c := range a.clases {
		records := map[string]*auditInventoryMember{}
		add := func(kind, name, desc string, flags uint16) {
			if flags&5 == 0 {
				return // same public/protected domain as leeFirmasOracle
			}
			key := kind + " " + name + " " + desc
			r := records[key]
			if r == nil {
				r = &auditInventoryMember{Kind: kind, Name: name, Descriptor: desc}
				records[key] = r
			}
			for _, old := range r.Flags {
				if old == flags {
					return
				}
			}
			r.Flags = append(r.Flags, flags)
		}
		for _, f := range c.campos {
			add("field", f.nombre, f.desc, f.access)
		}
		for _, m := range c.metodos {
			add("method", m.nombre, m.desc, m.access)
		}
		row := auditInventoryClass{
			Name: c.interno, Flags: c.access, InnerFlags: c.innerAccess,
			Super: c.super, Interfaces: c.interfaces, Members: []auditInventoryMember{},
		}
		for _, r := range records {
			sort.Slice(r.Flags, func(i, j int) bool { return r.Flags[i] < r.Flags[j] })
			row.Members = append(row.Members, *r)
		}
		sort.Slice(row.Members, func(i, j int) bool {
			x, y := row.Members[i], row.Members[j]
			return x.Kind+" "+x.Name+" "+x.Descriptor < y.Kind+" "+y.Name+" "+y.Descriptor
		})
		classes = append(classes, row)
	}
	sort.Slice(classes, func(i, j int) bool { return classes[i].Name < classes[j].Name })
	return classes
}

func TestDumpSourceInventory(t *testing.T) {
	in, out := os.Getenv("APKC_SOURCE_AUDIT_INPUT"), os.Getenv("APKC_SOURCE_AUDIT_OUTPUT")
	if in == "" && out == "" {
		t.Skip("opt-in source-only inventory inputs not provided")
	}
	if in == "" || out == "" {
		t.Fatal("both source audit paths are required")
	}
	data, err := os.ReadFile(in)
	if err != nil {
		t.Fatal(err)
	}
	var inputs []auditInventoryInput
	if err := json.Unmarshal(data, &inputs); err != nil || len(inputs) == 0 {
		t.Fatalf("source pins: %v", err)
	}
	result := map[string][]auditInventoryClass{}
	for _, input := range inputs {
		if input.Key == "" || result[input.Key] != nil {
			t.Fatal("empty or duplicate inventory key")
		}
		data, err := os.ReadFile(input.Path)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != input.SHA256 {
			t.Fatalf("source digest mismatch: %s", input.Key)
		}
		a, err := leeAPI(bytes.NewReader(data))
		if err != nil || len(a.clases) == 0 {
			t.Fatalf("source parser: %s: %v", input.Key, err)
		}
		result[input.Key] = inventoryForAudit(a)
	}
	data, err = json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.Write(append(data, '\n')); err != nil {
		t.Fatal(err)
	}
}

func TestInventoryForAuditSeparatesFieldsMethods(t *testing.T) {
	a, err := leeAPI(bytes.NewBufferString(`package demo {
  public class Thing {
    ctor public Thing();
    field public static final int SIZE = 2;
    field protected java.lang.String label;
    method public void set(java.lang.String);
    method private void hidden();
  }
}`))
	if err != nil {
		t.Fatal(err)
	}
	rows := inventoryForAudit(a)
	if len(rows) != 1 || rows[0].Name != "demo/Thing" || len(rows[0].Members) != 4 {
		t.Fatalf("audit source rows: %+v", rows)
	}
	counts := map[string]int{}
	for _, m := range rows[0].Members {
		counts[m.Kind]++
	}
	if counts["field"] != 2 || counts["method"] != 2 {
		t.Fatalf("field and method inventory: %+v", counts)
	}
}
