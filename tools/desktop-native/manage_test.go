package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveRecordsVerifiesIdentityAndPreservesOthers(t *testing.T) {
	r := &registry{root: t.TempDir()}
	rows := []appRecord{{Paquete: "org.apkc.one", Nombre: "One"}, {Paquete: "org.apkc.two", Nombre: "Two"}}
	for i := range rows {
		b := []byte(rows[i].Nombre + " fixture")
		rows[i].SHA256 = digest(b)
		rows[i].Bytes = len(b)
		if e := os.MkdirAll(filepath.Dir(r.apk(rows[i])), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(r.apk(rows[i]), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	index, _ := json.Marshal(rows)
	if e := atomic(filepath.Join(r.root, "apps.json"), index); e != nil {
		t.Fatal(e)
	}
	wrong := rows[0]
	wrong.SHA256 = rows[1].SHA256
	if r.removeRecords([]appRecord{wrong}) == nil {
		t.Fatal("stale identity accepted")
	}
	if got, e := r.list(); e != nil || len(got) != 2 {
		t.Fatal(got, e)
	}
	if e := r.removeRecords(rows[:1]); e != nil {
		t.Fatal(e)
	}
	got, e := r.list()
	if e != nil || len(got) != 1 || got[0].Paquete != rows[1].Paquete {
		t.Fatal(got, e)
	}
	if _, e := os.Stat(r.apk(rows[0])); !os.IsNotExist(e) {
		t.Fatal("removed APK still present", e)
	}
	if e = r.removeRecords(got); e != nil {
		t.Fatal(e)
	}
	got, e = r.list()
	if e != nil || len(got) != 0 {
		t.Fatal(got, e)
	}
}
