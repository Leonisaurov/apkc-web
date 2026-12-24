package main

import (
	"archive/zip"
	"os"
	"testing"
)

// TestReadDexComposeRealNamesBeyondU16 puede apuntar a un APK Compose real con
// APKC_COMPOSE_APK. La muestra de comprobación tiene 86.051 cadenas en classes.dex,
// por lo que contrasta los nombres que se rompían al truncar name_idx a 16 bits.
func TestReadDexComposeRealNamesBeyondU16(t *testing.T) {
	apk := os.Getenv("APKC_COMPOSE_APK")
	if apk == "" {
		t.Skip("set APKC_COMPOSE_APK to a real Compose APK with a large string pool")
	}
	z, err := zip.OpenReader(apk)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()

	dxs, porClase, _, err := dexDelApkConNombres(&z.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const actividad = "Landroidx/activity/ComponentActivity;"
	const claseCore = "Landroidx/core/app/ComponentActivity;"
	d := porClase[actividad]
	if d == nil {
		t.Fatalf("the APK does not contain %s", actividad)
	}
	if cantidad := d.tableOff["string_ids"][0]; cantidad <= 1<<16 {
		t.Fatalf("the fixture has %d string_ids; it must exceed 65.536 to exercise uint32 name_idx", cantidad)
	}
	metodoEncontrado := false
	for _, ref := range d.methods {
		if ref.owner == actividad && ref.name == "getLifecycle" &&
			descDeProto(ref.proto) == "()Landroidx/lifecycle/Lifecycle;" {
			metodoEncontrado = true
			break
		}
	}
	if !metodoEncontrado {
		t.Fatal("getLifecycle was not resolved from the large DEX string pool")
	}
	programa, err := cargaPrograma(dxs...)
	if err != nil {
		t.Fatal(err)
	}
	if programa.clases[actividad].metodos["getLifecycle()Landroidx/lifecycle/Lifecycle;"] == nil {
		t.Fatal("getLifecycle was not attached to ComponentActivity's class data")
	}
	if programa.clases[claseCore] == nil {
		t.Fatalf("the APK does not contain %s", claseCore)
	}
	dCore := porClase[claseCore]
	if dCore == nil {
		t.Fatalf("the APK does not contain %s", claseCore)
	}
	var campoLifecycle bool
	for _, ref := range dCore.fields {
		if ref.owner == claseCore && ref.name == "lifecycleRegistry" &&
			ref.typeOf == "Landroidx/lifecycle/LifecycleRegistry;" {
			campoLifecycle = true
			break
		}
	}
	if !campoLifecycle {
		t.Fatal("lifecycleRegistry was not resolved from the large DEX string pool")
	}
}
