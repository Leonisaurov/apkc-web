package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGattActualServerDiagnostic(t *testing.T) {
	old, oldd := radioVirtualInvocar, radioVirtualDisponible
	defer func() { radioVirtualInvocar = old; radioVirtualDisponible = oldd }()
	radioVirtualDisponible = func() bool { return true }
	const svc = "22b822e2-0191-4821-9e82-000000000001"
	const attr = "22b822e2-0191-4821-9e82-000000000002"
	id := 0
	sent := 0
	rpc := func(v any) (json.RawMessage, error) { return json.Marshal(v) }
	radioVirtualInvocar = func(op string, args map[string]any) (json.RawMessage, error) {
		switch op {
		case "estado":
			return rpc(map[string]any{"gatt": true, "radio": true, "permisos": map[string]bool{"connect": true, "scan": true, "advertise": true}})
		case "gattPublicar":
			return rpc(map[string]any{"servicio": svc})
		case "gattAnunciar":
			return rpc(map[string]any{"activo": true})
		case "gattSolicitud":
			if id >= 3 || id > sent {
				return rpc(map[string]any{"estado": "espera"})
			}
			id++
			q := map[string]any{"estado": "solicitud", "solicitud": fmt.Sprintf("00112233-4455-6677-8899-aabbccddee%02d", id), "tipo": "leer", "servicio": svc, "caracteristica": attr, "remoto": map[string]any{"direccion": "02:00:00:00:00:01", "virtual": true}}
			if id == 2 {
				q["tipo"] = "escribir"
				q["datos"] = []int{7, 0, 255}
			}
			return rpc(q)
		case "gattResponder":
			sent++
			t.Logf("reply %d: %v", sent, args)
			if args["estado"] != int32(0) {
				t.Fatalf("respuesta GATT inválida %v", args)
			}
			if sent == 2 {
				if _, ok := args["datos"]; ok {
					t.Fatal("escritura con datos de respuesta")
				}
			} else {
				v, ok := args["datos"].([]int)
				want := []int{13, 0, 254}
				if sent == 3 {
					want = []int{7, 0, 255}
				}
				if !ok || len(v) != 3 || v[0] != want[0] || v[1] != want[1] || v[2] != want[2] {
					t.Fatalf("respuesta %d = %v", sent, v)
				}
			}
			return rpc(map[string]any{"respondida": true})
		default:
			return nil, fmt.Errorf("unexpected %s", op)
		}
	}
	path := os.Getenv("APKC_GATT_SERVER_APK")
	if path == "" {
		t.Skip("requiere APK GATT sintética firmada")
	}
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	s, e := nuevaSesionPreviewConOpciones(b, opcionesPreview{permisos: []string{"android.permission.BLUETOOTH_CONNECT", "android.permission.BLUETOOTH_SCAN", "android.permission.BLUETOOTH_ADVERTISE"}})
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 8; i++ {
		if e = s.aplicaEvento(eventoUsuario{Tipo: ordenAvanzarTipo, Dato: "100"}); e != nil {
			t.Fatal(e)
		}
		t.Logf("tick %d, id=%d sent=%d, avisos=%v cola=%d", i, id, sent, s.m.avisos, len(s.m.cola))
	}
	j, _ := json.Marshal(s.m.capturas)
	t.Log(string(j))
	if sent != 3 || !strings.Contains(string(j), "GATT SERVER WRITE 1 7 0 255") || len(s.m.avisos) != 0 {
		t.Fatal("not complete")
	}
}
