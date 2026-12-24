package nativearm64

import "testing"

func TestN14AudioUnavailableIsOptInProviderScoped(t *testing.T) {
	t.Setenv("APKC_NATIVE_AUDIO_UNAVAILABLE","")
	g,e:=NewGuest(26);if e!=nil{t.Fatal(e)}
	req:=ImportRequirement{Name:"slCreateEngine",Library:"libOpenSLES.so"}
	if g.audioUnavailableImport(req,nil){t.Fatal("default must execute real Android audio")}
	t.Setenv("APKC_NATIVE_AUDIO_UNAVAILABLE","1")
	g,e=NewGuest(26);if e!=nil{t.Fatal(e)}
	if !g.audioUnavailableImport(req,nil)||!g.audioUnavailableImport(ImportRequirement{Name:"slCreateEngine"},[]string{"libOpenSLES.so"}){t.Fatal("explicit policy did not bind")}
	if g.audioUnavailableImport(ImportRequirement{Name:"slCreateEngine",Library:"libother.so"},[]string{"libOpenSLES.so"})||g.audioUnavailableImport(ImportRequirement{Name:"SL_IID_ENGINE",Library:"libOpenSLES.so"},nil){t.Fatal("incorrect provider or data symbol intercepted")}
	p:=uint64(probeHeap+0x100)
	if e=g.memory.WriteUint(p,8,0x12345678);e!=nil{t.Fatal(e)}
	v,e:=g.Call(g.stub("audio-unavailable:slCreateEngine"),[]uint64{p,0,0,0,0,0},nil)
	if e!=nil||v!=4{t.Fatal(v,e)}
	if v,e:=g.memory.ReadUint(p,8);e!=nil||v!=0{t.Fatal(v,e)}
	v,e=g.Call(g.stub("audio-unavailable:slCreateEngine"),[]uint64{0,0,0,0,0,0},nil)
	if e!=nil||v!=2{t.Fatal(v,e)}
}
