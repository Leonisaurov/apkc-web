#!/usr/bin/env bash
# Descarga únicamente las fuentes y atribuciones públicas fijadas. No JARs.
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd)
api=${1:?nivel de API obligatorio}
out=${2:?directorio nuevo obligatorio}
# Una caché es opcional y sus bytes siempre se validan contra el mismo pin.
cache=${3:-}
case "$api" in
  27) tag=android-8.1.0_r1 ;;
  28) tag=android-9.0.0_r1 ;;
  29) tag=android-10.0.0_r1 ;;
  30) tag=android-11.0.0_r1 ;;
  31) tag=android-12.0.0_r1 ;;
  32) tag=android-12.1.0_r1 ;;
  33) tag=android-13.0.0_r1 ;;
  34) tag=android-14.0.0_r75 ;;
  35) tag=android-15.0.0_r1 ;;
  *) echo "Nivel no admitido por esta descarga: $api" >&2; exit 2 ;;
esac

# Valida cobertura exacta de ambos manifiestos antes de crear la salida.
# Solo los nombres fijados, planos y únicos pueden participar.
python3 - "$here/aosp/$api.fuentes" "$here/aosp/$api.sha256" <<'PY'
import pathlib,re,sys
paths,hashes=map(pathlib.Path,sys.argv[1:])
sources={}
for line in paths.read_text().splitlines():
    row=line.split()
    if len(row)!=3: raise SystemExit("Entrada de fuente inválida")
    name,repo,path=row
    if (name in sources or not re.fullmatch(r"[A-Za-z0-9_.-]+",name)
        or name in (".","..") or not re.fullmatch(r"[A-Za-z0-9_./-]+",repo)
        or not re.fullmatch(r"[A-Za-z0-9_./-]+",path)
        or any(t in ("",".","..") for v in (repo,path) for t in v.split("/"))):
        raise SystemExit("Manifiesto de fuentes inválido")
    sources[name]=(repo,path)
digest={}
for line in hashes.read_text().splitlines():
    row=line.split()
    if len(row)!=2 or not re.fullmatch(r"[0-9a-f]{64}",row[0]) or row[1] in digest:
        raise SystemExit("Manifiesto de huellas inválido")
    digest[row[1]]=row[0]
if not sources or set(sources)!=set(digest):
    raise SystemExit("Manifiestos de rutas y huellas no coinciden")
PY
mkdir -- "$out"
while read -r nombre repo ruta; do
  esperado=$(awk -v nombre="$nombre" '$2==nombre {print $1}' "$here/aosp/$api.sha256")
  provisional="$out/$nombre.part"
  if [ -n "$cache" ] && [ -f "$cache/$nombre" ] &&
     [ "$(sha256sum -- "$cache/$nombre" | awk '{print $1}')" = "$esperado" ]; then
    cp -- "$cache/$nombre" "$provisional"
  else
    curl --fail --silent --show-error --location --retry 2 --max-time 90 \
      "https://android.googlesource.com/platform/$repo/+/refs/tags/$tag/$ruta?format=TEXT" |
      base64 -d > "$provisional"
  fi
  printf '%s  %s\n' "$esperado" "$provisional" | sha256sum --strict -c -
  mv -- "$provisional" "$out/$nombre"
done < "$here/aosp/$api.fuentes"
(cd -- "$out" && sha256sum --strict -c "$here/aosp/$api.sha256")
