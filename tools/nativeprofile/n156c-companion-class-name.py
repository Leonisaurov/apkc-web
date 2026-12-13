#!/usr/bin/env python3
"""Route JNI Class.getName through the existing DEX Class reflection stub.
Do not synthesize a name from the method owner or bypass receiver validation.
"""
import pathlib,sys
p=pathlib.Path(sys.argv[1])/'preview.go'
s=p.read_text()
def one(old,new):
    global s
    assert s.count(old)==1,repr(old)
    s=s.replace(old,new,1)
one('case owner == "java/lang/Class" && name == "getClassLoader" && signature == "()Ljava/lang/ClassLoader;":','''case owner == "java/lang/Class" && ((name == "getClassLoader" && signature == "()Ljava/lang/ClassLoader;") || (name == "getName" && signature == "()Ljava/lang/String;")):''')
one('if !strings.HasPrefix(desc, "[") && len(desc) != 1 {','if !strings.HasPrefix(desc, "[") && !(len(desc) == 1 && strings.Contains("ZBCSIJFDV", desc)) {')
one('\treturn result, true, nil\n}\n\n// ReadJNIAsset','''    if name == "getName" {
        text, ok := textoDeStringJNI(result)
        if !ok { return nil, true, fmt.Errorf("Class.getName did not return a String") }
        return text, true, nil
    }
    return result, true, nil
}

// ReadJNIAsset''')
p.write_text(s)
p=p.with_name('preview_native_test.go')
with p.open('a') as f:
    f.write('''
func TestN156CJNIClassName(t *testing.T) {
    m:=nuevaMaquina(&programaDalvik{clases:map[string]*claseDalvik{}},nil)
    for _,c:=range []struct{identity,want string}{
        {"org/godotengine/godot/plugin/AndroidRuntimePlugin","org.godotengine.godot.plugin.AndroidRuntimePlugin"},
        {"pkg/Outer$Inner","pkg.Outer$Inner"},{"java/lang/String","java.lang.String"},
        {"[Ljava/lang/String;","[Ljava.lang.String;"},{"[[I","[[I"},{"I","int"},{"V","void"},{"A","A"},
    } {
        v,ok,e:=m.InvokeJNIClassLoaderMethod("java/lang/Class","getName","()Ljava/lang/String;",nativearm64.GuestClass{Name:c.identity},nil)
        if !ok||e!=nil||v!=c.want {t.Fatalf("class name %+v: %v %t %v",c,v,ok,e)}
    }
    for _,bad:=range []any{nil,nativearm64.GuestClass{},cadenaObjeto("not a class")} {
        if _,ok,e:=m.InvokeJNIClassLoaderMethod("java/lang/Class","getName","()Ljava/lang/String;",bad,nil);!ok||e==nil {t.Fatalf("invalid class receiver accepted: %v",bad)}
    }
    if _,ok,e:=m.InvokeJNIClassLoaderMethod("java/lang/Class","getName","()Ljava/lang/String;",nativearm64.GuestClass{Name:"java/lang/String"},[]any{int32(1)});!ok||e==nil {t.Fatal("unexpected argument accepted")}
    if _,ok,e:=m.InvokeJNIClassLoaderMethod("java/lang/Class","getName","()I",nativearm64.GuestClass{Name:"java/lang/String"},nil);ok||e!=nil {t.Fatal("wrong method signature handled")}
}
''')
