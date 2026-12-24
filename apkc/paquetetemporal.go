package main

// El paquete y la firma se escriben primero en un temporal del mismo directorio y luego se
// renombran. Ese temporal no puede llevar un nombre derivado del destino: `ruta + ".tmp"` es
// predecible y, en un directorio compartido, deja que otro usuario plante allí un enlace simbólico
// antes de la escritura, con lo que los bytes del paquete acaban donde apunte el enlace. CreateTemp
// abre con O_EXCL y un nombre aleatorio, así que ni sigue un enlace que ya exista ni reutiliza uno.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// abrirTemporalDePaquete abre un temporal junto a ruta, en el mismo sistema de ficheros, para que
// el rename final sea atómico. Devuelve el fichero y su ruta; quien lo llama borra la ruta si no
// llega a renombrarla.
func abrirTemporalDePaquete(ruta string) (*os.File, string, error) {
	f, err := os.CreateTemp(filepath.Dir(ruta), ".apkc-*")
	if err != nil {
		return nil, "", err
	}
	return f, f.Name(), nil
}

// resolverPassword acepta la contraseña literal o la forma "file:<ruta>" que usa apksigner. La
// forma con fichero es la que evita que la contraseña viaje en una línea de órdenes, donde la lee
// cualquiera que liste procesos.
func resolverPassword(valor string) (string, error) {
	ruta, conFichero := strings.CutPrefix(valor, "file:")
	if !conFichero {
		return valor, nil
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return "", fmt.Errorf("no se puede leer la contraseña de %s: %w", ruta, err)
	}
	// Un fichero escrito con `echo` lleva un salto de línea final que no forma parte de la
	// contraseña; apksigner lo recorta igual al leer su propio file:.
	return strings.TrimRight(string(datos), "\r\n"), nil
}

// esBajoTmp dice si una ruta está en la tmpfs de /tmp, que en escritorio tiene cuota de
// usuario y está prohibida para temporales (regla 12 del repo). Se compara la ruta limpia
// para que "/tmp/./x" y "/tmp/../tmp/x" caigan en el mismo sitio.
func esBajoTmp(ruta string) bool {
	limpia := filepath.Clean(ruta)
	return limpia == "/tmp" || strings.HasPrefix(limpia, "/tmp"+string(os.PathSeparator))
}

// directorioCacheParaPassword devuelve un directorio propio bajo PREFIX (o, si no hay,
// bajo la caché del usuario), siempre fuera de /tmp, y lo crea con 0700.
func directorioCacheParaPassword() (string, error) {
	base := os.Getenv("PREFIX")
	if base == "" || esBajoTmp(base) {
		if cache, err := os.UserCacheDir(); err == nil && cache != "" && !esBajoTmp(cache) {
			base = filepath.Join(cache, "apkc-web")
		}
	}
	if base == "" || esBajoTmp(base) {
		return "", fmt.Errorf("no hay directorio de caché fuera de /tmp para la contraseña del keystore")
	}
	dir := filepath.Join(base, "tmp", "apkc-password")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("no se puede crear %s: %w", dir, err)
	}
	return dir, nil
}

// directorioParaPassword prefiere el directorio del keystore, salvo que esté bajo /tmp
// o no exista como directorio; entonces cae al de caché propio. Es lo que evita que un
// `--keystore /tmp/x.p12` siga dejando la contraseña en la tmpfs prohibida.
func directorioParaPassword(dir string) (string, error) {
	if dir != "" && !esBajoTmp(dir) {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir, nil
		}
	}
	return directorioCacheParaPassword()
}

// crearTemporalDePassword abre el fichero de la contraseña en `dir` y, si ese directorio
// no se puede usar aunque parezca escribible, repite en el de caché. CreateTemp abre con
// O_EXCL y modo 0600; el Chmod explícito lo mantiene aunque cambie el umask del proceso.
func crearTemporalDePassword(dir, prefijo string) (*os.File, error) {
	elegido, err := directorioParaPassword(dir)
	if err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(elegido, prefijo)
	if err != nil {
		if elegido == dir {
			// el directorio del keystore parecía usable pero no se pudo escribir en él
			elegido, err = directorioCacheParaPassword()
			if err != nil {
				return nil, err
			}
			f, err = os.CreateTemp(elegido, prefijo)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		os.Remove(f.Name())
		return nil, err
	}
	return f, nil
}

// escribirPasswordTemporal deja la contraseña en un fichero de solo el dueño y devuelve su ruta,
// que el llamador borra. Es el puente entre una contraseña que llega en memoria y un programa
// externo que sabe leerla con --ks-pass file:. El directorio lo elige el llamador —el del
// keystore— salvo que caiga en /tmp o no se pueda usar, en cuyo caso se usa la caché propia.
func escribirPasswordTemporal(dir, prefijo, password string) (string, error) {
	f, err := crearTemporalDePassword(dir, prefijo)
	if err != nil {
		return "", err
	}
	ruta := f.Name()
	if _, err := f.WriteString(password); err != nil {
		f.Close()
		os.Remove(ruta)
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(ruta)
		return "", err
	}
	return ruta, nil
}
