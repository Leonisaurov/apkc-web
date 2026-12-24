package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	hashTemas29    = "92d44ea1799e5a31f2e019d59ffd3a15a654a15c40a94b1062b0cdb9ae65eafb"
	hashMaterial29 = "765dba50b1c5ce317443df63590acaf32856c26ccd83a28f10b71f04f1337c05"
	maxXMLTemas    = 256 * 1024
)

var dimensionEntera = regexp.MustCompile(`^([0-9]{1,5})(dp|dip|sp)$`)

var nombreTema = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.]*$`)

type temaARSC struct {
	padre uint32
	items []registroARSC
}

type declaracionTema struct {
	Nombre string  `xml:"name,attr"`
	Padre  *string `xml:"parent,attr"`
	Hijos  []struct {
		XMLName xml.Name
		Nombre  string `xml:"name,attr"`
		Texto   string `xml:",chardata"`
		Cuerpo  string `xml:",innerxml"`
	} `xml:",any"`
}

func temasAOSP29(ruta string, api int, recursos []recurso) (map[uint32]temaARSC, error) {
	return estilosAOSP29(ruta, api, recursos, nil, false)
}

func estilosAOSP29(ruta string, api int, recursos []recurso, attrs map[string]*defAtributo, material bool) (map[uint32]temaARSC, error) {
	if api != 29 {
		return nil, fmt.Errorf("la proyección de temas se verificó solo para API 29")
	}
	f, err := os.Open(ruta)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxXMLTemas+1))
	if err != nil {
		return nil, err
	}
	hash, nombre := hashTemas29, "styles.xml"
	if material {
		hash, nombre = hashMaterial29, "themes_material.xml"
	}
	if len(b) > maxXMLTemas || fmt.Sprintf("%x", sha256.Sum256(b)) != hash {
		return nil, fmt.Errorf("%s no coincide con la fuente AOSP fijada", nombre)
	}
	return interpretaTemasConAttrs(b, recursos, attrs)
}

func interpretaTemas(b []byte, recursos []recurso) (map[uint32]temaARSC, error) {
	return interpretaTemasConAttrs(b, recursos, nil)
}

func interpretaTemasConAttrs(b []byte, recursos []recurso, attrs map[string]*defAtributo) (map[uint32]temaARSC, error) {
	if len(b) > maxXMLTemas {
		return nil, fmt.Errorf("styles.xml demasiado grande")
	}
	ids := make(map[string]uint32)
	for _, r := range recursos {
		if r.id>>24 == 1 {
			ids[r.tipo+"/"+r.nombre] = r.id
		}
	}
	result := map[uint32]temaARSC{}
	seen := map[uint32]bool{}
	d := xml.NewDecoder(bytes.NewReader(b))
	nivel := 0
	raiz := false
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch v := tok.(type) {
		case xml.Directive:
			return nil, fmt.Errorf("directiva XML no permitida")
		case xml.StartElement:
			if nivel == 0 {
				if raiz || v.Name != (xml.Name{Local: "resources"}) {
					return nil, fmt.Errorf("raíz resources inválida")
				}
				raiz = true
				nivel++
				continue
			}
			if nivel != 1 || v.Name != (xml.Name{Local: "style"}) {
				if err := d.Skip(); err != nil {
					return nil, err
				}
				continue
			}
			var s declaracionTema
			if err := d.DecodeElement(&s, &v); err != nil {
				return nil, err
			}
			id := ids["style/"+s.Nombre]
			if id == 0 || !nombreTema.MatchString(s.Nombre) {
				continue
			}
			if seen[id] {
				return nil, fmt.Errorf("estilo público repetido: %s", s.Nombre)
			}
			seen[id] = true
			padre := ""
			if s.Padre != nil {
				padre = strings.TrimPrefix(*s.Padre, "@style/")
			} else if i := strings.LastIndexByte(s.Nombre, '.'); i >= 0 {
				padre = s.Nombre[:i]
			}
			t := temaARSC{padre: ids["style/"+padre]}
			if padre != "" && (!nombreTema.MatchString(padre) || t.padre == 0) {
				continue
			}
			cubre := true
			claves := map[uint32]bool{}
			for _, x := range s.Hijos {
				k := ids["attr/"+x.Nombre]
				val, ok := valorTema(strings.TrimSpace(x.Texto), ids, attrs[x.Nombre])
				if x.XMLName != (xml.Name{Local: "item"}) || k == 0 || claves[k] ||
					strings.Contains(x.Cuerpo, "<") || !ok {
					cubre = false
					break
				}
				claves[k] = true
				t.items = append(t.items, registroARSC{nombre: k, valor: val})
			}
			if cubre {
				sort.Slice(t.items, func(i, j int) bool { return t.items[i].nombre < t.items[j].nombre })
				result[id] = t
			}
		case xml.EndElement:
			nivel--
		}
	}
	if !raiz || nivel != 0 {
		return nil, fmt.Errorf("falta una raíz resources completa")
	}
	// Solo proyecta cadenas completas en este fichero. No deja un padre colgante.
	for id := range result {
		visitados := map[uint32]bool{}
		var actual = id
		for actual != 0 {
			t, hay := result[actual]
			if !hay {
				delete(result, id)
				break
			}
			if visitados[actual] {
				return nil, fmt.Errorf("herencia circular de estilos")
			}
			visitados[actual] = true
			actual = t.padre
		}
	}
	return result, nil
}

func valorTema(s string, ids map[string]uint32, def *defAtributo) (valorARSC, bool) {
	switch s {
	case "true":
		return valorARSC{tipo: 0x12, datos: 0xffffffff}, true
	case "false":
		return valorARSC{tipo: 0x12}, true
	}
	if strings.HasPrefix(s, "@") {
		if id := ids[s[1:]]; id != 0 {
			return valorARSC{tipo: 1, datos: id}, true
		}
	}
	if strings.HasPrefix(s, "?") {
		n := strings.TrimPrefix(s[1:], "attr/")
		if id := ids["attr/"+n]; id != 0 {
			return valorARSC{tipo: 2, datos: id}, true
		}
	}
	if def != nil && def.formato&0x40 != 0 {
		if partes := dimensionEntera.FindStringSubmatch(s); partes != nil {
			n, err := strconv.ParseUint(partes[1], 10, 16)
			if err == nil && n <= 32767 {
				unidad := uint32(1) // dp
				if partes[2] == "sp" {
					unidad = 2
				}
				return valorARSC{tipo: 5, datos: uint32(n)<<8 | unidad}, true
			}
		}
	}
	if def != nil && def.formato&0x30000 == 0x20000 && def.flags {
		v := uint32(0)
		for _, nombre := range strings.Split(s, "|") {
			n, ok := def.items[strings.TrimSpace(nombre)]
			if !ok || n < 0 || uint64(n) > uint64(^uint32(0)) {
				return valorARSC{}, false
			}
			v |= uint32(n)
		}
		return valorARSC{tipo: 0x11, datos: v}, true
	}
	return valorARSC{}, false
}
