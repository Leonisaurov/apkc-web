package main

// Unir las dos mitades del paso 3-G: el arbol en texto (arbol.go) y los recursos de los values
// (valores.go) producen la tabla, y de la tabla numerada salen los dos AXML y la R. Es lo que hace
// `aapt2 link`, escrito en Go.
//
// El orden del trabajo no es capricho: un layout declara ids con `@+id/pulsar`, esos ids entran en la
// tabla, y el id de un recurso es su INDICE dentro del tipo (parrafo 29). O sea que las referencias no
// se pueden escribir hasta que la tabla esta ordenada y numerada. De ahi las dos pasadas.

import (
	"fmt"
	"path"
	"strings"
)

// opcionesDeEnlace son las que aapt2 recibe por bandera y que aqui se pasan a mano: la version con la
// que se compila, que el manifiesto gana cuatro atributos de estas, y su nombre en texto.
type opcionesDeEnlace struct {
	compileSdkVersion  int
	compileSdkCodename string
	// autoVersion reproduce el `--auto-version` por defecto de aapt2: añade una copia `layout-v1`
	// de cada layout base (medido en §171). Los fixtures del repo usan --no-auto-version.
	autoVersion bool
}

// idsNuevosDeArbol son los `@+id/nombre` que un arbol declara. Se apuntan antes de numerar.
func idsNuevosDeArbol(a *arbolFuente) []recursoEntabla {
	out := []recursoEntabla{}
	visto := map[string]bool{}
	var recorrer func(*nodoFuente)
	recorrer = func(n *nodoFuente) {
		for _, attr := range n.attrs {
			if !strings.HasPrefix(attr.texto, "@+id/") {
				continue
			}
			nombre := strings.TrimPrefix(attr.texto, "@+id/")
			if visto[nombre] {
				continue
			}
			visto[nombre] = true
			// medido: el valor de una entrada de tipo id es un booleano a cero (parrafo 29, variante A)
			out = append(out, recursoEntabla{tipo: "id", clave: nombre, valor: valorEscribir{tipo: tipoBooleano}})
		}
		for _, h := range n.hijos {
			recorrer(h)
		}
	}
	if a != nil && a.raiz != nil {
		recorrer(a.raiz)
	}
	return out
}

// idsDelPaquete invierte la tabla ya ordenada: "style/AppTheme" -> 0x7f030000. Es el mapa con el que se
// resuelven las referencias del propio paquete en la segunda pasada.
func idsDelPaquete(t tablaEscribir) (map[string]uint32, error) {
	out := map[string]uint32{}
	for _, ti := range t.tipos {
		if int(ti.id) > len(t.nombresTipo) {
			return nil, fmt.Errorf("el tipo %d no tiene nombre", ti.id)
		}
		nombreTipo := t.nombresTipo[int(ti.id)-1]
		// las claves son las de la union de configuraciones; el bloque base tiene una entrada por
		// clave, con `falta` cuando solo existe en `values-es` (parrafo 94)
		if len(ti.bloques) == 0 {
			return nil, fmt.Errorf("el tipo %d no tiene configuraciones", ti.id)
		}
		for j, e := range ti.bloques[0].entradas {
			if e.clave >= len(t.claves) {
				return nil, fmt.Errorf("la entrada %d del tipo %s nombra la clave %d y hay %d", j, nombreTipo, e.clave, len(t.claves))
			}
			out[nombreTipo+"/"+t.claves[e.clave]] = t.idPaquete<<24 | uint32(ti.id)<<16 | uint32(j)
		}
	}
	return out, nil
}

// resuelveReferenciaDePaquete traduce `@style/AppTheme` o `@id/pulsar` contra la tabla numerada.
func resuelveReferenciaDePaquete(texto string, ids map[string]uint32) (uint32, error) {
	cuerpo := strings.TrimPrefix(texto, "@")
	cuerpo = strings.TrimPrefix(cuerpo, "+") // un `@+id/x` ya quedo declarado en la primera pasada
	i := strings.Index(cuerpo, "/")
	if i < 0 {
		return 0, fmt.Errorf("%q no es de forma @tipo/nombre", texto)
	}
	tipo, nombre := cuerpo[:i], cuerpo[i+1:]
	id, ok := ids[tipo+"/"+nombre]
	if !ok {
		return 0, fmt.Errorf("%q no esta entre los recursos del paquete", texto)
	}
	return id, nil
}

// valorDeAtributoDa el Res_value de un atributo de un arbol. `m` resuelve los enum y flags y las
// referencias al framework; `ids` resuelve las referencias al paquete propio, que no pueden resolverse
// antes de numerar la tabla.
func valorDeAtributo(attr attrFuente, m *marcoRecursos, ids map[string]uint32) (valorEscribir, error) {
	if strings.HasPrefix(attr.texto, "@android:") {
		id, err := referenciaDeFramework(attr.texto, m)
		if err != nil {
			return valorEscribir{}, err
		}
		return valorEscribir{tipo: tipoReferencia, datos: id}, nil
	}
	if strings.HasPrefix(attr.texto, "@") {
		id, err := resuelveReferenciaDePaquete(attr.texto, ids)
		if err != nil {
			return valorEscribir{}, err
		}
		return valorEscribir{tipo: tipoReferencia, datos: id}, nil
	}
	// Los atributos con el bit de `dimension` en su formato se escriben como dimensión compleja,
	// no como cadena: es el Res_value que aapt2 pone en minWidth y en layout_width, medido
	// byte a byte en el §436.
	if v, ok := dimensionDeAtributo(attr.nombre, attr.texto, m); ok {
		return v, nil
	}
	// Un valor compuesto (`protectionLevel="signature|privileged"`) es la OR de los valores que
	// el framework guarda para cada nombre, medido en §158 contra aapt2: 0x2 | 0x10 = 0x12, con el
	// tipo hexadecimal que le corresponde al atributo de formato flags.
	if strings.Contains(attr.texto, "|") {
		datos := uint32(0)
		parte := strings.Split(attr.texto, "|")
		for i, nombre := range parte {
			nombre = strings.TrimSpace(nombre)
			v, encontrado := m.valoresDeAtributo(attr.nombre)[nombre]
			if !encontrado {
				return valorEscribir{}, fmt.Errorf("%s: el valor %q de %s no está en el framework",
					attr.nombre, nombre, attr.texto)
			}
			if i == 0 {
				datos = v.datos
			} else {
				datos |= v.datos
			}
		}
		tipo := byte(tipoEnteroDec)
		if m.esFlags(attr.nombre) {
			tipo = tipoEnteroHex
		}
		return valorEscribir{tipo: tipo, datos: datos}, nil
	}
	// el nombre del atributo es la clave de los enum: `layout_width` -> wrap_content, `gravity` -> center
	for nombre, v := range m.valoresDeAtributo(attr.nombre) {
		if nombre == attr.texto {
			if v.tipo == tipoEnteroDec && m.esFlags(attr.nombre) {
				v.tipo = tipoEnteroHex
			}
			return v, nil
		}
	}
	switch attr.texto {
	case "true":
		return valorEscribir{tipo: tipoBooleano, datos: 0xffffffff}, nil
	case "false":
		return valorEscribir{tipo: tipoBooleano, datos: 0}, nil
	}
	if v, err := colorDeTexto(attr.texto); err == nil {
		return v, nil
	}
	if v, err := enteroDeTexto(attr.texto); err == nil {
		return v, nil
	}
	return valorEscribir{tipo: tipoCadena, texto: attr.texto}, nil
}

// documentoDeArbol materializa el AXML de un arbol. `utf8` es el modo del pool, que se midio distinto
// segun la herramienta que escribe el fichero: UTF-8 en los layouts (los compila `aapt2 compile`) y
// UTF-16 en el manifiesto (lo enlaza `aapt2 link`).
func documentoDeArbol(a *arbolFuente, ruta string, m *marcoRecursos, ids map[string]uint32, utf8 bool, extras []atributoEscribir) (*documentoAXML, error) {
	prefijoRecursos, declarado := a.prefijos[uriDeRecursos]
	ns := []declaracionNS{}
	if declarado {
		ns = append(ns, declaracionNS{prefijo: prefijoRecursos, uri: uriDeRecursos, linea: a.lineaDe[prefijoRecursos]})
	}
	raiz, err := nodoAXMLDe(a.raiz, m, ids, prefijoRecursos, extras)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ruta, err)
	}
	return &documentoAXML{ns: ns, raiz: raiz, utf8: utf8}, nil
}

// nodoAXMLDe convierte un nodo del arbol en su elemento Escribir, con el id de cada atributo resuelto
// contra la tabla del framework.
func nodoAXMLDe(n *nodoFuente, m *marcoRecursos, ids map[string]uint32, prefijoRecursos string, extras []atributoEscribir) (*elementoEscribir, error) {
	out := &elementoEscribir{nombre: n.nombre, linea: n.linea}
	if n.prefijo != "" {
		if n.prefijo != prefijoRecursos {
			return nil, fmt.Errorf("el elemento %q usa un prefijo no medido (%q)", n.nombre, n.prefijo)
		}
		out.ns = n.prefijo
	}
	for _, attr := range n.attrs {
		escrito := atributoEscribir{ns: attr.prefijo, nombre: attr.nombre}
		if attr.prefijo != "" {
			id, err := m.idDeAtributo(attr.nombre)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", n.nombre, err)
			}
			escrito.id = id
		}
		v, err := valorDeAtributo(attr, m, ids)
		if err != nil {
			return nil, fmt.Errorf("%s: atributo %s: %w", n.nombre, attr.nombre, err)
		}
		escrito.tipo, escrito.texto, escrito.datos = v.tipo, v.texto, v.datos
		out.attrs = append(out.attrs, escrito)
	}
	out.attrs = append(out.attrs, extras...)
	for _, h := range n.hijos {
		hijo, err := nodoAXMLDe(h, m, ids, prefijoRecursos, nil)
		if err != nil {
			return nil, err
		}
		out.hijos = append(out.hijos, hijo)
	}
	return out, nil
}

// atributosQueElEnlaceAnyade: los cuatro que aapt2 escribe en <manifest> sin que esten en el fuente
// (parrafo 30, medidos sobre el fichero fijado). compileSdkVersion y platformBuildVersionCode salen
// enteros, compileSdkVersionCodename cadena, y platformBuildVersionName ENTERO aunque el texto sea "14".
func atributosQueElEnlaceAnade(opts opcionesDeEnlace, m *marcoRecursos) ([]atributoEscribir, error) {
	// Oreo no publica ninguno de los dos ids de metadatos de compilación.
	// Su aapt2 no los generaba y aapt2 moderno permite omitir los cuatro
	// con la opción no_compile_sdk_metadata de ManifestFixer. No inventamos ids, ni aceptamos una
	// pareja incompleta ni un SDK más reciente con los atributos ausentes.
	if opts.compileSdkVersion == 27 {
		_, tieneVersion := m.ids["attr/compileSdkVersion"]
		_, tieneNombre := m.ids["attr/compileSdkVersionCodename"]
		if !tieneVersion && !tieneNombre {
			return nil, nil
		}
	}

	idDe := func(nombre string) (uint32, error) {
		if nombre == "platformBuildVersionCode" || nombre == "platformBuildVersionName" {
			return 0, nil // sin namespace: no van al mapa de recursos
		}
		return m.idDeAtributo(nombre)
	}
	// medido en el fichero fijado: platformBuildVersionCode es el numero de API (34) y
	// platformBuildVersionName es el NUMERO DE VERSION de Android escrito como entero (14), con crudo
	// -1. El nombre sale del codename, que en la fijacion vale "14".
	// `14` va como entero; un codename no numerico (`12L`, `8.1`) va como cadena, que es lo que
	// escribe aapt2 (medido en el parrafo 108).
	nombrePlataforma, errNumero := enteroDeTexto(opts.compileSdkCodename)
	tipoNombre, datosNombre, textoNombre := byte(tipoEnteroDec), uint32(0), ""
	if errNumero == nil {
		datosNombre = nombrePlataforma.datos
	} else {
		tipoNombre, textoNombre = tipoCadena, opts.compileSdkCodename
	}
	out := []atributoEscribir{}
	for _, par := range []struct {
		ns, nombre, texto string
		tipo              byte
		datos             uint32
	}{
		{"android", "compileSdkVersion", "", tipoEnteroDec, uint32(opts.compileSdkVersion)},
		{"android", "compileSdkVersionCodename", opts.compileSdkCodename, tipoCadena, 0},
		{"", "platformBuildVersionCode", "", tipoEnteroDec, uint32(opts.compileSdkVersion)},
		{"", "platformBuildVersionName", textoNombre, tipoNombre, datosNombre},
	} {
		id, err := idDe(par.nombre)
		if err != nil {
			return nil, err
		}
		v := valorEscribir{tipo: par.tipo, datos: par.datos}
		if par.tipo == tipoCadena {
			v = valorEscribir{tipo: tipoCadena, texto: par.texto}
		}
		out = append(out, atributoEscribir{ns: par.ns, nombre: par.nombre, id: id, tipo: v.tipo, texto: v.texto, datos: v.datos})
	}
	return out, nil
}

// proyectoEnlazado es lo que sale de enlazarProyecto: la tabla, los dos AXML y la R.
type proyectoEnlazado struct {
	tabla      tablaEscribir
	manifiesto documentoAXML
	layouts    map[string]documentoAXML
	// ficheros son los recursos binarios (drawable/mipmap): viajan tal cual al apk y su entrada de la
	// tabla es una cadena con la ruta (parrafo 93).
	ficheros map[string][]byte
	r        string
	// manifestJava es el Manifest.java de los `<permission>` del manifiesto, como el de aapt2.
	manifestJava string
}

// enlazarProyecto hace las dos pasadas. `valores` son los res/values/*.xml, `layouts` los
// res/layout/*.xml y `manifiesto` el AndroidManifest.xml, todos en texto.
func enlazarProyecto(valores, layouts, ficheros []fuenteXML, manifiesto fuenteXML, m *marcoRecursos, opts opcionesDeEnlace) (*proyectoEnlazado, error) {
	if opts.autoVersion {
		base := []fuenteXML{}
		for _, f := range layouts {
			if f.config == "" {
				base = append(base, fuenteXML{
					nombre:    "res/layout-v1/" + path.Base(f.nombre),
					contenido: f.contenido, config: "v1",
				})
			}
		}
		layouts = append(layouts, base...)
	}
	recursos := []recursoEntabla{}
	styleables := []styleableEscribir{}
	for _, f := range ficheros {
		// el archivo no se parsea: su entrada es la ruta dentro del apk, tipo cadena, y el fichero
		// viaja literal. Medido con `aapt2 dump resources` en el parrafo 93: `drawable/icono`
		// `(file) res/drawable/icono.png type=PNG`.
		recursos = append(recursos, recursoEntabla{
			tipo:   tipoDeRecurso(f.nombre),
			config: f.config,
			clave:  claveDeLayout(f.nombre),
			valor:  valorEscribir{tipo: tipoCadena},
			texto:  f.nombre,
		})
	}
	// Una clave la pueden declarar el proyecto, la isla de una dependencia y el propio `.aar` que
	// sigue en `jar/`. No se descarta por fichero: se resuelve por clave (tipo, nombre y
	// configuración) con una prioridad fija —proyecto, luego isla, luego AAR— y, a igual prioridad,
	// por el nombre de la fuente y el del fichero, que no dependen del orden de lectura: dos
	// corridas con el orden invertido eligen la misma. aapt2 rechaza dos valores duplicados; aquí
	// el importador deja los dos ficheros en el árbol, así que la elección se avisa.
	type declaracion struct {
		fichero int
		entrada int
	}
	declaradas := make([][]recursoEntabla, len(valores))
	estilosDe := make([][]styleableEscribir, len(valores))
	gana := map[string]declaracion{}
	// Un `<declare-styleable>` no lleva configuración: su nombre es la clave. Dos AAR que declaran
	// «Vista» producían dos clases en R.java (javac rechaza el identificador repetido), así que se
	// resuelve con la misma prioridad y el mismo desempate que los values.
	ganaEstilo := map[string]declaracion{}
	for i, f := range valores {
		nuevos, estilos, err := recursosYStyleables(f, m)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.nombre, err)
		}
		for j := range nuevos {
			nuevos[j].config = f.config
		}
		declaradas[i], estilosDe[i] = nuevos, estilos
		for j, e := range estilos {
			antes, yaHay := ganaEstilo[e.nombre]
			if !yaHay {
				ganaEstilo[e.nombre] = declaracion{fichero: i, entrada: j}
				continue
			}
			if antes.fichero == i {
				// el mismo styleable repetido dentro de un fichero: se queda el último, sin aviso
				ganaEstilo[e.nombre] = declaracion{fichero: i, entrada: j}
				continue
			}
			clave := recursoEntabla{tipo: "styleable", clave: e.nombre}
			if !prefiereA(f, valores[antes.fichero]) {
				avisarClaveRepetida(clave, valores[antes.fichero], f)
				continue
			}
			avisarClaveRepetida(clave, f, valores[antes.fichero])
			ganaEstilo[e.nombre] = declaracion{fichero: i, entrada: j}
		}
		for j, r := range nuevos {
			k := r.tipo + "\x00" + r.clave + "\x00" + f.config
			antes, yaHay := gana[k]
			if !yaHay {
				gana[k] = declaracion{fichero: i, entrada: j}
				continue
			}
			if antes.fichero == i {
				// la misma clave repetida dentro de un fichero: se queda la última, sin aviso
				gana[k] = declaracion{fichero: i, entrada: j}
				continue
			}
			if !prefiereA(f, valores[antes.fichero]) {
				avisarClaveRepetida(r, valores[antes.fichero], f)
				continue
			}
			avisarClaveRepetida(r, f, valores[antes.fichero])
			gana[k] = declaracion{fichero: i, entrada: j}
		}
	}
	for i, f := range valores {
		for j, r := range declaradas[i] {
			if gana[r.tipo+"\x00"+r.clave+"\x00"+f.config] != (declaracion{fichero: i, entrada: j}) {
				continue
			}
			recursos = append(recursos, r)
		}
		for j, e := range estilosDe[i] {
			if ganaEstilo[e.nombre] != (declaracion{fichero: i, entrada: j}) {
				continue
			}
			styleables = append(styleables, e)
		}
	}
	// primera pasada por los arboles: descubrir los ids que declaran
	arbolManifesto, err := leerArbolDe(manifiesto)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", manifiesto.nombre, err)
	}
	recursos = append(recursos, idsNuevosDeArbol(arbolManifesto)...)
	arboles := map[string]*arbolFuente{}
	for _, f := range layouts {
		a, err := leerArbolDe(f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.nombre, err)
		}
		arboles[f.nombre] = a
		recursos = append(recursos, idsNuevosDeArbol(a)...)
	}

	paquete, err := nombreDelPaquete(arbolManifesto)
	if err != nil {
		return nil, err
	}
	if err := recursosDeFicheroRepetidos(layouts, ficheros); err != nil {
		return nil, err
	}
	tabla, err := tablaDeRecursos(recursos, layouts, ficheros, styleables, paquete)
	if err != nil {
		return nil, err
	}
	ids, err := idsDelPaquete(*tabla)
	if err != nil {
		return nil, err
	}

	salida := &proyectoEnlazado{tabla: *tabla, layouts: map[string]documentoAXML{}, ficheros: map[string][]byte{}}
	for _, f := range ficheros {
		salida.ficheros[f.nombre] = f.contenido
	}
	extras, err := atributosQueElEnlaceAnade(opts, m)
	if err != nil {
		return nil, err
	}
	man, err := documentoDeArbol(arbolManifesto, manifiesto.nombre, m, ids, false, extras)
	if err != nil {
		return nil, err
	}
	salida.manifiesto = *man
	for _, f := range layouts {
		doc, err := documentoDeArbol(arboles[f.nombre], f.nombre, m, ids, true, nil)
		if err != nil {
			return nil, err
		}
		salida.layouts[f.nombre] = *doc
	}
	r, err := rDeTabla(*tabla, m)
	if err != nil {
		return nil, err
	}
	salida.r = r
	salida.manifestJava = manifestJavaDe(arbolManifesto, paquete)
	return salida, nil
}

// prioridadDe ordena las fuentes de una misma clave: el proyecto manda sobre la isla y la isla sobre
// el `.aar` que sigue en `jar/`. Un `fuenteXML` de dependencia sin marca se lee como isla.
func prioridadDe(f fuenteXML) int {
	if f.prioridad > 0 {
		return f.prioridad
	}
	if f.deDependencia {
		return 1
	}
	return 0
}

// prefiereA dice si `nueva` gana a `actual` cuando las dos declaran la misma clave: primero la
// prioridad y después el nombre de la fuente y el del fichero. Ninguno de los dos depende del orden
// de lectura, así que la misma pareja de fuentes elige siempre la misma ganadora.
func prefiereA(nueva, actual fuenteXML) bool {
	pn, pa := prioridadDe(nueva), prioridadDe(actual)
	if pn != pa {
		return pn < pa
	}
	if nueva.origen != actual.origen {
		return nueva.origen < actual.origen
	}
	return nueva.nombre < actual.nombre
}

// origenDe nombra una fuente en el aviso. Si el lector no la marcó (un `fuenteXML` armado a mano),
// vale el nombre del fichero.
func origenDe(f fuenteXML) string {
	if f.origen != "" {
		return f.origen
	}
	return f.nombre
}

// avisarClaveRepetida nombra la clave, las dos fuentes y la que se queda: sin esto, un valor que el
// AAR declara y no aparece en el apk no tiene explicación a la vista.
func avisarClaveRepetida(r recursoEntabla, gana, pierde fuenteXML) {
	clave := r.tipo + "/" + r.clave
	if r.config != "" {
		clave += " (" + r.config + ")"
	}
	LogW("build", "la clave", clave, "la declaran", origenDe(pierde), "("+pierde.nombre+") y",
		origenDe(gana), "("+gana.nombre+"): gana", origenDe(gana))
}

// manifestJavaDe: el `Manifest.java` que aapt2 escribe cuando el manifiesto declara `<permission>`.
// Solo lleva los nombres, en el orden del manifiesto, dentro de `public static final class permission`
// (medido en el parrafo 102). Sin permisos devuelve vacío.
func manifestJavaDe(a *arbolFuente, paquete string) string {
	nombres := []string{}
	var andar func(*nodoFuente)
	andar = func(n *nodoFuente) {
		if n.nombre == "permission" {
			if nombre, ok := n.atribuDe("android", "name"); ok && nombre != "" {
				nombres = append(nombres, nombre)
			}
		}
		for _, h := range n.hijos {
			andar(h)
		}
	}
	if a != nil && a.raiz != nil {
		andar(a.raiz)
	}
	if len(nombres) == 0 {
		return ""
	}
	sb := strings.Builder{}
	sb.WriteString("/* AUTO-GENERATED FILE. DO NOT MODIFY.\n *\n")
	sb.WriteString(" * This class was automatically generated by the\n")
	sb.WriteString(" * aapt tool from the resource data it found. It\n")
	sb.WriteString(" * should not be modified by hand.\n */\n\n")
	sb.WriteString("package " + paquete + ";\n\n")
	sb.WriteString("public final class Manifest {\n")
	sb.WriteString("  public static final class permission {\n")
	for _, nombre := range nombres {
		ident := identificadorJava(strings.TrimPrefix(nombre, paquete+"."))
		sb.WriteString("    public static final String " + ident + "=\"" + nombre + "\";\n")
	}
	sb.WriteString("  }\n\n}")
	return sb.String()
}

// recursosDeFicheroRepetidos: dos recursos de fichero (layout, menu, xml, drawable, mipmap, raw) con
// el mismo tipo, nombre y configuración acabarían en la misma entrada del apk y uno taparía al otro
// sin decirlo. Pasa en cuanto la app y un AAR importado traen el mismo `layout/main.xml`, porque la
// isla de `res/__deps` no viaja en la ruta; aapt2 lo rechaza igual, con «duplicate value». Se nombra
// el fichero que llega de más, que es el único que el usuario puede quitar.
func recursosDeFicheroRepetidos(layouts, ficheros []fuenteXML) error {
	visto := map[string]string{}
	for _, grupo := range [][]fuenteXML{layouts, ficheros} {
		for _, f := range grupo {
			tipo := tipoDeRecurso(f.nombre)
			clave := tipo + "/" + claveDeLayout(f.nombre) + "@" + f.config
			if antes, ok := visto[clave]; ok {
				return fmt.Errorf("%s: el recurso %s/%s ya lo declara %s; dos ficheros con el mismo tipo, nombre y configuración no caben en el apk", f.nombre, tipo, claveDeLayout(f.nombre), antes)
			}
			visto[clave] = f.nombre
		}
	}
	return nil
}

// nombreDelPaquete saca el atributo `package` del root del manifiesto, que es de donde aapt2 toma el
// nombre del paquete (medido: vale 0x7f en los ids, y el nombre sale del fuente).
func nombreDelPaquete(a *arbolFuente) (string, error) {
	paquete, ok := a.raiz.atribuDe("", "package")
	if !ok || paquete == "" {
		return "", fmt.Errorf("el manifiesto no declara package")
	}
	return paquete, nil
}
