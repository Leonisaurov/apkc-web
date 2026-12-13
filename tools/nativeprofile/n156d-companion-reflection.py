#!/usr/bin/env python3
# Constructor enumeration follows D21.10 candidate constructorReflectD215;
# declared method metadata follows actual Godot 4.6.2 JavaClassWrapper::_wrap.
from pathlib import Path
import sys
root=Path(sys.argv[1]); p=root/'preview.go'; s=p.read_text()
anchor='\towner = nombreClaseJNI(owner)\n\tvar object *objetoDalvik\n\tswitch {'
assert s.count(anchor)==1
s=s.replace(anchor,'''\towner = nombreClaseJNI(owner)
	if value, handled, err := m.jniReflectionN156(owner, name, signature, receiver, args); handled || err != nil {
		return value, handled, err
	}
	var object *objetoDalvik
	switch {''',1)
anchor='// ReadJNIAsset reads only the current APK'
assert s.count(anchor)==1
s=s.replace(anchor,'''// jniReflectionN156 exposes only real loaded DEX reflection metadata.
func (m *maquinaDalvik) jniReflectionN156(owner, name, sig string, receiver any, args []any) (any, bool, error) {
	const ctor = "Ljava/lang/reflect/Constructor;"
	const method = "Ljava/lang/reflect/Method;"
	literal := func(desc string) *objetoDalvik { return &objetoDalvik{clase:"Ljava/lang/Class;", campos:map[string]any{"Ljava/lang/Class;.$tipo":desc}} }
	bad := func(reason string) (any,bool,error) { return nil,true,fmt.Errorf("JNI reflection %s.%s%s: %s",owner,name,sig,reason) }
	classDesc := func() string {
		if c, ok := receiver.(nativearm64.GuestClass); ok && c.Name!="" {
			if strings.HasPrefix(c.Name,"[") || (len(c.Name)==1 && strings.Contains("ZBCSIJFDV",c.Name)) { return c.Name }
			return "L"+c.Name+";"
		}
		return claseDeLiteral(receiver)
	}
	if owner=="java/lang/Class" {
		if name=="getName" && sig=="()Ljava/lang/String;" {
			// Class literals returned in parameter arrays retain their DEX identity.
			if desc:=claseDeLiteral(receiver); desc!="" && len(args)==0 {
				return m.InvokeJNIClassLoaderMethod(owner,name,sig,nativearm64.GuestClass{Name:nombreClaseJNI(desc)},nil)
			}
		}
		var typ string
		switch { case name=="getConstructors" && sig=="()[Ljava/lang/reflect/Constructor;": typ=ctor
		case name=="getDeclaredMethods" && sig=="()[Ljava/lang/reflect/Method;": typ=method
		default:return nil,false,nil }
		desc:=classDesc()
		if len(args)!=0 || desc=="" || m.prog==nil {return bad("invalid class or arguments")}
		cl:=m.prog.clases[desc]
		if cl==nil {return bad("class metadata not loaded: "+desc)}
		keys:=[]string{}
		for k,met:=range cl.metodos { if met==nil {return bad("nil method metadata")}; if (typ==ctor && met.nombre=="<init>" && met.acceso&1!=0) || (typ==method && met.nombre!="<init>" && met.nombre!="<clinit>") {keys=append(keys,k)} }
		sort.Strings(keys)
		a:=&arregloDalvik{tipo:"["+typ}
		for _,k:=range keys { met:=cl.metodos[k]; a.datos=append(a.datos,&objetoDalvik{clase:typ,campos:map[string]any{"reflection.n156.owner":desc,"reflection.n156.name":met.nombre,"reflection.n156.proto":met.proto}}) }
		return a,true,nil
	}
	if owner!="java/lang/reflect/Constructor" && owner!="java/lang/reflect/Method" {return nil,false,nil}
	if !(name=="getModifiers" && sig=="()I" || name=="getParameterTypes" && sig=="()[Ljava/lang/Class;" || owner=="java/lang/reflect/Method" && (name=="getName" && sig=="()Ljava/lang/String;" || name=="getReturnType" && sig=="()Ljava/lang/Class;")) {return nil,false,nil}
	o,ok:=receiver.(*objetoDalvik)
	if !ok || o==nil || o.clase!="L"+owner+";" || len(args)!=0 || m.prog==nil {return bad("invalid member receiver or arguments")}
	desc,_:=o.campos["reflection.n156.owner"].(string); member,_:=o.campos["reflection.n156.name"].(string); proto,_:=o.campos["reflection.n156.proto"].(string)
	cl:=m.prog.clases[desc]; if cl==nil {return bad("member owner metadata not loaded")}; met:=cl.metodos[member+proto]; if met==nil {return bad("member metadata not loaded")}
	if (owner=="java/lang/reflect/Constructor")!=(met.nombre=="<init>") || met.nombre=="<clinit>" {return bad("member kind mismatch")}
	switch name {
	case "getModifiers":return int32(met.acceso & 0xffff),true,nil
	case "getName":return met.nombre,true,nil
	case "getReturnType":if met.retorno=="" {return bad("missing return type")};return literal(met.retorno),true,nil
	case "getParameterTypes":a:=&arregloDalvik{tipo:"[Ljava/lang/Class;"}; for _,typ:=range camposDelProto(met.proto) {a.datos=append(a.datos,literal(typ))}; return a,true,nil
	}
	return nil,false,nil
}

'''+anchor,1)
p.write_text(s)
t=root/'preview_native_test.go'; t.write_text(t.read_text()+'''
func TestN156DJNIReflectionMetadata(t *testing.T) {
 const desc="Ltest/Plugin;"
 methods:=map[string]*metodoDalvik{}
 for _,met:=range []*metodoDalvik{{nombre:"<init>",proto:"(I)V",retorno:"V",acceso:0x10001},{nombre:"<init>",proto:"()V",retorno:"V",acceso:2},{nombre:"<clinit>",proto:"()V",retorno:"V",acceso:8},{nombre:"foo",proto:"(ILjava/lang/String;)[I",retorno:"[I",acceso:9},{nombre:"foo",proto:"()V",retorno:"V",acceso:2}} {methods[met.nombre+met.proto]=met}
 m:=nuevaMaquina(&programaDalvik{clases:map[string]*claseDalvik{desc:{nombre:desc,metodos:methods}}},nil)
 class:=nativearm64.GuestClass{Name:"test/Plugin"}
 call:=func(owner,name,sig string,recv any) any {t.Helper();v,h,e:=m.InvokeJNIClassLoaderMethod(owner,name,sig,recv,nil);if !h||e!=nil {t.Fatalf("%s.%s: %v %t %v",owner,name,v,h,e)};return v}
 const C="java/lang/Class";const R="java/lang/reflect/Constructor";const M="java/lang/reflect/Method"
 ct:=call(C,"getConstructors","()[Ljava/lang/reflect/Constructor;",class).(*arregloDalvik)
 if len(ct.datos)!=1||call(R,"getModifiers","()I",ct.datos[0])!=int32(1) {t.Fatal(ct)}
 cp:=call(R,"getParameterTypes","()[Ljava/lang/Class;",ct.datos[0]).(*arregloDalvik)
 if len(cp.datos)!=1||call(C,"getName","()Ljava/lang/String;",cp.datos[0])!="int" {t.Fatal(cp)}
 ms:=call(C,"getDeclaredMethods","()[Ljava/lang/reflect/Method;",class).(*arregloDalvik)
 if len(ms.datos)!=2 {t.Fatal(ms)}
 for _,mem:=range ms.datos {if call(M,"getName","()Ljava/lang/String;",mem)!="foo" {t.Fatal(mem)}; p:=call(M,"getParameterTypes","()[Ljava/lang/Class;",mem).(*arregloDalvik);ret:=call(M,"getReturnType","()Ljava/lang/Class;",mem);switch call(M,"getModifiers","()I",mem){case int32(2):if len(p.datos)!=0||call(C,"getName","()Ljava/lang/String;",ret)!="void" {t.Fatal(p,ret)};case int32(9):if len(p.datos)!=2||call(C,"getName","()Ljava/lang/String;",p.datos[1])!="java.lang.String"||call(C,"getName","()Ljava/lang/String;",ret)!="[I" {t.Fatal(p,ret)};default:t.Fatal(mem)}}
 for _,bad:=range []any{nil,nativearm64.GuestClass{Name:"test/Unknown"},cadenaObjeto("wrong")} {if _,h,e:=m.InvokeJNIClassLoaderMethod(C,"getConstructors","()[Ljava/lang/reflect/Constructor;",bad,nil);!h||e==nil {t.Fatal("bad class accepted",bad)}}
 if _,h,e:=m.InvokeJNIClassLoaderMethod(R,"getModifiers","()I",ms.datos[0],nil);!h||e==nil {t.Fatal("method accepted as constructor")}
 if _,h,e:=m.InvokeJNIClassLoaderMethod(C,"getConstructors","()[Ljava/lang/reflect/Constructor;",class,[]any{1});!h||e==nil {t.Fatal("extra arg accepted")}
}
''')
