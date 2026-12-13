package nativearm64

import "testing"

func TestN13WorkerSharedBionicCredentials(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.initializeBionicGuestState(); err != nil {
		t.Fatal(err)
	}
	p, err := g.allocate(256)
	if err != nil {
		t.Fatal(err)
	}
	const code = 0x78000000
	if err = g.memory.Map(code, []byte{1, 0, 0, 0xd4, 0xc0, 3, 0x5f, 0xd6}); err != nil {
		t.Fatal(err)
	}
	for _, offset := range []uint64{128, 136} {
		g.cpu.X[0], g.cpu.X[1], g.cpu.X[2], g.cpu.X[3] = p+offset, 0, code, 0
		if err = g.threadCreate(g.cpu); err != nil || g.cpu.X[0] != 0 {
			t.Fatal(err, g.cpu.X[0])
		}
	}
	for _, pair := range []struct{ uid, gid uint32 }{{10000, 10000}, {10042, 10043}} {
		g.guestProcessState.GuestUID, g.guestProcessState.GuestGID = pair.uid, pair.gid
		for _, offset := range []uint64{128, 136} {
			id, err := g.memory.ReadUint(p+offset, 8)
			if err != nil {
				t.Fatal(err)
			}
			worker := g.threadByID(id).cpu
			for _, tc := range []struct{ number, want uint64 }{
				{linuxSysGetUID, uint64(pair.uid)},
				{linuxSysGetEUID, uint64(pair.uid)},
				{linuxSysGetGID, uint64(pair.gid)},
				{linuxSysGetEGID, uint64(pair.gid)},
			} {
				worker.PC = code
				worker.X[8], worker.X[0], worker.X[1] = tc.number, 0xdeadbeef, 0xcafebabe
				if e := worker.step(); e != nil || worker.X[0] != tc.want || worker.X[1] != 0xcafebabe {
					t.Fatalf("worker %d syscall %d: returned %d, X1=%x, err=%v, want %d", id, tc.number, worker.X[0], worker.X[1], e, tc.want)
				}
			}
		}
	}
}
