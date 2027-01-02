# WISP: rechazar CONNECT inválido antes de copiar el nombre (2027-01-02)

Rama aislada `feat/go-toolchain-maintained-qualification`. Base
`fcee0f61c38c08da07d6db29527c9df77829170b`, WISP 53245183312,
matriz 53245183287 y gate 53245183329 verdes (matriz y gate al segundo
intento, sin cambios al SHA). No es despliegue.

## Falsación

El parser del relay convertía todo el hostname de CONNECT a string antes
de comprobar el tipo de flujo, el límite de 253 bytes, UTF-8 o NUL/CR/LF.
Un mensaje WebSocket de 1.048.581 bytes, dentro del límite de entrada,
producía una segunda asignación de 1.048.576 bytes tan solo para devolver
CLOSE/41. El servidor ya rechazaba sin resolver o consumir cupo; no se
demuestra aquí ninguna caída de servicio ni evasión de política.

Se comprueba la vista de bytes primero, se preserva la prioridad de los
errores y se copia únicamente el hostname aceptado por el parser. El
resultado válido sigue siendo dueño de su string: DNS/dial asíncronos no
pueden ver cambios en el búfer de lectura que reutiliza el relay. Las
políticas host/IP/Origin, TLS y los límites de mensaje/sesión no cambian.

## Medición local

Linux AMD64, AMD EPYC 9V74, Go 1.27.5 local, GOMAXPROCS=2. Desde
`tools/wispd`, con GOCACHE/GOPATH de trabajo, se aplicó el mismo test a la
base y al candidato (overlay de `tramas.go` extraído de la base exacta).

```sh
go test -v -run '^TestConnect(InvalidoSinAsignacion|ValidoConPropiedad|ExcesivoNoConsumeCupo)$' .
go test -run '^$' -bench '^BenchmarkConnect(Invalido1MiB|Valido)$' -benchmem -benchtime=200ms -count=5 .
go test -race -count=8 -run '^TestConnect(InvalidoSinAsignacion|ValidoConPropiedad|ExcesivoNoConsumeCupo)$' .
go test -run '^$' -fuzz '^FuzzConnectParidad$' -fuzztime=15s -parallel=2 .
go vet ./...
go test -race -count=3 ./...
```

- Base: 5/8 subcasos rojos por asignación (1 por rechazo). Candidato:
  los ocho pasan con cero asignaciones; conserva el motivo y el resultado
  vacío, incluida la prioridad de tipos desconocidos. El caso válido de
  253 bytes TCP/UDP pasa incluso al mutar el búfer de entrada.
- WebSocket real local y destino TCP loopback: 16 CONNECT máximos
  consecutivos, 16 CLOSE/41, cero resoluciones y cero flujos admitidos;
  después, un eco íntegro en el mismo WebSocket, una resolución y un
  flujo terminado, cero sesiones, tokens y bytes de entrada al cerrar.
  Tanto la base como el candidato pasan este caso funcional.
- Pruebas focales con race, ocho repeticiones, PASS (7,799 s).
- Fuzz de paridad con oráculo de semántica anterior: 241.872 ejecuciones,
  44 entradas interesantes nuevas, PASS (15,106 s).
- `go vet ./...`: rc 0. Suite completa relay con race, tres repeticiones: PASS (17,563 s); cmd/wispcheck no tiene tests propios.

Benchmark del parser únicamente (no incluye WebSocket, DNS, red ni GC
del proceso completo):

| Caso | Base ns/op (5 muestras) | Candidato ns/op (5 muestras) | B/op base → candidato | allocs/op |
| --- | --- | --- | --- | --- |
| CONNECT máximo inválido | 74603, 102056, 74405, 79464, 86982 | 8,309, 7,917, 7,822, 7,990, 8,083 | 1048576–1048577 → 0 | 1 → 0 |
| Nombre Maven válido | 50,69, 52,33, 54,96, 47,63, 52,36 | 44,23, 44,80, 48,50, 43,42, 46,83 | 24 → 24 | 1 → 1 |

La vía inválida larga comprueba la longitud en tiempo constante, no lee
1 MiB, por lo que no se expresa como caudal. No se afirma una mejora de
latencia extremo a extremo; la lectura WebSocket sigue recibiendo y
acotando el mensaje completo. La asignación necesaria de solicitudes
válidas se conserva. Se incorpora fuzz de paridad al workflow aislado,
con artefacto de log, sin quitar pruebas existentes. CI del candidato
exacto pendiente.
