# Paridad funcional APKC Emulator Web → GTK Linux

Rama de revisión independiente `review/linux-native-parity-20270102`.
No se mezclan cambios con main, Pages, Surge ni ramas activas.
Referencia de comparación: web `1cc3344fd46bcdc3f5aa994e4f2433fe0f3a52be`,
Studio `16fc3031c376faacc3e8be26d897d4c8c20afa` (ancestros de la revisión).
El núcleo continúa único en el submódulo Emulador; Linux solo consume su contrato y
usa GTK/Cairo/Pango para la composición nativa. El navegador se usa solamente como
oráculo externo, no en la aplicación Linux.

**No se declara paridad completa mientras quede una fila sin verificar.** Las
capacidades de compilador/editor de APKC Studio no se confunden con el emulador.
USB, Bluetooth físico, Wi-Fi físico, WISP, ADB completo y ART universal se mantienen
fuera del alcance acordado originalmente.

| Capacidad del emulador web | Estado GTK | Fuente de evidencia |
|---|---|---|
| Importar APK, instalar, abrir, inventario, iconos reales/fallback | PASS | Gate vertical anterior y XDND actual |
| Arrastrar APK, reinstalación, inválida no destruye sesión | PASS | `drop_ui_gate.py`, dos APK reales, gesto X11 |
| Ejecutar, cerrar y reabrir, registro persistente | PASS | Gate vertical y XDND |
| DEX / recursos / PackageManager | Mismo núcleo | Pin recursivo; no implica todas las apps |
| EditText, búsqueda, botones, ListView, diálogo custom | PASS demostrado para ApkShare | Gate vertical anterior; repetir tras cambios |
| Capturas de textos, último valor incluso vacío; filas sin ID | PASS parcial | Normalización de capturas y prueba texto vacío |
| CheckBox, RadioButton, Switch, ToggleButton | PASS funcional | Fixture de paridad UI firmada y X11 |
| Opciones de menú, ítems reales, Toast | PASS | Fixture menú, respuesta DEX y captura GTK |
| Canvas onDraw (color, línea, rectángulo, círculo, texto) | PASS para cinco ops | Fixture DEX real y traza Cairo/Pango |
| Diálogo editable, cursor y acción de aceptación | PASS para fixture | Escribir Dialog123 mediante teclado y callback real |
| Scroll vertical y clic en botón fuera de primera pantalla | PASS para fixture | Rueda X11 y botón inferior ejecutado |
| Recrear actividad | Implementación; prueba completa pendiente | Acepta evento seguro del núcleo |
| Gestos táctiles/arrastre interno del guest | NOT TESTED | Adaptador permite evento seguro; falta entrada GTK |
| Consentimiento, exportación y revocación de oferta | PASS previo | Gate vertical anterior, debe conservarse |
| Instalar update de revisión, descubrir y consentir | PASS parcial | Primera entrega, consulta HTTPS y tests Git/Go; gate entre commits reales en curso |
| Permisos declarados, persistencia por identidad, solicitudes | PENDIENTE | Studio tiene panel de permisos |
| Importar y convertir AAB/perfil módulos | PENDIENTE | Studio usa aab-plan y aab-apk |
| Hot swap DEX explícito y recursos | PENDIENTE | Studio usa órdenes verificadas de intercambio; no abrir rutas arbitrarias host |
| Diagnósticos, consola, diagnóstico de nativos, registro | PENDIENTE | Studio presenta canales del modelo |
| Controles de reloj/pausa, reinicio y ciclo de vida | PENDIENTE de cobertura | Bombeo automático existente y recreación |
| Navegación y gestos/superficies avanzadas, listas complejas | NOT TESTED | Se necesitan apps de referencia y casos adversariales |
| Selector Android de aplicaciones (ResolverActivity) | NO IMPLEMENTADO en el núcleo | Puente de archivo no es ResolverActivity |
| Fid. visual exacta, estilos/mediciones, decor del sistema | NOT TESTED de forma general | GTK nativo aproximado, no igualdad de píxeles |
| USB/BT/Wi-Fi físicos, WISP, ADB completo, ART universal | Fuera de alcance | Instrucción original |

## Gate nuevo

```sh
# Desde la revisión con submódulos actualizados:
sh tools/materializar-emulador.sh "$PWD"
CGO_ENABLED=0 go test -C tools/desktop-native .
CGO_ENABLED=0 go build -C apkc -o /ruta/privada/apkc .
CGO_ENABLED=0 go build -C tools/desktop-native -o /ruta/privada/apkc-gtk .
# Copiar fixtures/parity-ui a ruta privada, crear un keystore fixture temporal y construirlo
# con el mismo comando documentado en REVIEW.md (no publicar el APK ni la clave).
xvfb-run -a -s '-screen 0 1100x950x24' python3 tools/desktop-native/parity_ui_gate.py \
  --gtk /ruta/privada/apkc-gtk --core /ruta/privada/apkc \
  --fixture /ruta/privada/parity-ui/build/app.apk \
  --icon studio/apkc-emulador/assets/android-default-app-icon-api34.png --out /ruta/privada/evidencia
```

Prueba local con ventana GTK real, fixture firmada, interacción X11 y modelo Go:
`PASS real GTK: draw operations, dynamic empty, marked widgets, options menu, Toast, dialog input, scroll and bottom action`.
Se encontró un rechazo real al pulsar el menú: el filtro de la sesión Linux
omitía `--menu-item`. Se corrigió en el único núcleo con lista cerrada de eventos
sin acceso a rutas host; las órdenes peligrosas siguen rechazadas. La prueba
unitaria y el gate visual son ambos necesarios. No se suben APK privadas.

CI usa solo fixtures sintéticas, no la APK del propietario.
