package main

import (
	"archive/zip"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

type moduloPlanAAB struct {
	Nombre       string   `json:"nombre"`
	Tipo         string   `json:"tipo"`
	Entrega      string   `json:"entrega"`
	Fusing       string   `json:"fusing"`
	Condiciones  []string `json:"condiciones,omitempty"`
	Dependencias []string `json:"dependencias,omitempty"`
	Incluido     bool     `json:"incluido"`
	Motivo       string   `json:"motivo"`
}

type planAAB struct {
	Version       int             `json:"version"`
	SDK           int             `json:"sdk"`
	Seleccionados []string        `json:"seleccionados"`
	Modulos       []moduloPlanAAB `json:"modulos"`
}

// inventarioModulosAAB lee únicamente la estructura necesaria para seleccionar módulos. Valida
// nombres, límites ZIP y manifests antes de producir un plan; no extrae código ni recursos.
func inventarioModulosAAB(entrada string) (map[string]resumenModuloAAB, error) {
	zr, err := zip.OpenReader(entrada)
	if err != nil {
		return nil, fmt.Errorf("no se pudo abrir el AAB como ZIP: %w", err)
	}
	defer zr.Close()
	if len(zr.File) > maxZipEntradasAAB {
		return nil, fmt.Errorf("el bundle tiene %d entradas; el límite seguro es %d", len(zr.File), maxZipEntradasAAB)
	}
	vistos := map[string]bool{}
	modulos := map[string]bool{}
	paquetesAssets := map[string]bool{}
	manifiestos := map[string][]byte{}
	var total, totalManifiestos uint64
	hayConfig, hayManifestBase := false, false
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name, err := validaEntradaZipAAB(f, vistos, &total)
		if err != nil {
			return nil, err
		}
		if name == "BundleConfig.pb" {
			hayConfig = true
			continue
		}
		if strings.HasPrefix(name, "META-INF/") || strings.HasPrefix(name, "BUNDLE-METADATA/") {
			continue
		}
		modulo, rel, ok := strings.Cut(name, "/")
		if !ok {
			return nil, fmt.Errorf("entrada de bundle fuera de un módulo: %s", name)
		}
		if modulo == "base" {
			if rel == "manifest/AndroidManifest.xml" {
				hayManifestBase = true
			}
			continue
		}
		modulos[modulo] = true
		if rel == "assets.pb" {
			paquetesAssets[modulo] = true
		}
		if rel != "manifest/AndroidManifest.xml" {
			continue
		}
		if f.UncompressedSize64 > maxManifiestoAAB {
			return nil, fmt.Errorf("%s supera el límite de 8 MiB para un manifest de módulo", name)
		}
		totalManifiestos += f.UncompressedSize64
		if totalManifiestos > maxManifiestosAAB {
			return nil, fmt.Errorf("los manifests de módulos adicionales superan el límite de 64 MiB")
		}
		r, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("no se pudo abrir %s: %w", name, err)
		}
		manifest, readErr := io.ReadAll(io.LimitReader(r, maxManifiestoAAB+1))
		closeErr := r.Close()
		if readErr != nil {
			return nil, fmt.Errorf("no se pudo leer %s: %w", name, readErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("no se pudo cerrar %s: %w", name, closeErr)
		}
		if len(manifest) > maxManifiestoAAB || uint64(len(manifest)) != f.UncompressedSize64 {
			return nil, fmt.Errorf("%s no coincide con el tamaño declarado por el ZIP", name)
		}
		manifiestos[modulo] = manifest
	}
	if !hayConfig || !hayManifestBase {
		return nil, fmt.Errorf("el ZIP no contiene BundleConfig.pb y base/manifest/AndroidManifest.xml; no se reconoce como Android App Bundle")
	}
	ids := make([]string, 0, len(modulos))
	for id := range modulos {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := make(map[string]resumenModuloAAB, len(ids))
	for _, id := range ids {
		manifest, ok := manifiestos[id]
		if !ok {
			return nil, fmt.Errorf("el módulo %s no contiene manifest/AndroidManifest.xml", id)
		}
		resumen, err := resumenManifiestoModuloAAB(manifest, paquetesAssets[id])
		if err != nil {
			return nil, fmt.Errorf("el módulo %s no se puede clasificar: %w", id, err)
		}
		result[id] = resumen
	}
	return result, nil
}

func planificarModulosAAB(modulos map[string]resumenModuloAAB, sdk int, solicitados []string) (planAAB, error) {
	if sdk < 1 {
		return planAAB{}, fmt.Errorf("el perfil requiere un nivel SDK mayor que cero")
	}
	if modulos == nil {
		modulos = map[string]resumenModuloAAB{}
	}
	ids := make([]string, 0, len(modulos))
	for id := range modulos {
		if id == "" || id == "base" {
			return planAAB{}, fmt.Errorf("identificador de módulo inválido %q", id)
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	requested := map[string]bool{}
	for _, id := range solicitados {
		id = strings.TrimSpace(id)
		if id == "" || id == "base" {
			continue
		}
		if _, ok := modulos[id]; !ok {
			return planAAB{}, fmt.Errorf("el AAB no contiene el módulo solicitado %q", id)
		}
		requested[id] = true
	}
	selected := map[string]bool{"base": true}
	reasons := map[string]string{"base": "siempre incluido"}
	for _, id := range ids {
		m := modulos[id]
		want := requested[id]
		switch {
		case strings.HasPrefix(m.entrega, "install-time"):
			matches, why, err := coincideCondicionesSDK(m, sdk)
			if err != nil {
				reasons[id] = "condición no evaluada: " + err.Error()
			} else if matches {
				selected[id] = true
				if want {
					reasons[id] = "incluido por install-time; también solicitado"
				} else {
					reasons[id] = why
				}
			} else {
				reasons[id] = why
				if want {
					return planAAB{}, fmt.Errorf("el módulo solicitado %s no coincide con el perfil SDK %d: %s", id, sdk, why)
				}
			}
		case m.entrega == "on-demand" || strings.HasPrefix(m.entrega, "on-demand ") ||
			m.entrega == "fast-follow" && m.tipo == "asset pack":
			if want {
				selected[id] = true
				reasons[id] = "incluido por selección explícita"
			} else {
				reasons[id] = "requiere selección explícita"
			}
		default:
			reasons[id] = "entrega sin regla de selección compatible: " + m.entrega
		}
	}
	for id := range requested {
		if !selected[id] {
			return planAAB{}, fmt.Errorf("el módulo %s no se pudo seleccionar: %s", id, reasons[id])
		}
	}
	if err := cierraDependenciasAAB(modulos, selected, reasons, sdk); err != nil {
		return planAAB{}, err
	}
	selectedIDs := make([]string, 0, len(selected))
	for id := range selected {
		selectedIDs = append(selectedIDs, id)
	}
	sort.Strings(selectedIDs)
	result := planAAB{Version: 1, SDK: sdk, Seleccionados: selectedIDs}
	for _, id := range ids {
		m := modulos[id]
		result.Modulos = append(result.Modulos, moduloPlanAAB{
			Nombre: id, Tipo: m.tipo, Entrega: m.entrega, Fusing: m.fusion, Condiciones: append([]string(nil), m.condiciones...),
			Dependencias: append([]string(nil), m.dependencias...), Incluido: selected[id], Motivo: reasons[id],
		})
	}
	return result, nil
}

func coincideCondicionesSDK(m resumenModuloAAB, sdk int) (bool, string, error) {
	minSDK, maxSDK := 0, 0
	for _, condition := range m.condiciones {
		name, value, ok := strings.Cut(condition, "=")
		if !ok {
			return false, "", fmt.Errorf("%s", condition)
		}
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 {
			return false, "", fmt.Errorf("valor inválido %q en %s", value, name)
		}
		switch name {
		case "min-sdk":
			if minSDK != 0 {
				return false, "", fmt.Errorf("condición min-sdk duplicada")
			}
			minSDK = n
		case "max-sdk":
			if maxSDK != 0 {
				return false, "", fmt.Errorf("condición max-sdk duplicada")
			}
			maxSDK = n
		default:
			return false, "", fmt.Errorf("%s aún requiere datos de dispositivo", name)
		}
	}
	if minSDK != 0 && maxSDK != 0 && minSDK > maxSDK {
		return false, "", fmt.Errorf("min-sdk=%d supera max-sdk=%d", minSDK, maxSDK)
	}
	if minSDK != 0 && sdk < minSDK {
		return false, fmt.Sprintf("SDK %d menor que min-sdk=%d", sdk, minSDK), nil
	}
	if maxSDK != 0 && sdk > maxSDK {
		return false, fmt.Sprintf("SDK %d mayor que max-sdk=%d", sdk, maxSDK), nil
	}
	return true, fmt.Sprintf("condiciones SDK satisfechas para SDK %d", sdk), nil
}

func cierraDependenciasAAB(modulos map[string]resumenModuloAAB, selected map[string]bool, reasons map[string]string, sdk int) error {
	state := map[string]uint8{}
	var visit func(string) error
	visit = func(id string) error {
		if state[id] == 1 {
			return fmt.Errorf("ciclo en dependencias de módulos AAB que incluye %s", id)
		}
		if state[id] == 2 {
			return nil
		}
		state[id] = 1
		m, exists := modulos[id]
		if !exists {
			if id == "base" {
				state[id] = 2
				return nil
			}
			return fmt.Errorf("dependencia AAB no encontrada: %s", id)
		}
		for _, dep := range m.dependencias {
			if dep != "base" && !selected[dep] {
				dependency, exists := modulos[dep]
				if !exists {
					return fmt.Errorf("el módulo %s depende del módulo inexistente %s", id, dep)
				}
				if dependency.tipo == "asset pack" {
					return fmt.Errorf("el módulo %s declara uses-split hacia asset pack %s", id, dep)
				}
				if strings.HasPrefix(dependency.entrega, "install-time") {
					matches, why, err := coincideCondicionesSDK(dependency, sdk)
					if err != nil || !matches {
						if err != nil {
							why = "condición no evaluada: " + err.Error()
						}
						return fmt.Errorf("el módulo %s requiere %s, que no se puede incluir: %s", id, dep, why)
					}
				} else if !strings.HasPrefix(dependency.entrega, "on-demand") &&
					!(dependency.entrega == "fast-follow" && dependency.tipo == "asset pack") {
					return fmt.Errorf("el módulo %s depende de %s con entrega sin soporte: %s", id, dep, dependency.entrega)
				}
				selected[dep] = true
				reasons[dep] = "dependencia requerida por " + id
			}
			if dep != "base" {
				if err := visit(dep); err != nil {
					return err
				}
			}
		}
		state[id] = 2
		return nil
	}
	ids := make([]string, 0, len(selected))
	for id := range selected {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}

func comandoAABPlan() {
	set := flag.NewFlagSet("aab-plan", flag.ContinueOnError)
	set.SetOutput(os.Stderr)
	sdk := set.Int("sdk", 0, "nivel API Android del perfil")
	include := set.String("incluir", "", "módulos on-demand/fast-follow separados por coma")
	if err := set.Parse(os.Args[2:]); err != nil {
		LogF("aab-plan", err.Error())
	}
	if set.NArg() != 1 || *sdk < 1 {
		LogF("aab-plan", "uso: apkc aab-plan --sdk nivel-api [--incluir modulo,modulo] app.aab")
	}
	modulos, err := inventarioModulosAAB(set.Arg(0))
	if err != nil {
		LogF("aab-plan", err.Error())
	}
	plan, err := planificarModulosAAB(modulos, *sdk, strings.Split(*include, ","))
	if err != nil {
		LogF("aab-plan", err.Error())
	}
	if err := json.NewEncoder(os.Stdout).Encode(plan); err != nil {
		LogF("aab-plan", err.Error())
	}
}
