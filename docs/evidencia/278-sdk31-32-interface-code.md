# §677 — Forma default/static de interfaces API31/32

§676 mostró Function con andThen/compose abstractos y identity
static+abstract, contrario a la declaración auténtica. Las fuentes
libcore-current.txt idénticas 31/32 fijadas por SHA
f4adc5be403a7972f6895d84eed031c3fcac090d3bc0d8d59b748bc8f9a953af
declaran Function<T,R> líneas 15709–15713 e IntUnaryOperator
15748–15752 con andThen/compose default e identity static.
No se fabrican variantes ni cuerpos funcionales.

Se reutiliza generador existente SHA
5c4417f89c1673194eb563e5bc0ae104359c804adb6797ae2a6a7f1ee0d5e7ae,
sin compilar Go ni descargar. Reconstrucción con los perfiles de
§662 exactos:
`-api API -tag TAG -in BASE -icu-aosp ICU -wifi-aosp WIFI
-connectivity-aosp CONNECTIVITY -media-aosp MEDIA
-mediaprovider-aosp MEDIAPROVIDER -ike-aosp IKE
-conscrypt-aosp CONSCRYPT -platform-modules-aosp MODULOS
-appsearch-aosp12 APPSEARCH`.
Sin opt-in reproduce ambos JAR históricos byte a byte. Añadir
`-preserve-interface-code` produce dos generaciones idénticas con
JAR y procedencia comparados. Verificador §659 confirma solo
quitar ACC_ABSTRACT y anexar Code inerte exacto
aconst_null; athrow a interfaces no anotación que declaran
default/static auténticos:
* API31 93 interfaces, 392 métodos;
  generado SHA174a35722ba3e488cab062f878860b8f01bcf1b587a87742fb9b5ce59ea9e481.
* API32 95 interfaces, 397 métodos;
  generado SHA cc41cfb885ab22224bc68d1eb1f7b2b46545296991ccddb5a50645b5ba337b15.

`signaturemeta/project_interface_code.py API BEFORE AFTER PILOT OUT`
exige SHA exactos de los tres JAR. Obtiene las transformaciones de
la pareja generada verificada, y las aplica sobre los bytes del
candidato genérico §676. No sustituye clases por binarios externos.
Solo flags/Code nuevos y UTF8 Code si necesario; comprueba antes
header/campos/métodos/atributos sin otra diferencia y, en los
tres owners solapados (Comparator, Map.Entry, Function), confirma
que la única extensión previa era Signature y la preserva.
Cada clase transformada se revierte byte a byte; verifica ZIP
inventory y atributos resultantes, incluido ConstantValue, Signature,
Exceptions y clase. El verificador independiente de §659 pasa también
sobre la pareja piloto/proyección. Proyección reproducida dos veces
con reporte idéntico:
* API31 366811c4d5c7173cdf45be768b6d72edddcaa2733b54fd7cea511eb91f80c166
* API32 27b7ec5b5a6847fd4ab7ae1a0edd7521617268c791eaf7395b3cea208d587d7a

Todos los otros miembros intactos. Oracle público exacto:
31 5065/5065 clases y 70409/70409 firmas; 32 5071/5071 y
70489/70489. Cero pérdidas/recuperaciones de descriptores.
Ocho pruebas graph pass; no nueva construcción Go por disco
compartido, se mantiene la suite previamente verificada.

## Compilación/dispatch, no ejecución

Testigos fixtures/legacy-interface y retropruebas §676.
Javac17 -source 8 -target 8 -bootclasspath; WASM 2ce9b1d SHA
ced759730b2b3a416d1c1fded41234e3f385cadd4fc81ac4a2da62224d517836.
Resultados idénticos para 31 y 32.

| Testigo | javac previo | WASM previo | javac corregido | WASM corregido |
|---|---|---|---|---|
| DefaultDispatchGood | acepta | acepta | acepta | acepta |
| StaticDispatchGood | acepta | acepta | acepta | acepta |
| DefaultFunctionProbe | rechazo | rechazo | acepta | acepta |
| FunctionDefaultGood | rechazo | rechazo | acepta | rechazo |
| MissingAbstractBad | rechazo | rechazo | rechazo | rechazo |
| StaticArityBad | rechazo | rechazo | rechazo | rechazo |
| StaticReceiverBad | rechazo | rechazo | rechazo | rechazo |
| DefaultArgumentBad | rechazo | acepta | rechazo | acepta |
| FunctionGood | acepta | acepta | acepta | acepta |
| FunctionBad | rechazo | rechazo | rechazo | rechazo |
| RawGood | acepta | acepta | acepta | acepta |
| NewerBoundaryBad | rechazo | rechazo | rechazo | rechazo |

DefaultFunctionProbe antes rechazado §676, ahora correctamente
compila con un único método abstracto apply(String).
Javap confirma despacho WASM invokeinterface
IntUnaryOperator.andThen y applyAsInt; invokestatic InterfaceMethod
IntUnaryOperator.identity, descriptores exactos. Function.andThen
ahora ACC_PUBLIC default, identity ACC_PUBLIC/STATIC; metadata
genérica e invocación borrada no modificadas.

Dos brechas independientes del compilador persisten: WASM acepta
IntUnaryOperator.andThen("wrong") y emite .class; rechaza búsqueda
de this.andThen(Function.identity()) en una clase que implementa
Function, javac acepta una vez reparados defaults. Se comunica al
frente compiler. No se ejecuta el Code inerte ni se afirma
compatibilidad universal. Replays propios retirados tras cmp.
Sin publicación, pin, catálogo, nueva descarga ni modificación
del compilador/runtime.
