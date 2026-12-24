// Package signaturemeta extracts candidate JVMS Signatures from Metalava
// signature-format source. It never edits a classfile or SDK, and does not
// invent a resolution for unknown names. Consumers must still match the
// erased class hierarchy and member descriptors of the target SDK.
package signaturemeta

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
)

type Input struct {
	Name   string
	Reader io.Reader
}
type Source struct {
	File string `json:"file"`
	Line int    `json:"line"`
}
type Class struct {
	Name       string   `json:"name"`
	Super      string   `json:"super"`
	Interfaces []string `json:"interfaces"`
	Signature  string   `json:"signature"`
	References []string `json:"references"`
	Enclosing  []string `json:"enclosing"`
	Source     Source   `json:"source"`
}
type Method struct {
	Owner          string   `json:"owner"`
	Name           string   `json:"name"`
	Descriptor     string   `json:"descriptor"`
	Signature      string   `json:"signature"`
	References     []string `json:"references"`
	OwnerSignature string   `json:"ownerSignature"`
	Enclosing      []string `json:"enclosing"`
	Source         Source   `json:"source"`
}
type Issue struct {
	Owner  string `json:"owner"`
	Source Source `json:"source"`
	Reason string `json:"reason"`
}
type Result struct {
	Classes         []Class  `json:"classes"`
	Methods         []Method `json:"methods"`
	Issues          []Issue  `json:"issues"`
	DeclaredClasses int      `json:"declaredClasses"`
	DeclaredMethods int      `json:"declaredMethods"`
}

type segment struct {
	name string
	args []*typ
}
type typ struct {
	seg     []segment
	dim     int
	varargs bool
	wild    byte
	bound   *typ
}
type formal struct {
	name   string
	bounds []*typ
}
type decl struct {
	canon, pkg, binary, kind string
	stationary               bool
	formals                  []formal
	parents                  []*typ
	interfaces               []*typ
	members                  []member
	source                   Source
	bad                      bool
}
type member struct {
	text   string
	source Source
}

type parser struct {
	ts    []string
	i     int
	depth int
}

func (p *parser) peek() string {
	if p.i < len(p.ts) {
		return p.ts[p.i]
	}
	return ""
}
func (p *parser) take(v string) bool {
	if p.peek() == v {
		p.i++
		return true
	}
	return false
}
func (p *parser) need(v string) error {
	if !p.take(v) {
		return fmt.Errorf("expected %q, found %q", v, p.peek())
	}
	return nil
}
func (p *parser) ident() (string, error) {
	s := p.peek()
	if !ident(s) {
		return "", fmt.Errorf("expected identifier, found %q", s)
	}
	p.i++
	return s, nil
}
func ident(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || c == '$' || i > 0 && c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}
func lex(s string) ([]string, error) {
	var out []string
	for i := 0; i < len(s); {
		c := s[i]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			i++
			continue
		}
		if strings.HasPrefix(s[i:], "//") {
			break
		}
		if c == '@' {
			// Annotation arguments may themselves contain annotations, arrays,
			// parentheses and quoted strings. Skip the balanced payload, not
			// just text up to its first closing parenthesis.
			j := i + 1
			for j < len(s) && ((s[j] >= 'a' && s[j] <= 'z') || (s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= '0' && s[j] <= '9') || strings.ContainsRune("_$.", rune(s[j]))) {
				j++
			}
			if j == i+1 {
				return nil, fmt.Errorf("annotation without name")
			}
			if s[i+1:j] == "interface" {
				out = append(out, "@interface")
				i = j
				continue
			}
			for j < len(s) && (s[j] == ' ' || s[j] == '\t') {
				j++
			}
			if j < len(s) && s[j] == '(' {
				d := 0
				quote := byte(0)
				closed := false
				for ; j < len(s); j++ {
					ch := s[j]
					if quote != 0 {
						if ch == '\\' {
							j++
						} else if ch == quote {
							quote = 0
						}
						continue
					}
					if ch == '"' || ch == '\'' {
						quote = ch
						continue
					}
					if ch == '(' {
						d++
					}
					if ch == ')' {
						d--
						if d == 0 {
							j++
							closed = true
							break
						}
					}
				}
				if !closed {
					return nil, fmt.Errorf("unterminated annotation")
				}
			}
			i = j
			continue
		}
		if strings.HasPrefix(s[i:], "...") {
			out = append(out, "...")
			i += 3
			continue
		}
		if strings.ContainsRune(".<>,?[]&(){};=", rune(c)) {
			out = append(out, string(c))
			i++
			continue
		}
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c == '$' {
			j := i + 1
			for j < len(s) && ((s[j] >= 'a' && s[j] <= 'z') || (s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= '0' && s[j] <= '9') || s[j] == '_' || s[j] == '$' || s[j] == '-') {
				j++
			}
			out = append(out, s[i:j])
			i = j
			continue
		}
		// Annotation default values are outside a method signature. Leave a
		// sentinel rather than interpreting literals as types.
		if c == '"' || c == '\'' || (c >= '0' && c <= '9') || c == '-' {
			out = append(out, "<literal>")
			break
		}
		return nil, fmt.Errorf("unsupported token %q", c)
	}
	return out, nil
}
func (p *parser) path() (string, error) {
	s, e := p.ident()
	if e != nil {
		return "", e
	}
	for p.take(".") {
		n, e := p.ident()
		if e != nil {
			return "", e
		}
		s += "." + n
	}
	return s, nil
}
func (p *parser) ty(wild bool) (*typ, error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > 128 {
		return nil, fmt.Errorf("type nesting limit")
	}
	t := &typ{}
	if p.take("?") {
		if !wild {
			return nil, fmt.Errorf("wildcard outside a type argument")
		}
		t.wild = '*'
		if p.take("extends") {
			t.wild = '+'
		} else if p.take("super") {
			t.wild = '-'
		}
		if t.wild != '*' {
			b, e := p.ty(false)
			if e != nil {
				return nil, e
			}
			t.bound = b
		}
		return t, nil
	}
	for {
		n, e := p.ident()
		if e != nil {
			return nil, e
		}
		x := segment{name: n}
		if p.take("<") {
			for {
				a, e := p.ty(true)
				if e != nil {
					return nil, e
				}
				x.args = append(x.args, a)
				if p.take(">") {
					break
				}
				if e := p.need(","); e != nil {
					return nil, e
				}
			}
		}
		t.seg = append(t.seg, x)
		if !p.take(".") {
			break
		}
	}
	for p.take("[") {
		if e := p.need("]"); e != nil {
			return nil, e
		}
		t.dim++
	}
	if p.take("...") {
		t.dim++
		t.varargs = true
	}
	return t, nil
}
func (p *parser) forms() ([]formal, error) {
	if !p.take("<") {
		return nil, nil
	}
	var f []formal
	seen := map[string]bool{}
	for {
		n, e := p.ident()
		if e != nil {
			return nil, e
		}
		if seen[n] {
			return nil, fmt.Errorf("duplicate type parameter %s", n)
		}
		seen[n] = true
		x := formal{name: n}
		if p.take("extends") {
			for {
				t, e := p.ty(false)
				if e != nil {
					return nil, e
				}
				x.bounds = append(x.bounds, t)
				if !p.take("&") {
					break
				}
			}
		}
		f = append(f, x)
		if p.take(">") {
			return f, nil
		}
		if e := p.need(","); e != nil {
			return nil, e
		}
	}
}
func modifier(s string) bool {
	switch s {
	case "public", "protected", "private", "static", "final", "abstract", "native", "synchronized", "strictfp", "default", "transient", "volatile", "sealed", "non-sealed", "deprecated":
		return true
	}
	return false
}
func parseDecl(text, pkg string, src Source) (*decl, error) {
	ts, e := lex(text)
	if e != nil {
		return nil, e
	}
	p := parser{ts: ts}
	stationary := false
	for modifier(p.peek()) {
		if p.peek() == "static" {
			stationary = true
		}
		p.i++
	}
	kind := p.peek()
	if kind != "class" && kind != "interface" && kind != "enum" && kind != "@interface" {
		return nil, fmt.Errorf("unsupported class declaration")
	}
	p.i++
	n, e := p.path()
	if e != nil {
		return nil, e
	}
	fs, e := p.forms()
	if e != nil {
		return nil, e
	}
	d := &decl{canon: pkg + "." + n, pkg: pkg, binary: strings.ReplaceAll(pkg, ".", "/") + "/" + strings.ReplaceAll(n, ".", "$"), kind: kind, stationary: stationary || kind != "class", formals: fs, source: src}
	if p.take("extends") {
		for p.peek() != "" && p.peek() != "implements" && p.peek() != "{" && p.peek() != "permits" {
			t, e := p.ty(false)
			if e != nil {
				return nil, e
			}
			d.parents = append(d.parents, t)
			p.take(",")
		}
	}
	if p.take("implements") {
		for p.peek() != "" && p.peek() != "{" && p.peek() != "permits" {
			t, e := p.ty(false)
			if e != nil {
				return nil, e
			}
			d.interfaces = append(d.interfaces, t)
			p.take(",")
		}
	}
	if p.take("permits") {
		return nil, fmt.Errorf("sealed hierarchy not measured")
	}
	if e := p.need("{"); e != nil {
		return nil, e
	}
	if p.peek() != "" {
		return nil, fmt.Errorf("trailing class declaration tokens")
	}
	if kind == "class" && len(d.parents) > 1 {
		return nil, fmt.Errorf("multiple class superclasses")
	}
	if kind == "interface" {
		d.interfaces = append(d.parents, d.interfaces...)
		d.parents = nil
	}
	return d, nil
}
func scan(in Input, ds map[string]*decl, res *Result) error {
	scanner := bufio.NewScanner(in.Reader)
	scanner.Buffer(make([]byte, 65536), 4*1024*1024)
	pkg := ""
	var current *decl
	pending := ""
	start := 0
	line := 0
	issue := func(owner string, src Source, e error) { res.Issues = append(res.Issues, Issue{owner, src, e.Error()}) }
	for scanner.Scan() {
		line++
		s := strings.TrimSpace(scanner.Text())
		if s == "" || strings.HasPrefix(s, "//") {
			continue
		}
		if pending != "" {
			pending += " " + s
		} else {
			pending = s
			start = line
		}
		if !strings.HasSuffix(pending, "{") && !strings.HasSuffix(pending, "}") && !strings.HasSuffix(pending, ";") {
			continue
		}
		s = pending
		pending = ""
		src := Source{in.Name, start}
		if strings.HasPrefix(s, "package ") && strings.HasSuffix(s, "{") {
			pkg = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(s, "package "), "{"))
			current = nil
			continue
		}
		if s == "}" {
			current = nil
			continue
		}
		if strings.HasPrefix(s, "method ") || strings.HasPrefix(s, "ctor ") {
			res.DeclaredMethods++
			if current == nil {
				issue("", src, fmt.Errorf("member without indexed class"))
				continue
			}
			current.members = append(current.members, member{s, src})
			continue
		}
		if strings.HasSuffix(s, "{") {
			res.DeclaredClasses++
			d, e := parseDecl(s, pkg, src)
			if e != nil {
				issue("", src, e)
				current = nil
				continue
			}
			if prev, exists := ds[d.canon]; exists {
				prev.bad = true
				issue(d.canon, src, fmt.Errorf("duplicate class declaration"))
				current = nil
				continue
			}
			ds[d.canon] = d
			current = d
		}
	}
	if pending != "" {
		issue("", Source{in.Name, start}, fmt.Errorf("unterminated declaration"))
	}
	return scanner.Err()
}

type binding struct {
	f     formal
	owner *decl
	vars  map[string]*binding
}
type scope struct {
	owner     *decl
	vars      map[string]*binding
	ds        map[string]*decl
	refs      map[string]bool
	enclosing []string
}

func (s scope) resolve(n string) (*decl, error) {
	found := func(d *decl) (*decl, error) {
		if s.refs != nil {
			s.refs[d.binary] = true
		}
		return d, nil
	}
	if d := s.ds[n]; d != nil && !d.bad {
		return found(d)
	}
	if s.owner != nil {
		// Lexical nested names first, then current package, then java.lang.
		for owner := s.owner.canon; strings.HasPrefix(owner, s.owner.pkg+"."); {
			if d := s.ds[owner+"."+n]; d != nil && !d.bad {
				return found(d)
			}
			i := strings.LastIndexByte(owner, '.')
			if i < 0 {
				break
			}
			owner = owner[:i]
		}
		if d := s.ds[s.owner.pkg+"."+n]; d != nil && !d.bad {
			return found(d)
		}
	}
	if d := s.ds["java.lang."+n]; d != nil && !d.bad {
		return found(d)
	}
	return nil, fmt.Errorf("unresolved type %s", n)
}
func simple(t *typ) string {
	if len(t.seg) == 1 && len(t.seg[0].args) == 0 {
		return t.seg[0].name
	}
	return ""
}
func joined(t *typ) string {
	p := make([]string, len(t.seg))
	for i, x := range t.seg {
		p[i] = x.name
	}
	return strings.Join(p, ".")
}

var prim = map[string]string{"void": "V", "boolean": "Z", "byte": "B", "char": "C", "short": "S", "int": "I", "long": "J", "float": "F", "double": "D"}

type encoded struct {
	sig, desc string
	generic   bool
}

func (s scope) erasure(n string, active map[*binding]bool) (string, error) {
	v, ok := s.vars[n]
	if !ok {
		return "", fmt.Errorf("unresolved type variable %s", n)
	}
	if active[v] {
		return "", fmt.Errorf("cyclic type-variable erasure %s", n)
	}
	if len(v.f.bounds) == 0 {
		d, e := s.resolve("java.lang.Object")
		if e != nil {
			return "", e
		}
		return "L" + d.binary + ";", nil
	}
	active[v] = true
	defer delete(active, v)
	t := v.f.bounds[0]
	// Bounds resolve in their declaration's lexical environment. A
	// method's <T> cannot retroactively change an outer U extends T.
	ss := scope{owner: v.owner, vars: v.vars, ds: s.ds, refs: s.refs}
	if k := simple(t); k != "" {
		if _, ok := ss.vars[k]; ok {
			return ss.erasure(k, active)
		}
	}
	if t.dim != 0 || t.wild != 0 || prim[simple(t)] != "" {
		return "", fmt.Errorf("invalid first bound of %s", n)
	}
	d, e := ss.resolve(joined(t))
	if e != nil {
		return "", e
	}
	return "L" + d.binary + ";", nil
}
func (s scope) encode(t *typ, allowVoid bool) (encoded, error) {
	if t == nil {
		return encoded{}, fmt.Errorf("missing type")
	}
	if t.varargs {
		return encoded{}, fmt.Errorf("varargs outside a method parameter")
	}
	dim := strings.Repeat("[", t.dim)
	if t.wild != 0 {
		if t.wild == '*' {
			return encoded{sig: "*", generic: true}, nil
		}
		b, e := s.encode(t.bound, false)
		if e != nil {
			return encoded{}, e
		}
		if !reference(b.desc) {
			return encoded{}, fmt.Errorf("non-reference wildcard bound")
		}
		return encoded{sig: string(t.wild) + b.sig, generic: true}, nil
	}
	if d, ok := prim[simple(t)]; ok {
		if d == "V" && (!allowVoid || t.dim > 0) {
			return encoded{}, fmt.Errorf("void in non-return type")
		}
		return encoded{dim + d, dim + d, false}, nil
	}
	if n := simple(t); n != "" {
		if _, ok := s.vars[n]; ok {
			d, e := s.erasure(n, map[*binding]bool{})
			if e != nil {
				return encoded{}, e
			}
			return encoded{dim + "T" + n + ";", dim + d, true}, nil
		}
	}
	d, e := s.resolve(joined(t))
	if e != nil {
		return encoded{}, e
	}
	// Find the first parameterized segment. Prefixes are resolved via
	// declared binary identity, never the capitalization of a name.
	first := -1
	for i, x := range t.seg {
		if len(x.args) > 0 {
			first = i
			break
		}
	}
	raw := dim + "L" + d.binary + ";"
	if first < 0 {
		return encoded{raw, raw, false}, nil
	}
	var b strings.Builder
	b.WriteString(dim)
	b.WriteByte('L')
	for i := first; i < len(t.seg); i++ {
		sub := &typ{seg: t.seg[:i+1]}
		part, e := s.resolve(joined(sub))
		if e != nil {
			return encoded{}, e
		}
		x := t.seg[i]
		if i == first {
			b.WriteString(part.binary)
		} else {
			b.WriteByte('.')
			b.WriteString(x.name)
		}
		if len(x.args) > 0 {
			if len(x.args) != len(part.formals) {
				return encoded{}, fmt.Errorf("arity of %s: %d arguments, %d formal parameters", part.canon, len(x.args), len(part.formals))
			}
			b.WriteByte('<')
			for _, a := range x.args {
				y, e := s.encode(a, false)
				if e != nil {
					return encoded{}, e
				}
				if a.wild == 0 && !reference(y.desc) {
					return encoded{}, fmt.Errorf("primitive type argument")
				}
				b.WriteString(y.sig)
			}
			b.WriteByte('>')
		}
	}
	b.WriteByte(';')
	return encoded{b.String(), raw, true}, nil
}
func reference(s string) bool { return len(s) > 0 && (s[0] == 'L' || s[0] == '[') }
func (s scope) formalSignature(fs []formal) (string, error) {
	if len(fs) == 0 {
		return "", nil
	}
	var b strings.Builder
	b.WriteByte('<')
	for _, f := range fs {
		b.WriteString(f.name)
		b.WriteByte(':')
		if len(f.bounds) == 0 {
			n, e := s.resolve("java.lang.Object")
			if e != nil {
				return "", e
			}
			b.WriteString("L" + n.binary + ";")
			continue
		}
		for i, t := range f.bounds {
			a, e := s.encode(t, false)
			if e != nil {
				return "", e
			}
			if !reference(a.desc) || t.dim > 0 || t.wild != 0 {
				return "", fmt.Errorf("invalid formal bound %s", f.name)
			}
			variable := s.vars[simple(t)]
			isInterface := false
			if variable == nil {
				d, e := s.resolve(joined(t))
				if e != nil {
					return "", e
				}
				isInterface = d.kind == "interface" || d.kind == "@interface"
			}
			if i > 0 && !isInterface {
				return "", fmt.Errorf("non-interface additional bound %s", f.name)
			}
			if i > 0 || isInterface {
				b.WriteByte(':')
			}
			b.WriteString(a.sig)
		}
	}
	b.WriteByte('>')
	return b.String(), nil
}
func bindings(parent map[string]*binding, fs []formal, d *decl) map[string]*binding {
	env := map[string]*binding{}
	for k, v := range parent {
		env[k] = v
	}
	for _, f := range fs {
		env[f.name] = &binding{f, d, env}
	}
	return env
}
func classScope(ds map[string]*decl, d *decl) scope {
	env := map[string]*binding{}
	chain := []*decl{d}
	for n := d; !n.stationary; {
		i := strings.LastIndexByte(n.canon, '.')
		if i < 0 {
			break
		}
		parent := ds[n.canon[:i]]
		if parent == nil || parent.bad {
			break
		}
		chain = append(chain, parent)
		n = parent
	}
	for i := len(chain) - 1; i >= 0; i-- {
		env = bindings(env, chain[i].formals, chain[i])
	}
	enclosing := []string{}
	for _, parent := range chain[1:] {
		if len(parent.formals) > 0 {
			enclosing = append(enclosing, parent.binary)
		}
	}
	return scope{owner: d, vars: env, ds: ds, enclosing: enclosing}
}
func references(meta map[string]bool) []string {
	out := make([]string, 0, len(meta))
	for n := range meta {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
func classMeta(s scope, d *decl) (Class, error) {
	c := Class{Name: d.binary, Source: d.source, Interfaces: []string{}, Enclosing: s.enclosing}
	s.refs = map[string]bool{}
	prefix, e := s.formalSignature(d.formals)
	if e != nil {
		return c, e
	}
	// Validate erasure for every declared variable, also those unused by
	// methods. Cyclic declarations must never lead to a partial Signature.
	for _, f := range d.formals {
		if _, e := s.erasure(f.name, map[*binding]bool{}); e != nil {
			return c, e
		}
	}
	var b strings.Builder
	b.WriteString(prefix)
	generic := prefix != ""
	sup := &typ{seg: []segment{{name: "java"}, {name: "lang"}, {name: "Object"}}}
	interfaces := append([]*typ(nil), d.interfaces...)
	if d.kind == "enum" {
		if len(d.formals) > 0 || len(d.parents) > 0 {
			return c, fmt.Errorf("enum has explicit formal/supertype")
		}
		// JLS 8.9: the direct superclass of enum E is Enum<E>.
		name := strings.Split(d.canon, ".")
		own := &typ{}
		for _, x := range name {
			own.seg = append(own.seg, segment{name: x})
		}
		sup = &typ{seg: []segment{{name: "java"}, {name: "lang"}, {name: "Enum", args: []*typ{own}}}}
	} else if d.kind == "@interface" {
		if len(d.formals) > 0 || len(d.parents) > 0 || len(d.interfaces) > 0 {
			return c, fmt.Errorf("annotation has explicit formal/supertype")
		}
		interfaces = append(interfaces, &typ{seg: []segment{{name: "java"}, {name: "lang"}, {name: "annotation"}, {name: "Annotation"}}})
	} else if len(d.parents) > 0 {
		sup = d.parents[0]
	}
	if d.canon == "java.lang.Object" {
		return c, nil
	}
	if _, variable := s.vars[simple(sup)]; variable {
		return c, fmt.Errorf("type variable as superclass")
	}
	sd, e := s.resolve(joined(sup))
	if e != nil {
		return c, e
	}
	if sd.kind == "interface" || sd.kind == "@interface" {
		return c, fmt.Errorf("interface as superclass")
	}
	a, e := s.encode(sup, false)
	if e != nil {
		return c, e
	}
	if !strings.HasPrefix(a.desc, "L") {
		return c, fmt.Errorf("non-class superclass")
	}
	c.Super = strings.TrimSuffix(strings.TrimPrefix(a.desc, "L"), ";")
	b.WriteString(a.sig)
	generic = generic || a.generic
	seen := map[string]bool{}
	for _, t := range interfaces {
		if _, variable := s.vars[simple(t)]; variable {
			return c, fmt.Errorf("type variable as superinterface")
		}
		id, e := s.resolve(joined(t))
		if e != nil {
			return c, e
		}
		if id.kind != "interface" && id.kind != "@interface" {
			return c, fmt.Errorf("non-interface superinterface %s", id.canon)
		}
		a, e := s.encode(t, false)
		if e != nil {
			return c, e
		}
		if !strings.HasPrefix(a.desc, "L") {
			return c, fmt.Errorf("invalid superinterface")
		}
		raw := strings.TrimSuffix(strings.TrimPrefix(a.desc, "L"), ";")
		if seen[raw] {
			return c, fmt.Errorf("duplicate superinterface %s", raw)
		}
		seen[raw] = true
		c.Interfaces = append(c.Interfaces, raw)
		b.WriteString(a.sig)
		generic = generic || a.generic
	}
	if generic {
		c.Signature = b.String()
	}
	c.References = references(s.refs)
	return c, nil
}
func methodMeta(s scope, m member) (Method, error) {
	out := Method{Owner: s.owner.binary, Source: m.source, Enclosing: s.enclosing}
	s.refs = map[string]bool{}
	ts, e := lex(m.text)
	if e != nil {
		return out, e
	}
	p := parser{ts: ts}
	ctor := p.take("ctor")
	if !ctor {
		if e := p.need("method"); e != nil {
			return out, e
		}
	}
	for modifier(p.peek()) {
		p.i++
	}
	fs, e := p.forms()
	if e != nil {
		return out, e
	}
	// Method variables may shadow class variables. Their formal order is
	// preserved. For erasure of a class variable, see the declaration scope.
	s.vars = bindings(s.vars, fs, s.owner)
	prefix, e := s.formalSignature(fs)
	if e != nil {
		return out, e
	}
	for _, f := range fs {
		if _, e := s.erasure(f.name, map[*binding]bool{}); e != nil {
			return out, e
		}
	}
	generic := prefix != ""
	var ret encoded
	if ctor {
		n, e := p.path()
		if e != nil {
			return out, e
		}
		short := s.owner.canon[strings.LastIndex(s.owner.canon, ".")+1:]
		if n != short && n != s.owner.canon && n != strings.TrimPrefix(s.owner.canon, s.owner.pkg+".") {
			return out, fmt.Errorf("constructor name does not match %s", s.owner.canon)
		}
		out.Name = "<init>"
		ret = encoded{"V", "V", false}
	} else {
		t, e := p.ty(false)
		if e != nil {
			return out, e
		}
		ret, e = s.encode(t, true)
		if e != nil {
			return out, e
		}
		out.Name, e = p.ident()
		if e != nil {
			return out, e
		}
	}
	if e := p.need("("); e != nil {
		return out, e
	}
	var sig, desc strings.Builder
	sig.WriteString(prefix)
	sig.WriteByte('(')
	desc.WriteByte('(')
	if !p.take(")") {
		for {
			t, e := p.ty(false)
			if e != nil {
				return out, e
			}
			variadic := t.varargs
			t.varargs = false
			a, e := s.encode(t, false)
			if e != nil {
				return out, e
			}
			sig.WriteString(a.sig)
			desc.WriteString(a.desc)
			generic = generic || a.generic
			if p.take(")") {
				break
			}
			if variadic {
				return out, fmt.Errorf("varargs must be last")
			}
			if e := p.need(","); e != nil {
				return out, e
			}
		}
	}
	sig.WriteByte(')')
	desc.WriteByte(')')
	sig.WriteString(ret.sig)
	desc.WriteString(ret.desc)
	generic = generic || ret.generic
	if p.take("throws") {
		var all []encoded
		genericThrows := false
		for {
			t, e := p.ty(false)
			if e != nil {
				return out, e
			}
			a, e := s.encode(t, false)
			if e != nil {
				return out, e
			}
			if !strings.HasPrefix(a.desc, "L") {
				return out, fmt.Errorf("invalid throws type")
			}
			all = append(all, a)
			genericThrows = genericThrows || a.generic
			if !p.take(",") {
				break
			}
		}
		if genericThrows {
			for _, a := range all {
				sig.WriteByte('^')
				sig.WriteString(a.sig)
			}
			generic = true
		}
	}
	if p.take("default") {
		if s.owner.kind != "@interface" || !strings.HasSuffix(strings.TrimSpace(m.text), ";") || p.peek() == "" || p.peek() == ";" {
			return out, fmt.Errorf("invalid annotation default suffix")
		}
		// Only the Signature is extracted. AnnotationDefault is a
		// separate attribute; its payload remains untouched.
	} else {
		if e := p.need(";"); e != nil {
			return out, e
		}
		if p.peek() != "" {
			return out, fmt.Errorf("trailing method tokens")
		}
	}
	out.Descriptor = desc.String()
	if generic {
		out.Signature = sig.String()
	}
	out.References = references(s.refs)
	return out, nil
}

// Extract returns a deterministic list of candidates and explicit issues.
// Nothing is emitted for a declaration whose required type cannot be
// resolved. Caller supplies provenance-verified source streams.
func Extract(inputs []Input) (Result, error) {
	res := Result{Classes: []Class{}, Methods: []Method{}, Issues: []Issue{}}
	ds := map[string]*decl{}
	for _, in := range inputs {
		if in.Reader == nil {
			return res, fmt.Errorf("nil input %s", in.Name)
		}
		if e := scan(in, ds, &res); e != nil {
			return res, e
		}
	}
	names := make([]string, 0, len(ds))
	for n := range ds {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		d := ds[n]
		if d.bad {
			continue
		}
		s := classScope(ds, d)
		c, e := classMeta(s, d)
		if e != nil {
			res.Issues = append(res.Issues, Issue{d.binary, d.source, e.Error()})
			continue
		}
		if c.Signature != "" {
			res.Classes = append(res.Classes, c)
		}
		seen := map[string]Method{}
		conflicts := map[string]bool{}
		for _, m := range d.members {
			out, e := methodMeta(s, m)
			if e != nil {
				res.Issues = append(res.Issues, Issue{d.binary, m.source, e.Error()})
				continue
			}
			out.OwnerSignature = c.Signature
			key := out.Name + out.Descriptor
			if _, ok := seen[key]; ok {
				conflicts[key] = true
				res.Issues = append(res.Issues, Issue{d.binary, m.source, "conflicting erased method " + key})
			}
			seen[key] = out
		}
		keys := make([]string, 0, len(seen))
		for k := range seen {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !conflicts[k] && seen[k].Signature != "" {
				res.Methods = append(res.Methods, seen[k])
			}
		}
	}
	sort.Slice(res.Classes, func(i, j int) bool { return res.Classes[i].Name < res.Classes[j].Name })
	sort.Slice(res.Methods, func(i, j int) bool {
		a, b := res.Methods[i], res.Methods[j]
		if a.Owner != b.Owner {
			return a.Owner < b.Owner
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.Descriptor < b.Descriptor
	})
	sort.SliceStable(res.Issues, func(i, j int) bool {
		a, b := res.Issues[i], res.Issues[j]
		if a.Source.File != b.Source.File {
			return a.Source.File < b.Source.File
		}
		if a.Source.Line != b.Source.Line {
			return a.Source.Line < b.Source.Line
		}
		return a.Reason < b.Reason
	})
	return res, nil
}
