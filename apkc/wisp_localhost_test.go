package main

// El espejo en Go de `esIpLiteral` de studio/red-general.js: localhost y
// cualquier *.localhost se rechazan después de quitar TODOS los puntos finales,
// no solo uno. Antes `foo.localhost` y `foo.localhost.` pasaban la puerta del
// núcleo aunque la página los rechazara.

import "testing"

func TestHostMavenValidoRechazaLocalhostConPuntosFinales(t *testing.T) {
	for _, host := range []string{
		"localhost", "localhost.", "localhost..",
		"foo.localhost", "foo.localhost.", "foo.localhost..", "foo.localhost...",
		"FOO.LOCALHOST..", "127.0.0.1..",
	} {
		t.Run(host, func(t *testing.T) {
			if hostMavenValido(host) {
				t.Fatalf("hostMavenValido(%q) aceptó un nombre que la página rechaza", host)
			}
		})
	}
	// `example.localhost.evil.com` termina en .com, no en .localhost: la regla
	// de host lo acepta; la resolución DNS y la allowlist lo filtran después.
	for _, host := range []string{"repo1.maven.org", "repo.maven.apache.org.", "example.localhost.evil.com"} {
		t.Run(host, func(t *testing.T) {
			if !hostMavenValido(host) {
				t.Fatalf("hostMavenValido(%q) rechazó un nombre que la regla acepta", host)
			}
		})
	}
}

func TestURLGeneralRechazaLocalhostComoLaPagina(t *testing.T) {
	for _, url := range []string{
		"https://localhost/x",
		"https://foo.localhost/x",
		"https://foo.localhost./x",
		"https://foo.localhost../x",
		"https://FOO.LOCALHOST../x",
		"https://127.0.0.1../x",
	} {
		t.Run(url, func(t *testing.T) {
			host, puerto, ruta, err := validarURLRedGeneral(url)
			if err == nil {
				t.Fatalf("validarURLRedGeneral(%q) aceptó %q:%d%s; la página lo rechaza", url, host, puerto, ruta)
			}
		})
	}
	host, puerto, ruta, err := validarURLRedGeneral("https://repo.maven.apache.org./x")
	if err != nil || host != "repo.maven.apache.org" || puerto != 443 || ruta != "/x" {
		t.Fatalf("un espejo legítimo con punto final fue rechazado: host=%q puerto=%d ruta=%q err=%v", host, puerto, ruta, err)
	}
}
