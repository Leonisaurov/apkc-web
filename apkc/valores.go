package main

// Leer los res/values/*.xml en texto y producir la tabla de recursos, que es la primera mitad del
// paso 3-G. Las formas de los valores NO estan supuestas: `string` sale tipo 0x03 con el texto en el
// pool global, `color` 0x1d con el ARGB, `bool` 0x12 con -1 o 0, `item type="id"` 0x12 a cero y con
// banderas 0x0004, y el estilo como valor complejo con sus registros ordenados por id de atributo —
// todo visto en las variantes del parrafo 29 y en los ficheros fijados del parrafo 24.
//
// El orden de emision es el medido: tipos alfabeticos con id = posicion mas uno, entradas de cada
// tipo ordenadas por nombre, claves en el orden de emision y pool global ASCII. Por eso el id de un
// recurso es paquete<<24 | tipo<<16 | indice, sin need de una segunda pasada: en un values.xml no hay
// referencias al propio paquete (las referencias `@+id/…` viven en los layouts, y esas si necesitan
// la segunda pasada de layouts.go).

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// fuenteXML es un fichero del proyecto en texto: su ruta dentro del apk y su contenido.
type fuenteXML struct {
	nombre    string
	contenido []byte
	// config es el calificador de una segunda configuracion, hoy solo el idioma de `values-es`
	// (parrafo 94). Vacío es la configuracion base.
	config string
	// deDependencia dice que el fichero entró por `res/__deps/<isla>/` (un AAR importado). Sirve para
	// resolver por prioridad: un value del proyecto gana al de la dependencia con el mismo tipo,
	// nombre y configuración, sin depender del orden en que se leyeron las carpetas.
	deDependencia bool
	// origen nombra la fuente para el aviso de una clave declarada dos veces: «el proyecto», «la isla
	// <isla>» o «el AAR <fichero>.aar». Vacío se lee como el nombre del fichero.
	origen string
	// prioridad desempata la misma clave: 0 el proyecto, 1 la isla de `res/__deps` y 2 el `res/` de
	// un `.aar` que sigue en `jar/`. Un fuenteXML de dependencia sin marca vale como isla.
	prioridad int
}

// recursoEntabla es una entrada de la tabla antes de ordenar: su tipo, su clave y el valor ya resuelto
// (o los registros, si es compleja).
type recursoEntabla struct {
	tipo     string
	config   string
	clave    string
	valor    valorEscribir
	texto    string // el texto del valor, que es lo que va al pool global cuando el valor es cadena
	compleja bool
	padre    uint32
	items    []registroEscribir
}

// tablaDeRecursos ordena como ordena aapt2 y arma el modelo: tipos alfabeticos con id = posicion mas
// uno, entradas de cada tipo por nombre, claves en el orden de emision y pool global ASCII con las
// rutas de los layouts y los textos de las cadenas. Las banderas salen de la regla medida en el
// parrafo 29: 0x0004 en el tipo id, 0x0001 en un valor complejo, 0 en el resto.
func tablaDeRecursos(recursos []recursoEntabla, layouts, ficheros []fuenteXML, styleables []styleableEscribir, paquete string) (*tablaEscribir, error) {
	// aapt2 descarta una clave que solo existe en una configuracion secundaria: avisa
	// «removing resource … without required default value» y no entra ni en la tabla ni en el pool
	// (medido en el parrafo 94). La base define el conjunto de claves de cada tipo.
	base := map[string]bool{}
	todosTiposBrutos := map[string]bool{}
	for _, r := range recursos {
		todosTiposBrutos[r.tipo] = true
		if r.config == "" {
			base[r.tipo+"\x00"+r.clave] = true
		}
	}
	filtrados := recursos[:0]
	for _, r := range recursos {
		if r.config != "" && !base[r.tipo+"\x00"+r.clave] {
			continue
		}
		filtrados = append(filtrados, r)
	}
	recursos = filtrados

	// aapt2 da un id a cada tipo declarado ANTES de descartar las claves sin valor base, y deja el
	// hueco con un nombre de relleno `?N` en la tabla de nombres de tipo (medido con build-tools
	// 35.0.1: un bool y un integer que solo existen en values-es dejaron `?1`, `?2` y string quedo
	// con id 3). Por eso los nombres se sacan de los recursos sin filtrar.
	nombresTipos := map[string]bool{}
	for n := range todosTiposBrutos {
		nombresTipos[n] = true
	}
	for _, f := range layouts {
		nombresTipos[tipoDeRecurso(f.nombre)] = true
	}
	for _, f := range ficheros {
		nombresTipos[tipoDeRecurso(f.nombre)] = true
	}
	todosLosTipos := make([]string, 0, len(nombresTipos))
	for n := range nombresTipos {
		todosLosTipos = append(todosLosTipos, n)
	}
	sort.Strings(todosLosTipos)
	conEntradas := map[string]bool{}
	for _, r := range recursos {
		conEntradas[r.tipo] = true
	}
	for _, f := range layouts {
		conEntradas[tipoDeRecurso(f.nombre)] = true
	}
	for _, f := range ficheros {
		conEntradas[tipoDeRecurso(f.nombre)] = true
	}
	tipos := make([]string, len(todosLosTipos))
	for i, n := range todosLosTipos {
		if conEntradas[n] {
			tipos[i] = n
		} else {
			tipos[i] = fmt.Sprintf("?%d", i+1)
		}
	}

	// los ids de los recursos, que hacen falta antes de escribir los mapas de `enum`/`flags`: el
	// tipo es la posicion alfabetica mas uno y la entrada su posicion entre las claves ordenadas
	idDeRecurso := map[string]uint32{}
	for i, nombreTipo := range tipos {
		conjunto := map[string]bool{}
		for _, r := range recursos {
			if r.tipo == nombreTipo {
				conjunto[r.clave] = true
			}
		}
		for _, f := range layouts {
			if tipoDeRecurso(f.nombre) == nombreTipo {
				conjunto[claveDeLayout(f.nombre)] = true
			}
		}
		clavesTipo := make([]string, 0, len(conjunto))
		for k := range conjunto {
			clavesTipo = append(clavesTipo, k)
		}
		sort.Strings(clavesTipo)
		for j, k := range clavesTipo {
			idDeRecurso[nombreTipo+"/"+k] = 0x7f000000 | uint32(i+1)<<16 | uint32(j)
		}
	}

	// El pool global de aapt2 va por configuraciones: primero la base, ordenada por texto, y después
	// cada idioma, también ordenado por texto. Medido en el parrafo 94: `Icono`, `Uno` (base) y
	// `Icono ES` (es); con `Dos`/`Uno` la base sale `Dos`, `Uno`.
	global := []string{}
	configsGlobal := map[string][]string{}
	for _, f := range layouts {
		global = append(global, f.nombre)
	}
	for _, f := range ficheros {
		global = append(global, f.nombre)
	}
	for _, r := range recursos {
		if r.config == "" && r.valor.tipo == tipoCadena && r.texto != "" {
			global = append(global, r.texto)
		}
		if r.compleja {
			// los `string-array` y los `plurals` llevan sus textos en los registros, no en r.texto;
			// si la entrada es localizada, el texto va en su configuración, no en la base
			// (auditoría R-1, frente 8)
			for _, item := range r.items {
				if item.valor.tipo == tipoCadena && item.valor.texto != "" {
					if r.config == "" {
						global = append(global, item.valor.texto)
					} else {
						configsGlobal[r.config] = append(configsGlobal[r.config], item.valor.texto)
					}
				}
			}
		}
	}
	sort.Strings(global)
	for _, r := range recursos {
		if r.config != "" && r.valor.tipo == tipoCadena && r.texto != "" {
			configsGlobal[r.config] = append(configsGlobal[r.config], r.texto)
		}
	}
	nombresConfig := make([]string, 0, len(configsGlobal))
	for cfg := range configsGlobal {
		nombresConfig = append(nombresConfig, cfg)
	}
	// el pool global sigue el orden de configuracion del arsc, no el alfabetico: con values-es y
	// values-rZZ, aapt2 pone primero "Region rZZ" (locale 0x31e7) y despues "Region es" (0x7365)
	sort.SliceStable(nombresConfig, func(a, b int) bool { return menorConfig(nombresConfig[a], nombresConfig[b]) })
	for _, cfg := range nombresConfig {
		textos := configsGlobal[cfg]
		sort.Strings(textos)
		global = append(global, textos...)
	}
	global = sinRepetidos(global)
	indiceGlobal := map[string]int{}
	for i, s := range global {
		indiceGlobal[s] = i
	}

	claves := []string{}
	indiceClave := map[string]int{}
	escritos := []tipoEscribir{}
	for i, nombreTipo := range tipos {
		entradas := []recursoEntabla{}
		for _, r := range recursos {
			if r.tipo == nombreTipo {
				entradas = append(entradas, r)
			}
		}
		for _, f := range layouts {
			if tipoDeRecurso(f.nombre) != nombreTipo {
				continue
			}
			entradas = append(entradas, recursoEntabla{
				tipo:   nombreTipo,
				config: f.config,
				clave:  claveDeLayout(f.nombre),
				valor:  valorEscribir{tipo: tipoCadena},
				texto:  f.nombre,
			})
		}
		sort.SliceStable(entradas, func(a, b int) bool { return entradas[a].clave < entradas[b].clave })
		// las claves del tipo son la union de las configuraciones; cada bloque lleva una entrada por
		// clave, con `falta` cuando esa configuracion no la declara (medido en `values-es`, parrafo 94)
		conjunto := map[string]bool{}
		for _, r := range entradas {
			conjunto[r.clave] = true
		}
		clavesTipo := make([]string, 0, len(conjunto))
		for k := range conjunto {
			clavesTipo = append(clavesTipo, k)
		}
		sort.Strings(clavesTipo)
		for _, k := range clavesTipo {
			if _, ok := indiceClave[k]; !ok {
				indiceClave[k] = len(claves)
				claves = append(claves, k)
			}
		}
		porConfigYClave := map[string]recursoEntabla{}
		configs := []string{""}
		vistas := map[string]bool{"": true}
		for _, r := range entradas {
			porConfigYClave[r.config+"\x00"+r.clave] = r
			if !vistas[r.config] {
				vistas[r.config] = true
				configs = append(configs, r.config)
			}
		}
		// las configuraciones van en el orden de su valor, no en el del nombre: port (1) antes que
		// land (2) y las densidades de menor a mayor (ldpi, mdpi, …), medido en el §137
		sort.SliceStable(configs[1:], func(a, b int) bool {
			return menorConfig(configs[1:][a], configs[1:][b])
		})
		bloques := []bloqueEscribir{}
		for _, cfg := range configs {
			bloque := bloqueEscribir{config: cfg, entradas: make([]entradaEscribir, 0, len(clavesTipo))}
			for _, clave := range clavesTipo {
				r, ok := porConfigYClave[cfg+"\x00"+clave]
				if !ok {
					bloque.entradas = append(bloque.entradas, entradaEscribir{clave: indiceClave[clave], falta: true})
					continue
				}
				registros := append([]registroEscribir(nil), r.items...)
				for i := range registros {
					if registros[i].nombreId != "" {
						id, ok := idDeRecurso["id/"+registros[i].nombreId]
						if !ok {
							return nil, fmt.Errorf("%s/%s referencia el id %q, que no esta en la tabla", r.tipo, r.clave, registros[i].nombreId)
						}
						registros[i].nombre = id
					}
					if registros[i].valor.tipo == tipoCadena {
						indice, ok := indiceGlobal[registros[i].valor.texto]
						if !ok {
							return nil, fmt.Errorf("la cadena de un registro de %s/%s no esta en el pool global", r.tipo, r.clave)
						}
						registros[i].valor.datos = uint32(indice)
					}
				}
				e := entradaEscribir{clave: indiceClave[clave], compleja: r.compleja, padre: r.padre, registros: registros}
				switch {
				case r.compleja:
					e.flags = 0x0001
				case nombreTipo == "id":
					e.flags = 0x0004
					e.valor = r.valor
				case r.valor.tipo == tipoCadena:
					indice, ok := indiceGlobal[r.texto]
					if !ok {
						return nil, fmt.Errorf("la cadena de %s/%s no esta en el pool global", r.tipo, r.clave)
					}
					e.flags = 0
					e.valor = valorEscribir{tipo: tipoCadena, datos: uint32(indice)}
				default:
					e.valor = r.valor
				}
				bloque.entradas = append(bloque.entradas, e)
			}
			if len(bloque.entradas) > 0 {
				bloques = append(bloques, bloque)
			}
		}
		if len(bloques) == 0 {
			continue
		}
		// la bandera del spec por clave dice en qué configuraciones aparece: aapt2 pone 0x0004
		// (locale) en `app_name` porque está en values y en values-es, y 0 en `otro` (parrafo 94)
		specFlags := make([]uint32, len(clavesTipo))
		for j, clave := range clavesTipo {
			for _, cfg := range configs[1:] {
				if _, ok := porConfigYClave[cfg+"\x00"+clave]; ok {
					specFlags[j] |= mascaraConfig(cfg)
				}
			}
		}
		escritos = append(escritos, tipoEscribir{
			id:        byte(i + 1),
			specFlags: specFlags,
			bloques:   bloques,
		})
	}
	return &tablaEscribir{
		idPaquete:     0x7f,
		nombrePaquete: paquete,
		global:        global,
		globalUTF8:    true, // medido: el pool global del arsc de aapt2 sale UTF-8
		nombresTipo:   tipos,
		nombresUTF8:   false, // y el de nombres de tipo, UTF-16
		claves:        claves,
		clavesUTF8:    true,
		tipos:         escritos,
		styleables:    styleables,
	}, nil
}

// claveDeConfig: la clave con la que aapt2 ordena las configuraciones dentro de un tipo. Es la
// comparación lexicográfica de ResTable_config::compare de AOSP, medida con build-tools 35.0.1:
// imsi → locale → screenType → input → screenSize → version → screenLayout → screenLayout2 →
// colorMode → uiMode → smallestWidth → screenSizeDp. Los campos que este enlazador no escribe
// (imsi, screenSize, screenLayout2, colorMode, screenSizeDp) quedan a cero. `grupo` es el locale,
// `numero` la densidad (los 16 bits altos de screenType) y `texto` todos los campos en hexadecimal
// de anchura fija. Así comparar la terna equivale a comparar los campos en orden, sin desbordar un
// `int` de 32 bits en wasm con `nodpi` (screenType 0xffff0000). Por eso un `finger` (screenType
// 0x00000300) va después de `land` (screenType 2), `qwerty` (input 2) antes que `dpad` (input 0x200),
// `car` (version 8, uiMode 3) antes que `v21` (version 21) y `es` (locale) después de todos.
func claveDeConfig(cfg string) (grupo, numero int, texto string) {
	f := camposDeConfig(cfg)
	grupo, numero = int(f.locale), int(f.screenType>>16)
	texto = fmt.Sprintf("%08x%08x%08x%08x%08x%08x%08x%08x%08x",
		f.locale, f.screenType, f.input, f.screenSize, f.version,
		f.screenLayout, f.uiMode, f.smallestWidth, f.screenSizeDp)
	return grupo, numero, texto
}

// menorConfig compara dos calificadores por los campos de ResTable_config, en el orden en que
// aapt2 los coloca en los bloques y en el pool global (§137). Lo usan los dos sitios que antes
// coincidian solo porque ordenaban el mismo texto de distinta forma: los bloques de tipo y las
// cadenas de configuracion del pool global.
func menorConfig(a, b string) bool {
	ga, na, ta := claveDeConfig(a)
	gb, nb, tb := claveDeConfig(b)
	if ga != gb {
		return ga < gb
	}
	if na != nb {
		return na < nb
	}
	return ta < tb
}

// mascaraConfig: las banderas del spec_map que aapt2 pone para cada configuración medida. Son la
// unión de las banderas de todos los calificadores del nombre: locale 0x0004, touchscreen 0x0008,
// keyboard 0x0010, navigation 0x0040, orientación 0x0080, densidad 0x0100, versión 0x0400,
// screenLayout 0x0800, uiMode 0x1000 y smallestScreenWidthDp 0x2000. Medido uno a uno con
// build-tools 35.0.1: touchscreen 0x0008, keyboard 0x0010, navigation 0x0040, uiMode 0x1400 (la
// versión implícita 8 se suma), small 0x0c00, mdpi 0x0500, sw600dp 0x2400 y v21 0x0400.
func mascaraConfig(cfg string) uint32 {
	f := camposDeConfig(cfg)
	var banderas uint32
	if f.locale != 0 {
		banderas |= 0x0004
	}
	if f.screenType != 0 {
		if f.screenType&0xffff0000 != 0 {
			banderas |= 0x0100 // densidad
		}
		if f.screenType&0x000000ff != 0 {
			banderas |= 0x0080 // orientación
		}
		if f.screenType&0x0000ff00 != 0 {
			banderas |= 0x0008 // touchscreen
		}
	}
	if f.input != 0 {
		if f.input&0x000000ff != 0 {
			banderas |= 0x0010 // keyboard
		}
		if f.input&0x0000ff00 != 0 {
			banderas |= 0x0040 // navigation
		}
	}
	if f.version != 0 {
		banderas |= 0x0400
	}
	if f.screenLayout != 0 {
		banderas |= 0x0800
	}
	if f.uiMode != 0 {
		banderas |= 0x1000
	}
	if f.smallestWidth != 0 {
		banderas |= 0x2000
	}
	if banderas == 0 {
		return 0x0004
	}
	return banderas
}

// sinRepetidos conserva el orden, que ya viene sorted.
func sinRepetidos(s []string) []string {
	out := s[:0]
	visto := map[string]bool{}
	for _, x := range s {
		if visto[x] {
			continue
		}
		visto[x] = true
		out = append(out, x)
	}
	return out
}

// claveDeLayout saca el nombre del recurso de la ruta: res/layout/main.xml -> main.
func claveDeLayout(ruta string) string {
	base := ruta
	if i := strings.LastIndex(base, "/"); i >= 0 {
		base = base[i+1:]
	}
	if i := strings.LastIndex(base, "."); i > 0 {
		base = base[:i]
	}
	return base
}

// resourcesDeValores traduce un res/values/*.xml en entradas listas para la tabla. `m` es la tabla del
// framework, que hace falta para los nombres de atributo de los items de un estilo.
func recursosDeValores(f fuenteXML, m *marcoRecursos) ([]recursoEntabla, error) {
	out, _, err := recursosYStyleables(f, m)
	return out, err
}

func recursosYStyleables(f fuenteXML, m *marcoRecursos) ([]recursoEntabla, []styleableEscribir, error) {
	out := []recursoEntabla{}
	estilos := []styleableEscribir{}
	d := xml.NewDecoder(strings.NewReader(string(f.contenido)))
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return out, estilos, nil
		}
		if err != nil {
			return nil, nil, err
		}
		raiz, esInicio := tok.(xml.StartElement)
		if !esInicio || raiz.Name.Local != "resources" {
			continue
		}
		for {
			tok, err := d.Token()
			if err != nil {
				return nil, nil, fmt.Errorf("el <resources> no se cierra: %w", err)
			}
			if fin, esFin := tok.(xml.EndElement); esFin && fin.Name.Local == "resources" {
				break
			}
			el, esInicio := tok.(xml.StartElement)
			if !esInicio {
				continue
			}
			if el.Name.Local == "declare-styleable" {
				estilo, attrs, err := styleableDeElemento(d, el)
				if err != nil {
					return nil, nil, fmt.Errorf("%s: %w", el.Name.Local, err)
				}
				estilos = append(estilos, estilo)
				out = append(out, attrs...)
				continue
			}
			r, ids, err := recursoDeValor(d, el, m)
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", el.Name.Local, err)
			}
			out = append(out, r)
			for _, id := range ids {
				// como un `<item type="id">`: booleano a cero (medido en la variante A del §29)
				out = append(out, recursoEntabla{tipo: "id", clave: id, valor: valorEscribir{tipo: tipoBooleano}})
			}
		}
	}
}

// styleableDeElemento: un <declare-styleable name="Vista"> con sus <attr name="…"/>. El styleable no
// lleva entrada en resources.arsc; sus atributos sí, y `aapt2` los declara si el hijo trae `format`
// (parrafo 106).
func styleableDeElemento(d *xml.Decoder, el xml.StartElement) (styleableEscribir, []recursoEntabla, error) {
	estilo := styleableEscribir{}
	for _, a := range el.Attr {
		if a.Name.Local == "name" {
			estilo.nombre = a.Value
		}
	}
	if estilo.nombre == "" {
		return estilo, nil, fmt.Errorf("un declare-styleable sin nombre")
	}
	attrs := []recursoEntabla{}
	for {
		tok, err := d.Token()
		if err != nil {
			return estilo, nil, fmt.Errorf("el declare-styleable no se cierra: %w", err)
		}
		if fin, esFin := tok.(xml.EndElement); esFin && fin.Name.Local == "declare-styleable" {
			return estilo, attrs, nil
		}
		hijo, esInicio := tok.(xml.StartElement)
		if !esInicio || hijo.Name.Local != "attr" {
			continue
		}
		nombre, formato := "", ""
		for _, a := range hijo.Attr {
			switch a.Name.Local {
			case "name":
				nombre = a.Value
			case "format":
				formato = a.Value
			}
		}
		if nombre == "" {
			return estilo, nil, fmt.Errorf("un attr del styleable %s sin nombre", estilo.nombre)
		}
		estilo.attrs = append(estilo.attrs, nombre)
		if formato != "" {
			v, err := formatoDeAttr(formato)
			if err != nil {
				return estilo, nil, err
			}
			attrs = append(attrs, recursoEntabla{tipo: "attr", clave: nombre, compleja: true,
				items: []registroEscribir{{nombre: 0x01000000, valor: valorEscribir{tipo: tipoEnteroDec, datos: v}}}})
		}
	}
}

// formatoDeAttr: los bits de `android:attr/format` medidos en el parrafo 106: string 0x01,
// reference 0x02, integer 0x04, boolean 0x08, color 0x10, float 0x20, dimension 0x40 y fraction 0x80.
func formatoDeAttr(formato string) (uint32, error) {
	bits := uint32(0)
	for _, parte := range strings.Split(formato, "|") {
		switch strings.TrimSpace(parte) {
		case "string":
			bits |= 0x01
		case "reference":
			bits |= 0x02
		case "integer":
			bits |= 0x04
		case "boolean":
			bits |= 0x08
		case "color":
			bits |= 0x10
		case "float":
			bits |= 0x20
		case "dimension":
			bits |= 0x40
		case "fraction":
			bits |= 0x80
		// los dos formatos con hijos: el mapa del atributo lleva este bit y después un registro por
		// hijo con el id de su recurso `id` (§135)
		case "enum":
			bits |= 0x00010000
		case "flags":
			bits |= 0x00020000
		default:
			return 0, fmt.Errorf("el format %q de un attr no esta medido", parte)
		}
	}
	return bits, nil
}

// recursoDeValor lee un elemento hijo de <resources> y devuelve su entrada.
// hijosDeAttr: los `<enum>`/`<flag>` de un `format="enum"`/`"flags"`. Cada hijo se guarda como
// registro con el nombre del recurso `id` que lo representa (su numero se resuelve al ordenar la
// tabla) y el entero como valor; los registros van ordenados por ese nombre, que es el orden de los
// ids (§135). Un attr sin hijos de esos formatos no consume nada mas.
func hijosDeAttr(d *xml.Decoder, attr string, bits uint32) ([]registroEscribir, []string, error) {
	if bits&0x00010000 == 0 && bits&0x00020000 == 0 {
		return nil, nil, nil
	}
	out := []registroEscribir{}
	ids := []string{}
	for {
		tok, err := d.Token()
		if err != nil {
			return nil, nil, fmt.Errorf("el attr %s no se cierra: %w", attr, err)
		}
		if fin, esFin := tok.(xml.EndElement); esFin && fin.Name.Local == "attr" {
			break
		}
		el, esInicio := tok.(xml.StartElement)
		if !esInicio {
			continue
		}
		if el.Name.Local != "enum" && el.Name.Local != "flag" {
			continue
		}
		nombre, valor := "", ""
		for _, a := range el.Attr {
			switch a.Name.Local {
			case "name":
				nombre = a.Value
			case "value":
				valor = a.Value
			}
		}
		if nombre == "" {
			return nil, nil, fmt.Errorf("un %s del attr %s sin nombre", el.Name.Local, attr)
		}
		if _, err := textoDeElemento(d, el.Name.Local); err != nil {
			return nil, nil, err
		}
		// aapt2 lee estos enteros en decimal: con base 0, `010` sería 8 y `08` ni siquiera
		// se podría leer (auditoría R-1, frente 8). Los negativos funcionan igual en base 10.
		// El prefijo `0x` se acepta de forma explícita para no perder el hex que sí admitía
		// la base cero; `010` sigue siendo decimal porque solo se mira el prefijo, no la base.
		base, cifras := 10, valor
		if strings.HasPrefix(valor, "0x") || strings.HasPrefix(valor, "0X") {
			base, cifras = 16, valor[2:]
		}
		n, err := strconv.ParseInt(cifras, base, 32)
		if err != nil {
			return nil, nil, fmt.Errorf("el valor %q del %s %s no es un entero: %w", valor, el.Name.Local, nombre, err)
		}
		out = append(out, registroEscribir{nombreId: nombre,
			valor: valorEscribir{tipo: tipoEnteroDec, datos: uint32(int32(n))}})
		ids = append(ids, nombre)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].nombreId < out[j].nombreId })
	sort.Strings(ids)
	return out, sinRepetidos(ids), nil
}

func recursoDeValor(d *xml.Decoder, el xml.StartElement, m *marcoRecursos) (recursoEntabla, []string, error) {
	nombre := ""
	padre := ""
	formato := ""
	tipo := el.Name.Local
	for _, a := range el.Attr {
		if a.Name.Space == "xmlns" || a.Name.Local == "xmlns" {
			continue
		}
		switch a.Name.Local {
		case "name":
			nombre = a.Value
		case "parent":
			padre = a.Value
		case "type":
			if tipo == "item" {
				tipo = a.Value
			}
		case "format":
			formato = a.Value
		}
	}
	if nombre == "" {
		return recursoEntabla{}, nil, fmt.Errorf("un %s sin nombre", el.Name.Local)
	}
	if tipo == "attr" {
		if formato == "" {
			return recursoEntabla{}, nil, fmt.Errorf("un attr sin format no esta medido")
		}
		bits, err := formatoDeAttr(formato)
		if err != nil {
			return recursoEntabla{}, nil, err
		}
		items := []registroEscribir{{nombre: 0x01000000, valor: valorEscribir{tipo: tipoEnteroDec, datos: bits}}}
		// `format="enum"`/`"flags"` con hijos: cada hijo es un recurso `id` y el mapa del atributo
		// lo referencia, con el entero como valor (medido en el §135 con aapt2)
		hijos, ids, err := hijosDeAttr(d, nombre, bits)
		if err != nil {
			return recursoEntabla{}, nil, err
		}
		items = append(items, hijos...)
		return recursoEntabla{tipo: "attr", clave: nombre, compleja: true, items: items}, ids, nil
	}
	if tipo == "style" {
		items, err := itemsDeEstilo(d, "style", m)
		if err != nil {
			return recursoEntabla{}, nil, err
		}
		padreId := uint32(0)
		if padre != "" {
			id, err := referenciaDeFramework(padre, m)
			if err != nil {
				return recursoEntabla{}, nil, fmt.Errorf("el padre %q: %w", padre, err)
			}
			padreId = id
		}
		return recursoEntabla{tipo: "style", clave: nombre, compleja: true, padre: padreId, items: items}, nil, nil
	}

	if tipo == "string-array" || tipo == "integer-array" {
		items, err := itemsDeArray(d, el.Name.Local, tipo == "integer-array")
		if err != nil {
			return recursoEntabla{}, nil, err
		}
		return recursoEntabla{tipo: "array", clave: nombre, compleja: true, items: items}, nil, nil
	}
	if tipo == "plurals" {
		items, err := itemsDePlural(d, el.Name.Local)
		if err != nil {
			return recursoEntabla{}, nil, err
		}
		return recursoEntabla{tipo: "plurals", clave: nombre, compleja: true, items: items}, nil, nil
	}
	texto, err := textoDeElemento(d, el.Name.Local)
	if err != nil {
		return recursoEntabla{}, nil, err
	}
	if tipo == "id" {
		// medido en la variante A del parrafo 29: el valor de un id es un booleano a cero
		return recursoEntabla{tipo: "id", clave: nombre, valor: valorEscribir{tipo: tipoBooleano}}, nil, nil
	}
	v, err := valorDeTexto(tipo, nombre, texto, m)
	if err != nil {
		return recursoEntabla{}, nil, err
	}
	// Un alias escalar del framework conserva un Res_value TYPE_REFERENCE:
	// su tipo declarado es el del destino, no el del campo de datos del AXML.
	if v.tipo == tipoReferencia {
		switch tipo {
		case "string", "color", "bool", "integer", "fraction":
			destino, _, _ := strings.Cut(strings.TrimPrefix(texto, "@android:"), "/")
			if tipo != destino || !m.publicos[v.datos] {
				return recursoEntabla{}, nil, fmt.Errorf("%s/%s: alias %q no apunta a un recurso público del mismo tipo", tipo, nombre, texto)
			}
			return recursoEntabla{tipo: tipo, clave: nombre, valor: v, texto: texto}, nil, nil
		}
	}
	// el fuente declara la forma del recurso, y esa forma se exige: un <color> que no casa como color
	// es un error del proyecto, no una cadena. Medidos en la variante A del parrafo 29: string sale
	// 0x03 con el texto en el pool global, color 0x1d con el ARGB, bool 0x12 y entero 0x10.
	switch tipo {
	case "string":
		v = valorEscribir{tipo: tipoCadena}
	case "color":
		if v.tipo != 0x1d {
			return recursoEntabla{}, nil, fmt.Errorf("%s/%s declara color y el texto %q no lo es", tipo, nombre, texto)
		}
	case "bool":
		if v.tipo != tipoBooleano {
			return recursoEntabla{}, nil, fmt.Errorf("%s/%s declara bool y el texto %q no es true ni false", tipo, nombre, texto)
		}
	case "integer":
		if v.tipo != tipoEnteroDec {
			return recursoEntabla{}, nil, fmt.Errorf("%s/%s declara %s y el texto %q no es un numero", tipo, nombre, tipo, texto)
		}
	case "fraction":
		v, err = fraccionDeTexto(texto)
		if err != nil {
			return recursoEntabla{}, nil, fmt.Errorf("%s/%s: %w", tipo, nombre, err)
		}
	default:
		return recursoEntabla{}, nil, fmt.Errorf("el tipo %q de %s/%s no esta medido por este enlazador", tipo, tipo, nombre)
	}
	return recursoEntabla{tipo: tipo, clave: nombre, valor: v, texto: texto}, nil, nil
}

// itemsDeArray: los `<item>` de un `string-array` o `integer-array`. Medido en el parrafo 95: el
// nombre de cada registro es 0x01000000 | (índice + 1), el padre 0 y la bandera 0x0001; el valor es
// una cadena (0x03) o un entero (0x10).
func itemsDeArray(d *xml.Decoder, nombre string, entero bool) ([]registroEscribir, error) {
	out := []registroEscribir{}
	indice := 0
	for {
		tok, err := d.Token()
		if err != nil {
			return nil, fmt.Errorf("el %s no se cierra: %w", nombre, err)
		}
		if fin, esFin := tok.(xml.EndElement); esFin && fin.Name.Local == nombre {
			return out, nil
		}
		item, esInicio := tok.(xml.StartElement)
		if !esInicio || item.Name.Local != "item" {
			continue
		}
		texto, err := textoDeElemento(d, "item")
		if err != nil {
			return nil, err
		}
		v := valorEscribir{tipo: tipoCadena, texto: texto}
		if entero {
			v, err = enteroDeTexto(texto)
			if err != nil {
				return nil, fmt.Errorf("el item %q de %s no es un entero", texto, nombre)
			}
		}
		indice++
		out = append(out, registroEscribir{nombre: 0x01000000 | uint32(indice), valor: v})
	}
}

// itemsDePlural: los `<item quantity="one|other|…">` de un `<plurals>`. Los nombres de los registros
// son los ids de cantidad medidos con aapt2 (parrafo 95): other 0x01000004, zero 0x01000005,
// one 0x01000006, two 0x01000007, few 0x01000008 y many 0x01000009.
func itemsDePlural(d *xml.Decoder, nombre string) ([]registroEscribir, error) {
	cantidades := map[string]uint32{
		"other": 0x01000004, "zero": 0x01000005, "one": 0x01000006,
		"two": 0x01000007, "few": 0x01000008, "many": 0x01000009,
	}
	vistos := map[string]bool{}
	out := []registroEscribir{}
	for {
		tok, err := d.Token()
		if err != nil {
			return nil, fmt.Errorf("el %s no se cierra: %w", nombre, err)
		}
		if fin, esFin := tok.(xml.EndElement); esFin && fin.Name.Local == nombre {
			// aapt2 conserva el orden del fuente en los registros de un plural (medido: one antes
			// que other, no ordenado por id)
			return out, nil
		}
		item, esInicio := tok.(xml.StartElement)
		if !esInicio || item.Name.Local != "item" {
			continue
		}
		cantidad := ""
		for _, a := range item.Attr {
			if a.Name.Local == "quantity" {
				cantidad = a.Value
			}
		}
		// aapt2 rechaza la cantidad repetida con error: duplicate quantity. Medido con dos
		// `quantity="one"`: rc 1, mientras aquí se emitían dos registros 0x01000006.
		if vistos[cantidad] {
			return nil, fmt.Errorf("la cantidad %q de %s está duplicada", cantidad, nombre)
		}
		vistos[cantidad] = true
		id, ok := cantidades[cantidad]
		if !ok {
			return nil, fmt.Errorf("la cantidad %q de %s no esta medida", cantidad, nombre)
		}
		texto, err := textoDeElemento(d, "item")
		if err != nil {
			return nil, err
		}
		out = append(out, registroEscribir{nombre: id, valor: valorEscribir{tipo: tipoCadena, texto: texto}})
	}
}

// itemsDeEstilo anda los <item name="android:X">valor</item> de un estilo y los deja ordenados por su
// id de atributo, que es como los emite aapt2 (parrafo 27).
func itemsDeEstilo(d *xml.Decoder, nombre string, m *marcoRecursos) ([]registroEscribir, error) {
	out := []registroEscribir{}
	for {
		tok, err := d.Token()
		if err != nil {
			return nil, fmt.Errorf("el %s no se cierra: %w", nombre, err)
		}
		if fin, esFin := tok.(xml.EndElement); esFin && fin.Name.Local == nombre {
			sort.SliceStable(out, func(a, b int) bool { return out[a].nombre < out[b].nombre })
			return out, nil
		}
		item, esInicio := tok.(xml.StartElement)
		if !esInicio || item.Name.Local != "item" {
			continue
		}
		atributo := ""
		for _, a := range item.Attr {
			if a.Name.Local == "name" {
				atributo = a.Value
			}
		}
		sinPrefijo, ok := sinPrefijoAndroid(atributo)
		if !ok {
			return nil, fmt.Errorf("el item %q no es android: y aqui solo se midio ese prefijo", atributo)
		}
		id, err := m.idDeAtributo(sinPrefijo)
		if err != nil {
			return nil, err
		}
		texto, err := textoDeElemento(d, "item")
		if err != nil {
			return nil, err
		}
		v, err := valorDeTexto(sinPrefijo, sinPrefijo, texto, m)
		if err != nil {
			return nil, err
		}
		out = append(out, registroEscribir{nombre: id, valor: v})
	}
}

// sinPrefijoAndroid: los items de un estilo se escriben `android:windowBackground`; cualquier otro
// prefijo no esta medido.
func sinPrefijoAndroid(nombre string) (string, bool) {
	if !strings.HasPrefix(nombre, "android:") {
		return "", false
	}
	return strings.TrimPrefix(nombre, "android:"), true
}

// textoDeElemento consume un elemento hoja y devuelve su texto.
func textoDeElemento(d *xml.Decoder, nombre string) (string, error) {
	sb := strings.Builder{}
	for {
		tok, err := d.Token()
		if err != nil {
			return "", fmt.Errorf("%s sin cierre: %w", nombre, err)
		}
		switch v := tok.(type) {
		case xml.CharData:
			sb.Write([]byte(v))
		case xml.EndElement:
			return sb.String(), nil
		case xml.StartElement:
			return "", fmt.Errorf("%s lleva un hijo %q, y eso no esta medido", nombre, v.Name.Local)
		}
	}
}

const (
	// tipoDimenCompleja es TYPE_DIMENSION (0x05): un valor complejo de Res_value. Medido con
	// `aapt2 dump resources` sobre los items `android:minWidth` de un estilo: el Res_value es
	// `08 00 00 05 01 c8 00 00` para 200dp (mantisa 200, radix 0, unidad dp).
	tipoDimenCompleja byte = 0x05
	// formatoDimension es el bit de `android:format="dimension"` en la máscara del atributo del
	// framework (§106): el mismo 0x40 que formatoDeAttr pone y que aapt2 guarda en el primer
	// registro del valor complejo del attr.
	formatoDimension uint32 = 0x40
)

// escalasDeDimension convierte la mantisa compleja en valor: radix 0 multiplicado por 1, y los
// radix 1, 2 y 3 por 1/128, 1/32768 y 1/8388608. Medido con aapt2 sobre 256.5dp (radix 1),
// 200.5dp (radix 2), 0.25dp (radix 3) y los enteros 200dp/120dp (radix 0).
var escalasDeDimension = [...]float32{1, 1.0 / 128, 1.0 / 32768, 1.0 / 8388608}

// dimensionDeAtributo responde para cualquier atributo del framework cuya máscara de formato
// tenga el bit de dimension, y solo cuando el texto se valida como dimensión. La decisión sale del
// formato del attr (§106) y no de una lista de ids: `aapt2 dump resources` sobre android-34 da
// `minWidth`/`minHeight`/`padding`/`textSize` con `type=dimension` y `layout_width`/
// `layout_height` con `type=dimension|enum`, y `aapt2 dump xmltree` escribe los seis como
// `200.000000dp` (§436). Devuelve false en cualquier otro caso para que la decisión habitual
// (enum, booleano, color, entero, cadena) siga siendo la misma que antes.
func dimensionDeAtributo(atributo, texto string, m *marcoRecursos) (valorEscribir, bool) {
	if m == nil || m.formatos[atributo]&formatoDimension == 0 {
		return valorEscribir{}, false
	}
	v, err := dimensionDeTexto(texto)
	if err != nil {
		return valorEscribir{}, false
	}
	return v, true
}

// dimensionDeTexto escribe el Res_value complejo que aapt2 da a `200dp`, `14sp`, `8px`, `3pt`,
// `4in` y `5mm`: la mantisa en los 24 bits altos, el radix en los dos bits siguientes y la unidad
// en el nibble bajo. Los enteros usan radix 0; los decimales eligen el radix por su magnitud,
// como en los valores medidos (0.25dp -> 0x20000031, 200.5dp -> 0x64400021).
func dimensionDeTexto(texto string) (valorEscribir, error) {
	s := strings.TrimSpace(texto)
	i := len(s)
	for i > 0 && s[i-1] >= 'a' && s[i-1] <= 'z' {
		i--
	}
	if i == 0 || i == len(s) {
		return valorEscribir{}, fmt.Errorf("%q no es una dimensión", texto)
	}
	unidades := map[string]uint32{"px": 0, "dp": 1, "dip": 1, "sp": 2, "pt": 3, "in": 4, "mm": 5}
	unidad, ok := unidades[s[i:]]
	if !ok {
		return valorEscribir{}, fmt.Errorf("%q no es una dimensión: la unidad %q no está medida", texto, s[i:])
	}
	f, err := strconv.ParseFloat(s[:i], 32)
	if err != nil {
		return valorEscribir{}, fmt.Errorf("%q no es una dimensión: %w", texto, err)
	}
	magnitud := float32(f)
	if magnitud < 0 {
		magnitud = -magnitud
	}
	radix := 0
	mantisa := magnitud
	if magnitud != float32(math.Trunc(float64(magnitud))) {
		switch {
		case magnitud < 1:
			radix = 3
		case magnitud < 256:
			radix = 2
		case magnitud < 65536:
			radix = 1
		}
		mantisa = magnitud / escalasDeDimension[radix]
	}
	n := int64(math.Round(float64(mantisa)))
	if f < 0 {
		n = -n
	}
	datos := (uint32(n)&0xffffff)<<8 | uint32(radix)<<4 | unidad
	return valorEscribir{tipo: tipoDimenCompleja, datos: datos}, nil
}

// valorDeTexto decide el Res_value de un texto con las reglas medidas: primero los enum o flags del
// atributo del framework (con SU tipo de dato, parrafo 34), luego booleano, color, entero y por ultimo
// cadena. Las referencias `@…` las resuelve referenciaDe, que es otra funcion porque una referencia al
// propio paquete no se puede resolver hasta tener la tabla numerada.
func valorDeTexto(atributo, clave, texto string, m *marcoRecursos) (valorEscribir, error) {
	if strings.HasPrefix(texto, "@android:") {
		id, err := referenciaDeFramework(texto, m)
		if err != nil {
			return valorEscribir{}, err
		}
		return valorEscribir{tipo: tipoReferencia, datos: id}, nil
	}
	if strings.HasPrefix(texto, "@") {
		return valorEscribir{}, fmt.Errorf("la referencia %q de %s/%s apunta al paquete propio: se resuelve con la tabla numerada", texto, atributo, clave)
	}
	if v, ok := dimensionDeAtributo(atributo, texto, m); ok {
		return v, nil
	}
	for nombre, v := range m.valoresDeAtributo(atributo) {
		if nombre == texto {
			return v, nil
		}
	}
	switch texto {
	case "true":
		return valorEscribir{tipo: tipoBooleano, datos: 0xffffffff}, nil
	case "false":
		return valorEscribir{tipo: tipoBooleano, datos: 0}, nil
	}
	if v, err := colorDeTexto(texto); err == nil {
		return v, nil
	}
	if v, err := enteroDeTexto(texto); err == nil {
		return v, nil
	}
	return valorEscribir{tipo: tipoCadena, datos: 0}, nil
}

// enteroDeTexto: un numero sale entero decimal (0x10) con los negativos tal cuales, que es como el
// manifiesto y los layouts del parrafo 30 escriben versionCode, -1 y -2.
func enteroDeTexto(texto string) (valorEscribir, error) {
	n, err := strconv.ParseInt(texto, 10, 64)
	if err != nil {
		return valorEscribir{}, fmt.Errorf("no es entero")
	}
	return valorEscribir{tipo: tipoEnteroDec, datos: uint32(int32(n))}, nil
}

// fraccionDeTexto: `50%` y `50%p` salen tipo fracción 0x06. Medido en el parrafo 105: 0.25/0.5/0.75
// usan radix 3 (`0x20000030`/`0x40000030`/`0x60000030`), 1.0 es `0x100`, 1.5 es `0xC00020` y el
// bit bajo distingue `%p` (`0x31`). La cuenta se hace en float32, como aapt2: 10% da `0x0CCCCD30`.
// Las negativas también se aceptan: la mantisa va como complemento a dos de 24 bits (aapt2 da
// `0xf9999a30` a `-5%`, `0xffffff00` a `-100%` y `0xff400020` a `-150%`).
func fraccionDeTexto(texto string) (valorEscribir, error) {
	s := strings.TrimSpace(texto)
	porcentaje := false
	if strings.HasSuffix(s, "%p") {
		porcentaje, s = true, strings.TrimSuffix(s, "%p")
	} else if strings.HasSuffix(s, "%") {
		s = strings.TrimSuffix(s, "%")
	} else {
		return valorEscribir{}, fmt.Errorf("%q no es una fracción (falta %%)", texto)
	}
	f, err := strconv.ParseFloat(s, 32)
	if err != nil {
		return valorEscribir{}, fmt.Errorf("%q no es una fracción", texto)
	}
	v := float32(f) / 100
	magnitud := v
	if magnitud < 0 {
		magnitud = -magnitud
	}
	var datos uint32
	switch {
	case magnitud == 0:
		datos = 0
	case float64(magnitud) == math.Trunc(float64(magnitud)):
		// aapt2 guarda los enteros con radix 0: 100% es 0x100, 200% es 0x200 y -100% su
		// complemento a dos de 24 bits, 0xffffff00. Medido en el arsc de build-tools 35.0.1.
		datos = uint32(int32(v)) << 8
	case magnitud < 1:
		// aapt2 redondea hacia arriba el valor de 24 bits: 10% da 0x0CCCCD30, no 0x0CCCCC30
		datos = uint32(math.Ceil(float64(v*float32(8388608.0))))<<8 | 0x30
	default:
		datos = uint32(math.Ceil(float64(v*float32(8388608.0)))) | 0x20
	}
	if porcentaje {
		datos |= 1
	}
	return valorEscribir{tipo: 0x06, datos: datos}, nil
}

// colorDeTexto: #RGB, #RRGGBB y #AARRGGBB salen como ARGB8 (0x1d), el tipo que llevo statusBarColor
// "#FFFFFF" a ffffffff en el fichero fijado.
func colorDeTexto(texto string) (valorEscribir, error) {
	if !strings.HasPrefix(texto, "#") {
		return valorEscribir{}, fmt.Errorf("no es color")
	}
	dig := texto[1:]
	switch len(dig) {
	case 3:
		// El #RGB corto se expande a seis dígitos y, como el #RRGGBB, lleva el alfa opaco
		// delante: aapt2 da #ff333333 para #333, no #00333333 (medido con `aapt2 dump
		// resources` sobre las entradas 0x01010098 y 0x010100d4 del tema de ApkShare).
		dig = "ff" + string([]byte{dig[0], dig[0], dig[1], dig[1], dig[2], dig[2]})
	case 6:
		dig = "ff" + dig
	case 8:
	default:
		return valorEscribir{}, fmt.Errorf("no es color")
	}
	n, err := strconv.ParseUint(dig, 16, 32)
	if err != nil {
		return valorEscribir{}, fmt.Errorf("no es color")
	}
	return valorEscribir{tipo: 0x1d, datos: uint32(n)}, nil
}

// referenciaDeFramework resuelve `@android:style/TextAppearance.Large` contra la tabla del SDK. Es lo
// que hace falta para el padre de un estilo y para un valor que apunta a un recurso del framework.
func referenciaDeFramework(texto string, m *marcoRecursos) (uint32, error) {
	cuerpo := strings.TrimPrefix(texto, "@")
	i := strings.Index(cuerpo, ":")
	if i < 0 {
		return 0, fmt.Errorf("%q apunta al paquete propio, y eso se resuelve con la tabla numerada", texto)
	}
	prefijo, resto := cuerpo[:i], cuerpo[i+1:]
	if prefijo != "android" {
		return 0, fmt.Errorf("el prefijo %q no esta medido: solo se resuelve android:", prefijo)
	}
	slash := strings.Index(resto, "/")
	if slash < 0 {
		return 0, fmt.Errorf("%q no es de forma @android:tipo/nombre", texto)
	}
	return m.idDe(resto[:slash], resto[slash+1:])
}
