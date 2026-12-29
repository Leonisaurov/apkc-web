//go:build !js

package main

// La lambda del fuente contra el android.jar de stubs que sirve la página. Ese jar no escribe el
// atributo `Signature` y el escritor que lo generó dejaba los `default` de la API como abstractos:
// `java/util/function/Consumer` sale con `accept(LT;)V` y `andThen(...)Consumer`, los dos con
// `ACC_ABSTRACT`. `samDe` los leía como dos métodos funcionales y descartaba la única sobrecarga
// del constructor que recibe la lambda. El oráculo sigue siendo javac 17
// `--release 8 -g:lines,source`: `--release` toma `java.util.function.Consumer` del JDK, no del jar,
// así que el dex de referencia es el mismo tanto con el stub como con el android.jar del SDK.

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fuenteCuatroCandidatas: la forma mínima del bloqueo de la página. Los constructores
// no se heredan; `ApkAdapter` declara explícitamente tres sobrecargas `(Context,int,int)`, `(Context,int,Object[])` y
// `(Context,int,List)`, y declara el suyo `(Context,List<Apk>,Consumer<Apk>)`. Son cuatro
// candidatas de tres argumentos y solo la última puede recibir la lambda.
const fuenteCuatroCandidatas = `package p;

import java.util.List;
import java.util.function.Consumer;

class Context {}

class ArrayAdapter {
    ArrayAdapter(Context c, int resource, int id) {}
    ArrayAdapter(Context c, int resource, Object[] objects) {}
    ArrayAdapter(Context c, int resource, List objects) {}
}

class Apk {}

class ApkAdapter extends ArrayAdapter {
    ApkAdapter(Context c, int resource, int id) { super(c, resource, id); }
    ApkAdapter(Context c, int resource, Object[] objects) { super(c, resource, objects); }
    ApkAdapter(Context c, int resource, List objects) { super(c, resource, objects); }
    ApkAdapter(Context c, List<Apk> apks, Consumer<Apk> fn) {
        super(c, 0, apks);
    }
}

class X {
    void f(List<Apk> apks) {
        new ApkAdapter(new Context(), apks, apk -> g(apk));
    }

    void g(Apk apk) {}
}
`

// fuenteDosAbstractos: una interfaz del fuente con dos métodos abstractos de verdad. La
// exclusión de `default` del stub no puede hacerla funcional.
const fuenteDosAbstractos = `package p;

interface Dos {
    void uno(Object o);
    void dos(Object o);
}

class H {
    H(Dos d) {}
}

class X {
    void f() {
        new H(x -> g(x));
    }

    void g(Object o) {}
}
`

// stubJarDelCache usa el artefacto histórico para el control negativo. Si no
// existe, fabrica un fixture aislado con Consumer defectuoso; no se distribuye
// ni se usa como candidato de release.
func stubJarDelCache(t *testing.T) string {
	t.Helper()
	ruta := os.Getenv("APKC_STUB_JAR")
	if ruta == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			t.Fatalf("sin HOME para buscar el jar de stubs: %v", err)
		}
		ruta = filepath.Join(home, ".cache", "apkc-web", "androidjar", "android-stub-34-full.jar")
		if _, err := os.Stat(ruta); os.IsNotExist(err) {
			return stubConsumerSintetico(t, jarDelSDKExigido(t))
		} else if err != nil {
			t.Fatalf("consultando stub histórico: %v", err)
		}
	}
	b, err := abrirBuscador(ruta)
	if err != nil {
		t.Fatalf("sin android.jar de stubs en %s: %v", ruta, err)
	}
	b.cerrar()
	t.Log("artefacto histórico del stub disponible")
	return ruta
}

// stubJarCorregidoExigido exige el JAR recién generado con
// -preserve-interface-code. La prueba positiva nunca sustituye ese artefacto
// por el fixture histórico defectuoso.
func stubJarCorregidoExigido(t *testing.T) string {
	t.Helper()
	ruta := os.Getenv("APKC_STUB_JAR")
	if ruta == "" {
		t.Fatal("sin APKC_STUB_JAR: la prueba positiva requiere el android-stub-34.jar generado con -preserve-interface-code")
	}
	cp, err := abrirBuscador(ruta)
	if err != nil {
		t.Fatalf("abriendo el stub corregido %s: %v", ruta, err)
	}
	cp.cerrar()
	return ruta
}

// El SDK original es el oráculo independiente; sólo el fixture de metadata
// rota se sintetiza. Todos los demás bytes comprimidos se mantienen con Copy.
func stubConsumerSintetico(t *testing.T, sdk string) string {
	t.Helper()
	original, err := zip.OpenReader(sdk)
	if err != nil {
		t.Fatal(err)
	}
	defer original.Close()
	ruta := filepath.Join(t.TempDir(), "stub-consumer-sintetico.jar")
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z := zip.NewWriter(f)
	consumer := classFixture{name: "java/util/function/Consumer", super: "java/lang/Object", access: 0x0601,
		methods: []memberFixture{
			{name: "accept", descriptor: "(LT;)V", access: 0x0401},
			{name: "andThen", descriptor: "(Ljava/util/function/Consumer;)Ljava/util/function/Consumer;", access: 0x0401},
		}}.bytes()
	sustituida := 0
	for _, entrada := range original.File {
		if entrada.Name == "java/util/function/Consumer.class" {
			sustituida++
			w, e := z.Create(entrada.Name)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = w.Write(consumer); e != nil {
				t.Fatal(e)
			}
		} else if e := z.Copy(entrada); e != nil {
			t.Fatal(e)
		}
	}
	if sustituida != 1 {
		t.Fatalf("se esperaba una Consumer en el SDK, hay %d", sustituida)
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	if e := f.Close(); e != nil {
		t.Fatal(e)
	}
	t.Log("fixture sintético explícito: Consumer sin Signature y dos abstractos; demás entradas del SDK intactas")
	return ruta
}

// compruebaElDefectoDelStub: la medida que justifica el test. Si el jar ya trae `Signature` o el
// `andThen` default bien marcado, esta prueba no está midiendo lo que dice su nombre.
func compruebaElDefectoDelStub(t *testing.T, ruta string) {
	t.Helper()
	cp, err := abrirClasspath([]string{ruta})
	if err != nil {
		t.Fatalf("abriendo el classpath del stub: %v", err)
	}
	defer cp.cerrar()
	cf, err := cp.claseDelJar("java/util/function/Consumer")
	if err != nil {
		t.Fatalf("leyendo Consumer del stub: %v", err)
	}
	if cf.Signature != "" {
		t.Fatalf("el stub ya trae Signature de clase (%q): el defecto desaparecio", cf.Signature)
	}
	accept, andThen := false, false
	for _, m := range cf.Methods {
		if m.Name == "accept" {
			accept = true
			if m.Desc != "(LT;)V" || m.Signature != "" || m.Access&accAbstract == 0 || m.HasCode {
				t.Fatalf("accept del stub: descriptor %q, Signature %q", m.Desc, m.Signature)
			}
		}
		if m.Name == "andThen" {
			andThen = true
			if m.Access&accAbstract == 0 || m.HasCode {
				t.Fatalf("andThen del stub ya no es abstracto sin Code: flags %#x, Code %v", m.Access, m.HasCode)
			}
		}
	}
	if !accept || !andThen {
		t.Fatal("faltan miembros del defecto documentado")
	}
}

// compruebaDefaultsCorregidos comprueba la forma classfile del JAR de release:
// accept sigue siendo abstracto y andThen es default con el cuerpo inert del
// generador. No acepta una conversión indiscriminada de todos los métodos.
func compruebaDefaultsCorregidos(t *testing.T, ruta string) {
	t.Helper()
	cp, err := abrirClasspath([]string{ruta})
	if err != nil {
		t.Fatalf("abriendo el classpath del stub corregido: %v", err)
	}
	defer cp.cerrar()
	cf, err := cp.claseDelJar("java/util/function/Consumer")
	if err != nil {
		t.Fatalf("leyendo Consumer del stub corregido: %v", err)
	}
	if cf.Signature != "<T:Ljava/lang/Object;>Ljava/lang/Object;" {
		t.Fatalf("Consumer no conserva el Signature oficial de API 34 (%q)", cf.Signature)
	}
	accept, andThen := false, false
	for _, m := range cf.Methods {
		switch m.Name {
		case "accept":
			accept = true
			if m.Desc != "(Ljava/lang/Object;)V" || m.Signature != "(TT;)V" || m.Access&accAbstract == 0 || m.HasCode {
				t.Fatalf("accept no conserva firma/abstracción oficial: descriptor %q Signature %q flags %#x Code %v", m.Desc, m.Signature, m.Access, m.HasCode)
			}
		case "andThen":
			andThen = true
			if m.Signature != "(Ljava/util/function/Consumer<-TT;>;)Ljava/util/function/Consumer<TT;>;" || m.Access&accAbstract != 0 || !m.HasCode {
				t.Fatalf("andThen no conserva firma/default con Code inert: Signature %q flags %#x Code %v", m.Signature, m.Access, m.HasCode)
			}
		}
	}
	if !accept || !andThen {
		t.Fatal("faltan los miembros de Consumer")
	}
}

// TestFirmasAPI34AusentesEnElStub comprueba solo metadata copiada de los dos
// ficheros públicos exactos de firmas. Los descriptores siguen borrados; estos
// Signatures classfile aportan la información genérica que necesita el
// resolvedor para la misma superficie de SDK que ve javac.
func TestFirmasAPI34AusentesEnElStub(t *testing.T) {
	ruta := stubJarCorregidoExigido(t)
	cp, err := abrirClasspath([]string{ruta})
	if err != nil {
		t.Fatal(err)
	}
	defer cp.cerrar()
	checks := []struct {
		owner    string
		classSig string
		methods  map[string]string
	}{
		{"java/security/PrivilegedAction", "<T:Ljava/lang/Object;>Ljava/lang/Object;", map[string]string{"run()Ljava/lang/Object;": "()TT;"}},
		{"android/widget/AdapterView", "<T::Landroid/widget/Adapter;>Landroid/view/ViewGroup;", map[string]string{"getAdapter()Landroid/widget/Adapter;": "()TT;", "setAdapter(Landroid/widget/Adapter;)V": "(TT;)V"}},
		{"android/widget/ArrayAdapter", "<T:Ljava/lang/Object;>Landroid/widget/BaseAdapter;Landroid/widget/Filterable;Landroid/widget/ThemedSpinnerAdapter;", map[string]string{"getItem(I)Ljava/lang/Object;": "(I)TT;"}},
		{"android/os/Parcelable$Creator", "<T:Ljava/lang/Object;>Ljava/lang/Object;", map[string]string{"createFromParcel(Landroid/os/Parcel;)Ljava/lang/Object;": "(Landroid/os/Parcel;)TT;", "newArray(I)[Ljava/lang/Object;": "(I)[TT;"}},
		{"android/os/Parcelable$ClassLoaderCreator", "<T:Ljava/lang/Object;>Ljava/lang/Object;Landroid/os/Parcelable$Creator<TT;>;", map[string]string{"createFromParcel(Landroid/os/Parcel;Ljava/lang/ClassLoader;)Ljava/lang/Object;": "(Landroid/os/Parcel;Ljava/lang/ClassLoader;)TT;"}},
		{"android/widget/AdapterView$OnItemClickListener", "", map[string]string{"onItemClick(Landroid/widget/AdapterView;Landroid/view/View;IJ)V": "(Landroid/widget/AdapterView<*>;Landroid/view/View;IJ)V"}},
	}
	for _, check := range checks {
		cf, e := cp.claseDelJar(check.owner)
		if e != nil {
			t.Fatalf("leyendo %s del stub API 34: %v", check.owner, e)
		}
		if cf.Signature != check.classSig {
			t.Errorf("%s class Signature = %q, want %q", check.owner, cf.Signature, check.classSig)
		}
		seen := map[string]string{}
		for _, method := range cf.Methods {
			seen[method.Name+method.Desc] = method.Signature
		}
		for key, signature := range check.methods {
			if got := seen[key]; got != signature {
				t.Errorf("%s.%s Signature = %q, want %q", check.owner, key, got, signature)
			}
		}
	}
}

// La reconstrucción conserva incluso los bytes comprimidos de cada otra
// entrada: el oráculo no se modifica y el fallo se aísla a una clase.
func TestStubConsumerSinteticoSoloCambiaConsumer(t *testing.T) {
	sdk := jarDelSDKExigido(t)
	fixture := stubConsumerSintetico(t, sdk)
	compruebaElDefectoDelStub(t, fixture)
	a, err := zip.OpenReader(sdk)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := zip.OpenReader(fixture)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if len(a.File) != len(b.File) {
		t.Fatal("inventario ZIP distinto")
	}
	huella := func(f *zip.File) []byte {
		r, e := f.OpenRaw()
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		if _, e = io.Copy(h, r); e != nil {
			t.Fatal(e)
		}
		return h.Sum(nil)
	}
	cambios := 0
	for i, entrada := range a.File {
		otra := b.File[i]
		if entrada.Name != otra.Name {
			t.Fatalf("nombre ZIP distinto en %d", i)
		}
		igual := bytes.Equal(huella(entrada), huella(otra))
		if entrada.Name == "java/util/function/Consumer.class" {
			if igual {
				t.Fatal("el fixture no reprodujo el defecto")
			}
			cambios++
		} else if !igual || entrada.CRC32 != otra.CRC32 || entrada.Method != otra.Method || entrada.UncompressedSize64 != otra.UncompressedSize64 {
			t.Fatalf("otra entrada cambió: %s", entrada.Name)
		}
	}
	if cambios != 1 {
		t.Fatalf("%d entradas objetivo", cambios)
	}
}

// javacConFuentes: el oráculo. `--release 8` resuelve `java.util.function.Consumer` en el JDK,
// mientras que nuestro emisor lo lee del jar que se le pase.
func javacConFuentes(t *testing.T, javac, jar string, fuentes []fuenteJava, raiz string) []classFull {
	t.Helper()
	for _, f := range fuentes {
		pon(t, raiz, f.nombre[len("src/"):], f.contenido)
	}
	salida := filepath.Join(raiz, "javac-out")
	args := []string{"--release", "8", "-g:lines,source", "-classpath", jar, "-d", salida}
	for _, f := range fuentes {
		args = append(args, filepath.Join(raiz, f.nombre[len("src/"):]))
	}
	if out, err := exec.Command(javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac 17 rechazo el caso: %v\n%s", err, out)
	}
	clases, err := leeClases([]string{salida})
	if err != nil {
		t.Fatalf("leyendo lo de javac: %v", err)
	}
	return clases
}

// TestSAMDelStubCoincideConJavac17: el bloqueo de la página, con el jar de stubs de un
// lado y javac del otro. El dex entero byte a byte exige el mismo SAM borrado e instanciado.
func TestSAMDelStubCoincideConJavac17(t *testing.T) {
	stub := stubJarCorregidoExigido(t)
	compruebaDefaultsCorregidos(t, stub)
	javac := javac17Exigido(t)
	raiz := t.TempDir()
	deJavac := javacConFuentes(t, javac, stub, fuentesLambda, raiz)

	for _, caso := range []struct {
		nombre string
		jar    string
	}{
		{"stub", stub},
		{"sdk", jarDelSDK(t)},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			nuestras, err := compilarProyectoJava(fuentesLambda, caso.jar)
			if err != nil {
				t.Fatalf("el emisor rechazo la lambda con %s: %v", caso.nombre, err)
			}
			emitida := porInterno(nuestras, "share/apps/util/MainActivity")
			if emitida == nil {
				t.Fatalf("no salio MainActivity (%s)", nombresDe(nuestras))
			}
			nuestra := leer(t, emitida)
			m, ok := buscaMetodo(nuestra, "lambda$openAppDetailsDialog$0")
			if !ok || m.Desc != "(Lshare/apps/util/Apk;)V" {
				t.Fatalf("el implementador no toma el Apk del parametro formal: %+v", m)
			}
			if len(nuestra.BootstrapMethods) != 1 {
				t.Fatalf("%d filas de BootstrapMethods, se esperaba una", len(nuestra.BootstrapMethods))
			}
			suyo := porNombre(t, deJavac, "Lshare/apps/util/MainActivity;")
			comparaMetodos(t, nuestra, suyo)
			if err := comparaDex(t, nuestras, deJavac); err != nil {
				t.Fatal(err)
			}
			t.Logf("dex byte a byte con javac 17: %d B", longitudDelDex(t, clasesLeidas(t, nuestras)))
		})
	}
}

// TestFalsificacionDelStubRestauraElBloqueo: con el interruptor encendido el lector se queda con
// el defecto publicado y vuelve a salir el error literal de las cuatro candidatas.
func TestFalsificacionDelStubRestauraElBloqueo(t *testing.T) {
	stub := stubConsumerSintetico(t, jarDelSDKExigido(t))
	compruebaElDefectoDelStub(t, stub)
	fuentes := []fuenteJava{{nombre: "X.java", contenido: fuenteCuatroCandidatas}}

	if _, err := compilarProyectoJava(fuentes, stub); err != nil {
		t.Fatalf("con la correccion puesta, la llamada con cuatro candidatas fallo: %v", err)
	}

	tratarDefaultsDeStubComoAbstractos = true
	defer func() { tratarDefaultsDeStubComoAbstractos = false }()
	_, err := compilarProyectoJava(fuentes, stub)
	if err == nil {
		t.Fatal("la falsificacion acepto la lambda: el interruptor no restauro el bloqueo")
	}
	quiero := "tiene 4 candidatas de 3 argumentos"
	if !strings.Contains(err.Error(), quiero) {
		t.Fatalf("el error no cuenta las cuatro candidatas: %v", err)
	}
	quiero = "ninguna recibe una interface funcional donde va la lambda"
	if !strings.Contains(err.Error(), quiero) {
		t.Fatalf("el error no es el literal de la pagina: %v", err)
	}
	quiero = "(Lp/Context;Ljava/util/List;Ljava/util/function/Consumer;)V"
	if !strings.Contains(err.Error(), quiero) {
		t.Fatalf("el error no nombra la candidata de Consumer: %v", err)
	}
	t.Logf("error falsificado: %v", err)
}

// TestInterfazConDosAbstractosSeSigueRechazando: la corrección no convierte en funcional cualquier
// interfaz con un método que cuadre; dos métodos abstractos de verdad se rechazan por su nombre.
func TestInterfazConDosAbstractosSeSigueRechazando(t *testing.T) {
	stub := stubJarDelCache(t)
	fuentes := []fuenteJava{{nombre: "X.java", contenido: fuenteDosAbstractos}}
	_, err := compilarProyectoJava(fuentes, stub)
	if err == nil {
		t.Fatal("el emisor acepto una interface con dos metodos abstractos")
	}
	if !strings.Contains(err.Error(), "ninguna recibe una interface funcional donde va la lambda") {
		t.Fatalf("el rechazo no es el de la sobrecarga sin candidata: %v", err)
	}
	t.Logf("rechazo: %v", err)
}

// TestVariablesDeDescriptorStub: la convención del jar (`LT;`, `LR;`) no se confunde con un tipo
// real (`Ljava/lang/Object;`, `LApk;`). Sin esto el descriptor del SAM queda sin instanciar.
func TestVariablesDeDescriptorStub(t *testing.T) {
	casos := []struct {
		desc   string
		quiero []string
	}{
		{"(LT;)V", []string{"T"}},
		{"(LT;LU;)LR;", []string{"T", "U", "R"}},
		{"(Ljava/lang/Object;)V", nil},
		{"(LApk;)V", nil},
		{"(LT;Ljava/lang/Object;)V", []string{"T"}},
	}
	for _, c := range casos {
		got := variablesDeDescriptor(c.desc)
		if strings.Join(got, ",") != strings.Join(c.quiero, ",") {
			t.Errorf("variablesDeDescriptor(%q) = %v, queria %v", c.desc, got, c.quiero)
		}
	}
}
