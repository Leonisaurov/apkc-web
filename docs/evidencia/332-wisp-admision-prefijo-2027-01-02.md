# WISP: prefijo de control con admisión atómica y memoria acotada

Base exacta 05f71fe748cea317911da7919e292b683ab32e97,
rama feat/go-toolchain-maintained-qualification, Go 1.27.5.
Sin despliegue ni cambios de TLS/origin/egress.

## Regresiones del transporte JS/WASM

El mismo mensaje excesivo se representa mediante dos eventos internos:
prefijo CONTINUE/CLOSE válido y error de flujo DATA. Con sólo una ranura
disponible, el primer evento entraba y se cerraba la sesión al intentar
el segundo. Base rojo: quedan 4096 eventos/36864 B tras haber tenido
4095/36855 B. Con dos ranuras ya funcionaba. La unidad de admisión ahora
es el mensaje: comprobar cupo de ambos eventos y suma de bytes bajo
colaMu, después append conjunto o cierre general; eventos anteriores
todavía se drenan. No se reduce capacidad ni se altera el orden.

Además, recortar cabecera[:control:control] no libera su backing de
36860 bytes. 128 mensajes excesivos con un CONTINUE de 9 B cada uno,
mismo ArrayBuffer JS reutilizado, retenían aproximadamente 5.28 MB en
heap Go después de GC con sólo 1152 B contabilizados. El candidato
copia sólo el prefijo útil; la memoria temporal máxima para inspección
sigue acotada, no copia el DATA excesivo.

Node/WASM, test focal memoria únicamente, tres repeticiones:
- Base: delta HeapAlloc 5276744, 5276272, 5276272 B, tres rojos.
- Candidato final: 35912, 35488, 35488 B, tres verdes.
Reducción del delta de heap retenido en esta prueba ~99.3%, no
medición de RSS ni rendimiento de producción. El test verifica los
256 eventos, orden, drenaje y cota 2 MiB con margen para metadatos.

## Calificación local

- Base admisión 1 rojo/2 verde, candidato final tres repeticiones
  focales de los tres límites anteriores, los dos de cupo y memoria:
  18/18 casos. WebSocket mock y ArrayBuffer real.
- Go nativo race WISP suite count2 PASS 5.049s; vet PASS.
- Primera suite Node en paralelo abortó por Value.Invoke on undefined
  en un mock antiguo que dormía 1ms antes de invocar onopen, sin
  comprobar instalación. Focal base 20/20 no reprodujo esa carrera.
  Se sustituyó el temporizador ciego en cinco mocks por espera acotada
  a los manejadores instalados (sin alterar producción ni las aserciones).
  Suite Node final count2 PASS, 176 casos de nivel superior PASS, sin
  debilitar pruebas. SHA256 del binario:
  a668955a51f17a45f9bfdf3b62c122d84f3baa193eddb66877d9990e97c31631.
- Chromium real/relay real count2, PASS 15.865s, 90/90 flujos,
  24 sesiones de ciclo de vida, dos EOF ambiguos,
  0 reservas y sesiones. Los seis casos mock se ejecutan dentro del
  mismo Chromium (doce total). Incluye cota de memoria y cupos;
  no afirma que DATA excesivo haya atravesado el relay real.
  Maven no ejecutado localmente. CI nuevos casos en los tres motores.

## Base calificada

05f71fe7: WISP 53286248470 verde en segundo intento exacto, primer
intento cancelado en instalación Playwright/APT tras 25 min antes de
navegadores. Segundo relay job165028727579 artifact18461699376
SHA256 aa223dc33eae288948efce509f3647193427fdc7b1d358445f0a521f7e845f68
CRC OK. Mantenido 165020268402/18460449997 primer intento.
552/552 flujos Chromium/Firefox/WebKit, 144 sesiones de ciclo de vida,
12 EOF, 36 casos mock, 1.112.392 ejecuciones fuzz en segundo banco,
Maven TLS 1.708.006 B y gates Studio aprobados.
Matriz 53286248484: 62947 PASS (31884 native +31063 WASM), 160/187
omitidas, cero fallos; gate 53286248475: 288 Chromium, APK/AAB firmas,
WebKit Linux/macOS, ART omitido por KVM=no. Publicación omitida.
CI exacta del incremento nuevo pendiente.
