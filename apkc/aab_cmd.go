package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func comandoAABAPK() {
	set := flag.NewFlagSet("aab-apk", flag.ContinueOnError)
	set.SetOutput(os.Stderr)
	out := set.String("o", "", "ruta del APK generado")
	sdk := set.Int("sdk", 0, "nivel API Android para seleccionar módulos (requerido si el AAB tiene módulos extra)")
	include := set.String("incluir", "", "módulos on-demand/fast-follow separados por coma")
	if err := set.Parse(os.Args[2:]); err != nil {
		LogF("aab-apk", err.Error())
		return
	}
	if set.NArg() != 1 || *out == "" {
		LogF("aab-apk", "uso: apkc aab-apk -o salida.apk [--sdk nivel-api] [--incluir modulo,modulo] entrada.aab")
		return
	}
	if *sdk < 0 {
		LogF("aab-apk", "--sdk no puede ser negativo")
		return
	}
	if *sdk == 0 && strings.TrimSpace(*include) != "" {
		LogF("aab-apk", "--incluir requiere un --sdk mayor que cero")
		return
	}
	if err := convertirAABConPerfil(set.Arg(0), *out, *sdk, strings.Split(*include, ",")); err != nil {
		LogF("aab-apk", err.Error())
		return
	}
	f, err := os.Stat(*out)
	if err != nil {
		LogF("aab-apk", "no se pudo verificar la salida:", err.Error())
		return
	}
	if *sdk > 0 {
		fmt.Printf("APK sin firmar: %s (%d bytes; perfil SDK %d)\n", *out, f.Size(), *sdk)
	} else {
		fmt.Printf("APK sin firmar: %s (%d bytes)\n", *out, f.Size())
	}
}
