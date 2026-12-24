#!/bin/sh
# Banco de ejecución del fork. No es un test de bytes ni una comparación de `javap`: **ejecuta** lo
# que este fork compila y lo compara con lo que ejecuta la JVM y con lo que ejecuta `d8` sobre el
# mismo fuente. Sirve para adquirir instrucciones sin montar una app: el `.dex` va a
# /data/local/tmp y se corre con `app_process` por `rish`, sin instalar nada, sin pantalla y sin
# permisos de nada.
#
#   uso: sh banco/banco.sh              # con el binario de siempre
#        APKC=$PREFIX/tmp/apkc-gate sh banco/banco.sh
#
# Tres salidas y un veredicto. El código de salida del proceso es el dato: `p.Arranque` termina con
# `System.exit(total)`, así que cualquier error de emisor, traductor o asignación de registros se ve
# como un rc distinto o como un VerifyError en el stderr.
set -e
# `pipefail` no es POSIX (dash no lo tiene), pero mksh/bash sí: sin él `base64 -w0 | enAparato`
# devuelve el rc de enAparato aunque base64 haya fallado y subiera un dex vacío. Se pide con
# guardia porque con `set -e` una opción no soportada abortaría aquí sin motivo.
set -o pipefail 2>/dev/null || true
# En Termux PREFIX es /data/data/com.termux/files/usr; en escritorio tools/entorno.sh lo fija al
# directorio de cache de apkc-web. Usar la ruta de Termux quemada hacia que el banco abortara antes
# de mirar el aparato, sin motivo ni mensaje (auditoria R-3, pendiente de autorizacion).
P=${PREFIX:-/data/data/com.termux/files/usr}
AQUI=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
APKC=${APKC:-$P/tmp/apkc-gate}
SDK=${ANDROID_HOME:-$HOME/Android}
JAR=${ANDROID_JAR:-$SDK/platforms/android-34/android.jar}
# La version de build-tools se elige como en studio/e2e.sh —la mas alta del SDK—, no por una ruta
# fija: tras un reset de fabrica los enlaces de la carpeta vieja quedan con el contexto SELinux del
# usuario anterior y son inaccesibles (aapt2 y d8: permission denied).
BT=${BT:-$(ls -d "$SDK"/build-tools/* 2>/dev/null | sort -V | tail -1)}
[ -x "${BT:-}/d8" ] || { echo "banco: no hay d8 ejecutable en ${BT:-<sin build-tools>}/d8" >&2; exit 1; }
JDK=${JAVA_HOME:-$(dirname "$(dirname "$(command -v javac)")")}
TRABAJO=${TRABAJO:-$P/tmp/banco}
DEXDUMP=/apex/com.android.art/bin/dexdump
# El aparato se alcanza con `rish` (el shell de Shizuku) o, si hay root, con `/usr/sbin/sudo`:
# el `sudo` de Termux no encuentra un `su` que soporte -c. `sudo sh -c` equivale a `rish -c`, pero
# hay que distinguirlos: con un RISH absoluto, llamar `sudo -c` sería una forma inválida.
SUDO=/usr/sbin/sudo
RISH=${RISH:-}
if [ -z "$RISH" ]; then
	if command -v rish >/dev/null 2>&1; then
		RISH=rish
	elif [ -x "$SUDO" ] && "$SUDO" -n true 2>/dev/null; then
		RISH=$SUDO
	fi
fi
MODO_SUDO=0
case ${RISH##*/} in
	sudo) MODO_SUDO=1 ;;
	# Adaptador ADB para el cell de Droidloom: `adb shell sh -c`, mismo patrón que sudo,
	# pero adbd ya hereda BOOTCLASSPATH/DEX2OATBOOTCLASSPATH de init y /proc/<zygote>/environ
	# no es legible para uid shell. Modo 2 = sin preludio, la shell del aparato lo trae.
	sudo-adb) MODO_SUDO=2 ;;
esac

# con `sudo`, `app_process64` arranca sin el entorno de Android y aborta con
# «BOOTCLASSPATH and DEX2OATBOOTCLASSPATH must not be empty». Shizuku ya lo trae; para root se copia
# el de zygote64, que es el mismo que usa el sistema (medido tras el reset, 2026-11-08).
PRELUDIO_APARATO=
if [ "$MODO_SUDO" = 1 ]; then
	zygote=$("$RISH" sh -c 'pidof zygote64 2>/dev/null || pidof zygote 2>/dev/null' | tr -d '\r') || true
	if [ -z "$zygote" ]; then
		echo "banco: no hay zygote64 ni zygote en el aparato; sin su BOOTCLASSPATH app_process64 aborta" >&2
		exit 1
	fi
	# sin grep|sed: un grep sin coincidencias devolvía 1 y dejaba el preludio vacío en silencio
	entorno=$("$RISH" sh -c "tr '\0' '\n' < /proc/$zygote/environ" | tr -d '\r') || true
	while IFS= read -r fila; do
		case $fila in
		BOOTCLASSPATH=*|DEX2OATBOOTCLASSPATH=*|SYSTEMSERVERCLASSPATH=*|STANDALONE_SYSTEMSERVER_JARS=*)
			if [ -z "$PRELUDIO_APARATO" ]; then
				PRELUDIO_APARATO="export $fila"
			else
				PRELUDIO_APARATO="$PRELUDIO_APARATO; export $fila"
			fi
			;;
		esac
	done <<EOF
$entorno
EOF
	if [ -z "$PRELUDIO_APARATO" ]; then
		echo "banco: el entorno de zygote ($zygote) no trae BOOTCLASSPATH; app_process64 no arrancaría" >&2
		exit 1
	fi
fi

# enAparato: un comando en la shell del aparato. `rish -c` y `sudo sh -c` son lo mismo para lo que
# hace falta aquí (escribir en /data/local/tmp, correr `app_process64` y `dexdump`). MODO_SUDO
# distingue los dos: con un RISH absoluto, `$RISH -c` sería `sudo -c`, forma inválida.
enAparato() {
	if [ "$MODO_SUDO" -ge 1 ]; then
		if [ -n "$PRELUDIO_APARATO" ]; then
			"$RISH" sh -c "$PRELUDIO_APARATO; $1"
		else
			"$RISH" sh -c "$1"
		fi
	else
		"$RISH" -c "$1"
	fi
}

[ -x "$APKC" ] || { echo "banco: falta el binario en $APKC (go build -o $APKC . en apkc/)"; exit 1; }
[ -n "$RISH" ] || { echo "banco: ni rish (Shizuku) ni /usr/sbin/sudo; sin uno de los dos el banco no puede ejecutar dex" >&2; exit 1; }
# dexdump vive en el aparato: comprobar allí que existe y es ejecutable, no en el escritorio
enAparato "[ -x $DEXDUMP ] && echo dexdump=ok" 2>/dev/null | grep -q 'dexdump=ok' || {
	echo "banco: no hay dexdump ejecutable en $DEXDUMP (en el aparato)" >&2; exit 1; }
# el trabajo tiene que quedar bajo el tmp de Termux: el guion lo borra al empezar
case $TRABAJO in
	$P/tmp/*) ;;
	*) echo "banco: TRABAJO tiene que estar bajo $P/tmp (es $TRABAJO)"; exit 1 ;;
esac

rm -rf "$TRABAJO"
mkdir -p "$TRABAJO/jc" "$TRABAJO/scr" "$TRABAJO/nuestro" "$TRABAJO/d8" "$TRABAJO/d8desde"

# 1. las clases de referencia: javac hace las dos, y nuestro emisor hace Ver
"$JDK/bin/javac" -d "$TRABAJO/scr" "$AQUI/banco/src/p/Ver.java"
"$JDK/bin/javac" -cp "$TRABAJO/scr" -d "$TRABAJO/jc" "$AQUI/banco/src/p/Arranque.java"
"$APKC" compile --android-jar "$JAR" -o "$TRABAJO/nuestro" "$AQUI/banco/src/p/Ver.java" >"$TRABAJO/compile.log" 2>&1 || {
	echo "banco: apkc compile fallo"; tail -3 "$TRABAJO/compile.log"; exit 1; }
cp "$TRABAJO/jc/p/Arranque.class" "$TRABAJO/nuestro/p/"

# 1b. el camino "todo nuestro" (§66): las DOS fuentes compiladas por `apkc compile` —el `main` con
#     `String[]` incluido— y dexadas por `apkc dex`. "Ni javac ni d8" se comprueba, no se afirma
#     por construcción: dos señuelos en el PATH dejan marca y fallan si apkc levanta uno.
#     Límite de esta comprobación: `apkc/doctor.go` resuelve `javacPath`/`d8Path` a rutas absolutas,
#     así que un lanzamiento por ruta absoluta NO dejaría marca en el PATH. Para falsificar eso
#     haría falta `strace` o correr el banco en el aparato (fuera del alcance de este guion).
mkdir -p "$TRABAJO/todo" "$TRABAJO/sin-procesos"
for herramienta in javac d8; do
	cat > "$TRABAJO/sin-procesos/$herramienta" <<SENUELO
#!/bin/sh
printf '%s\n' "$herramienta" >> "$TRABAJO/sin-procesos/uso"
exit 99
SENUELO
	chmod +x "$TRABAJO/sin-procesos/$herramienta"
done
PATH_ORIGINAL=$PATH
PATH="$TRABAJO/sin-procesos:$PATH"
"$APKC" compile --android-jar "$JAR" -o "$TRABAJO/todo" \
	"$AQUI/banco/src/p/Ver.java" "$AQUI/banco/src/p/Arranque.java" >"$TRABAJO/todo.log" 2>&1 || {
	echo "banco: apkc compile (todo nuestro) fallo"; tail -3 "$TRABAJO/todo.log"; exit 1; }
"$APKC" dex -o "$TRABAJO/todo.dex" "$TRABAJO/todo" >"$TRABAJO/tododex.log" 2>&1 || {
	echo "banco: apkc dex (todo nuestro) fallo"; tail -3 "$TRABAJO/tododex.log"; exit 1; }
PATH=$PATH_ORIGINAL
if [ -f "$TRABAJO/sin-procesos/uso" ]; then
	echo "banco: el camino «todo nuestro» levantó $(sort -u "$TRABAJO/sin-procesos/uso" | tr '\n' ' ')(se esperaba sin javac ni d8)" >&2
	exit 1
fi
echo "banco: el camino «todo nuestro» no levantó javac ni d8  ok"

# 2. los tres dex: el nuestro (nuestra Ver + javac Arranque), el de d8 sobre javac, y el de d8
#    sobre nuestra Ver (para separar "el emisor escribe bien" de "el traductor dexa bien")
"$APKC" dex -o "$TRABAJO/nuestro.dex" "$TRABAJO/nuestro" >"$TRABAJO/dex.log" 2>&1 || {
	echo "banco: apkc dex fallo"; tail -3 "$TRABAJO/dex.log"; exit 1; }
"$BT/d8" --release --min-api 21 --lib "$JAR" --output "$TRABAJO/d8" \
	"$TRABAJO/scr/p/"*.class "$TRABAJO/jc/p/Arranque.class" >/dev/null 2>&1
"$BT/d8" --release --min-api 21 --lib "$JAR" --output "$TRABAJO/d8desde" \
	"$TRABAJO/nuestro/p/"*.class >/dev/null 2>&1

# 3. la JVM, que es el oráculo que no necesita teléfono: código de salida **y texto**
set +e
java_out=$("$JDK/bin/java" -cp "$TRABAJO/scr:$TRABAJO/jc" p.Arranque 2>&1); jvm=$?
set -e
echo "  jvm (javac): rc=$jvm, salida: $(printf '%s' "$java_out" | tr '\n' '|')"
# 102 es el rc medido de p.Arranque (Ver.total): sin este literal, un oráculo cambiado haría
# que todos los dex «pasaran» aunque ejecutaran otra cosa. Fail-closed.
[ "$jvm" = 102 ] || { echo "banco: la JVM devolvió rc=$jvm, se esperaba 102; el oráculo cambió" >&2; exit 1; }

# 4. el aparato ejecuta los tres dex, sin instalar nada
sube() { # nombre -> /data/local/tmp/ nombre .dex
	b64=$(base64 -w0 "$2") || return 1
	[ -n "$b64" ] || { echo "banco: base64 dejó vacío $2; no subo un dex vacío" >&2; return 1; }
	printf '%s' "$b64" | enAparato "toybox base64 -d > /data/local/tmp/$1.dex"
}
corre() { # alias -> salida y rc del app_process. La salida se deja en un fichero del aparato y se baja
	# en base64: con una tuberia directa el cliente de rish deja el texto del programa en el terminal y
	# devuelve solo la ultima linea, y el banco compararia contra nada (visto en la primera corrida).
	i=0
	while [ $i -lt 3 ]; do
		enAparato "export CLASSPATH=/data/local/tmp/$1.dex; /system/bin/app_process64 /data/local/tmp p.Arranque > /data/local/tmp/$1.out 2>&1; echo rc=\$? >> /data/local/tmp/$1.out" >/dev/null 2>&1
		# la bajada se redirige a un fichero local: cuando rish ve un terminal duplica ahi lo que imprime
		enAparato "toybox base64 /data/local/tmp/$1.out" > "$TRABAJO/corre.b64" 2>/dev/null
		sal=$(base64 -d < "$TRABAJO/corre.b64" | tr -d '\r')
		case $sal in *"rc="*) break ;; esac
		i=$((i + 1))
		sleep 2
	done
	printf '%s\n' "$sal"
}
veredicto() { # alias de dex, descripcion
	s=$1; t=$2
	set +e
	sal=$(corre "$s"); rcs=$(echo "$sal" | sed -n 's/^rc=//p' | tail -1)
	set -e
	txt=$(printf '%s\n' "$sal" | sed '/^rc=/d')
	v=$(echo "$sal" | grep -c "VerifyError\|NoClassDefFound" || true)
	if [ "$rcs" = "$jvm" ] && [ "$txt" = "$java_out" ] && [ "$v" = "0" ]; then
		echo "  $t: rc=$rcs y salida igual a la JVM  ok"
	else
		echo "  $t: rc=$rcs y salida «$(printf '%s' "$txt" | tr '\n' '|')» contra rc=$jvm «$(printf '%s' "$java_out" | tr '\n' '|')»  FALLO"
		printf '%s\n' "$sal" | sed 's/^/      /'
		exit 1
	fi
	# el rc se lee en la MISMA llamada que corre dexdump, y se reintenta: con dos llamadas seguidas el
	# cliente leía el fichero antes de que el aparato lo escribiera, y a veces rish devuelve la salida
	# vacía aunque el comando haya corrido (el veredicto salia con el `rc` en blanco)
	dv=""
	i=0
	while [ $i -lt 4 ]; do
		enAparato "$DEXDUMP /data/local/tmp/$s.dex >/dev/null 2>&1; echo \$?" > "$TRABAJO/dv.txt" 2>/dev/null
		dv=$(tr -d '\r' < "$TRABAJO/dv.txt")
		case $dv in *[0-9]*) break ;; esac
		i=$((i + 1))
		sleep 1
	done
	[ "$dv" = "0" ] && echo "    dexdump verificando: rc 0" || { echo "    dexdump rc=$dv"; exit 1; }
}
sube bnuestro "$TRABAJO/nuestro.dex"
sube bd8 "$TRABAJO/d8/classes.dex"
sube bd8desde "$TRABAJO/d8desde/classes.dex"
sube btodo "$TRABAJO/todo.dex"
veredicto bnuestro "nuestro dex (Go de punta a punta)"
veredicto bd8 "dex de d8 sobre javac"
veredicto bd8desde "dex de d8 sobre nuestra Ver"
veredicto btodo "nuestro dex con nuestro main (sin javac ni d8)"

# 5. el doble oráculo: se informa, no se exige. `d8` sobre nuestra `Ver` y sobre la de javac no salen
#    iguales porque el código de las dos clases no es el mismo (javac pliega `new StringBuilder();
#    append("...")` en el constructor `StringBuilder(String)` y nosotros escribimos las dos filas, §53),
#    y eso es una diferencia de forma ya aceptada. Lo que sí se exige es que las dos *ejecuten* igual,
#    que es lo que comprueban los veredictos de arriba.
if cmp -s "$TRABAJO/d8/classes.dex" "$TRABAJO/d8desde/classes.dex"; then
	echo "  d8 sobre javac y d8 sobre nuestra Ver: $(wc -c < "$TRABAJO/d8/classes.dex" | tr -d ' ') bytes idénticos"
else
	echo "  d8 sobre javac y d8 sobre nuestra Ver: $(wc -c < "$TRABAJO/d8/classes.dex" | tr -d ' ') y $(wc -c < "$TRABAJO/d8desde/classes.dex" | tr -d ' ') bytes (forma distinta: javac pliega el primer append en el constructor, §53)"
fi

# 6. la interoperabilidad que ningun oraculo de bytes daba: se ejecuta la Ver emitida por nosotros con
#    el Arranque de javac, en el arbol de paquetes que exige el classpath, con `-Xverify:all`. El
#    StackMapTable estaba en el plan 5.23 y se cerro en el §65: si vuelve a faltar, la JVM lo dice.
mkdir -p "$TRABAJO/mix/p"
cp "$TRABAJO/jc/p/Arranque.class" "$TRABAJO/mix/p/"
cp "$TRABAJO/nuestro/p/Ver"*.class "$TRABAJO/mix/p/"
cp "$TRABAJO/nuestro/p/Operable.class" "$TRABAJO/mix/p/"
set +e
mixto=$("$JDK/bin/java" -Xverify:all -cp "$TRABAJO/mix" p.Arranque 2>&1); mezcla=$?
set -e
if echo "$mixto" | grep -q "VerifyError\|StackMapTable\|Expecting a stackmap frame"; then
	echo "  jvm con nuestra clase emitida: VerifyError  FALLO"
	echo "$mixto" | head -3 | sed 's/^/      /'; exit 1
elif [ "$mezcla" != "$jvm" ] || [ "$mixto" != "$java_out" ]; then
	echo "  jvm con nuestra clase emitida: rc=$mezcla (la JVM dice $jvm)  FALLO"
	echo "$mixto" | head -3 | sed 's/^/      /'; exit 1
else
	echo "  jvm con nuestra clase emitida (Xverify:all): rc=$mezcla y salida igual a la JVM  ok"
fi
echo "banco: en orden"
