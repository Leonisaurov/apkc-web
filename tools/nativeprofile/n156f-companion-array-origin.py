#!/usr/bin/env python3
# Trace null array-length at its actual throw site (including the recent DEX PCs).
# Diagnostics only; preserve the NullPointerException.
from pathlib import Path
import sys
p=Path(sys.argv[1])/'previewinterprete.go';s=p.read_text()
a='    traceN156Count := 0\n';assert s.count(a)==1
s=s.replace(a,'''    traceN156Count := 0
    traceArrayN156 := os.Getenv("APKC_JNI_DIAGNOSTICS") == "1"
    var recentArrayN156 [16]int
    recentCountN156 := 0
''',1)
a='            pcEnCurso, opEnCurso = pc, op\n';assert s.count(a)==1
s=s.replace(a,'''            if traceArrayN156 { recentArrayN156[recentCountN156%len(recentArrayN156)] = pc; recentCountN156++ }
'''+a,1)
a='\t\t\t\t\treturn nil, nuevaExcepcion("Ljava/lang/NullPointerException;", "array-length sobre null")\n';assert s.count(a)==1
s=s.replace(a,'''                    if traceArrayN156 {
                        fmt.Fprintf(os.Stderr,"EGL15-ARRAY-NULL origin=%s.%s%s pc=%#04x source=v%d method=%s words=%04x\\n",clase,met.nombre,met.proto,pc,int(u>>12),m.metodoActual,ins)
                        start:=recentCountN156-len(recentArrayN156); if start<0 {start=0}
                        for j:=start;j<recentCountN156;j++ {
                            p:=recentArrayN156[j%len(recentArrayN156)]; op:=byte(ins[p]); target:=""; end:=p+3; if end>len(ins){end=len(ins)}
                            if p+1<len(ins) { idx:=int(ins[p+1]); if ((op>=0x6e&&op<=0x72)||(op>=0x74&&op<=0x78))&&idx<len(d.methods){r:=d.methods[idx];target=r.owner+"."+r.name+descDeProto(r.proto)} else if op>=0x52&&op<=0x6d&&idx<len(d.fields){r:=d.fields[idx];target=r.owner+"."+r.name+":"+r.typeOf} }
                            fmt.Fprintf(os.Stderr,"EGL15-ARRAY-HISTORY pc=%#04x words=%04x target=%s\\n",p,ins[p:end],target)
                        }
                        for i,v:=range regs {fmt.Fprintf(os.Stderr,"EGL15-ARRAY-REG v%d=%s\\n",i,describeN156(v))}
                    }
'''+a,1)
p.write_text(s)
t=p.with_name('preview_native_test.go');t.write_text(t.read_text()+'''
func TestN156FArrayLengthNullSemantics(t *testing.T){
 d:=&dexFile{}; m:=nuevaMaquina(&programaDalvik{dex:d,clases:map[string]*claseDalvik{}},nil)
 met:=&metodoDalvik{nombre:"length",proto:"([I)I",retorno:"I",acceso:8,dex:d,item:&codeItem{registersSize:2,insSize:1,insns:[]uint16{0x1021,0x000f}}}
 for _,diag:=range []string{"0","1"}{t.Setenv("APKC_JNI_DIAGNOSTICS",diag);for _,n:=range []int{0,3}{a:=&arregloDalvik{tipo:"[I",datos:make([]any,n)};v,e:=m.ejecutaCuerpo("Ltest/Array;",met,[]any{a},[]string{"[I"});if e!=nil||v!=int32(n){t.Fatal(diag,n,v,e)}};_,e:=m.ejecutaCuerpo("Ltest/Array;",met,[]any{nil},[]string{"[I"});ex:=excepcionDe(e);if ex==nil||ex.tipo!="Ljava/lang/NullPointerException;"{t.Fatal(diag,e)}}
}
''')
