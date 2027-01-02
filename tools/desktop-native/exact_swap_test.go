package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExactMethodSelectionAndSessionState(t *testing.T) {
	pkg := "org.apkc.review.swap"
	valid := "Lorg/apkc/review/swap/MainActivity;/value()Ljava/lang/String;"
	for _, sig := range []string{valid, "Lorg/apkc/review/swap/MainActivity;/run(Landroid/view/View;)V"} {
		if !validExactSignature(pkg, sig) {
			t.Fatal("valid signature rejected", sig)
		}
	}
	for _, sig := range []string{
		"Landroid/app/Activity;/onCreate()V", "Lorg/apkc/review/swap/MainActivity;",
		"Lorg/apkc/review/swap/MainActivity;/value", "Lorg/apkc/review/swap/MainActivity;/<init>()V",
		"Lorg/apkc/review/swap/MainActivity;/value()", valid + "\n", valid + "\x00",
		"Lorg/apkc/review/swap/MainActivity;/value()Ljava/lang/String;:evil",
	} {
		if validExactSignature(pkg, sig) {
			t.Fatal("incorrect signature allowed", sig)
		}
	}
	s := &session{}
	selector := pkg + ":" + valid
	for _, reset := range []string{exactUndoCommand, "--intercambiar", "--intercambiar-recursos", "--recrear"} {
		s.updateExactUndo([]string{exactSwapCommand, selector, "payload"})
		s.updateExactUndo([]string{"--pulsar", "id/run"})
		if s.exactUndo != selector {
			t.Fatal("ordinary click lost valid undo")
		}
		s.updateExactUndo([]string{reset})
		if s.exactUndo != "" {
			t.Fatal("stale exact undo after", reset)
		}
	}
	redacted := exactTraceArgs([]string{exactSwapCommand, selector, "secretpayload"})
	if strings.Contains(strings.Join(redacted, " "), "secretpayload") || redacted[1] != selector {
		t.Fatal("raw DEX in trace", redacted)
	}
}

func TestReadExactDexBounds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fixture.dex")
	raw := make([]byte, 112)
	copy(raw, "dex\n035\x00")
	if e := os.WriteFile(path, raw, 0600); e != nil {
		t.Fatal(e)
	}
	if b, e := readExactDex(path); e != nil || len(b) != len(raw) {
		t.Fatal(e)
	}
	if _, e := readExactDex(dir); e == nil {
		t.Fatal("directory accepted")
	}
	if e := os.WriteFile(path, []byte("dex\n035"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := readExactDex(path); e == nil {
		t.Fatal("short DEX accepted")
	}
	if e := os.WriteFile(path, make([]byte, exactDexLimit+1), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := readExactDex(path); e == nil {
		t.Fatal("oversized DEX accepted")
	}
}
