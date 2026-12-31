package main

// Allowlist de destinos: es la capa que impide usar el relay como proxy abierto.
// El Origin del navegador solo decide quién puede hablarle al relay; aquí se
// decide a qué host:puerto puede hablar el relay. Son dos capas distintas.
//
// Los dos hosts salen de apkc/depswisp.go:90-93. El puerto es 443 porque TLS
// va de punta a punta entre la pestaña y el espejo de Maven Central.
//
// El segundo nivel de acceso (/wisp-general/) acepta cualquier nombre DNS
// bien formado por 443, siempre que resuelva a direcciones globalmente
// enrutables. No es un proxy abierto: no se activa por defecto y exige una
// allowlist de Origin propia.

import (
	"context"
	"net"
	"regexp"
	"strconv"
	"strings"
)

const puertoDestino = 443

var destinosProduccion = map[string]uint16{
	"repo1.maven.org":       puertoDestino,
	"repo.maven.apache.org": puertoDestino,
}

// nombreDNS es literal: exige un nombre con al menos dos etiquetas,
// sin guiones en los extremos y sin caracteres fuera de [A-Za-z0-9-]. Un punto
// final se normaliza antes de aplicar la expresión, como en la política Maven.
var nombreDNS = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?(?:\.[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?)+$`)

// politicaDestinos separa la comprobación del nombre de la de la dirección
// resuelta. Así se puede inyectar una política de loopback en los tests sin
// añadir ninguna bandera que abra el relay en producción.
type politicaDestinos struct {
	host func(host string, puerto uint16, tipo byte) byte
	ip   func(ip net.IP, puerto uint16, tipo byte) byte
}

// redesNoEnrutables amplía la lista con los bloques especiales del registro
// IANA que no son destinos globalmente enrutables aunque no los cubra
// net.IP.IsPrivate/IsLoopback/IsLinkLocal: CGNAT, documentación, benchmarking,
// el espacio reservado y el bloque «este equipo en esta red» (0.0.0.0/8), que
// antes solo se bloqueaba en su dirección exacta y dejaba pasar, p. ej., 0.1.2.3.
var redesNoEnrutables = redesDeCIDR(
	"0.0.0.0/8",
	"100.64.0.0/10",
	"192.0.0.0/24",
	"192.0.2.0/24",
	"192.31.196.0/24", // AS112-v4
	"192.52.193.0/24", // AMT
	"192.88.99.0/24",  // relay 6to4, en desuso
	"192.175.48.0/24", // AS112 de delegación directa
	"198.18.0.0/15",
	"198.51.100.0/24",
	"203.0.113.0/24",
	"240.0.0.0/4",
	"2001::/23",     // asignaciones especiales, incluidas Teredo y benchmarking
	"2001:db8::/32", // documentación
	"2002::/16",     // transición 6to4
	"3fff::/20",     // documentación
)

func redesDeCIDR(cidrs ...string) []net.IPNet {
	redes := make([]net.IPNet, 0, len(cidrs))
	for _, cidr := range cidrs {
		_, red, err := net.ParseCIDR(cidr)
		if err != nil {
			panic("CIDR no enrutable inválido: " + cidr)
		}
		redes = append(redes, *red)
	}
	return redes
}

// direccionReservada cubre la dirección no especificada, loopback (127/8 y
// ::1), privadas (10/8, 172.16/12, 192.168/16 y fc00::/7), link-local
// (169.254/16 y fe80::/10), multicast y los bloques de redesNoEnrutables.
var espacioUnicastIPv6 = redesDeCIDR("2000::/3")[0]

func direccionReservada(ip net.IP) bool {
	if ip == nil || ip.IsUnspecified() || ip.IsLoopback() || ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return true
	}
	// Solo IPv6 unicast global; excluye traducción, site-local y prefijos
	// especiales fuera de 2000::/3. IPv4 mapeada conserva la política IPv4.
	if ip.To4() == nil && !espacioUnicastIPv6.Contains(ip) {
		return true
	}
	for _, red := range redesNoEnrutables {
		if red.Contains(ip) {
			return true
		}
	}
	return false
}

var politicaProduccion = politicaDestinos{
	host: func(host string, puerto uint16, tipo byte) byte {
		if puerto != puertoDestino {
			return motivoInfoInvalida
		}
		if tipo != tipoFlujoTCP {
			return motivoDestinoBloqueado
		}
		normalizado := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
		if normalizado == "" {
			return motivoInfoInvalida
		}
		if net.ParseIP(normalizado) != nil {
			return motivoInfoInvalida
		}
		if _, ok := destinosProduccion[normalizado]; !ok {
			return motivoDestinoBloqueado
		}
		return 0
	},
	ip: func(ip net.IP, puerto uint16, tipo byte) byte {
		if direccionReservada(ip) {
			return motivoInfoInvalida
		}
		// El nombre y el puerto ya pasaron la allowlist; aquí solo se descartan
		// direcciones reservadas. Bloquear también las públicas impediría los dos
		// CONNECT legítimos a los espejos de Maven Central.
		return 0
	},
}

// politicaGeneral es el segundo nivel de acceso: cualquier nombre DNS bien
// formado por 443 y TCP, con la misma comprobación de todas las IP resueltas
// que la política Maven. El punto final de los nombres totalmente cualificados
// se normaliza igual que en aquella, y la longitud se mide sobre el host solo.
var politicaGeneral = politicaDestinos{
	host: func(host string, puerto uint16, tipo byte) byte {
		if puerto != puertoDestino {
			return motivoInfoInvalida
		}
		if tipo != tipoFlujoTCP {
			return motivoDestinoBloqueado
		}
		normalizado := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
		if len(normalizado) > 253 || !nombreDNS.MatchString(normalizado) {
			return motivoInfoInvalida
		}
		if net.ParseIP(normalizado) != nil {
			return motivoInfoInvalida
		}
		return 0
	},
	ip: func(ip net.IP, puerto uint16, tipo byte) byte {
		if direccionReservada(ip) {
			return motivoInfoInvalida
		}
		return 0
	},
}

// resolverDestino valida todas las direcciones antes de abrir un socket.
// Devuelve solo IP numéricas ya comprobadas; el dial nunca repite DNS.
func (s *servidor) resolverDestino(ctx context.Context, host string, puerto uint16, tipo byte) ([]string, byte) {
	if motivo := s.destinos.host(host, puerto, tipo); motivo != 0 {
		return nil, motivo
	}
	host = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	ips, err := s.lookupIP(ctx, host)
	if err != nil || len(ips) == 0 {
		return nil, motivoHostInalcanzable
	}
	direcciones := make([]string, 0, len(ips))
	vistas := make(map[string]bool, len(ips))
	for _, direccion := range ips {
		if direccion.Zone != "" {
			return nil, motivoInfoInvalida
		}
		if motivo := s.destinos.ip(direccion.IP, puerto, tipo); motivo != 0 {
			return nil, motivo
		}
		dir := net.JoinHostPort(direccion.IP.String(), strconv.Itoa(int(puerto)))
		if !vistas[dir] {
			vistas[dir] = true
			direcciones = append(direcciones, dir)
		}
	}
	return direcciones, 0
}
