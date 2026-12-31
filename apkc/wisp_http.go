package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Los campos de cabecera HTTP son tokens ASCII. No se normaliza espacio entre
// el nombre y los dos puntos: interpretaciones distintas producen ambigüedad.
func nombreHTTPValido(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || strings.ContainsRune("!#$%&'*+-.^_`|~", rune(c)) {
			continue
		}
		return false
	}
	return true
}

// Las líneas no contienen controles salvo HTAB dentro del valor.
func lineaHTTPValida(s string) bool {
	for i := range len(s) {
		if s[i] < 0x20 && s[i] != '\t' || s[i] == 0x7f {
			return false
		}
	}
	return true
}
func longitudHTTP(s string, tope int) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("longitud vacía")
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("longitud no decimal")
		}
	}
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil || n > uint64(tope) {
		return 0, fmt.Errorf("longitud fuera del tope")
	}
	return int(n), nil
}

// Leer un byte más que el marco declarado basta para detectar exceso. No
// reservar todo lo anunciado antes de que llegue: una respuesta truncada con
// una longitud grande no debe consumir esa memoria.
func leerCuerpoLongitudWISP(r *bufio.Reader, n int) ([]byte, error) {
	cuerpo, err := io.ReadAll(io.LimitReader(r, int64(n)+1))
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer el cuerpo: %w", err)
	}
	if len(cuerpo) != n {
		return nil, fmt.Errorf("cuerpo de %d bytes no coincide con Content-Length %d", len(cuerpo), n)
	}
	return cuerpo, nil
}
