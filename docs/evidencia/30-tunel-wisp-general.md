## 403. Túnel TCP real por /wisp-general/ (2026-11-27)

Este bloque continúa el §400: allí se midió el despliegue del relay y su control de
acceso con handshake; aquí se mide un túnel TCP completo por `/wisp-general/`. El
cliente es un programa Go de caché, fuera del repo, que copia el formato de tramas
de `tools/wispd/cliente_prueba_test.go:78` y `tools/wispd/tramas.go:69` sin compartir
código con el relay (`main.go:3-5`). El relay desplegado lleva el binario sha
`1e90114cc3c6ff609efb884fd98cc52841d986fa469e0bf95423cd4cc00bfa1b`.

### Oráculo

Desde `/home/leonisauro/.cache/apkc-web/wisp-tunel-real/`:

    tcr -r 256M -q -- env GOTMPDIR=/home/leonisauro/.cache/apkc-web/wisp-tunel-real/gotmp GOFLAGS=-mod=mod /home/leonisauro/sdk/go1.24.0/bin/go run . | tee /home/leonisauro/.cache/apkc-web/wisp-tunel-real/salida.txt

### Salida literal

Contenido de `/home/leonisauro/.cache/apkc-web/wisp-tunel-real/salida.txt`, leído
con `sed -n '1,24p'`:

```
CA bundle: 118 raíces cargadas

=== caso positivo ===
handshake WSS: url=wss://wisp.dolci-vita.link/wisp-general/ Origin=http://127.0.0.1:8801 status=101 err=<nil>
CONNECT enviado: example.com:443 (TCP, streamID=1)
TLS dentro del tunel: OK version=0x0304 cipher=TLS_AES_128_GCM_SHA256 serverName=example.com
HTTP por el tunel: status=200 proto=HTTP/1.1 server="cloudflare"
cuerpo por el tunel: longitud=577 sha256=25ddf2c883e0d1958ea971d279a7e4f0fd446724ee3db7db19dadabd4a62e484
cuerpo guardado: /home/leonisauro/.cache/apkc-web/wisp-tunel-real/cuerpo-tunel.bin
directo Go: status=200 longitud=577 sha256=25ddf2c883e0d1958ea971d279a7e4f0fd446724ee3db7db19dadabd4a62e484
cmp byte a byte tunel vs directo Go: true

=== casos negativos ===
CONNECT negativo: 127.0.0.1:443
  handshake WSS: status=101 err=<nil>
  CLOSE recibido: motivo=0x41 (info-invalida)
CONNECT negativo: example.com:80
  handshake WSS: status=101 err=<nil>
  CLOSE recibido: motivo=0x41 (info-invalida)
CONNECT negativo: mal.example:443
  handshake WSS: status=101 err=<nil>
  CLOSE recibido: motivo=0x42 (host-inalcanzable)

negativos sin CLOSE limpio: 0 de 3
```

El cliente trata como fallo negativo cualquier `DATA inesperado`
(`main.go:339`); la salida no registra ninguno, por lo que los tres negativos
cierran con CLOSE limpio y sin DATA.

### Fronteras

- El túnel se midió con el cliente Go de caché, **no** desde la pestaña: el botón
  de red general aún no está cableado. No se afirma que la página use este túnel.
- `apksigner` y `zipalign` no aplican aquí: no se produjo ningún APK.
- Sin gate ni publicación.
- La causa del truncamiento con `Connection: close` queda `incierto`.
