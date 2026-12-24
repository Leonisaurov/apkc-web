#!/usr/bin/env bash
# Compatibilidad con el nombre usado por las instrucciones históricas.
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd)
exec bash "$here/descarga-aosp-base.sh" "$@"
