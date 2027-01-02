package main

import (
	"bytes"
	"net"
	"testing"
)

// El transporte UDP conserva los límites del datagrama, incluso el vacío.
// Es un socket UDP real; el segundo paquete permite falsar la pérdida del
// primero sin depender de que se agote un timeout.
func TestUDPDatagramaVacioYTope(t *testing.T) {
	_, url := servidorPrueba(t)
	host, puerto := ecoUDP(t)
	cl := abrirCliente(t, url, origenProduccion)
	cl.leer()
	const id uint32 = 7
	cl.connect(id, tipoFlujoUDP, host, puerto)
	maximo := bytes.Repeat([]byte{0x9b}, tamMaxDatagrama)
	cl.enviar(tipoData, id, nil)
	cl.enviar(tipoData, id, maximo)
	for i, esperado := range [][]byte{nil, maximo} {
		p := cl.leer()
		if p.tipo != tipoData || p.streamID != id || !bytes.Equal(p.carga, esperado) {
			t.Fatalf("datagrama %d: tipo=%02x id=%d bytes=%d; esperado DATA de %d bytes", i, p.tipo, p.streamID, len(p.carga), len(esperado))
		}
	}
}

// Si el destino responde por encima de la cota, no debe entregar al cliente
// una respuesta aparentemente válida pero truncada. El cierre es local al
// flujo UDP; el TCP hermano conserva su sesión y sus datos.
func TestUDPDatagramaExcesivoNoSeTrunca(t *testing.T) {
	_, url := servidorPrueba(t)
	udp, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = udp.Close() })
	go func() {
		buf := make([]byte, 16)
		_, addr, err := udp.ReadFromUDP(buf)
		if err == nil {
			_, _ = udp.WriteToUDP(bytes.Repeat([]byte{0xa5}, tamMaxDatagrama+1), addr)
		}
	}()
	hostTCP, puertoTCP := ecoTCP(t)
	cl := abrirCliente(t, url, origenProduccion)
	cl.leer()
	const idUDP, idTCP uint32 = 7, 8
	cl.connect(idUDP, tipoFlujoUDP, "127.0.0.1", uint16(udp.LocalAddr().(*net.UDPAddr).Port))
	cl.connect(idTCP, tipoFlujoTCP, hostTCP, puertoTCP)
	cl.enviar(tipoData, idUDP, []byte("peticion"))
	p := cl.leer()
	if p.tipo != tipoClose || p.streamID != idUDP || !bytes.Equal(p.carga, []byte{motivoInfoInvalida}) {
		t.Fatalf("datagrama excesivo: tipo=%02x id=%d bytes=%d; esperado CLOSE/%02x sin DATA parcial", p.tipo, p.streamID, len(p.carga), motivoInfoInvalida)
	}
	cl.enviar(tipoData, idTCP, []byte("hermano sano"))
	p = cl.leer()
	if p.tipo != tipoData || p.streamID != idTCP || string(p.carga) != "hermano sano" {
		t.Fatalf("flujo TCP hermano: tipo=%02x id=%d bytes=%q", p.tipo, p.streamID, p.carga)
	}
}
