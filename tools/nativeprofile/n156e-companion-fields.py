#!/usr/bin/env python3
# Preserve actual class_data field access flags, and reuse D20's field reader/boxing.
from pathlib import Path
import sys
root=Path(sys.argv[1]); p=root/'previewinterprete.go'; s=p.read_text()
a='\tcamposEstaticos  map[string]bool\n'; assert s.count(a)==1
s=s.replace(a,a+'\tcamposAccesoN156 map[string]uint32\n',1)
a='\t\t\t\tcamposEstaticos:    map[string]bool{},\n'; assert s.count(a)==1
s=s.replace(a,a+'\t\t\t\tcamposAccesoN156: map[string]uint32{},\n',1)
a='\t\t\t\tcl.camposDeclarados[declarado.name] = declarado\n'; assert s.count(a)==2
s=s.replace(a,a+'\t\t\t\tcl.camposAccesoN156[declarado.name] = f.accessFlags\n')
p.write_text(s)
p=root/'preview.go';s=p.read_text();a='\tconst ctor = "Ljava/lang/reflect/Constructor;"';assert s.count(a)==1
s=s.replace(a,'''\tif v,h,e:=m.jniFieldsN156(owner,name,sig,receiver,args); h || e!=nil {return v,h,e}
'''+a,1)
a='// ReadJNIAsset reads only the current APK'; assert s.count(a)==1
s=s.replace(a,'''// jniFieldsN156 enumerates public declared and inherited fields from loaded class_data.
func (m *maquinaDalvik) jniFieldsN156(owner,name,sig string,receiver any,args []any)(any,bool,error) {
 const fld="Ljava/lang/reflect/Field;"
 bad:=func(reason string)(any,bool,error){return nil,true,fmt.Errorf("JNI field reflection %s.%s%s: %s",owner,name,sig,reason)}
 if owner=="java/lang/Class" && name=="getFields" && sig=="()[Ljava/lang/reflect/Field;" {
  desc:=claseDeLiteral(receiver)
  if c,ok:=receiver.(nativearm64.GuestClass);ok && c.Name!="" {desc=c.Name;if !strings.HasPrefix(desc,"[") && !(len(desc)==1 && strings.Contains("ZBCSIJFDV",desc)){desc="L"+desc+";"}}
  if desc=="" || len(args)!=0 || m.prog==nil {return bad("invalid class or arguments")}
  a:=&arregloDalvik{tipo:"["+fld}
  if strings.HasPrefix(desc,"[") || esTipoPrimitivoClass(desc) {return a,true,nil}
  seen:=map[string]bool{}; var visit func(string)error
  visit=func(d string)error{
   if d=="" || d=="Ljava/lang/Object;" || seen[d]{return nil};seen[d]=true
   cl:=m.prog.clases[d];if cl==nil{return fmt.Errorf("class metadata not loaded: %s",d)}
   keys:=[]string{};for k:=range cl.camposDeclarados{flags,ok:=cl.camposAccesoN156[k];if !ok{return fmt.Errorf("access flags missing for %s.%s",d,k)};if flags&1!=0{keys=append(keys,k)}};sort.Strings(keys)
   for _,k:=range keys{f:=cl.camposDeclarados[k];a.datos=append(a.datos,&objetoDalvik{clase:fld,campos:map[string]any{"reflection.field.owner":d,"reflection.field.name":k,"reflection.field.type":f.typeOf,"reflection.field.static":cl.camposEstaticos[k]}})}
   for _,i:=range cl.interfaces{if e:=visit(i);e!=nil{return e}};return visit(cl.super)
  }
  if e:=visit(desc);e!=nil{return bad(e.Error())};return a,true,nil
 }
 if owner!="java/lang/reflect/Field" {return nil,false,nil}
 if !(name=="getName"&&sig=="()Ljava/lang/String;" || name=="getModifiers"&&sig=="()I" || name=="get"&&sig=="(Ljava/lang/Object;)Ljava/lang/Object;"){return nil,false,nil}
 o,ok:=receiver.(*objetoDalvik);if !ok||o==nil||o.clase!=fld||m.prog==nil{return bad("invalid Field receiver")}
 d,_:=o.campos["reflection.field.owner"].(string);k,_:=o.campos["reflection.field.name"].(string);cl:=m.prog.clases[d];if cl==nil{return bad("field owner metadata not loaded")}; f,ok:=cl.camposDeclarados[k];flags,valid:=cl.camposAccesoN156[k];if !ok||!valid||flags&1==0{return bad("public field metadata not loaded")}
 switch name{
 case "getName":if len(args)==0{return f.name,true,nil}
 case "getModifiers":if len(args)==0{return int32(flags&0xffff),true,nil}
 case "get":if len(args)==1{campo,v,e:=m.leeCampoReflexivo(o,args[0]);if e!=nil{return nil,true,e};v=empaquetaValorReflexivo(campo.referencia.typeOf,v);if esNuloDalvikRef(v){return nil,true,nil};return v,true,nil}
 }
 return bad("invalid Field arguments")
}

'''+a,1);p.write_text(s)
t=root/'preview_native_test.go';t.write_text(t.read_text()+'''
func TestN156EJNIFieldMetadata(t *testing.T){
 const base="Ltest/Base;";const child="Ltest/Child;";const iface="Ltest/Interface;";const C="java/lang/Class";const F="java/lang/reflect/Field"
 makeClass:=func(d,parent string,interfaces []string, fields map[string]uint32)*claseDalvik{cl:=&claseDalvik{nombre:d,super:parent,interfaces:interfaces,metodos:map[string]*metodoDalvik{},camposDeclarados:map[string]dexField{},camposAccesoN156:fields,camposEstaticos:map[string]bool{},estaticos:map[string]any{},clinitEstado:2};for n,flags:=range fields{cl.camposDeclarados[n]=dexField{owner:d,name:n,typeOf:"I"};cl.camposEstaticos[n]=flags&8!=0;cl.estaticos[d+"."+n]=int32(42)};return cl}
 classes:=map[string]*claseDalvik{base:makeClass(base,"Ljava/lang/Object;",nil,map[string]uint32{"inherited":9,"privateBase":2}),child:makeClass(child,base,[]string{iface},map[string]uint32{"local":1,"hidden":2,"constant":25}),iface:makeClass(iface,"Ljava/lang/Object;",nil,map[string]uint32{"interfaceConstant":25})}
 m:=nuevaMaquina(&programaDalvik{clases:classes},nil)
 call:=func(o,n,s string,r any, args ...any)any{t.Helper();v,h,e:=m.InvokeJNIClassLoaderMethod(o,n,s,r,args);if !h||e!=nil{t.Fatalf("%s.%s %v %t %v",o,n,v,h,e)};return v}
 a:=call(C,"getFields","()[Ljava/lang/reflect/Field;",nativearm64.GuestClass{Name:"test/Child"}).(*arregloDalvik);if len(a.datos)!=4{t.Fatal(a)}
 seen:=map[string]bool{};for _,v:=range a.datos{n:=call(F,"getName","()Ljava/lang/String;",v).(string);seen[n]=true;flags:=call(F,"getModifiers","()I",v).(int32);if flags&1==0{t.Fatal(n,flags)};if flags&8!=0{val:=call(F,"get","(Ljava/lang/Object;)Ljava/lang/Object;",v,nil).(*objetoDalvik);if val.clase!="Ljava/lang/Integer;"||val.campos["Ljava/lang/Integer;.value"]!=int32(42){t.Fatal(val)}}else{obj:=&objetoDalvik{clase:child,campos:map[string]any{child+".local":int32(17)}};val:=call(F,"get","(Ljava/lang/Object;)Ljava/lang/Object;",v,obj).(*objetoDalvik);if val.campos["Ljava/lang/Integer;.value"]!=int32(17){t.Fatal(val)};if _,h,e:=m.InvokeJNIClassLoaderMethod(F,"get","(Ljava/lang/Object;)Ljava/lang/Object;",v,[]any{nil});!h||e==nil{t.Fatal("null instance field accepted")}}}
 for _,n:=range []string{"inherited","local","constant","interfaceConstant"}{if !seen[n]{t.Fatal(n)}}
 classes[child].super="Ltest/Missing;";if _,h,e:=m.InvokeJNIClassLoaderMethod(C,"getFields","()[Ljava/lang/reflect/Field;",nativearm64.GuestClass{Name:"test/Child"},nil);!h||e==nil{t.Fatal("unknown parent accepted")}
}
''')
