package main

import (
	"encoding/json"
	"flag"
	"log"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
)

// El límite se fija aquí, no con GOMEMLIMIT: es un único mecanismo y no depende
// de cómo se arranque el proceso. debug.SetMemoryLimit devuelve el valor previo.
const limiteMemoria = 512 << 20

func fijarLimiteMemoria() int64 {
	return debug.SetMemoryLimit(limiteMemoria)
}

func main() {
	fijarLimiteMemoria()
	addr := flag.String("addr", "127.0.0.1:8800", "direccion de escucha")
	destinos := flag.String("destinos", "maven", "destinos permitidos: maven o general")
	origenes := flag.String("origenes", "", "origenes adicionales para /wisp/ separados por comas")
	origenesGenerales := flag.String("origenes-generales", "", "origenes para /wisp-general/ separados por comas")
	cert := flag.String("cert", "", "certificado TLS; vacio sirve ws://")
	key := flag.String("key", "", "clave privada TLS; vacia sirve ws://")
	credito := flag.Uint("credito", 64, "credito inicial en paquetes del CONTINUE de streamID=0")
	maxStreams := flag.Uint("maxstreams", 8, "flujos maximos por conexion")
	intervaloMetricas := flag.Duration("metricas-intervalo", 0, "intervalo de registros agregados sin datos de usuario (0 desactivado)")
	dev := flag.Bool("dev", false, "permite tambien los origenes locales de desarrollo")
	flag.Parse()
	if *intervaloMetricas < 0 || (*intervaloMetricas != 0 && *intervaloMetricas < time.Second) {
		log.Fatal("-metricas-intervalo debe ser cero o al menos 1s")
	}

	if *destinos != "maven" && *destinos != "general" {
		log.Fatal("-destinos debe ser maven o general")
	}
	if (*cert == "") != (*key == "") {
		log.Fatal("-cert y -key deben ir juntos")
	}
	if *credito == 0 || *credito > cupoPorFlujo {
		log.Fatalf("-credito debe estar entre 1 y %d", cupoPorFlujo)
	}
	if *maxStreams < 1 || *maxStreams > topeFlujosConexion {
		log.Fatalf("-maxstreams debe estar entre 1 y %d", topeFlujosConexion)
	}

	extras := make([]string, 0)
	for _, origen := range strings.Split(*origenes, ",") {
		if origen = strings.TrimSpace(origen); origen != "" {
			extras = append(extras, origen)
		}
	}
	generales := make([]string, 0)
	for _, origen := range strings.Split(*origenesGenerales, ",") {
		if origen = strings.TrimSpace(origen); origen != "" {
			generales = append(generales, origen)
		}
	}
	allow, err := nuevaAllowlist(*dev, extras, generales)
	if err != nil {
		log.Fatal(err)
	}

	relay := nuevoServidor(allow, uint32(*credito), int(*maxStreams))
	if *destinos == "general" {
		relay.generalHabilitado = true
	}
	if *intervaloMetricas > 0 {
		go func() {
			ticker := time.NewTicker(*intervaloMetricas)
			defer ticker.Stop()
			for range ticker.C {
				b, _ := json.Marshal(relay.resumen())
				log.Printf("wispd metricas %s", b)
			}
		}()
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           relay,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      10 * time.Second,
		MaxHeaderBytes:    16 << 10,
		IdleTimeout:       30 * time.Second,
		ErrorLog:          log.New(erroresHTTPAgregados{m: relay.metricas}, "", 0),
	}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	limitado := limitarListener(ln, maxSocketsHTTP)
	log.Printf("wispd escuchando en %s (destinos %s)", *addr, *destinos)
	if *cert != "" {
		log.Fatal(srv.ServeTLS(limitado, *cert, *key))
	}
	log.Fatal(srv.Serve(limitado))
}
