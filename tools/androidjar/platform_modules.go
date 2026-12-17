package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var platformModules33 = []struct{ file, class string }{
	{"graphics-current.txt", "android.graphics.ColorMatrix"},
	{"stats-current.txt", "android.util.StatsLog"},
	{"role-current.txt", "android.app.role.RoleManager"},
	{"extensions-current.txt", "android.os.ext.SdkExtensions"},
	{"adservices-current.txt", "android.adservices.AdServicesVersion"},
	{"sdksandbox-current.txt", "android.app.sdksandbox.SdkSandboxManager"},
}

func loadPlatformModules33(a *api, directory string, level int) ([]string, error) {
	if level != 33 {
		return nil, fmt.Errorf("los módulos públicos de plataforma están fijados solo para API 33")
	}
	manifest, err := aospFijado.ReadFile("aosp/33-platform-modules.sha256")
	if err != nil {
		return nil, err
	}
	if err = verificaFuentes(directory, string(manifest)); err != nil {
		return nil, err
	}
	noticePaths := make([]string, 0, 9)
	for _, line := range strings.Split(strings.TrimSpace(string(manifest)), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("firma de módulos de plataforma incompleta")
		}
		if !strings.HasSuffix(fields[1], "-current.txt") {
			noticePaths = append(noticePaths, filepath.Join(directory, fields[1]))
		}
	}
	fresh := make(map[string]*apiClase, len(platformModules33))
	for _, input := range platformModules33 {
		f, err := os.Open(filepath.Join(directory, input.file))
		if err != nil {
			return nil, err
		}
		parsed, err := leeAPI(f)
		_ = f.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", input.file, err)
		}
		if len(parsed.clases) != 1 || parsed.clases[input.class] == nil || a.clases[input.class] != nil {
			return nil, fmt.Errorf("%s: clase pública esperada no es única o ya existe", input.file)
		}
		class := parsed.clases[input.class]
		// These pinned fragments omit imports for implicit java.lang types.
		// Resolve only new declarations against the existing full catalog.
		for _, field := range class.campos {
			field.desc = arreglaDescriptor(field.desc, a.clases)
		}
		for _, method := range class.metodos {
			method.desc = arreglaDescriptor(method.desc, a.clases)
		}
		fresh[input.class] = class
	}
	for _, input := range platformModules33 {
		a.clases[input.class] = fresh[input.class]
		a.orden = append(a.orden, input.class)
	}
	return noticePaths, nil
}
