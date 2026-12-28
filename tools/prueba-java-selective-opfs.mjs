// Gate focal de emisión Java selectiva en Chromium/OPFS. Prepara una copia temporal de Studio,
// habilita el experimento solo en esa copia del worker y deja intactos los fuentes del submódulo.
import { spawnSync } from "node:child_process";
import fs from "node:fs";
import net from "node:net";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const raiz = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const estudio = path.join(raiz, "studio");
const requerido = ["APKC_WASM", "APK_EJEMPLO", "KS_EJEMPLO", "ANDROID_JAR", "GOROOT"];
for (const clave of requerido) {
  if (!process.env[clave] || !fs.existsSync(process.env[clave])) {
    throw new Error(`${clave} debe señalar un archivo o directorio local existente`);
  }
}
const clases = Number(process.env.APKC_I4_CLASSES || 100);
if (!Number.isInteger(clases) || clases < 2 || clases > 244) {
  throw new Error("APKC_I4_CLASSES debe ser un entero entre 2 y 244");
}

async function puertoLibre() {
  return new Promise((resolve, reject) => {
    const servidor = net.createServer();
    servidor.once("error", reject);
    servidor.listen(0, "127.0.0.1", () => {
      const { port } = servidor.address();
      servidor.close((error) => error ? reject(error) : resolve(port));
    });
  });
}

function reemplazarUnaVez(texto, antes, despues, nombre) {
  const primera = texto.indexOf(antes);
  if (primera < 0 || texto.indexOf(antes, primera + antes.length) >= 0) {
    throw new Error(`no se encontró una única ubicación para ${nombre}`);
  }
  return texto.slice(0, primera) + despues + texto.slice(primera + antes.length);
}

const temporal = fs.mkdtempSync(path.join(os.tmpdir(), "apkc-java-selective-opfs-"));
try {
  const copia = path.join(temporal, "studio");
  fs.cpSync(estudio, copia, { recursive: true });

  const workerPath = path.join(copia, "hospedador.js");
  const worker = fs.readFileSync(workerPath, "utf8");
  fs.writeFileSync(workerPath, reemplazarUnaVez(worker,
    'go.env = { HOME: "/home/usuario", ANDROID_HOME: "/android", JAVA_HOME: "/jvm", ...(env || {}) };',
    'go.env = { HOME: "/home/usuario", ANDROID_HOME: "/android", JAVA_HOME: "/jvm", APKC_EXPERIMENTAL_JAVA_SELECTIVE: "1", APKC_EXPERIMENTAL_JAVA_MANIFEST: "1", ...(env || {}) };',
    "las banderas experimentales del worker"));

  const pruebaPath = path.join(copia, "prueba-pestana.js");
  let prueba = fs.readFileSync(pruebaPath, "utf8");
  prueba = prueba.replaceAll("hospedador.", "window.hospedador.");
  prueba = prueba.replace("!!document.getElementById('codigo') && typeof correr === 'function'",
    "!!document.getElementById('codigo') && typeof correr === 'function' && !!window.hospedador");
  prueba = reemplazarUnaVez(prueba,
    '        const log = String(r.consola || "");\n',
    `        const log = String(r.consola || "");
        const javaLogs = log.split(String.fromCharCode(10)).filter(line => /Java selectiva experimental|Go Java output manifest/.test(line));
        let manifestClasses = null, manifestClassHashes = null, manifestError = null;
        try {
          const manifest = JSON.parse(new TextDecoder().decode(await window.hospedador.bytes("/proyecto/build/java-incremental-manifest.json")));
          const classes = manifest.classes || {};
          manifestClasses = Object.keys(classes).length;
          manifestClassHashes = Object.entries(classes).map(([name, value]) => [name, value.sha256]).sort((a,b) => a[0].localeCompare(b[0]));
        } catch (e) { manifestError = String(e && e.message || e); }
`,
    "captura de manifest y emisión selectiva");
  prueba = reemplazarUnaVez(prueba,
    "          entryHashes, detail, otherStages, classInput:",
    "          javaLogs, manifestClasses, manifestClassHashes, manifestError, entryHashes, detail, otherStages, classInput:",
    "resultado Java por build");
  prueba = reemplazarUnaVez(prueba,
    "const byteEquivalent = JSON.stringify(edit.entryHashes) === JSON.stringify(clean.entryHashes);",
    "const byteEquivalent = JSON.stringify(edit.entryHashes) === JSON.stringify(clean.entryHashes) && JSON.stringify(edit.manifestClassHashes) === JSON.stringify(clean.manifestClassHashes);",
    "comparación de todas las clases y entradas APK");
  prueba = reemplazarUnaVez(prueba,
    "fallback.fallbackBytesEqual = JSON.stringify(fallback.entryHashes) === JSON.stringify(fallbackClean.entryHashes);",
    "fallback.fallbackBytesEqual = JSON.stringify(fallback.entryHashes) === JSON.stringify(fallbackClean.entryHashes) && JSON.stringify(fallback.manifestClassHashes) === JSON.stringify(fallbackClean.manifestClassHashes);",
    "comparación del fallback de caché");
  fs.writeFileSync(pruebaPath, prueba);

  const [port, cdp] = await Promise.all([puertoLibre(), puertoLibre()]);
  const entorno = {
    ...process.env,
    APKC_I4_PERF: "1",
    APKC_I4_CLASSES: String(clases),
    CHROME_BIN: process.env.CHROME_BIN || (fs.existsSync("/usr/bin/chromium") ? "/usr/bin/chromium" : "chromium-browser"),
    PREFIX: temporal,
    STUDIO_SERVIDOR_PORT: String(port),
    STUDIO_PORT: String(cdp),
  };
  const corrida = spawnSync(process.execPath, [pruebaPath], {
    cwd: copia,
    env: entorno,
    encoding: "utf8",
    maxBuffer: 30 * 1024 * 1024,
  });
  const salida = String(corrida.stdout || "") + String(corrida.stderr || "");
  const linea = salida.split(/\r?\n/).find((x) => x.startsWith("I4_OPFS_PERFORMANCE "));
  if (!linea) throw new Error(`el gate no publicó sus mediciones (código ${corrida.status}):\n${salida.slice(-5000)}`);
  const datos = JSON.parse(linea.slice("I4_OPFS_PERFORMANCE ".length));
  const errores = [];
  for (const [i, par] of datos.runs.entries()) {
    const seleccion = par.edit.javaLogs.find((x) => x.includes("emisión Java selectiva experimental: 1 de ")) || "";
    if (!seleccion.includes(`1 de ${datos.classes + 4} salidas de clase emitidas`)) {
      errores.push(`par ${i + 1}: emisión selectiva ausente o roster inesperado`);
    }
    if (par.edit.manifestClasses !== datos.classes + 4 || par.edit.manifestError) {
      errores.push(`par ${i + 1}: manifiesto no persistido/validado`);
    }
    if (!par.byteEquivalent) errores.push(`par ${i + 1}: .class o entrada APK difiere del build limpio`);
  }
  if (!datos.fallback.fallbackWarning || !datos.fallback.fallbackBytesEqual) {
    errores.push("la caché DEX corrupta no cayó a salida byte equivalente");
  }
  if (corrida.status !== 0) errores.push(`el runner salió con ${corrida.status}`);
  console.log(JSON.stringify({
    fixture: datos.classes,
    editedClassesEmitted: datos.runs.map((x) => x.edit.javaLogs.find((linea) => linea.includes("emisión Java selectiva experimental: 1 de ")) || null),
    manifestClassCount: datos.runs.map((x) => x.edit.manifestClasses),
    classAndAPKEquality: datos.runs.map((x) => x.byteEquivalent),
    editCleanWallMs: datos.runs.map((x) => [x.edit.wallMs, x.clean.wallMs]),
    editCleanDexStageMs: datos.runs.map((x) => [x.edit.dexStageMs, x.clean.dexStageMs]),
    medianEditCleanWallMs: [datos.medianEditWallMs, datos.medianCleanWallMs],
    corruptCacheFallbackEqual: datos.fallback.fallbackBytesEqual,
    firstBuildFallbackReason: datos.runs[0].seed.javaLogs.find((linea) => linea.includes("se usó el build completo")) || null,
    errors: errores,
  }, null, 2));
  if (errores.length) throw new Error(errores.join("; "));
} finally {
  fs.rmSync(temporal, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
}
