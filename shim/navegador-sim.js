// hospedador con forma de navegador para apkc.wasm: no usa el fs de Node, sino un fs en memoria
// con la misma API (24 funciones) que exige src/syscall/fs_js.go. Si apkc corre aquí, puede correr
// en una pestaña con OPFS detras, sin server y sin SDK.
//
// necesita wasm_exec.js junto a este fichero (no se versiona, es de tu GOROOT):
//   cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .
// uso: node navegador-sim.js [opciones] <apkc.wasm> <comando de apkc...>
//   --montar <fichero real>:<ruta dentro del fs simulado>   (repetible)
//   --exportar <ruta simulada>:<fichero real>                (repetible)
// Ejemplo, firmar un apk sin ningún programa externo y sin server:
//   node navegador-sim.js --montar build/app.apk:/in.apk --montar ~/.android/debug.keystore:/ks.p12 \
//     --exportar /out.apk:/tmp/signed.wasm.apk "$PREFIX/tmp/apkc-wasm.wasm" \
//     sign --keystore /ks.p12 --out /out.apk /in.apk
// ver ../README.md y ../docs/evidencia.md para lo que medido y lo que todavia bloquea.
const fs = require("fs");
const os = require("os");
// los flujos reales y el proceso REAL hay que capturarlos antes de sustituir globalThis.process:
// si no, la salida de apkc se escribe contra el process falso y no la ve nadie, y `exit` se
// queda resolviendo `process` en el momento de llamarlo —ya sustituido—, de modo que el exit
// falso solo anota el código y no termina nada: node seguía vivo en epoll_wait con
// «(apkc devolvio 1)» ya impreso y había que matarlo con SIGTERM (rc 143)
const procesoReal = process;
const salirReal = procesoReal.exit.bind(procesoReal);
const procReal = { stdout: process.stdout, stderr: process.stderr, exit: (c) => salirCon(c) };

// --- las opciones del hospedador ---------------------------------------------------------
// van antes del camino al wasm, porque lo que viene despues es el argv de apkc y el shim
// no tiene nada que opinar sobre ello
const montaje = [], exportacion = [];
const argvOpciones = process.argv.slice(2);
for (let i = 0; i < argvOpciones.length; ) {
  const arg = argvOpciones[i];
  if (arg === "--montar" || arg === "--exportar") {
    const destino = arg === "--montar" ? montaje : exportacion;
    const valor = argvOpciones[i + 1];
    if (!valor || !valor.includes(":")) {
      procReal.stderr.write(`${arg} pide <real>:<simulado> o <simulado>:<real>\n`);
      procReal.exit(2);
    }
    const corte = valor.indexOf(":");
    destino.push([valor.slice(0, corte), valor.slice(corte + 1)]);
    argvOpciones.splice(i, 2);
    continue;
  }
  // El primer camino al wasm cierra las opciones del hospedador: lo que viene después es argv
  // de apkc, y un `--montar`, `--exportar` o `--` suyo no puede ser robado por aquí.
  if (arg.endsWith(".wasm")) break;
  if (arg === "--") { argvOpciones.splice(i, 1); break; }
  i++;
}

// --- el sistema de ficheros en memoria -------------------------------------------------
const raiz = new Map();
const modoDir = 0o040000 | 0o755;
const modoFile = 0o100644;
// el mismo valor que publica el `process` falso de más abajo: el kernel aplica la umask al crear y
// hasta ahora el shim no la aplicaba porque tampoco aplicaba el modo que Go le pasa
const umask = 0o022;
// `permiso` es el modo con el que Go pide crear (os.OpenFile, os.CreateTemp, os.WriteFile). Se tiraba
// a la basura: todo nodo nuevo nacía 0644 y un os.CreateTemp(dir, patrón, 0600) salía legible por
// otros. Solo se aplica al crear; un fichero que ya existe conserva su modo, como en Linux.
function nuevoNodo(calle, esDir, permiso) {
  const ahora = Date.now();
  const base = esDir ? modoDir : modoFile;
  const n = {
    dir: esDir, data: esDir ? null : new Uint8Array(0),
    mode: permiso === undefined ? base : (base & 0o170000) | ((permiso & 0o7777) & ~umask),
    mtimeMs: ahora, atimeMs: ahora, ctimeMs: ahora, uid: 1000, gid: 1000, hijos: esDir ? new Set() : null,
  };
  raiz.set(calle, n);
  return n;
}
nuevoNodo("/", true);
nuevoNodo("/tmp", true);   // testing.T.TempDir lo pide por defecto; sin el, los tests fallan
                          // por el shim y no por el código que se quiere medir

const err = (code, calle) => Object.assign(new Error(code + ": " + code + ", " + calle), { code, path: calle });

function limpiar(calle) {
  let p = calle.replace(/\/+$/, "");
  return p === "" ? "/" : p;
}
function absoluta(calle) {
  if (typeof calle !== "string") return calle;
  const p = calle.startsWith("/") ? calle : limpiar(process.cwd() + "/" + calle);
  // .. y . sin resolver un mapa plano: apkc usa rutas relativas simples
  const tramos = [];
  for (const t of p.split("/")) {
    if (t === "" || t === ".") continue;
    if (t === "..") tramos.pop();
    else tramos.push(t);
  }
  return "/" + tramos.join("/");
}
function padre(calle) {
  const i = calle.lastIndexOf("/");
  return i <= 0 ? "/" : calle.slice(0, i);
}
function existe(calle) { return raiz.has(calle); }

// abrir un camino: los directorios intermedios no se crean solos (igual que node)
function resolverAbierto(calle) {
  const partes = calle.split("/").filter(Boolean);
  let actual = "/";
  for (let i = 0; i < partes.length - 1; i++) {
    actual = actual === "/" ? "/" + partes[i] : actual + "/" + partes[i];
    const n = raiz.get(actual);
    if (!n) return { error: err("ENOENT", calle) };
    if (!n.dir) return { error: err("ENOTDIR", calle) };
  }
  return { ok: true };
}

let proximoFd = 10;
const descriptores = new Map();

// el código con el que se va el programa dentro del hospedador: lo anotan las dos salidas
// que existen (process.exit y la que informa wasm_exec). Gana la ÚLTIMA: un exit(0) temprano
// seguido de un fallo real tenía que devolver 0 y ocultaba el fallo.
let codigoDeSalida = null;
function anotarSalida(c) {
  codigoDeSalida = (c === undefined ? 0 : c);
}

// el único camino por el que node se va: fija el código en el proceso REAL y espera a que
// stdout y stderr hayan vaciado lo suyo antes de salir con el exit real. process.exit no
// espera a un pipe, y por ahí van el recuento de ficheros y «(apkc devolvio N)», que es lo
// que se lee al final del gate. Ojo: no vale escribir un trozo vacío y esperar su callback,
// porque node lo llama sin esperar a los anteriores (medido: salía a los 300 ms con dos
// tercios de los 200 KB todavía en el buffer); lo que sí manda es writableLength, que es el
// dato que aún no ha llegado al pipe. Se sondea hasta que sea cero: mientras el consumidor
// drena despacio NO se corta, y solo se fuerza si lleva dos minutos sin moverse un byte. El
// sondeo va con referencia (sin unref) a propósito: medido, con el temporizador suelto el
// bucle se vaciaba antes de que stdio acabara de drenar y node salía con el buffer a medias.
function salirCon(codigo) {
  if (typeof codigo !== "number" || !Number.isFinite(codigo)) codigo = 1;
  procesoReal.exitCode = codigo;
  const enBuffer = () => (procReal.stdout.writableLength || 0) + (procReal.stderr.writableLength || 0);
  let saliendo = false;
  let ultimo = -1;
  let desde = Date.now();
  const vigilar = () => {
    if (saliendo) return;
    const ahora = enBuffer();
    if (ahora === 0) {                      // ya está todo en los pipes: el exit no pierde nada
      saliendo = true;
      return salirReal(codigo);
    }
    if (ahora !== ultimo) {                 // el buffer se mueve: el consumidor está drenando
      ultimo = ahora;
      desde = Date.now();
    } else if (Date.now() - desde >= 120000) {   // dos minutos sin moverse: consumidor muerto
      // sincrónico a propósito: este aviso tiene que salir aunque el pipe no drene
      fs.writeSync(2, `[shim] la salida lleva 120 s sin drenar (${ahora} bytes pendientes): se corta\n`);
      saliendo = true;
      return salirReal(codigo);
    }
    setTimeout(vigilar, 20);
  };
  vigilar();
}

// stdin, stdout y stderr viven en el objeto fs, no en el árbol: sin esto la salida de apkc
// se pierde en un EBADF mudo y el experimento parece callar cuando es el shim el que calla
const consola = (flujo) => ({
  nodo: { dir: false, data: new Uint8Array(0), mode: modoFile, mtimeMs: Date.now(), atimeMs: Date.now(), ctimeMs: Date.now(), uid: 1000, gid: 1000 },
  pos: 0,
  calle: flujo === 0 ? "/dev/stdin" : flujo === 1 ? "/dev/stdout" : "/dev/stderr",
  flujo,
});
descriptores.set(0, consola(0));
descriptores.set(1, consola(1));
descriptores.set(2, consola(2));

function statDe(n, calle) {
  return {
    // Go copia estos campos uno a uno (fs_js.go: setStat); falta uno y el runtime entra en
    // pánico dentro de os.MkdirAll, que parece un fallo de apkc y es del shim
    dev: 1, ino: [...raiz.keys()].indexOf(calle) + 2,
    mode: n.mode,
    nlink: n.dir ? 2 : 1,
    uid: n.uid, gid: n.gid,
    rdev: 0,
    size: n.dir ? 4096 : n.data.length,
    blksize: 4096, blocks: 8,
    atimeMs: n.atimeMs, mtimeMs: n.mtimeMs, ctimeMs: n.ctimeMs,
    isDirectory: () => n.dir,
    isFile: () => !n.dir,
    isSymbolicLink: () => false,
  };
}

const N = { // constantes de node/linux, con los valores que Go espera traducir
  O_RDONLY: 0, O_WRONLY: 1, O_RDWR: 2, O_CREAT: 0o100, O_EXCL: 0o200, O_TRUNC: 0o1000,
  O_APPEND: 0o2000, O_SYNC: 0o4010000, O_DIRECTORY: 0o40000, COPYFILE_EXCL: 1,
  S_IFDIR: 0o40000, S_IFREG: 0o100000, S_IFLNK: 0o120000,
};

function llamar(cb) {
  return (errores, valor) => setImmediate(() => (errores ? cb(errores) : cb(null, valor)));
}

const fsSim = {
  constants: N,
  open(calle, flags, modo, cb) {
    const r = cb;
    if (typeof modo === "function") return this.open(calle, flags, 0o666, modo);
    const a = absoluta(String(calle));
    const camino = resolverAbierto(a);
    if (camino.error) return void llamar(r)(camino.error);
    const existente = raiz.get(a);
    if (existente && (flags & N.O_EXCL) && (flags & N.O_CREAT)) return void llamar(r)(err("EEXIST", a));
    if (!existente) {
      if (!(flags & N.O_CREAT)) return void llamar(r)(err("ENOENT", a));
      // el modo es el de la creación: por defecto 0666 (el kernel lo recorta con la umask, así que
      // sin modo explícito sigue saliendo 0644). Con O_CREAT sobre un fichero que ya existe, Linux
      // ignora el modo: aquí no se toca, que la rama de arriba ya lo dejó intacto.
      nuevoNodo(a, false, modo === undefined ? 0o666 : modo);
    }
    const n = raiz.get(a);
    if (n.dir && (flags & (N.O_WRONLY | N.O_RDWR))) return void llamar(r)(err("EISDIR", a));
    if (!n.dir && (flags & N.O_TRUNC)) n.data = new Uint8Array(0);
    const fd = proximoFd++;
    descriptores.set(fd, { nodo: n, pos: flags & N.O_APPEND ? n.data.length : 0, calle: a });
    llamar(r)(null, fd);
  },
  close(fd, cb) { descriptores.delete(fd); if (cb) cb(null); },
  read(fd, buf, offset, length, pos, cb) {
    const d = descriptores.get(fd);
    if (!d) return void llamar(cb)(err("EBADF", "fd" + fd));
    if (d.flujo === 0) return void llamar(cb)(null, 0);   // stdin vacio: apkc usa el valor por defecto
    const desde = pos === null || pos === undefined ? d.pos : pos;
    const fin = Math.min(d.nodo.data.length, desde + length);
    const n = Math.max(0, fin - desde);
    buf.set(d.nodo.data.subarray(desde, fin), offset);
    if (pos === null || pos === undefined) d.pos = fin;
    llamar(cb)(null, n);
  },
  write(fd, buf, offset, length, pos, cb) {
    const d = descriptores.get(fd);
    if (!d) return void llamar(cb)(err("EBADF", "fd" + fd));
    const trozo = buf.subarray(offset, offset + length);
    if (d.flujo) {                                     // 1 y 2 van a la consola de verdad
      (d.flujo === 1 ? procReal.stdout : procReal.stderr).write(Buffer.from(trozo));
      return void llamar(cb)(null, trozo.length);
    }
    const desde = pos === null || pos === undefined ? d.nodo.data.length : pos;
    const salida = new Uint8Array(Math.max(d.nodo.data.length, desde + trozo.length));
    salida.set(d.nodo.data);
    salida.set(trozo, desde);
    d.nodo.data = salida;
    d.nodo.mtimeMs = Date.now();
    if (pos === null || pos === undefined) d.pos = desde + trozo.length;
    llamar(cb)(null, trozo.length);
  },
  fstat(fd, cb) {
    const d = descriptores.get(fd);
    if (!d) return void llamar(cb)(err("EBADF", "fd" + fd));
    llamar(cb)(null, statDe(d.nodo, d.calle));
  },
  stat(calle, cb) {
    const a = absoluta(String(calle));
    const n = raiz.get(a);
    if (!n) return void llamar(cb)(err("ENOENT", a));
    llamar(cb)(null, statDe(n, a));
  },
  lstat(calle, cb) { return fsSim.stat(calle, cb); },
  readdir(calle, cb) {
    const a = absoluta(String(calle));
    const n = raiz.get(a);
    if (!n) return void llamar(cb)(err("ENOENT", a));
    const nombre = a === "/" ? "" : a.slice(a.lastIndexOf("/") + 1);
    llamar(cb)(null, [...raiz.keys()]
      .filter((k) => k !== a && padre(k) === a)
      .map((k) => k.slice(k.lastIndexOf("/") + 1))
      .concat([]));
    void nombre;
  },
  mkdir(calle, modo, cb) {
    if (typeof modo === "function") return fsSim.mkdir(calle, 0o777, modo);
    const a = absoluta(String(calle));
    if (existe(a)) return void llamar(cb)(err("EEXIST", a));
    const p = padre(a);
    if (!existe(p)) return void llamar(cb)(err("ENOENT", a));
    if (!raiz.get(p).dir) return void llamar(cb)(err("ENOTDIR", a));
    nuevoNodo(a, true);
    if (cb) cb(null);
  },
  rmdir(calle, cb) {
    const a = absoluta(String(calle));
    const n = raiz.get(a);
    if (!n) return void llamar(cb)(err("ENOENT", a));
    if (!n.dir) return void llamar(cb)(err("ENOTDIR", a));
    if ([...raiz.keys()].some((k) => padre(k) === a)) return void llamar(cb)(err("ENOTEMPTY", a));
    raiz.delete(a);
    if (cb) cb(null);
  },
  unlink(calle, cb) {
    const a = absoluta(String(calle));
    const n = raiz.get(a);
    if (!n) return void llamar(cb)(err("ENOENT", a));
    // un directorio no se borra con unlink: Linux contesta EISDIR y os.Remove cae a rmdir (y
    // rmdir, si queda algo dentro, contesta ENOTEMPTY, que es lo que hace recorrer a RemoveAll).
    // Sin esto el shim borraba el nodo del directorio y dejaba los hijos huérfanos en el mapa:
    // Stat seguía viendo `build/res/layout` —así MkdirAll no lo recreaba— y el open del recurso
    // fallaba con ENOENT porque `build/res` ya no existía. Es el árbol que dejaba a medias el
    // enlace de recursos tras vaciar `build/res` y escribir `build/res/layout/x.xml`
    if (n.dir) return void llamar(cb)(err("EISDIR", a));
    raiz.delete(a);
    if (cb) cb(null);
  },
  rename(a, b, cb) {
    const de = absoluta(String(a)), hasta = absoluta(String(b));
    const n = raiz.get(de);
    if (!n) return void llamar(cb)(err("ENOENT", de));
    // mover el subtree entero: apkc publica un cubo con rename, y un directorio con ficheros
    // dentro que se quede atras es un build a medias
    const hijos = [...raiz.entries()].filter(([k]) => k === de || k.startsWith(de + "/"));
    for (const [k, v] of hijos) { raiz.delete(k); raiz.set(hasta + k.slice(de.length), v); }
    if (cb) cb(null);
  },
  // la capa de syscalls usa las versiones asincronas; el RUNTIME de Go escribe panicos y
  // traces con writeSync, y si no existe el programa muere al intentar avisar de un error
  writeSync(fd, buf, offset = 0, length = buf.length - offset, position = null) {
    const d = descriptores.get(fd);
    if (!d) throw err("EBADF", "fd" + fd);
    const trozo = buf.subarray(offset, offset + length);
    if (d.flujo) {
      (d.flujo === 1 ? procReal.stdout : procReal.stderr).write(Buffer.from(trozo));
      return trozo.length;
    }
    const desde = position === null ? d.nodo.data.length : position;
    const salida = new Uint8Array(Math.max(d.nodo.data.length, desde + trozo.length));
    salida.set(d.nodo.data);
    salida.set(trozo, desde);
    d.nodo.data = salida;
    if (position === null) d.pos = desde + trozo.length;
    return trozo.length;
  },
  ftruncate(fd, largo, cb) {
    const d = descriptores.get(fd);
    if (!d) return void llamar(cb)(err("EBADF", "fd" + fd));
    const s = new Uint8Array(largo); s.set(d.nodo.data.subarray(0, Math.min(largo, d.nodo.data.length)));
    d.nodo.data = s;
    if (cb) cb(null);
  },
  truncate(calle, largo, cb) {
    const n = raiz.get(absoluta(String(calle)));
    if (!n) return void llamar(cb)(err("ENOENT", String(calle)));
    const s = new Uint8Array(largo); s.set(n.data.subarray(0, Math.min(largo, n.data.length)));
    n.data = s;
    if (cb) cb(null);
  },
  utimes(calle, atime, mtime, cb) {
    const n = raiz.get(absoluta(String(calle)));
    if (!n) return void llamar(cb)(err("ENOENT", String(calle)));
    n.atimeMs = Math.round(atime * 1000); n.mtimeMs = Math.round(mtime * 1000);
    if (cb) cb(null);
  },
  chmod(calle, modo, cb) { const n = raiz.get(absoluta(String(calle))); if (n) n.mode = (n.dir ? 0o40000 : 0o100000) | (modo & 0o7777); if (cb) cb(n ? null : err("ENOENT", String(calle))); },
  fchmod(fd, modo, cb) { const d = descriptores.get(fd); if (d) d.nodo.mode = (d.nodo.dir ? 0o40000 : 0o100000) | (modo & 0o7777); if (cb) cb(null); },
  chown(calle, u, g, cb) { const n = raiz.get(absoluta(String(calle))); if (n) { n.uid = u; n.gid = g; } if (cb) cb(n ? null : err("ENOENT", String(calle))); },
  fchown(fd, u, g, cb) { const d = descriptores.get(fd); if (d) { d.nodo.uid = u; d.nodo.gid = g; } if (cb) cb(null); },
  lchown(calle, u, g, cb) { fsSim.chown(calle, u, g, cb); },
  fsync(fd, cb) { if (cb) cb(null); },
  symlink(dest, origen, cb) { const a = absoluta(String(origen)); raiz.set(a, { dir: false, data: new Uint8Array(Buffer.from(String(dest))), mode: 0o120000 | 0o777, mtimeMs: Date.now(), atimeMs: Date.now(), ctimeMs: Date.now(), uid: 1000, gid: 1000 }); if (cb) cb(null); },
  readlink(calle, cb) { const n = raiz.get(absoluta(String(calle))); if (!n) return void llamar(cb)(err("ENOENT", String(calle))); llamar(cb)(null, Buffer.from(n.data).toString()); },
  link(a, b, cb) { const n = raiz.get(absoluta(String(a))); if (n) raiz.set(absoluta(String(b)), n); if (cb) cb(n ? null : err("ENOENT", String(a))); },
  realpath(calle, cb) { const a = absoluta(String(calle)); if (cb) cb(raiz.get(a) ? null : err("ENOENT", a), a); },
};

// --- el resto del entorno de navegador ---------------------------------------------------
let cwd = "/";
const pathSim = {
  resolve: (...partes) => absoluta(partes.length ? partes.join("/") : cwd),
  isAbsolute: (p) => String(p).startsWith("/"),
  dirname: (p) => padre(absoluta(String(p))),
  basename: (p) => { const a = absoluta(String(p)); return a.slice(a.lastIndexOf("/") + 1); },
  sep: "/",
  join: (...p) => absoluta(p.join("/")),
};

// experimento: argv y cwd REALES, antes de sustituir globalThis.process por el falso
const argvReal = argvOpciones;
const cwdReal = process.cwd();

globalThis.fs = fsSim;
globalThis.path = pathSim;
globalThis.process = {
  cwd: () => cwd,
  chdir: (p) => { const a = absoluta(String(p)); if (!raiz.get(a)) throw err("ENOENT", a); cwd = a; },
  argv: [],
  env: {},
  getuid: () => 1000, getgid: () => 1000, geteuid: () => 1000, getegid: () => 1000,
  getgroups: () => [], umask: () => umask,   // una sola definición: la que aplica nuevoNodo al crear
  platform: "browser", arch: "wasm",
  on: () => {}, exit: (c) => { anotarSalida(c); },   // la anota; exportarYResumir decide cuándo se va node
};
globalThis.TextEncoder = TextEncoder;
globalThis.TextDecoder = TextDecoder;
globalThis.performance = performance;
globalThis.crypto = crypto;
globalThis.require = require;                    // la sigue necesitando wasm_exec.js
globalThis.__fsSim = () => raiz;                 // para inspeccionar el resultado desde fuera

// --- montar ficheros reales y exportar los producidos -------------------------------------
// Sin esto el hospedador solo puede crear, no leer lo que alguien ya tiene: firmar un apk
// exige meter el apk y el keystore en el árbol simulado y sacar el resultado fuera.
function expandir(ruta) {
  if (ruta === "~") return os.homedir();
  if (ruta.startsWith("~/")) return os.homedir() + ruta.slice(1);
  return ruta.startsWith("/") ? ruta : cwdReal + "/" + ruta;
}
function asegurarDirectorios(a) {
  const tramos = a.split("/").filter(Boolean);
  tramos.pop();                                  // el último es el fichero
  let actual = "/";
  for (const t of tramos) {
    actual = actual === "/" ? "/" + t : actual + "/" + t;
    if (!raiz.get(actual)) nuevoNodo(actual, true);
  }
}

for (const [real, destino] of montaje) {
  const a = absoluta(expandir(destino));
  const contenido = fs.readFileSync(expandir(real));   // throws: el fichero que falta es un error del hospedador
  asegurarDirectorios(a);
  const n = nuevoNodo(a, false);
  n.data = new Uint8Array(contenido);
  procReal.stdout.write(`[shim] montado ${real} en ${a} (${n.data.length} bytes)\n`);
}

require("./wasm_exec.js");
const go = new Go();
// argvReal ya viene recortado (empieza en el camino al wasm), así que el argv de apkc
// es todo lo que viene despues, no lo que viene a partir del tercero
go.argv = ["apkc", ...argvReal.slice(1)];
go.env = { HOME: "/home/usuario", ANDROID_HOME: "/android", JAVA_HOME: "/jvm" };
// `wisp-get` lee su petición de go.env, no de argv ni de OPFS. Las variables APKC_WISP_ del
// proceso real se pasan tal cual para poder falsificar el comando sin tocar el shim. APK_FDROID
// también viaja tal cual: entorno.sh monta la APK real en ese mismo camino absoluto del fs
// simulado, así que la prueba abre la ruta que recibe sin distinción entre nativo y wasm.
// JAVAC17 NO se reenvía: exec.LookPath está inactivo en js/wasm (lp_wasm.go devuelve ErrNotFound
// siempre), de modo que el oráculo javac no puede existir aquí; esas pruebas se saltan con motivo
// en la capa wasm y se ejecutan de verdad en la capa nativa.
const variablesReenviadas = new Set(["APK_FDROID"]);
for (const clave of Object.keys(procesoReal.env || {})) {
  if (clave.startsWith("APKC_WISP_") || variablesReenviadas.has(clave)) go.env[clave] = procesoReal.env[clave];
}
// wasm_exec.js: run() espera this._exitPromise, y quien lo resuelve es la implementación
// POR DEFECTO de this.exit. Sustituir go.exit sin resolverla deja el promise de run() sin
// terminar: la exportación nunca corre y el temporizador de scheduling del propio
// wasm_exec salta despues con "Go program has already exited".
go.exit = (c) => {
  anotarSalida(c);
  // y se descartan los temporizadores que Go tenia pendientes: wasm_exec reanuda el
  // programa desde un setTimeout, y si el programa ya salio, _resume lanza
  // "Go program has already exited" y node muere con rc 1 *despues* de que la suite
  // pasara entera, que es el peor fallo posible porque el verde esta en el log
  if (go._scheduledTimeouts) {
    for (const id of go._scheduledTimeouts.values()) clearTimeout(id);
    go._scheduledTimeouts.clear();
  }
  go._resolveExitPromise();
};

function exportarYResumir() {
  for (const [origen, real] of exportacion) {
    const a = absoluta(expandir(origen));
    const n = raiz.get(a);
    if (!n || n.dir) {
      procReal.stderr.write(`[shim] nada que exportar en ${a}\n`);
      if (codigoDeSalida === null || codigoDeSalida === 0) codigoDeSalida = 1;
      continue;
    }
    fs.writeFileSync(expandir(real), Buffer.from(n.data));
    procReal.stdout.write(`[shim] exportado ${a} a ${real} (${n.data.length} bytes)\n`);
  }
  const arbol = [...raiz.keys()].filter((k) => k !== "/" && !raiz.get(k).dir).sort();
  procReal.stdout.write(`--- ficheros en la memoria simulada: ${arbol.length}\n`);
  for (const k of arbol.slice(0, 25)) procReal.stdout.write(`    ${k} ${raiz.get(k).data.length} bytes\n`);
  if (codigoDeSalida !== 0) procReal.stdout.write(`(apkc devolvio ${codigoDeSalida})\n`);
  salirCon(codigoDeSalida === null ? 1 : codigoDeSalida);
}

WebAssembly.instantiate(fs.readFileSync(argvReal[0]), go.importObject)
  .then((r) => go.run(r.instance))
  .then(exportarYResumir)
  .catch((e) => { procReal.stderr.write("FALLO al instanciar o ejecutar: " + e.message + "\n"); procReal.exit(2); });
