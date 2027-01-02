# WISP: aislar DATA excesivo tras un prefijo de control completo

Base exacta 9277f0d47c81c4dfb1550d95c34e290e8dafb8a7, rama aislada
feat/go-toolchain-maintained-qualification, Go 1.27.5.

## Regresión concreta

El transporte JS copiaba sólo 1024 B de un ArrayBuffer excesivo
para identificar DATA tras CONTINUE/CLOSE. Un prefijo válido de
115 CONTINUE (1035 B), o de 4095 CONTINUE (36855 B), perdía los
controles y cerraba la sesión en lugar de aislar el DATA del flujo 9.
TestWISPTransportePrefijoGrandeControlCompleto base rojo en ambos
subcasos, 0 B/0 eventos. El caso de 4096 CONTINUE + DATA (total4097)
ya cerraba sesión; preservar esa defensa. Native
TestWISPPrefijoGrandeRespetaCotaPaquetes base rojo: el clasificador
aceptaba más de 4096 paquetes, id9/control36864/true.

Se copia sólo el máximo prefijo legítimo: (4096-1)*9+5=36860 B,
usando vista Uint8Array del ArrayBuffer (sin copia JS adicional);
no se convierte la carga excesiva. El clasificador ahora cuenta
DATA dentro del límite de paquetes, y rechaza exceso sin aplicar
control parcial. Se mantiene el límite de mensaje, política TLS/
origin/egress, defensa de saturación y resto del protocolo.
No es una autorización para recibir DATA ilimitado.

## Calificación

- 40/40 race focal native PASS1.173 s. Candidato final suite WISP
  race2 PASS4.763 s, vet PASS. Test nuevo valida 115,4095,4096.
- Fuzz propiedad de clasificación (prefijo completo y DATA dentro
  de cota) con corte actualizado, seed115 y bordes grandes en
  pruebas deterministas. Primer intento con seeds36 KiB PASS352
  ejecuciones/13.035 s, penalización del ritmo. Se conservan los
  bordes deterministas (native/JS/browser), seed115 en fuzz, sin
  cambiar producción. Final PASS4117 ejecuciones/13.029 s; ritmo
  local limitado, sin atribuirlo a mejora de producción.
- WASM final SHA-256
  38357eb3c388ee39440acf30e81956409fef0af78ebf8a6eacec078b5bd6fe07;
  Node suite WISP PASS con los tres subcasos JS. Verifica exactitud
  del control, dos eventos acotados, flujo 9 aislado y DATA hermano
  siguiente íntegro; exceso de paquetes cierra sesión sin control.
- Banco de navegador ampliado (no se omite prueba previa):
  Chromium real, relay real, 2/2 PASS16.825 s, 90/90 flujos,
  24 ciclos de vida, dos EOF ambiguos, cero reservas/sesiones.
  En los mismos motores se ejecuta además test con WebSocket mock
  y ArrayBuffer real, 6/6 subcasos (tres por recorrido). No afirma
  que el oversized DATA haya viajado por el relay real; Maven
  no ejecutado localmente. Se incluye prueba en CI navegador.

## Calificación de la base

9277f0d4: tres workflows exactos verdes al primer intento,
WISP53283793158, matriz53283793147 y gate53283793220.
552/552 flujos, 144 ciclos de vida, 1484905 ejecuciones fuzz,
62939 PASS (31882 nativas +31057 WASM), 160/187 omitidas, cero fallos.
Gate 288 Chromium, APK/AAB firmas, WebKit Linux y macOS
Playwright rc0, marcadores y verificador165016904784 PASS.
ART omitido por KVM=no, publicación omitida. CI exacta del nuevo
incremento pendiente.
