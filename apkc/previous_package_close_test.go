package main

import (
	"errors"
	"io"
	"os"
	"testing"
)

type failingPackageCloser struct{}

func (failingPackageCloser) Close() error { return io.ErrUnexpectedEOF }
func TestPreviousPackageCloseBeforeReplacementIdempotent(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "previous")
	if err != nil {
		t.Fatal(err)
	}
	p := &previousPackage{file: f, closers: []io.Closer{failingPackageCloser{}}}
	if err := p.Close(); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("first close: %v", err)
	}
	if p.file != nil || len(p.closers) != 0 {
		t.Fatal("live descriptor after close")
	}
	if _, err := f.Stat(); err == nil {
		t.Fatal("actual file remained open")
	}
	if err := p.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
}
