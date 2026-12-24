package main

import (
	"apkc-web/androidjar/signaturemeta"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: signaturemeta pinned-api.txt [other-api.txt ...]")
		os.Exit(2)
	}
	var inputs []signaturemeta.Input
	var files []*os.File
	for _, name := range os.Args[1:] {
		f, e := os.Open(name)
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		files = append(files, f)
		inputs = append(inputs, signaturemeta.Input{Name: filepath.Base(name), Reader: f})
	}
	defer func() {
		for _, f := range files {
			f.Close()
		}
	}()
	r, e := signaturemeta.Extract(inputs)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if e := enc.Encode(r); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
