# Informe: ejecutar las operaciones de `apps.md` en este escritorio con Droidloom

**Fecha:** 2026-11-30
**Contexto:** escritorio Linux con Droidloom (cell en el usuario 1000); datos de otro frente,
transcritos aquí con la sintaxis de los comandos comprobada.
**Aparato histórico de `apps.md`:** MEGA 3, Android 15 (SDK 35), Termux/Arch ARM, Magisk, uid 10237, `u:r:magisk:s0`. `apps.md` sigue siendo correcto para ese aparato: no se modifica.

## Lo que aquí no existe

No hay Termux, chroot, Magisk, `termux-open-url`, `rish`, `enter.sh` ni `ACCESO-ANDROID.md`.
Lo que depende de esas piezas no se reproduce: se sustituye por `adb` contra el cell.

## Arrancar, identificar y devolver el cell

```sh
droidloomctl status --json                      # state: "stopped" o "running"
droidloomctl start                              # tarda ~30 s; vuelve a preguntar el status
SERIE=$(adb devices -l | awk '/model:Droidloom|device:droidloom/{print $1}')
echo "$SERIE"                                   # serial volátil: no quemar la IP ni reutilizarlo
```

Arranca si `status` dice `stopped`; devuélvelo con `droidloomctl stop`. Siempre `adb -s "$SERIE"`:
sin `-s` medirías otro aparato; el serial cambia cada sesión y se recalcula con la orden de arriba.

## Lo que funciona en el cell

Todas estas órdenes corrieron por `adb -s "$SERIE" shell ...` (o `exec-out` para píxeles):

```sh
adb -s "$SERIE" shell am start --user 0 -n com.android.settings/.Settings
adb -s "$SERIE" shell cmd package list packages
adb -s "$SERIE" shell cmd package resolve-activity --brief -n com.android.settings/.Settings
adb -s "$SERIE" shell pm list packages
adb -s "$SERIE" shell dumpsys activity activities | grep topResumedActivity
adb -s "$SERIE" shell input keyevent 3
adb -s "$SERIE" shell getprop ro.build.version.sdk          # -> 37
adb -s "$SERIE" exec-out screencap -p > cell.png            # devuelve bytes PNG
```

Aquí `cmd` y `pm` funcionan: la shell del cell ya es uid 2000 (`shell`), sin `sudo`/`rish`/`su`,
así que no hay `Permission Denial` ni `Failed transaction`. El SDK es 37, no 35.

El `screencap` del display 0 puede salir negro por `FLAG_SECURE` en el `DisplayDevice`. Para píxeles
válidos hay que crear un display virtual (`cmd virtualdevice`, `dumpsys SurfaceFlinger --display-id`,
`am start --display` y `screencap -p -d` con el ID de 64 bits); la skill `droidloom-launch` lo detalla.

## Tabla de sustituciones

| Comando de `apps.md` | Sustituto aquí | No aplica |
| --- | --- | --- |
| `am start --user 0 -n ...` | `adb -s "$SERIE" shell am start --user 0 -n ...` | — |
| `cmd package list packages` | `adb -s "$SERIE" shell cmd package list packages` | — |
| `cmd package resolve-activity --user 0 ...` | `adb -s "$SERIE" shell cmd package resolve-activity ...` | — |
| `pm list packages` | `adb -s "$SERIE" shell pm list packages` | — |
| `sudo dumpsys activity activities` | `adb -s "$SERIE" shell dumpsys activity activities` | el `sudo` sobra |
| `sudo screencap -p ...` | `adb -s "$SERIE" exec-out screencap -p` (display virtual) | el `sudo` sobra |
| `input keyevent 3` / `input tap` | `adb -s "$SERIE" shell input keyevent 3` | — |
| `getprop ro.build.version.sdk` | `adb -s "$SERIE" shell getprop ro.build.version.sdk` | — |
| `termux-open-url`, `am start VIEW` | — | no hay navegador; `am start VIEW` no resuelve |
| Brave Nightly (`com.brave.browser_nightly`) | — | no instalado en el cell |
| `sudo` / `rish` / `su` / `sudo -u shell` | — | el cell ya corre como uid 2000 (`shell`) |
| `enter.sh`, `chroot`, copiar `BOOTCLASSPATH` de `zygote64` | — | no hay Termux ni chroot |
| `ACCESO-ANDROID.md` | — | no existe aquí |

## Capturas: solo el framebuffer del cell

Toda captura válida sale del framebuffer del cell por `adb -s "$SERIE" exec-out screencap -p` (o del
display virtual si el 0 sale negro), **nunca** del escritorio: prohibido `import`, `scrot`,
`gnome-screenshot`, `grim`, `spectacle`, `xwd`, `ffmpeg -f x11grab`/`-f wayland`, `Page.captureScreenshot`,
D-Bus `org.gnome.Shell.Screenshot` y Mutter ScreenCast; la ruta DMA-BUF a Wayland no valida píxeles.
