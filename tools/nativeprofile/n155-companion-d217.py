#!/usr/bin/env python3
"""Import the three already implemented D21.7b operations into the disposable D20 native diagnostic.
No changes to the companion repository, and no synthetic visibility or render callbacks.
"""
import pathlib,sys
p=pathlib.Path(sys.argv[1])/"previewinterprete.go"
up=pathlib.Path(sys.argv[2]).read_text()
s=p.read_text()
def one(old,new):
    global s
    assert s.count(old)==1,repr(old[:80])
    s=s.replace(old,new,1)
def block(start,end):
    i=up.index(start)
    return up[i:up.index(end,i)]
get=block('\tcase "getVisibility":\n','\tcase "setVisibility":\n')
one('\tcase "setVisibility":\n',get+'\tcase "setVisibility":\n')
ops=block('\tcase "remove":\n\t\tif esLista()', '\tcase "add":\n\t\t// `Menu.add`')
one('\tcase "add":\n\t\t// `Menu.add`',ops+'\tcase "add":\n\t\t// `Menu.add`')
# Preserve a modeled empty list as non-nil. Both D20 and the pinned D21.7b
# asList constructor currently collapse [] into nil, which makes addAll reject
# a valid empty collection. Unknown objects still remain unsupported.
one('}, lista: append([]any(nil), arr.datos...)}, true, nil','}, lista: append([]any{}, arr.datos...)}, true, nil')
one('obj.campos["vista.visibilidad"] = vals[0]\n\t\t\treturn nil, true, nil','''if os.Getenv("APKC_JNI_DIAGNOSTICS")=="1" && m.eglSessionN14!=nil {
                fmt.Fprintf(os.Stderr,"EGL15-VISIBILITY method=%s view=%p class=%s from=%v to=%v\\n",m.metodoActual,obj,obj.clase,obj.campos["vista.visibilidad"],vals[0])
            }
            obj.campos["vista.visibilidad"] = vals[0]
            return nil, true, nil''')
one('v := obj.lista[i]\n\t\t\t\tobj.lista = slices.Delete(obj.lista, int(i), int(i)+1)','''v := obj.lista[i]
                if os.Getenv("APKC_JNI_DIAGNOSTICS")=="1" && m.eglSessionN14!=nil && strings.Contains(m.metodoActual,"GLThread") {fmt.Fprintf(os.Stderr,"EGL15-EVENT remove index=%d remaining=%d type=%T\\n",i,len(obj.lista)-1,v)}
                obj.lista = slices.Delete(obj.lista, int(i), int(i)+1)''')
# D21.7b's strict addAll exposes an earlier missing standard collection API.
# A real empty list is not null; retain immutability and never hide NPEs.
one('\tcase "singletonList":\n','''    case "emptyList":
        if len(vals)==0&&es("Ljava/util/Collections;")&&proto=="()Ljava/util/List;" {
            return &objetoDalvik{clase:"Ljava/util/ArrayList;",campos:map[string]any{"lista.inmutable":true},lista:[]any{}},true,nil
        }
    case "singletonList":
''')
one('src := vals[len(vals)-1]\n\t\t\tif esNuloDalvikRef(src) {','''src := vals[len(vals)-1]
            if os.Getenv("APKC_JNI_DIAGNOSTICS")=="1"&&m.eglSessionN14!=nil{
                fmt.Fprintf(os.Stderr,"EGL15-ADDALL method=%s src=%T null=%t dest=%s size=%d\\n",m.metodoActual,src,esNuloDalvikRef(src),obj.clase,len(obj.lista))
            }
            if esNuloDalvikRef(src) {''')
p.write_text(s)
p=p.with_name("preview_native_test.go")
s=p.read_text()
s+='''
func TestN155D217ViewAndQueue(t *testing.T){
    m:=nuevaMaquina(&programaDalvik{clases:map[string]*claseDalvik{}},nil)
    invoke:=func(c,n,proto string,a []any,o any) any {
        t.Helper()
        v,ok,e:=m.intentaStub([]string{c},n,proto,a,o)
        if e!=nil||!ok{t.Fatalf("%s.%s: handled=%t error=%v",c,n,ok,e)}
        return v
    }
    view:=&objetoDalvik{clase:"Landroid/widget/FrameLayout;",campos:map[string]any{}}
    invoke("Landroid/view/View;","setVisibility","(I)V",[]any{int32(4)},view)
    if got:=invoke("Landroid/view/View;","getVisibility","()I",nil,view);got!=int32(4){t.Fatal(got)}
    list:=&objetoDalvik{clase:"Ljava/util/ArrayList;",campos:map[string]any{},lista:[]any{}}
    emptyCollections:=invoke("Ljava/util/Collections;","emptyList","()Ljava/util/List;",nil,nil)
    if got:=invoke(list.clase,"addAll","(Ljava/util/Collection;)Z",[]any{emptyCollections},list);got!=int32(0){t.Fatal(got)}
    arr:=&arregloDalvik{tipo:"[Ljava/lang/Object;",datos:[]any{}}
    empty:=invoke("Ljava/util/Arrays;","asList","([Ljava/lang/Object;)Ljava/util/List;",[]any{arr},nil)
    if got:=invoke(list.clase,"addAll","(Ljava/util/Collection;)Z",[]any{empty},list);got!=int32(0){t.Fatal(got)}
    event:=&objetoDalvik{clase:"Ljava/lang/Runnable;",campos:map[string]any{}}
    arr.datos=[]any{event}
    source:=invoke("Ljava/util/Arrays;","asList","([Ljava/lang/Object;)Ljava/util/List;",[]any{arr},nil)
    if got:=invoke(list.clase,"addAll","(Ljava/util/Collection;)Z",[]any{source},list);got!=int32(1){t.Fatal(got)}
    if got:=invoke(list.clase,"remove","(I)Ljava/lang/Object;",[]any{int32(0)},list);got!=event||len(list.lista)!=0{t.Fatal(got,len(list.lista))}
    if len(source.(*objetoDalvik).lista)!=1{t.Fatal("source mutated")}
}
'''
p.write_text(s)
