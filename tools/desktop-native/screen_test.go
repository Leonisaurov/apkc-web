package main

import (
	"math"
	"testing"
)

func TestPhoneFitPreservesSelectedAspectAndBounds(t *testing.T) {
	for _, c := range []struct {
		base screenSize
		w, h int
	}{
		{screenSize{360, 640}, 1072, 876},
		{screenSize{411, 823}, 1072, 876},
		{screenSize{1600, 2000}, 3000, 4000},
	} {
		fitted := fitScreen(c.base, c.w, c.h)
		if !fitted.valid() || fitted.Width > c.w || fitted.Height > c.h {
			t.Fatalf("invalid fit %+v within %dx%d", fitted, c.w, c.h)
		}
		if math.Abs(float64(fitted.Width)/float64(fitted.Height)-float64(c.base.Width)/float64(c.base.Height)) > 0.005 {
			t.Fatalf("aspect ratio changed %+v -> %+v", c.base, fitted)
		}
	}
	a := frontend{screen: screenSize{411, 823}, fullscreen: true, phoneScreen: screenSize{500, 1000}}
	if a.displaySize() != a.phoneScreen {
		t.Fatal("phone fit unused")
	}
	a.fullscreen = false
	if a.displaySize() != a.screen || a.screen != (screenSize{411, 823}) {
		t.Fatal("saved device settings changed")
	}
}
