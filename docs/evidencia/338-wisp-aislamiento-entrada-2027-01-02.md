# §338 — Reserva de entrada WISP entre sesiones (2027-01-02)

Base exacta `3160a1649fdba4f25f587f223ac41585044e42a8`, rama aislada `feat/go-toolchain-maintained-qualification`; Go 1.27.5, Linux amd64, GOMAXPROCS=2, GOMEMLIMIT=1536MiB. Relay únicamente, cliente sin cambios.

## Falsación

`go test -count=1 -run '^TestEntradaReservaEntreSesiones$' -v .` desde tools/wispd: dos conexiones WebSocket locales de arnés, colas de una sesión pendientes de DNS/Write. 16 flujos × 64 DATA de 16 KiB retenían los 16.777.216 B globales; la base rechazó el DATA de otra sesión (cola sana=0, flujo cerrado, rc1 0,032 s). No se envía tráfico externo.

Candidato divide **la misma cota de 16 MiB** en 14 MiB comunes y 128 KiB privados por cada una de las 16 sesiones admitidas. Una trama puede dividirse entre ambos presupuestos; si no cabe la parte común, revierte la reserva privada antes de cerrar sólo el flujo limitado. El descriptor conserva los bytes de cuota común para liberar exactamente ambas partes al escribir o descartar; queda el contador global anterior. No bloquea al lector, no cambia ventanas TCP, UDP, TLS, Origin ni egress. No garantiza admitir una trama superior a la cuota privada cuando la común está llena; tampoco reparte entre flujos de una misma sesión. Añade un contador por conexión y 8 B al descriptor de cola.

- Focal `go test -race -count=5 -run '^TestEntradaReserva' -v .`: 10/10 PASS 1,149 s. Sesión detenida retiene 14.811.136/16.777.216 B, socket TCP sintético real de la otra recibe los bytes `sano` mediante net.Pipe; cero reservas globales/comunes/privadas tras cierre. Test separado para trama con cuota dividida y rollback completo cuando la común está ocupada.
- Relay `go test -race -count=2 ./...` PASS 13,113 s, `go vet ./...` rc0.

## Cargas pareadas TLS real local

Compilar base desde `git archive 3160a16 tools/wispd` y candidato, B,C,C,B sin otros bancos concurrentes locales, `APKC_WISP_CARGA_RONDAS=128 APKC_WISP_CARGA_SESIONES=8` y luego 16; 8/64 y 16/128 sesiones/flujos, 258285568 y 516571136 B por dirección por ejecución; 6.198.853.632 B bidireccionales verificados byte a byte. Demora de aplicación de 15 ms en fase degradada, no netem.

|Sesiones|Corrida|Sostenida MiB/s|Degradada MiB/s|Recuperada MiB/s|Pico heap B|
|---:|---|---:|---:|---:|---:|
|8|B1|388,22|92,18|426,49|9469624|
|8|C1|413,19|92,44|443,34|9293624|
|8|C2|428,59|88,83|458,06|8927336|
|8|B2|502,01|88,95|511,73|8961368|
|16|B1|443,84|182,51|477,59|17681296|
|16|C1|477,59|184,11|481,72|18271416|
|16|C2|482,84|177,36|505,86|19326704|
|16|B2|475,22|182,45|431,55|17951960|

Ocho PASS, cero reservas al final. No se reclama aceleración ni equivalencia estadística: pico heap incluye carga, servidor y destinos. El objetivo es aislamiento del presupuesto.

## Cliente y Chromium real

Cliente sin modificación: `go test -race -count=2 -run 'WISP|Wisp|wisp|PuenteWisp' .` PASS 6,146 s, vet rc0, WASM `72c64a4bca881597e75adde540ac49f4ab011f3182e9e08dba4860136baf12d8` idéntico byte a byte al anterior, Node focal PASS. `TestNavegadorWISPReal` Chromium real con TLS y WASM, race count=2 PASS 15,098 s, 90/90 flujos terminados, 24 sesiones lifecycle y pruebas previas incluye heap/contrapresión/crédito, cero reservas y sesiones. CI exacta pendiente, no despliegue.

## Cierre CI del commit exacto 810aa73 (2027-01-02 14:44 UTC)

WISP [53308937567](https://github.com/Leonisaurov/apkc-web/actions/runs/53308937567)
aprobó ambas variantes al primer intento: 552/552 flujos, 144 ciclos de
vida, 1.290.314 ejecuciones fuzz, cero sesiones/reservas. Matriz
[53308937625](https://github.com/Leonisaurov/apkc-web/actions/runs/53308937625)
aprobó tras un reintento exacto de TestCheckTiempo (31.888 native, 31.072
WASM, 347 skip y cero fallo); artefacto 18471880046 SHA256
ccd22f628503b2de4b11d20ba7206611c5113cf0a845d4ecc0240b74d4ee623c.
Gate [53308937574](https://github.com/Leonisaurov/apkc-web/actions/runs/53308937574)
aprobó tras un reintento exacto de recarga fría: 288 comprobaciones Chromium,
APK/AAB verificadas, recarga fría, WebKit Linux y Playwright WebKit macOS,
verificador aprobado; ART explícitamente omitido KVM=no, publicación
omitida. Artefactos verificados por CRC y SHA256. No se debilitó ninguna
prueba ni se desplegó.
