package main

import "testing"

func TestDroppedAPK(t *testing.T) {
	for _, tc := range []struct {
		raw, path string
		ignored   int
		ok        bool
	}{
		{"# comment\r\nfile:///tmp/My%20App.apk\r\n", "/tmp/My App.apk", 0, true},
		{"file://localhost/tmp/UPPER.APK\nfile:///tmp/other.apk", "/tmp/UPPER.APK", 1, true},
		{"https://example.com/app.apk", "", 0, false},
		{"file://remote/tmp/foo.apk", "", 0, false},
		{"file:///tmp/foo.apk?x=1", "", 0, false},
		{"file:///tmp/foo.txt", "", 0, false},
		{"file:///tmp/app.aab", "/tmp/app.aab", 0, true},
		{"file:relative.apk", "", 0, false},
		{"file:///tmp/foo%00.apk", "", 0, false},
	} {
		got, n, e := droppedAPK(tc.raw)
		if (e == nil) != tc.ok || got != tc.path || n != tc.ignored {
			t.Errorf("%q => %q %d %v", tc.raw, got, n, e)
		}
	}
}
