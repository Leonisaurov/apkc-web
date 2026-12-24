package nativearm64

import "testing"

func TestN156ProgressObservation(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	entry := uint64(0x16100000)
	// mov x0,#7; nop; nop; nop; ret
	if e = g.memory.Map(entry, []byte{0xe0, 0, 0x80, 0xd2, 0x1f, 0x20, 0x03, 0xd5, 0x1f, 0x20, 0x03, 0xd5, 0x1f, 0x20, 0x03, 0xd5, 0xc0, 0x03, 0x5f, 0xd6}); e != nil {
		t.Fatal(e)
	}
	var samples []uint64
	g.cpu.progressInterval = 2
	g.cpu.progressObserver = func(c *CPU) {
		samples = append(samples, c.Steps)
		if c.X[0] != 7 {
			t.Fatal(c.X[0])
		}
	}
	v, _, e := g.CallWithFP(entry, nil, nil)
	if e != nil || v != 7 || g.cpu.Steps != 5 || len(samples) != 2 || samples[0] != 2 || samples[1] != 4 {
		t.Fatal(v, e, g.cpu.Steps, samples)
	}
	samples = nil
	g.cpu.progressObserver = nil
	v, _, e = g.CallWithFP(entry, nil, nil)
	if e != nil || v != 7 || g.cpu.Steps != 5 || len(samples) != 0 {
		t.Fatal(v, e, g.cpu.Steps, samples)
	}
}
