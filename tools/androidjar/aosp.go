package main

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed LICENSE
var licenciaApache []byte

//go:embed aosp/*.sha256 aosp/*.fuentes
var aospFijado embed.FS

func verificaAOSP(dir string, api int, tag string) error {
	etiquetas := map[int]string{27: "android-8.1.0_r1", 28: "android-9.0.0_r1", 29: "android-10.0.0_r1", 30: "android-11.0.0_r1", 31: "android-12.0.0_r1", 32: "android-12.1.0_r1", 33: "android-13.0.0_r1", 34: "android-14.0.0_r75", 35: "android-15.0.0_r1"}
	want := etiquetas[api]
	if want == "" || tag != want {
		return fmt.Errorf("combinación API/etiqueta AOSP no verificada: %d/%s", api, tag)
	}
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d.sha256", api))
	if err != nil {
		return err
	}
	if err := verificaFuentes(dir, string(man)); err != nil {
		return err
	}
	if api >= 28 && api <= 32 {
		datos, err := os.ReadFile(filepath.Join(dir, "version_defaults.mk"))
		if err != nil {
			return err
		}
		return verificaNivelDeclarado(string(datos), api)
	}
	return nil
}

func verificaICUAOSP(dir string, api int) error {
	if api < 31 || api > 35 {
		return fmt.Errorf("la entrada pública de ICU está fijada solo para API 31 a 35")
	}
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-icu.sha256", api))
	if err != nil {
		return err
	}
	return verificaFuentes(dir, string(man))
}

func verificaWiFiAOSP(dir string, api int) error {
	if api != 31 && api != 32 && api != 33 {
		return fmt.Errorf("la entrada pública de Wi-Fi está fijada solo para API 31, 32 y 33")
	}
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-wifi.sha256", api))
	if err != nil {
		return err
	}
	return verificaFuentes(dir, string(man))
}

func verificaFuentes(dir, man string) error {
	for _, linea := range strings.Split(strings.TrimSpace(man), "\n") {
		partes := strings.Fields(linea)
		if len(partes) != 2 || filepath.Base(partes[1]) != partes[1] {
			return fmt.Errorf("entrada de procedencia AOSP inválida: %q", linea)
		}
		b, err := os.ReadFile(filepath.Join(dir, partes[1]))
		if err != nil {
			return err
		}
		if sum := fmt.Sprintf("%x", sha256.Sum256(b)); sum != partes[0] {
			return fmt.Errorf("SHA-256 no coincide para la fuente AOSP %s", partes[1])
		}
	}
	return nil
}

func verificaNivelDeclarado(mk string, api int) error {
	var n int
	for _, linea := range strings.Split(mk, "\n") {
		campos := strings.Fields(linea)
		if len(campos) == 0 || campos[0] != "PLATFORM_SDK_VERSION" {
			continue
		}
		if len(campos) != 3 || campos[1] != ":=" || campos[2] != fmt.Sprint(api) {
			return fmt.Errorf("la plataforma no declara API %d: %q", api, linea)
		}
		n++
	}
	if n != 1 {
		return fmt.Errorf("se esperaba una única declaración del nivel de plataforma, hay %d", n)
	}
	return nil
}

func verificaConnectivityAOSP(dir string, api int) error {
	if api < 31 || api > 33 {
		return fmt.Errorf("la entrada pública de Connectivity está fijada solo para API 31, 32 y 33")
	}
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-connectivity.sha256", api))
	if err != nil {
		return err
	}
	return verificaFuentes(dir, string(man))
}

func verificaMediaAOSP(dir string, api int) error {
	if api < 31 || api > 33 {
		return fmt.Errorf("la entrada pública de Media está fijada solo para API 31, 32 y 33")
	}
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-media.sha256", api))
	if err != nil {
		return err
	}
	return verificaFuentes(dir, string(man))
}

func verificaMediaProviderAOSP(dir string, api int) error {
	if api < 31 || api > 33 {
		return fmt.Errorf("la entrada pública de MediaProvider está fijada solo para API 31, 32 y 33")
	}
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-mediaprovider.sha256", api))
	if err != nil {
		return err
	}
	return verificaFuentes(dir, string(man))
}

func verificaAppSearchAOSP12(dir string, api int) error {
	if api != 31 && api != 32 {
		return fmt.Errorf("el perfil de AppSearch de frameworks/base está fijado solo para API 31 y 32")
	}
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-appsearch.sha256", api))
	if err != nil {
		return err
	}
	return verificaFuentes(dir, string(man))
}

func verificaIKEAOSP(dir string, api int) error {
	if api < 31 || api > 33 {
		return fmt.Errorf("la entrada pública de IKE está fijada solo para API 31, 32 y 33")
	}
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-ike.sha256", api))
	if err != nil {
		return err
	}
	return verificaFuentes(dir, string(man))
}

func verificaConscryptAOSP(dir string, api int) error {
	if api < 31 || api > 33 {
		return fmt.Errorf("la entrada pública de Conscrypt está fijada solo para API 31, 32 y 33")
	}
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-conscrypt.sha256", api))
	if err != nil {
		return err
	}
	return verificaFuentes(dir, string(man))
}
