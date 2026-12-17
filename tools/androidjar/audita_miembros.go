package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

type lectorClase struct {
	r   *bytes.Reader
	err error
}

func (l *lectorClase) n(bytes int) uint32 {
	var v uint32
	for i := 0; i < bytes; i++ {
		b, err := l.r.ReadByte()
		if err != nil {
			l.err = err
			return 0
		}
		v = (v << 8) | uint32(b)
	}
	return v
}

func (l *lectorClase) salta(n uint32) {
	if l.err == nil {
		if uint64(n) > uint64(l.r.Len()) {
			l.err = io.ErrUnexpectedEOF
		} else {
			_, l.err = l.r.Seek(int64(n), io.SeekCurrent)
		}
	}
}

func miembrosClase(b []byte) (map[string]bool, error) {
	l := lectorClase{r: bytes.NewReader(b)}
	if l.n(4) != 0xcafebabe {
		return nil, fmt.Errorf("no es una clase JVM")
	}
	l.salta(4)
	cp := make([]string, l.n(2))
	for i := 1; i < len(cp) && l.err == nil; i++ {
		switch tag := l.n(1); tag {
		case 1:
			n := int(l.n(2))
			data := make([]byte, n)
			if l.err == nil {
				_, l.err = io.ReadFull(l.r, data)
			}
			cp[i] = string(data)
		case 3, 4, 9, 10, 11, 12, 17, 18:
			l.salta(4)
		case 5, 6:
			l.salta(8)
			i++
		case 7, 8, 16, 19, 20:
			l.salta(2)
		case 15:
			l.salta(3)
		default:
			return nil, fmt.Errorf("entrada constante JVM desconocida: %d", tag)
		}
	}
	l.salta(6)
	l.salta(2 * l.n(2))
	miembros := map[string]bool{}
	for _, tipo := range []string{"f", "m"} {
		for count := l.n(2); count > 0 && l.err == nil; count-- {
			acc, nombre, desc := l.n(2), l.n(2), l.n(2)
			if nombre >= uint32(len(cp)) || desc >= uint32(len(cp)) {
				return nil, fmt.Errorf("referencia inválida en miembro")
			}
			if acc&5 != 0 {
				miembros[tipo+" "+cp[nombre]+" "+cp[desc]] = true
			}
			for attrs := l.n(2); attrs > 0 && l.err == nil; attrs-- {
				l.salta(2)
				l.salta(l.n(4))
			}
		}
	}
	return miembros, l.err
}

func auditaMiembros(oracle, jar string) error {
	f, err := os.Open(oracle)
	if err != nil {
		return err
	}
	defer f.Close()
	api, err := leeAPI(f)
	if err != nil {
		return err
	}
	z, err := zip.OpenReader(jar)
	if err != nil {
		return err
	}
	defer z.Close()
	clases := map[string]map[string]bool{}
	for _, entrada := range z.File {
		if !strings.HasSuffix(entrada.Name, ".class") {
			continue
		}
		rd, err := entrada.Open()
		if err != nil {
			return err
		}
		b, err := io.ReadAll(rd)
		rd.Close()
		if err != nil {
			return err
		}
		m, err := miembrosClase(b)
		if err != nil {
			return fmt.Errorf("%s: %w", entrada.Name, err)
		}
		clases[strings.TrimSuffix(entrada.Name, ".class")] = m
	}
	var presentes, claseAusente, miembroAusente, classEqual int
	for _, c := range api.clases {
		m, existe := clases[c.interno]
		if existe {
			classEqual++
		}
		compara := func(k string) {
			switch {
			case !existe:
				claseAusente++
			case !m[k]:
				miembroAusente++
			default:
				presentes++
			}
		}
		for _, f := range c.campos {
			if f.access&5 != 0 {
				compara("f " + f.nombre + " " + f.desc)
			}
		}
		for _, f := range c.metodos {
			if f.access&5 != 0 {
				compara("m " + f.nombre + " " + f.desc)
			}
		}
	}
	fmt.Printf("Clases presentes en ambos: %d / %d del oráculo\n", classEqual, len(api.clases))
	fmt.Printf("Miembros declarados presentes: %d; ausentes con clase: %d; ausentes por clase: %d\n",
		presentes, miembroAusente, claseAusente)
	fmt.Println("Solo nombres y descriptores JVM; no valida herencia, flags, genéricos ni recursos.")
	return nil
}

// El analizador consulta el JAR generado, no las estructuras que se enviaron al emisor.
