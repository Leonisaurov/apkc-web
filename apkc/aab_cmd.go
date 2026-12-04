package main

import (
	"flag"
	"fmt"
	"os"
)

func comandoAABAPK() {
	set := flag.NewFlagSet("aab-apk", flag.ContinueOnError)
	set.SetOutput(os.Stderr)
	out := set.String("o", "", "ruta del APK generado")
	if err := set.Parse(os.Args[2:]); err != nil {
		LogF("aab-apk", err.Error())
		return
	}
	if set.NArg() != 1 || *out == "" {
		LogF("aab-apk", "uso: apkc aab-apk -o salida.apk entrada.aab")
		return
	}
	if err := convertirAAB(set.Arg(0), *out); err != nil {
		LogF("aab-apk", err.Error())
		return
	}
	f, err := os.Stat(*out)
	if err != nil {
		LogF("aab-apk", "no se pudo verificar la salida:", err.Error())
		return
	}
	fmt.Printf("APK sin firmar: %s (%d bytes)\n", *out, f.Size())
}
