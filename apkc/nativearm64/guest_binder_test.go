package nativearm64

import "testing"

func openTestBinder(t *testing.T) (*Guest, int) {
	t.Helper()
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	pathAddress := probeHeap + 0x100
	if err := g.memory.Write(pathAddress, append([]byte("/dev/binder"), 0)); err != nil {
		t.Fatal(err)
	}
	g.cpu.X[0] = pathAddress
	g.cpu.X[1] = linuxOReadWrite | linuxOCloexec
	if err := g.callImport(g.cpu, "__open_2"); err != nil {
		t.Fatal(err)
	}
	fd := int(int32(g.cpu.X[0]))
	if fd < 3 {
		t.Fatalf("open /dev/binder returned invalid fd %d", fd)
	}
	return g, fd
}

func TestN13BinderDeviceHandshake(t *testing.T) {
	g, fd := openTestBinder(t)
	guestFile, ok := g.fileDescriptors[fd]
	if !ok || guestFile.binder == nil || guestFile.kind != "binder" {
		t.Fatalf("guest descriptor %d is not Binder: %#v", fd, guestFile)
	}
	processFile := g.guestProcessState.openFiles[uint64(fd)]
	if processFile == nil || processFile.binder != guestFile.binder {
		t.Fatalf("Binder descriptor %d was not shared with Bionic syscalls", fd)
	}

	versionAddress := probeHeap + 0x200
	g.cpu.X[0], g.cpu.X[1], g.cpu.X[2] = uint64(fd), guestBinderIoctlVersion, versionAddress
	if err := g.callImport(g.cpu, "ioctl"); err != nil {
		t.Fatal(err)
	}
	version, err := g.memory.ReadUint(versionAddress, 4)
	if err != nil || version != uint64(guestBinderProtocolVersion) {
		t.Fatalf("BINDER_VERSION=%d err=%v, want %d", version, err, guestBinderProtocolVersion)
	}
	if guestFile.binder.protocolVersion != guestBinderProtocolVersion {
		t.Fatalf("protocol version state=%d", guestFile.binder.protocolVersion)
	}

	threadsAddress := probeHeap + 0x220
	if err := g.memory.WriteUint(threadsAddress, 4, 15); err != nil {
		t.Fatal(err)
	}
	g.cpu.X[0], g.cpu.X[1], g.cpu.X[2] = uint64(fd), guestBinderIoctlSetMaxThreads, threadsAddress
	if err := g.callImport(g.cpu, "ioctl"); err != nil {
		t.Fatal(err)
	}
	if guestFile.binder.maxThreads != 15 {
		t.Fatalf("BINDER_SET_MAX_THREADS=%d, want 15", guestFile.binder.maxThreads)
	}

	g.cpu.X[0], g.cpu.X[1], g.cpu.X[2] = uint64(fd), guestBinderIoctlWriteRead, 0
	if err := g.callImport(g.cpu, "ioctl"); err != nil {
		t.Fatal(err)
	}
	if g.cpu.X[0] != 0xffffffff {
		t.Fatalf("invalid BINDER_WRITE_READ header unexpectedly succeeded: %#x", g.cpu.X[0])
	}
	errno, err := g.memory.ReadUint(g.threadErrno(g.cpu), 4)
	if err != nil || errno != 14 {
		t.Fatalf("BINDER_WRITE_READ errno=%d err=%v, want EFAULT", errno, err)
	}

	g.cpu.X[0] = uint64(fd)
	if err := g.callImport(g.cpu, "close"); err != nil {
		t.Fatal(err)
	}
	if _, ok := g.fileDescriptors[fd]; ok {
		t.Fatalf("guest Binder descriptor %d survived close", fd)
	}
	if _, ok := g.guestProcessState.openFiles[uint64(fd)]; ok {
		t.Fatalf("Bionic Binder descriptor %d survived close", fd)
	}
}

func TestN13BinderReadOnlyTransactionMmap(t *testing.T) {
	g, fd := openTestBinder(t)
	g.cpu.X[0] = 0
	g.cpu.X[1] = guestBinderVMSize
	g.cpu.X[2] = 1 // PROT_READ
	g.cpu.X[3] = linuxMAPPrivate | linuxMAPNoReserve
	g.cpu.X[4] = uint64(fd)
	g.cpu.X[5] = 0
	g.cpu.X[8] = linuxSysMmap
	stop, err := handleProcessSyscallWithFilesystem(g.cpu, &g.guestProcessState, nil, "/")
	if err != nil || stop {
		t.Fatalf("Binder mmap stop=%v err=%v", stop, err)
	}
	base := g.cpu.X[0]
	binder := g.fileDescriptors[fd].binder
	if base == 0 || binder.mappedBase != base || binder.mappedSize != guestBinderVMSize {
		t.Fatalf("Binder mapping base=%#x state=%#v", base, binder)
	}
	if _, err := g.memory.ReadUint(base, 4); err != nil {
		t.Fatalf("Binder transaction window is not mapped: %v", err)
	}
}

func TestN13BinderMmapRejectsWritableOrAnonymousMappings(t *testing.T) {
	g, fd := openTestBinder(t)
	g.cpu.X[0] = 0
	g.cpu.X[1] = guestBinderVMSize
	g.cpu.X[2] = 3 // PROT_READ|PROT_WRITE is not the Binder mapping contract.
	g.cpu.X[3] = linuxMAPPrivate | linuxMAPNoReserve
	g.cpu.X[4] = uint64(fd)
	g.cpu.X[5] = 0
	g.cpu.X[8] = linuxSysMmap
	_, err := handleProcessSyscallWithFilesystem(g.cpu, &g.guestProcessState, nil, "/")
	if err != nil {
		t.Fatal(err)
	}
	if g.cpu.X[0] != ^uint64(21) {
		t.Fatalf("writable Binder mmap returned %#x, want -EINVAL", g.cpu.X[0])
	}
}
