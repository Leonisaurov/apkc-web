package main

// Falsación permanente de la defensa en profundidad de la revocación. El relay
// sigue en la allowlist en todos los casos: lo que cambia es la decisión de
// consentimiento registrada en el núcleo. Ninguna prueba abre un socket: el
// obtendor es una costura que solo cuenta llamadas.

import (
	"crypto/x509"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"testing"
)

// conDecisionRestaurada guarda el estado del relay y lo devuelve al terminar,
// para que una revocación de esta prueba no afecte a las demás del paquete.
func conDecisionRestaurada(t *testing.T, relay string) {
	t.Helper()
	decisionesWISP.mu.Lock()
	anterior, visto := decisionesWISP.estado[relay]
	decisionesWISP.mu.Unlock()
	t.Cleanup(func() {
		decisionesWISP.mu.Lock()
		if visto {
			decisionesWISP.estado[relay] = anterior
		} else {
			delete(decisionesWISP.estado, relay)
		}
		decisionesWISP.mu.Unlock()
	})
}

func TestDecisionWISPRevocadaCierraElNucleo(t *testing.T) {
	relay := RelaysWISP()[0]
	conDecisionRestaurada(t, relay)

	token := autorizarDecisionWISP(relay)
	if !decisionVigenteWISP(relay, token) {
		t.Fatal("la decisión recién autorizada no está vigente")
	}
	if _, _, err := validarPeticionPuente(contratoPuenteWisp, relay, coordPuentePrueba, destinoPuentePrueba, token); err != nil {
		t.Fatalf("la resolución con la decisión vigente fue rechazada: %v", err)
	}

	revocarDecisionWISP(relay)
	for _, caso := range []struct {
		nombre string
		token  uint64
	}{
		{"generación autorizada antes de revocar", token},
		{"llamador heredado sin token", 0},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			_, _, err := validarPeticionPuente(contratoPuenteWisp, relay, coordPuentePrueba, destinoPuentePrueba, caso.token)
			if !errors.Is(err, ErrDecisionRevocada) {
				t.Fatalf("la resolución debía rechazarse con ErrDecisionRevocada; err=%v", err)
			}
		})
	}

	// Una autorización nueva abre de nuevo el relay con un token nuevo, pero la
	// generación anterior sigue siendo vieja: no puede revivir una revocación.
	nuevo := autorizarDecisionWISP(relay)
	if _, _, err := validarPeticionPuente(contratoPuenteWisp, relay, coordPuentePrueba, destinoPuentePrueba, nuevo); err != nil {
		t.Fatalf("la nueva decisión no autoriza el relay: %v", err)
	}
	if _, _, err := validarPeticionPuente(contratoPuenteWisp, relay, coordPuentePrueba, destinoPuentePrueba, token); !errors.Is(err, ErrDecisionRevocada) {
		t.Fatalf("la generación vieja no debía volver a valer: %v", err)
	}
}

// Condición 2b: el token viaja a la página como cadena decimal. Un uint64
// devuelto por el global de js/wasm se convierte a float64 en syscall/js y
// pierde el bit de 2^53+1; aquí se falsifica el round-trip exacto y se comprueba
// que la generación resultante sigue gobernando la autorización y la revocación.
func TestTokenDecisionJSRoundTripExacto(t *testing.T) {
	const gen = uint64(9007199254740993) // 2^53 + 1
	token := tokenDecisionWISP(gen)
	if _, ok := any(token).(string); !ok {
		t.Fatalf("el token devuelto al puente no es string sino %T", token)
	}
	if token != "9007199254740993" {
		t.Fatalf("token=%q, se esperaba \"9007199254740993\"", token)
	}
	// El mismo ParseUint(...,10,64) que usa campoUintPuente al leer la petición.
	recibido, err := strconv.ParseUint(token, 10, 64)
	if err != nil || recibido != gen {
		t.Fatalf("round-trip=%d err=%v, se esperaba %d", recibido, err, gen)
	}
	// Evidencia del fallo evitado: la ruta float64 sí redondea el token.
	redondeado := strconv.FormatUint(uint64(float64(gen)), 10)
	if redondeado == token {
		t.Fatal("la conversión float64 no redondeó; la falsificación no muestra el fallo")
	}
	t.Logf("generación=%d token=%q (%T) por float64=%q round-trip=%d", gen, token, token, redondeado, recibido)

	relay := RelaysWISP()[0]
	conDecisionRestaurada(t, relay)
	decisionesWISP.estado[relay] = estadoDecisionWISP{gen: gen, activa: true}
	if !decisionVigenteWISP(relay, recibido) {
		t.Fatal("la generación reconstruida desde la cadena no autoriza el relay")
	}
	revocarDecisionWISP(relay)
	if decisionVigenteWISP(relay, recibido) {
		t.Fatal("la revocación por generación no alcanzó al token reconstruido")
	}
}

// TestWispGetTrasRevocarNoAbreSocket comprueba la revocación en el comando de un
// solo disparo: la petición es válida en forma, CAs y huella, pero el núcleo no
// llama al obtendor después de revocar.
func TestWispGetTrasRevocarNoAbreSocket(t *testing.T) {
	relay := RelaysWISP()[0]
	conDecisionRestaurada(t, relay)
	token := autorizarDecisionWISP(relay)

	pem := pemDePrueba(t)
	huella := HuellaCAsPEM(pem)
	peticion := peticionWispGet{
		Version: contratoPuenteWisp, Relay: relay,
		Coordenada: coordPuentePrueba, Destino: destinoPuentePrueba,
		PEM: string(pem), Huella: hex.EncodeToString(huella[:]), Decision: token,
	}

	// Antes de revocar, la petición sí llega al obtendor (se devuelve un error
	// propio del transporte para no abrir nada de verdad).
	antes := 0
	_, err := resolverWispGet(peticion, func(ConfigWISP, *x509.CertPool, string) (respuestaPuenteWisp, error) {
		antes++
		return respuestaPuenteWisp{}, errors.New("transporte de prueba")
	})
	if err == nil || !strings.Contains(err.Error(), "transporte de prueba") {
		t.Fatalf("la petición válida no llegó al obtendor: %v", err)
	}
	if antes != 1 {
		t.Fatalf("el obtendor se llamó %d veces antes de revocar; se esperaba 1", antes)
	}

	revocarDecisionWISP(relay)
	despues := 0
	_, err = resolverWispGet(peticion, func(ConfigWISP, *x509.CertPool, string) (respuestaPuenteWisp, error) {
		despues++
		return respuestaPuenteWisp{}, errors.New("no debió abrir socket")
	})
	if !errors.Is(err, ErrDecisionRevocada) {
		t.Fatalf("tras revocar debía fallar con ErrDecisionRevocada; err=%v", err)
	}
	if despues != 0 {
		t.Fatalf("tras revocar se abrieron %d sockets; se esperaban 0", despues)
	}

	// La revocación también alcanza a una petición antigua sin campo decision.
	peticion.Decision = 0
	_, err = resolverWispGet(peticion, func(ConfigWISP, *x509.CertPool, string) (respuestaPuenteWisp, error) {
		despues++
		return respuestaPuenteWisp{}, errors.New("no debió abrir socket")
	})
	if !errors.Is(err, ErrDecisionRevocada) {
		t.Fatalf("la petición heredada tras revocar debía fallar; err=%v", err)
	}
	if despues != 0 {
		t.Fatalf("la petición heredada abrió %d sockets tras revocar", despues)
	}
}
