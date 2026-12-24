package main

import "testing"

func TestEnumSimpleProof(t *testing.T) {
	good := []string{
		"public enum X { A, B; }",
		"public enum X { /* token */ A, B, }",
	}
	for _, s := range good {
		n, e := pruebaEnumSimple(s, "X")
		if e != nil || len(n) != 2 {
			t.Fatalf("proof good failed: %v %v", n, e)
		}
	}
	for _, s := range []string{
		"enum X { A(1); X(int n) {} }",
		"enum X { A { public String toString(){return \"a\";} }; }",
		"enum X { A; X() {} }",
		"enum X { A, A; }",
	} {
		if _, e := pruebaEnumSimple(s, "X"); e == nil {
			t.Fatalf("unproved enum accepted: %q", s)
		}
	}
}

func TestEnumOwnerFromSource(t *testing.T) {
	name, e := enumOwnerFromSource("X.java", "package demo.pkg;\npublic enum X { A }")
	if e != nil || name != "demo.pkg.X" {
		t.Fatalf("owner invalid: %q %v", name, e)
	}
	for _, s := range []string{
		"package demo.pkg;\nclass A { public enum X { A } }",
		"package demo.pkg;\npublic enum Y { A }",
		"public enum X { A }",
	} {
		if _, e := enumOwnerFromSource("X.java", s); e == nil {
			t.Fatalf("unproven owner accepted %q", s)
		}
	}
}
