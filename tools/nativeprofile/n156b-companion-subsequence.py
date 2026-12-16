#!/usr/bin/env python3
"""Isolated import from unpublished Dalvik D21.10 candidate.
Archive SHA256 0906a372380f4e4721f2ed15ac653db662264f22217204b38b22c2c331e2a77a
previewinterprete.go SHA256 f04c1e94a0c41be37c4c600eec45c8411c041f94340dcad2a3785748e41e6d75
Preserves null checks and existing UTF-16 substring semantics.
"""
import pathlib, sys
p = pathlib.Path(sys.argv[1]) / 'previewinterprete.go'
s = p.read_text()
def one(old,new):
    global s
    assert s.count(old)==1,repr(old)
    s=s.replace(old,new,1)
start=s.index('\tcase "substring":\n')
end=s.index('\tcase "intValue":\n',start)
b=s[start:end]
assert b.count('case "substring":')==1
b2=b.replace('case "substring":','case "substring", "subSequence":',1).replace('&& (len(vals) == 1 || len(vals) == 2) {','&& ((nombre == "substring" && (len(vals) == 1 || len(vals) == 2)) || (nombre == "subSequence" && proto == "(II)Ljava/lang/CharSequence;" && len(vals) == 2)) {',1).replace('fmt.Errorf("substring sobre un receptor que no es una cadena")','fmt.Errorf("%s sobre un receptor que no es una cadena", nombre)',1)
assert b2!=b and 'subSequence" && proto' in b2
one(b,b2)
one('clase == "Lorg/godotengine/godot/Godot;" && met.nombre == "initEngine"','((clase == "Lorg/godotengine/godot/Godot;" && met.nombre == "initEngine") || (strings.HasPrefix(clase,"Lkotlin/text/StringsKt") && met.nombre == "trim"))')
p.write_text(s)
p=p.with_name('preview_native_test.go')
with p.open('a') as f:
    f.write('''
func TestN156BStringSubSequence(t *testing.T) {
    m:=nuevaMaquina(&programaDalvik{clases:map[string]*claseDalvik{}},nil)
    for _,c:=range []struct{input string; start,end int32; want string}{
        {"",0,0,""},{"a😀é",0,1,"a"},{"a😀é",1,3,"😀"},{"a😀é",3,4,"é"},{"a😀é",4,4,""},{" abc ",1,4,"abc"},
    } {
        v,ok,e:=m.intentaStub([]string{"Ljava/lang/CharSequence;","Ljava/lang/String;"},"subSequence","(II)Ljava/lang/CharSequence;",[]any{c.start,c.end},cadenaObjeto(c.input))
        if !ok||e!=nil||esNuloDalvikRef(v)||textoDe(v)!=c.want {t.Fatalf("subSequence %+v: %v %t %v",c,v,ok,e)}
    }
    for _,bounds:=range [][2]int32{{-1,0},{2,1},{0,5}} {
        if _,ok,e:=m.intentaStub([]string{"Ljava/lang/CharSequence;"},"subSequence","(II)Ljava/lang/CharSequence;",[]any{bounds[0],bounds[1]},cadenaObjeto("a😀é")); !ok||e==nil {t.Fatalf("invalid bounds accepted: %v",bounds)}
    }
    d:=&dexFile{methods:[]dexMethod{{owner:"Ljava/lang/Object;",name:"toString",proto:dexProto{returnType:"Ljava/lang/String;"}}}}
    if _,e:=m.invoca(0x6e,d,0,[]int{0},[]any{nil},"");e==nil {t.Fatal("null receiver accepted")}
}
''')
