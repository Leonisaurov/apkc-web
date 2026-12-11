package nativearm64

import "testing"

func TestN9ExceptionDescribe(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	table, err := g.memory.ReadUint(g.JNIEnvHandle(), 8)
	if err != nil {
		t.Fatal(err)
	}
	fn, err := g.memory.ReadUint(table+16*8, 8)
	if err != nil || fn == 0 {
		t.Fatalf("slot16=%#x %v", fn, err)
	}
	g.SetPendingException("java/lang/ClassNotFoundException", "fixture/Missing")
	if err := g.callImport(g.cpu, "JNIEnv.ExceptionDescribe"); err != nil {
		t.Fatal(err)
	}
	if _, _, pending := g.PendingException(); pending {
		t.Fatal("describe did not clear")
	}
	logs := g.Logs()
	if len(logs) != 1 || logs[0].Tag != "JNI.ExceptionDescribe" || logs[0].Format != "java/lang/ClassNotFoundException: fixture/Missing" {
		t.Fatalf("logs=%+v", logs)
	}
	if err := g.callImport(g.cpu, "JNIEnv.ExceptionDescribe"); err != nil || len(g.Logs()) != 1 {
		t.Fatalf("empty describe %v", err)
	}
}
