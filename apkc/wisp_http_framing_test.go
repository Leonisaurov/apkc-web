package main

import (
	"bufio"
	"io"
	"net"
	"testing"
)

func conexionHTTPWISP(raw string) net.Conn {
	a, b := net.Pipe()
	go func() {
		defer b.Close()
		r := bufio.NewReader(b)
		for {
			line, e := r.ReadString('\n')
			if e != nil {
				return
			}
			if line == "\r\n" {
				break
			}
		}
		_, _ = io.WriteString(b, raw)
	}()
	return a
}

func TestWISPMavenChunkedCompleto(t *testing.T) {
	c := conexionHTTPWISP("HTTP/1.1 200 OK\r\nTransfer-Encoding: chunked\r\nConnection: close\r\n\r\n3\r\nabc\r\n2\r\nde\r\n0\r\n\r\n")
	defer c.Close()
	b, e := getHTTPPuente(c, bufio.NewReader(c), "/fixture")
	if e != nil || string(b) != "abcde" {
		t.Fatalf("chunked completo: %q %v", b, e)
	}
}

func TestWISPHTTPFramingEstricto(t *testing.T) {
	casos := map[string]string{
		"LF sin CR":                "HTTP/1.1 200 OK\nContent-Length: 3\n\nabc",
		"longitud con signo":       "HTTP/1.1 200 OK\r\nContent-Length: +3\r\n\r\nabc",
		"nombre de campo inválido": "HTTP/1.1 200 OK\r\nContent-Length : 3\r\n\r\nabc",
		"longitud doble":           "HTTP/1.1 200 OK\r\nContent-Length: 3\r\ncontent-length: 3\r\n\r\nabc",
		"marcos ambiguos":          "HTTP/1.1 200 OK\r\nContent-Length: 3\r\nTransfer-Encoding: chunked\r\n\r\n3\r\nabc\r\n0\r\n\r\n",
		"cuerpo cortado":           "HTTP/1.1 200 OK\r\nContent-Length: 4\r\n\r\nabc",
		"cuerpo extra":             "HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nabc",
	}
	for nombre, raw := range casos {
		t.Run(nombre, func(t *testing.T) {
			c := conexionHTTPWISP(raw)
			b, e := getHTTPPuente(c, bufio.NewReader(c), "/fixture")
			_ = c.Close()
			if e == nil || len(b) != 0 {
				t.Errorf("Maven aceptó respuesta ambigua/truncada: %q, %v", b, e)
			}
			c = conexionHTTPWISP(raw)
			g, e := getHTTPGeneral(c, "example.com", "/fixture")
			_ = c.Close()
			if e == nil || len(g.Cuerpo) != 0 {
				t.Errorf("general aceptó respuesta ambigua/truncada: %q, %v", g.Cuerpo, e)
			}
		})
	}
}

func TestWISPMavenRedireccionNoSeConfundeConAusencia(t *testing.T) {
	n := 0
	_, e := obtenerConConn(func() (net.Conn, error) {
		n++
		return conexionHTTPWISP("HTTP/1.1 302 Found\r\nLocation: https://outside.invalid/a.jar\r\nContent-Length: 0\r\n\r\n"), nil
	}, coordPuentePrueba)
	if e == nil || n != 1 {
		t.Fatalf("redirección: err=%v conexiones=%d", e, n)
	}
}
