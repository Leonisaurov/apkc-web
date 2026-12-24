package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type platformModule struct{ file, class string }

var platformModules12 = []platformModule{
	{"graphics-current.txt", "android.graphics.ColorMatrix"},
	{"stats-current.txt", "android.util.StatsLog"},
	{"role-current.txt", "android.app.role.RoleManager"},
}

var platformModules33 = append(append([]platformModule(nil), platformModules12...),
	platformModule{"extensions-current.txt", "android.os.ext.SdkExtensions"},
	platformModule{"adservices-current.txt", "android.adservices.AdServicesVersion"},
	platformModule{"sdksandbox-current.txt", "android.app.sdksandbox.SdkSandboxManager"},
)

func loadPlatformModules(a *api, directory string, level int) ([]string, error) {
	var modules []platformModule
	switch level {
	case 31, 32:
		modules = platformModules12
	case 33:
		modules = platformModules33
	default:
		return nil, fmt.Errorf("los módulos públicos de plataforma están fijados solo para API 31, 32 y 33")
	}
	manifest, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-platform-modules.sha256", level))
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
	fresh := make(map[string]*apiClase, len(modules))
	for _, input := range modules {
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
		if level < 33 {
			class.soloConstructoresDeclarados = true
		}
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
	for _, input := range modules {
		a.clases[input.class] = fresh[input.class]
		a.orden = append(a.orden, input.class)
	}
	return noticePaths, nil
}
