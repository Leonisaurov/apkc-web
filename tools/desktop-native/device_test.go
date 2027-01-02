package main

import (
	"reflect"
	"testing"
)

func TestDeviceSettingsRoundTrip(t *testing.T) {
	r := &registry{root: t.TempDir()}
	d, e := r.deviceSettings()
	if e != nil || d.Locale != "" || len(d.Features) != 0 {
		t.Fatal(d, e)
	}
	d = deviceSettings{Locale: "es-MX", Features: []string{"android.hardware.type.watch"}}
	if e = r.saveDevice(d); e != nil {
		t.Fatal(e)
	}
	got, e := r.deviceSettings()
	if e != nil || !reflect.DeepEqual(got, d) {
		t.Fatal(got, e)
	}
	for _, bad := range []deviceSettings{{Locale: "../../etc"}, {Features: []string{"--rom"}}, {Features: []string{"hello world"}}} {
		if r.saveDevice(bad) == nil {
			t.Fatal("invalid accepted", bad)
		}
	}
	got, e = r.deviceSettings()
	if e != nil || !reflect.DeepEqual(got, d) {
		t.Fatal("previous overwritten", got, e)
	}
}
