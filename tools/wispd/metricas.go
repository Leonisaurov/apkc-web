package main

import (
	"sync/atomic"
)

// Solo totales del proceso. No hay etiquetas de host, IP, Origin, usuario,
// streamID, contenido, error crudo ni un endpoint HTTP de diagnóstico.
type metricasRelay struct {
	erroresHTTP          atomic.Uint64
	sesionesAdmitidas    atomic.Uint64
	origenDenegado       atomic.Uint64
	rutaDenegada         atomic.Uint64
	upgradeFallido       atomic.Uint64
	cupoSesionesDenegado atomic.Uint64
	mensajesInvalidos    atomic.Uint64
	flujosAdmitidos      atomic.Uint64
	flujosTerminados     atomic.Uint64
	cierresVoluntarios   atomic.Uint64
	cierresLimitados     atomic.Uint64
	cierresRed           atomic.Uint64
	cierresOtros         atomic.Uint64
	bytesAred            atomic.Uint64
	bytesAwebsocket      atomic.Uint64
	erroresEscrituraWS   atomic.Uint64
	picoEntradaBytes     atomic.Uint64
	picoSalidaPaquetes   atomic.Uint64
}

func maxObservado(c *atomic.Uint64, n uint64) {
	for anterior := c.Load(); n > anterior; anterior = c.Load() {
		if c.CompareAndSwap(anterior, n) {
			return
		}
	}
}

func (m *metricasRelay) cierre(motivo byte) {
	switch motivo {
	case motivoCierreVoluntario:
		m.cierresVoluntarios.Add(1)
	case motivoLimitado:
		m.cierresLimitados.Add(1)
	case motivoErrorRed, motivoHostInalcanzable, motivoTiempoAgotado, motivoConexionRechazada, motivoTransferenciaAgotada:
		m.cierresRed.Add(1)
	default:
		m.cierresOtros.Add(1)
	}
	m.flujosTerminados.Add(1)
}

type resumenMetricas struct {
	ErroresHTTP                 uint64 `json:"errores_http"`
	SesionesAdmitidas           uint64 `json:"sesiones_admitidas"`
	SesionesActivas             int    `json:"sesiones_activas"`
	OrigenDenegado              uint64 `json:"origen_denegado"`
	RutaDenegada                uint64 `json:"ruta_denegada"`
	UpgradeFallido              uint64 `json:"upgrade_fallido"`
	CupoSesionesDenegado        uint64 `json:"cupo_sesiones_denegado"`
	MensajesInvalidos           uint64 `json:"mensajes_invalidos"`
	FlujosAdmitidos             uint64 `json:"flujos_admitidos"`
	FlujosTerminados            uint64 `json:"flujos_terminados"`
	CierresVoluntarios          uint64 `json:"cierres_voluntarios"`
	CierresLimitados            uint64 `json:"cierres_limitados"`
	CierresRed                  uint64 `json:"cierres_red"`
	CierresOtros                uint64 `json:"cierres_otros"`
	BytesTramasCompletasAred    uint64 `json:"bytes_tramas_completas_a_red"`
	BytesDATAAwebsocket         uint64 `json:"bytes_data_a_websocket"`
	ErroresEscrituraWS          uint64 `json:"errores_escritura_ws"`
	EntradaBytes                int64  `json:"entrada_bytes"`
	SalidaPaquetes              int    `json:"salida_paquetes"`
	PicoEntradaBytes            uint64 `json:"pico_entrada_bytes"`
	PicoObservadoSalidaPaquetes uint64 `json:"pico_observado_salida_paquetes"`
}

// Instantánea no transaccional: los contadores acumulados y las cotas se leen
// sin bloquear tráfico. No se debe restar dos campos para deducir un saldo
// instantáneo exacto bajo concurrencia.
func (s *servidor) resumen() resumenMetricas {
	m := s.metricas
	return resumenMetricas{
		ErroresHTTP:       m.erroresHTTP.Load(),
		SesionesAdmitidas: m.sesionesAdmitidas.Load(), SesionesActivas: len(s.conexiones),
		OrigenDenegado: m.origenDenegado.Load(), RutaDenegada: m.rutaDenegada.Load(),
		UpgradeFallido: m.upgradeFallido.Load(), CupoSesionesDenegado: m.cupoSesionesDenegado.Load(),
		MensajesInvalidos: m.mensajesInvalidos.Load(),
		FlujosAdmitidos:   m.flujosAdmitidos.Load(), FlujosTerminados: m.flujosTerminados.Load(),
		CierresVoluntarios: m.cierresVoluntarios.Load(), CierresLimitados: m.cierresLimitados.Load(),
		CierresRed: m.cierresRed.Load(), CierresOtros: m.cierresOtros.Load(),
		BytesTramasCompletasAred: m.bytesAred.Load(), BytesDATAAwebsocket: m.bytesAwebsocket.Load(),
		ErroresEscrituraWS: m.erroresEscrituraWS.Load(), EntradaBytes: s.bytesEntrada.Load(), SalidaPaquetes: len(s.tokens),
		PicoEntradaBytes: m.picoEntradaBytes.Load(), PicoObservadoSalidaPaquetes: m.picoSalidaPaquetes.Load(),
	}
}

// net/http registra por defecto fallos TLS y pánicos con direcciones del cliente
// y texto de error. El diagnóstico de producción conserva solo la cantidad.
type erroresHTTPAgregados struct{ m *metricasRelay }

func (e erroresHTTPAgregados) Write(p []byte) (int, error) {
	e.m.erroresHTTP.Add(1)
	return len(p), nil
}
