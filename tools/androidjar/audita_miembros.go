package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

type lectorClase struct {
	r   *bytes.Reader
	err error
}

func (l *lectorClase) n(bytes int) uint32 {
	var v uint32
	for i := 0; i < bytes; i++ {
		b, err := l.r.ReadByte()
		if err != nil {
			l.err = err
			return 0
		}
		v = (v << 8) | uint32(b)
	}
	return v
}

func (l *lectorClase) salta(n uint32) {
	if l.err == nil {
		if uint64(n) > uint64(l.r.Len()) {
			l.err = io.ErrUnexpectedEOF
		} else {
			_, l.err = l.r.Seek(int64(n), io.SeekCurrent)
		}
	}
}

func miembrosClase(b []byte) (map[string]bool, error) {
	l := lectorClase{r: bytes.NewReader(b)}
	if l.n(4) != 0xcafebabe {
		return nil, fmt.Errorf("no es una clase JVM")
	}
	l.salta(4)
	cp := make([]string, l.n(2))
	for i := 1; i < len(cp) && l.err == nil; i++ {
		switch tag := l.n(1); tag {
		case 1:
			n := int(l.n(2))
			data := make([]byte, n)
			if l.err == nil {
				_, l.err = io.ReadFull(l.r, data)
			}
			cp[i] = string(data)
		case 3, 4, 9, 10, 11, 12, 17, 18:
			l.salta(4)
		case 5, 6:
			l.salta(8)
			i++
		case 7, 8, 16, 19, 20:
			l.salta(2)
		case 15:
			l.salta(3)
		default:
			return nil, fmt.Errorf("entrada constante JVM desconocida: %d", tag)
		}
	}
	l.salta(6)
	l.salta(2 * l.n(2))
	miembros := map[string]bool{}
	for _, tipo := range []string{"f", "m"} {
		for count := l.n(2); count > 0 && l.err == nil; count-- {
			acc, nombre, desc := l.n(2), l.n(2), l.n(2)
			if nombre >= uint32(len(cp)) || desc >= uint32(len(cp)) {
				return nil, fmt.Errorf("referencia inválida en miembro")
			}
			if acc&5 != 0 {
				miembros[tipo+" "+cp[nombre]+" "+cp[desc]] = true
			}
			for attrs := l.n(2); attrs > 0 && l.err == nil; attrs-- {
				l.salta(2)
				l.salta(l.n(4))
			}
		}
	}
	return miembros, l.err
}

type cuentaAPI struct {
	ClasesOraculo             int `json:"clases_oraculo"`
	ClasesJAR                 int `json:"clases_jar"`
	ClasesIguales             int `json:"clases_iguales"`
	ClasesFaltantes           int `json:"clases_faltantes"`
	ClasesSoloJAR             int `json:"clases_solo_jar"`
	MiembrosOraculo           int `json:"miembros_oraculo"`
	MiembrosJAR               int `json:"miembros_jar"`
	MiembrosIguales           int `json:"miembros_iguales"`
	MiembrosFaltantesConClase int `json:"miembros_faltantes_con_clase"`
	MiembrosFaltantesPorClase int `json:"miembros_faltantes_por_clase"`
	MiembrosSoloJAR           int `json:"miembros_solo_jar"`
}

type coberturaFirmas struct {
	Total       cuentaAPI             `json:"total"`
	Paquetes    map[string]*cuentaAPI `json:"por_paquete"`
	Detalle     *huecosFirmas         `json:"detalle,omitempty"`
	Comparacion *cambioFirmas         `json:"comparacion,omitempty"`
}

type huecosFirmas struct {
	Clases   []string         `json:"clases_faltantes"`
	Miembros []miembroAusente `json:"miembros_faltantes_con_clase"`
}

type miembroAusente struct {
	Clase string `json:"clase"`
	Firma string `json:"firma"`
}

func (r *coberturaFirmas) paquete(nombre string) *cuentaAPI {
	k := ""
	if i := strings.LastIndexByte(nombre, '/'); i >= 0 {
		k = strings.ReplaceAll(nombre[:i], "/", ".")
	}
	if r.Paquetes[k] == nil {
		r.Paquetes[k] = &cuentaAPI{}
	}
	return r.Paquetes[k]
}

func leeFirmasOracle(oracle string) (map[string]map[string]bool, error) {
	f, err := os.Open(oracle)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	a, err := leeAPI(f)
	if err != nil {
		return nil, err
	}
	if len(a.clases) == 0 {
		return nil, fmt.Errorf("el oráculo no declara ninguna clase")
	}
	esperadas := map[string]map[string]bool{}
	for _, c := range a.clases {
		m := map[string]bool{}
		for _, f := range c.campos {
			if f.access&5 != 0 {
				m["f "+f.nombre+" "+f.desc] = true
			}
		}
		for _, f := range c.metodos {
			if f.access&5 != 0 {
				m["m "+f.nombre+" "+f.desc] = true
			}
		}
		esperadas[c.interno] = m
	}
	return esperadas, nil
}

func leeFirmasJAR(jar string) (map[string]map[string]bool, error) {
	z, err := zip.OpenReader(jar)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	clases := map[string]map[string]bool{}
	for _, entrada := range z.File {
		if !strings.HasSuffix(entrada.Name, ".class") {
			continue
		}
		nombre := strings.TrimSuffix(entrada.Name, ".class")
		if _, existe := clases[nombre]; existe {
			return nil, fmt.Errorf("clase repetida en el JAR: %s", nombre)
		}
		rd, err := entrada.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(rd)
		rd.Close()
		if err != nil {
			return nil, err
		}
		m, err := miembrosClase(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entrada.Name, err)
		}
		clases[nombre] = m
	}
	if len(clases) == 0 {
		return nil, fmt.Errorf("el JAR no contiene clases")
	}
	return clases, nil
}

func cotejaFirmas(esperadas, clases map[string]map[string]bool) coberturaFirmas {
	return cotejaFirmasDetalle(esperadas, clases, false)
}

func cotejaFirmasDetalle(esperadas, clases map[string]map[string]bool, detalle bool) coberturaFirmas {
	r := coberturaFirmas{Paquetes: map[string]*cuentaAPI{}}
	if detalle {
		r.Detalle = &huecosFirmas{Clases: []string{}, Miembros: []miembroAusente{}}
	}
	for nombre, miembros := range esperadas {
		compilados, existe := clases[nombre]
		if detalle {
			if !existe {
				r.Detalle.Clases = append(r.Detalle.Clases, nombre)
			} else {
				for k := range miembros {
					if !compilados[k] {
						r.Detalle.Miembros = append(r.Detalle.Miembros, miembroAusente{Clase: nombre, Firma: k})
					}
				}
			}
		}
		for _, n := range []*cuentaAPI{&r.Total, r.paquete(nombre)} {
			n.ClasesOraculo++
			n.MiembrosOraculo += len(miembros)
			if !existe {
				n.ClasesFaltantes++
				n.MiembrosFaltantesPorClase += len(miembros)
				continue
			}
			n.ClasesIguales++
			for k := range miembros {
				if compilados[k] {
					n.MiembrosIguales++
				} else {
					n.MiembrosFaltantesConClase++
				}
			}
		}
	}
	for nombre, miembros := range clases {
		want, existe := esperadas[nombre]
		for _, n := range []*cuentaAPI{&r.Total, r.paquete(nombre)} {
			n.ClasesJAR++
			n.MiembrosJAR += len(miembros)
			if !existe {
				n.ClasesSoloJAR++
			}
			for k := range miembros {
				if !want[k] {
					n.MiembrosSoloJAR++
				}
			}
		}
	}
	if detalle {
		ordenaFirmas(r.Detalle.Clases, r.Detalle.Miembros)
	}
	return r
}

func ordenaFirmas(clases []string, miembros []miembroAusente) {
	sort.Strings(clases)
	sort.Slice(miembros, func(i, j int) bool {
		a, b := miembros[i], miembros[j]
		if a.Clase != b.Clase {
			return a.Clase < b.Clase
		}
		return a.Firma < b.Firma
	})
}

type conjuntoFirmas struct {
	Clases   []string         `json:"clases"`
	Miembros []miembroAusente `json:"miembros"`
}

type cambioFirmas struct {
	Perdidas    conjuntoFirmas `json:"perdidas"`
	Recuperadas conjuntoFirmas `json:"recuperadas"`
}

func comparaCobertura(esperadas, anterior, actual map[string]map[string]bool) cambioFirmas {
	vacio := func() conjuntoFirmas {
		return conjuntoFirmas{Clases: []string{}, Miembros: []miembroAusente{}}
	}
	d := cambioFirmas{Perdidas: vacio(), Recuperadas: vacio()}
	for clase, firmas := range esperadas {
		antes, tenia := anterior[clase]
		despues, tiene := actual[clase]
		switch {
		case tenia && !tiene:
			d.Perdidas.Clases = append(d.Perdidas.Clases, clase)
		case !tenia && tiene:
			d.Recuperadas.Clases = append(d.Recuperadas.Clases, clase)
		}
		for firma := range firmas {
			switch {
			case antes[firma] && !despues[firma]:
				d.Perdidas.Miembros = append(d.Perdidas.Miembros, miembroAusente{Clase: clase, Firma: firma})
			case !antes[firma] && despues[firma]:
				d.Recuperadas.Miembros = append(d.Recuperadas.Miembros, miembroAusente{Clase: clase, Firma: firma})
			}
		}
	}
	ordenaFirmas(d.Perdidas.Clases, d.Perdidas.Miembros)
	ordenaFirmas(d.Recuperadas.Clases, d.Recuperadas.Miembros)
	return d
}

func auditaMiembros(oracle, jar, baseline string, informeJSON, detalle, exigir bool) error {
	esperadas, err := leeFirmasOracle(oracle)
	if err != nil {
		return err
	}
	clases, err := leeFirmasJAR(jar)
	if err != nil {
		return err
	}
	r := cotejaFirmasDetalle(esperadas, clases, detalle)
	n := r.Total
	var perdida bool
	if baseline != "" {
		anterior, err := leeFirmasJAR(baseline)
		if err != nil {
			return fmt.Errorf("JAR de referencia: %w", err)
		}
		d := comparaCobertura(esperadas, anterior, clases)
		r.Comparacion = &d
		perdida = len(d.Perdidas.Clases)+len(d.Perdidas.Miembros) != 0
	}
	if informeJSON {
		if err := json.NewEncoder(os.Stdout).Encode(r); err != nil {
			return err
		}
	} else {
		fmt.Printf("Clases presentes en ambos: %d / %d del oráculo\n", n.ClasesIguales, n.ClasesOraculo)
		fmt.Printf("Miembros declarados presentes: %d; ausentes con clase: %d; ausentes por clase: %d\n",
			n.MiembrosIguales, n.MiembrosFaltantesConClase, n.MiembrosFaltantesPorClase)
		fmt.Println("Solo nombres y descriptores JVM; no valida herencia, flags, genéricos ni recursos.")
	}
	if perdida {
		return fmt.Errorf("regresión de firmas frente al JAR de referencia")
	}
	if exigir && (n.ClasesFaltantes != 0 || n.MiembrosFaltantesConClase != 0) {
		return fmt.Errorf("inventario incompleto: %d clases y %d miembros en clases presentes faltan", n.ClasesFaltantes, n.MiembrosFaltantesConClase)
	}
	return nil
}
