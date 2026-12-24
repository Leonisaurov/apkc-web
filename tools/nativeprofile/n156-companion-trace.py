#!/usr/bin/env python3
"""Trace the original DEX initEngine without changing its execution semantics."""
import pathlib
import sys

p = pathlib.Path(sys.argv[1]) / 'previewinterprete.go'
s = p.read_text()

def one(old, new):
    global s
    if s.count(old) != 1:
        raise ValueError(f'expected one anchor: {old!r}')
    s = s.replace(old, new, 1)

one('\tvar hayResultado bool\n\tponer :=', r'''\tvar hayResultado bool
    traceN156 := os.Getenv("APKC_JNI_DIAGNOSTICS") == "1" && clase == "Lorg/godotengine/godot/Godot;" && met.nombre == "initEngine"
    traceN156Count := 0
    describeN156 := func(v any) string {
        switch x := v.(type) {
        case nil: return "null"
        case *objetoDalvik:
            if x == nil { return "typed-null-object" }
            if x.clase == "Ljava/lang/String;" || x.clase == "Ljava/lang/CharSequence;" { return fmt.Sprintf("%s:%q", x.clase, x.texto) }
            return fmt.Sprintf("%s@%p", x.clase, x)
        case *arregloDalvik:
            if x == nil { return "typed-null-array" }
            return fmt.Sprintf("%s@%p", x.tipo, x)
        case string: return fmt.Sprintf("%q", x)
        case int32, int64, bool: return fmt.Sprintf("%T:%v", x, x)
        default: return fmt.Sprintf("%T", x)
        }
    }
    if traceN156 { fmt.Fprintf(os.Stderr, "EGL15-DEX156 code method=%s registers=%d words=%04x\n", m.metodoActual, len(regs), ins) }
    poner :='''.replace(r'\t','\t'))
one('\t\t\tpcEnCurso, opEnCurso = pc, op\n', r'''            if traceN156 && traceN156Count < 2048 {
                traceN156Count++
                target := ""
                if pc+1 < len(ins) {
                    idx := int(ins[pc+1])
                    if ((op >= 0x6e && op <= 0x72) || (op >= 0x74 && op <= 0x78)) && idx < len(d.methods) {
                        ref := d.methods[idx]
                        target = ref.owner + "." + ref.name + descDeProto(ref.proto)
                    } else if op >= 0x52 && op <= 0x6d && idx < len(d.fields) {
                        ref := d.fields[idx]
                        target = ref.owner + "." + ref.name + ":" + ref.typeOf
                    }
                }
                end := pc+3
                if end > len(ins) { end = len(ins) }
                values := make([]string, len(regs))
                for i, v := range regs { values[i] = fmt.Sprintf("v%d=%s", i, describeN156(v)) }
                fmt.Fprintf(os.Stderr, "EGL15-DEX156 pc=%#04x words=%04x target=%s result=%s regs=[%s]\n", pc, ins[pc:end], target, describeN156(resultado), strings.Join(values," "))
            }
            pcEnCurso, opEnCurso = pc, op
''')
p.write_text(s)
