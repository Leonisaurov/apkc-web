#!/usr/bin/env python3
"""Expose loaded DEX declared-method metadata to Java as well as JNI.
Preserve pre-existing framework-specific approximations; never fabricate annotations.
"""
from pathlib import Path
import sys
root=Path(sys.argv[1]); p=root/'previewinterprete.go'; s=p.read_text()
a='\tif valor, atendido, err := m.intentaRuntimeUnsafe(candidatos, nombre, proto, vals, receptor); atendido || err != nil {'
assert s.count(a)==1
s=s.replace(a,'''    if v,h,e:=m.javaReflectionN156(candidatos,nombre,proto,receptor,vals);h||e!=nil{return v,h,e}
'''+a,1)
# The existing DEX trace now includes the real plugin method which raised array-length.
a='(strings.HasPrefix(clase,"Lkotlin/text/StringsKt") && met.nombre == "trim")'
assert s.count(a)==1
s=s.replace(a,a+' || (clase == "Lorg/godotengine/godot/plugin/AndroidRuntimePlugin;" && met.nombre == "onRegisterPluginWithGodotNative")',1)
p.write_text(s)
p=root/'preview.go';s=p.read_text();a='// ReadJNIAsset reads only the current APK';assert s.count(a)==1
s=s.replace(a,'''// javaReflectionN156 shares actual loaded-method metadata with the JNI bridge.
// Keep old framework-specific stubs in their existing scope until the companion
// owns their full semantics. Unknown unloaded app classes are not fabricated.
func (m *maquinaDalvik) javaReflectionN156(candidates []string,name,sig string,receiver any,args []any)(any,bool,error){
 const cls="Ljava/lang/Class;"; const method="Ljava/lang/reflect/Method;"
 has:=func(want string)bool{for _,c:=range candidates{if c==want{return true}};return false}
 if has(cls)&&name=="getDeclaredMethods"&&sig=="()[Ljava/lang/reflect/Method;"&&len(args)==0 {
  d:=claseDeLiteral(receiver)
  if d==""||m.prog==nil{return nil,false,nil}
  if strings.HasPrefix(d,"[")||esTipoPrimitivoClass(d){return &arregloDalvik{tipo:"["+method},true,nil}
  if strings.HasPrefix(d,"Landroid/")||strings.HasPrefix(d,"Landroidx/")||m.prog.clases[d]==nil{return nil,false,nil}
  return m.jniReflectionN156("java/lang/Class",name,sig,receiver,args)
 }
 o,ok:=receiver.(*objetoDalvik)
 if !has(method)||!ok||o==nil||o.clase!=method||m.prog==nil{return nil,false,nil}
 owner,_:=o.campos["reflection.n156.owner"].(string);if owner==""{return nil,false,nil}
 member,_:=o.campos["reflection.n156.name"].(string);p,_:=o.campos["reflection.n156.proto"].(string)
 c:=m.prog.clases[owner];if c==nil||c.metodos[member+p]==nil{return nil,true,fmt.Errorf("missing declared method metadata: %s.%s%s",owner,member,p)}
 met:=c.metodos[member+p]
 if name=="isAnnotationPresent"&&sig=="(Ljava/lang/Class;)Z"&&len(args)==1 {
  if esNuloDalvikRef(args[0]){return nil,true,nuevaExcepcion("Ljava/lang/NullPointerException;","annotationClass is null")}
  annotation:=claseDeLiteral(args[0]);if annotation==""{return nil,true,fmt.Errorf("invalid annotation class")}
  found,e:=methodRuntimeAnnotationN156(met,owner,annotation);if e!=nil{return nil,true,e};return boolAInt(found),true,nil
 }
 v,h,e:=m.jniReflectionN156("java/lang/reflect/Method",name,sig,receiver,args)
 if h&&e==nil&&name=="getName"&&sig=="()Ljava/lang/String;" {if text,ok:=v.(string);ok{return cadenaObjeto(text),true,nil};return nil,true,fmt.Errorf("method name is not a string")}
 return v,h,e
}

// methodRuntimeAnnotationN156 reads method_annotations from the method's own
// DEX, not the class annotation set or a different multidex file.
func methodRuntimeAnnotationN156(met *metodoDalvik,owner,annotation string)(bool,error){
 if met==nil||met.dex==nil{return false,fmt.Errorf("method annotation DEX unavailable")};d:=met.dex
 var c *dexClass;for i:=range d.classes{if d.classes[i].name==owner{c=&d.classes[i];break}}
 if c==nil{return false,fmt.Errorf("method annotation class %s absent from declaring DEX",owner)}
 if c.annotationsOff==0{return false,nil}
 off:=c.annotationsOff;if e:=rangoDex(d.raw,off,16,"method annotations directory");e!=nil{return false,e}
 u32:=func(at uint32)uint32{return binary.LittleEndian.Uint32(d.raw[at:])}
 fields,methods,params:=u32(off+4),u32(off+8),u32(off+12)
 total:=uint64(fields)+uint64(methods)+uint64(params)
 if total>maxDexAnnotationElements{return false,fmt.Errorf("annotation directory too large: %d",total)}
 if e:=rangoDex(d.raw,off,16+8*total,"annotations directory entries");e!=nil{return false,e}
 var id uint32;matched:=false
 for i,r:=range d.methods{if r.owner==owner&&r.name==met.nombre&&descDeProto(r.proto)==met.proto{if matched{return false,fmt.Errorf("duplicate DEX method identity")};id=uint32(i);matched=true}}
 if !matched{return false,fmt.Errorf("method identity absent from declaring DEX: %s.%s%s",owner,met.nombre,met.proto)}
 var set uint32;seen:=false
 for i:=uint32(0);i<methods;i++{at:=off+16+8*(fields+i);idx:=u32(at);if e:=indiceDex(idx,len(d.methods),"method annotation index");e!=nil{return false,e};if idx==id{if seen{return false,fmt.Errorf("duplicate method annotation entry")};seen=true;set=u32(at+4)}}
 if !seen{return false,nil};if set==0{return false,fmt.Errorf("null method annotation set")}
 if e:=rangoDex(d.raw,set,4,"method annotation set");e!=nil{return false,e};count:=u32(set)
 if count>maxDexAnnotationElements{return false,fmt.Errorf("method annotation set too large: %d",count)}
 if e:=rangoDex(d.raw,set,4+4*uint64(count),"method annotation set entries");e!=nil{return false,e}
 for i:=uint32(0);i<count;i++{item:=u32(set+4+4*i);if item==0{return false,fmt.Errorf("null method annotation item")};if e:=rangoDex(d.raw,item,1,"method annotation item");e!=nil{return false,e};vis:=d.raw[item];a,_,e:=d.readEncodedAnnotation(item+1);if e!=nil{return false,e};if vis==visibilidadRuntime&&a.typeOf==annotation{return true,nil}}
 return false,nil
}

'''+a,1)
p.write_text(s)
t=root/'preview_native_test.go';t.write_text(t.read_text()+'''
func TestN156HJavaDeclaredMethods(t *testing.T){
 const owner="Ltest/Plugin;";const annotation="Ltest/Callable;";const other="Ltest/Other;"
 // Minimal annotations_directory_item, method_annotation and annotation_set_item.
 // Method index 1 has runtime Callable and SYSTEM Other; index 0 is unannotated.
 raw:=make([]byte,128);put:=func(off int,v uint32){binary.LittleEndian.PutUint32(raw[off:],v)}
 put(12,1);put(20,1);put(24,48);put(48,2);put(52,72);put(56,80)
 raw[72]=visibilidadRuntime;raw[73]=0;raw[74]=0;raw[80]=visibilidadSistema;raw[81]=1;raw[82]=0
 d:=&dexFile{raw:raw,types:[]string{annotation,other},classes:[]dexClass{{name:owner,annotationsOff:4}},methods:[]dexMethod{{owner:owner,name:"foo",proto:dexProto{returnType:"V"}},{owner:owner,name:"foo",proto:dexProto{params:[]string{"I"},returnType:"I"}}}}
 a:=&metodoDalvik{nombre:"foo",proto:"()V",retorno:"V",acceso:2,dex:d};b:=&metodoDalvik{nombre:"foo",proto:"(I)I",retorno:"I",acceso:1,dex:d};ctor:=&metodoDalvik{nombre:"<init>",proto:"()V",retorno:"V",acceso:1,dex:d}
 m:=nuevaMaquina(&programaDalvik{dex:d,clases:map[string]*claseDalvik{owner:{nombre:owner,metodos:map[string]*metodoDalvik{"foo()V":a,"foo(I)I":b,"<init>()V":ctor}},"Ltest/Empty;":{nombre:"Ltest/Empty;",metodos:map[string]*metodoDalvik{}}}},nil)
 lit:=func(s string)*objetoDalvik{return &objetoDalvik{clase:"Ljava/lang/Class;",campos:map[string]any{"Ljava/lang/Class;.$tipo":s}}}
 call:=func(c,n,p string,recv any,args ...any)any{t.Helper();v,h,e:=m.intentaStub([]string{c},n,p,args,recv);if !h||e!=nil{t.Fatalf("%s.%s: %v %t %v",c,n,v,h,e)};return v}
 const C="Ljava/lang/Class;";const M="Ljava/lang/reflect/Method;"
 methods:=call(C,"getDeclaredMethods","()[Ljava/lang/reflect/Method;",lit(owner)).(*arregloDalvik);if len(methods.datos)!=2{t.Fatal(methods)}
 for _,o:=range methods.datos{if textoDe(call(M,"getName","()Ljava/lang/String;",o))!="foo"{t.Fatal(o)};p:=call(M,"getParameterTypes","()[Ljava/lang/Class;",o).(*arregloDalvik);want:=int32(0);if len(p.datos)==1{want=1;if claseDeLiteral(p.datos[0])!="I"{t.Fatal(p)}};if got:=call(M,"isAnnotationPresent","(Ljava/lang/Class;)Z",o,lit(annotation));got!=want{t.Fatal(got,want)};if call(M,"isAnnotationPresent","(Ljava/lang/Class;)Z",o,lit(other))!=int32(0){t.Fatal("SYSTEM annotation leaked")};if _,h,e:=m.intentaStub([]string{M},"isAnnotationPresent","(Ljava/lang/Class;)Z",[]any{nil},o);!h||excepcionDe(e)==nil{t.Fatal("null annotation accepted",h,e)}}
 for _,desc:=range []string{"Ltest/Empty;","[I","I"}{v:=call(C,"getDeclaredMethods","()[Ljava/lang/reflect/Method;",lit(desc));if esNuloDalvikRef(v)||len(v.(*arregloDalvik).datos)!=0{t.Fatal(desc,v)}}
 if _,h,e:=m.javaReflectionN156([]string{C},"getDeclaredMethods","()[Ljava/lang/reflect/Method;",lit("Ltest/Missing;"),nil);h||e!=nil{t.Fatal("unloaded class fabricated",h,e)}
 put(24,127);if _,e:=methodRuntimeAnnotationN156(b,owner,annotation);e==nil{t.Fatal("malformed annotation set accepted")}
}
''')
