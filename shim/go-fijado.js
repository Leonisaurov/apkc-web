#!/usr/bin/env node
// Fuente única de la toolchain de las falsaciones del shim: delega en tools/wasm-exec-hash.sh
// la validación de la versión de Go y de la suma de wasm_exec.js. Sin esto cada sonda compilaba
// con el `go` del PATH (go1.27.4 en este escritorio), que está vedado por §312, y la guardia de
// wasm_exec.js miraba sitios distintos en cada guion.
const fs = require("fs");
const path = require("path");
const { spawnSync } = require("child_process");

const raiz = path.resolve(__dirname, "..");
const verificador = path.join(raiz, "tools", "wasm-exec-hash.sh");

// Sourcear el verificador exporta WASM_EXEC_ORIGEN; su mensaje informativo va a stderr para que
// stdout sea solo la ruta validada. Si la versión o la suma no son las fijadas, el `exit` del
// verificador aborta este `sh -c` y no se compila nada.
const resuelto = spawnSync("sh",
  ["-c", '. "$1" >&2 && printf "%s" "$WASM_EXEC_ORIGEN"', "sh", verificador],
  { cwd: raiz, encoding: "utf8", env: process.env });
if (resuelto.status !== 0 || !resuelto.stdout || !resuelto.stdout.trim()) {
  console.error("go-fijado: no pude resolver la toolchain fijada: " +
    ((resuelto.stderr || "") + (resuelto.error ? resuelto.error.message : "")).trim());
  process.exit(1);
}
const wasmExec = resuelto.stdout.trim();
// <GOROOT>/lib/wasm/wasm_exec.js → <GOROOT>
const goroot = path.dirname(path.dirname(path.dirname(wasmExec)));
const go = path.join(goroot, "bin", "go");
if (!fs.existsSync(go)) {
  console.error("go-fijado: no hay go ejecutable en " + go);
  process.exit(1);
}

// Guardia coherente en las cuatro falsaciones: el shim hace `require("./wasm_exec.js")`
// respecto a SU propio directorio (también cuando SHIM apunta a una copia), así que el JS
// validado se copia siempre junto al shim que se va a correr.
function asegurarWasmExec(dirDelShim) {
  const destino = path.join(dirDelShim, "wasm_exec.js");
  fs.copyFileSync(wasmExec, destino);
  return destino;
}

module.exports = { go, wasmExec, goroot, asegurarWasmExec };
