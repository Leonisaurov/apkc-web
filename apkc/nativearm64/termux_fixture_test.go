package nativearm64

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"testing"
)

const termuxJNIAndroidARM64SHA256 = "41fad4b73caa033dc4b3de113f743efbd0039af6889ae7dd40ecb739fef17242"

func TestBionicStandardStreamsAreOpaqueGuestDataCells(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	for index, name := range []string{"stdin", "stdout", "stderr"} {
		address, ok := platformDataSymbolAddress(name)
		if !ok {
			t.Fatalf("Bionic %s data symbol is not mapped", name)
		}
		value, err := runtime.memory.ReadUint(address, 8)
		if err != nil {
			t.Fatalf("read Bionic %s cell: %v", name, err)
		}
		want := probePlatformFileBase + uint64(index)*0x100
		if value != want {
			t.Errorf("Bionic %s cell=%#x, want opaque guest FILE token %#x", name, value, want)
		}
	}
}

func TestBionicCloseUsesOnlyGuestFileDescriptors(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	fd, err := runtime.OpenVirtualFileDescriptor("test-pipe")
	if err != nil {
		t.Fatal(err)
	}
	result, err := runtime.Call(runtime.stub("close"), []uint64{uint64(fd)}, nil)
	if err != nil || result != 0 || runtime.VirtualFileDescriptorOpen(fd) {
		t.Fatalf("close(%d) result=%#x open=%v err=%v", fd, result, runtime.VirtualFileDescriptorOpen(fd), err)
	}
	result, err = runtime.Call(runtime.stub("close"), []uint64{uint64(fd)}, nil)
	if err != nil || result != 0xffffffff {
		t.Fatalf("second close(%d) result=%#x, want -1, err=%v", fd, result, err)
	}
	errnoPointer, err := runtime.Call(runtime.stub("__errno"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	errno, err := runtime.memory.ReadUint(errnoPointer, 4)
	if err != nil || errno != 9 { // EBADF
		t.Fatalf("guest errno=%d, want EBADF (9), err=%v", errno, err)
	}
}

func TestBionicPTYWindowSizeIoctlsUseGuestMemory(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	fd, err := runtime.OpenVirtualPTY()
	if err != nil {
		t.Fatal(err)
	}
	address, err := runtime.allocate(8)
	if err != nil {
		t.Fatal(err)
	}
	winsize := make([]byte, 8)
	binary.LittleEndian.PutUint16(winsize[0:], 37)  // rows
	binary.LittleEndian.PutUint16(winsize[2:], 113) // columns
	binary.LittleEndian.PutUint16(winsize[4:], 452) // x pixels
	binary.LittleEndian.PutUint16(winsize[6:], 296) // y pixels
	if err := runtime.memory.Write(address, winsize); err != nil {
		t.Fatal(err)
	}
	result, err := runtime.Call(runtime.stub("ioctl"), []uint64{uint64(fd), guestTIOCSWINSZ, address}, nil)
	if err != nil || result != 0 {
		t.Fatalf("ioctl(TIOCSWINSZ)=%#x, err=%v", result, err)
	}
	rows, columns, xPixels, yPixels, ok := runtime.VirtualPTYWindowSize(fd)
	if !ok || rows != 37 || columns != 113 || xPixels != 452 || yPixels != 296 {
		t.Fatalf("stored PTY winsize=(%d,%d,%d,%d), ok=%v", rows, columns, xPixels, yPixels, ok)
	}
	if err := runtime.memory.Write(address, make([]byte, 8)); err != nil {
		t.Fatal(err)
	}
	result, err = runtime.Call(runtime.stub("ioctl"), []uint64{uint64(fd), guestTIOCGWINSZ, address}, nil)
	if err != nil || result != 0 {
		t.Fatalf("ioctl(TIOCGWINSZ)=%#x, err=%v", result, err)
	}
	got := make([]byte, 8)
	err = runtime.memory.Read(address, got)
	if err != nil || binary.LittleEndian.Uint16(got[0:2]) != 37 || binary.LittleEndian.Uint16(got[2:4]) != 113 ||
		binary.LittleEndian.Uint16(got[4:6]) != 452 || binary.LittleEndian.Uint16(got[6:8]) != 296 {
		t.Fatalf("readback PTY winsize=%v, err=%v", got, err)
	}
	if err := runtime.SetVirtualPTYWindowSize(fd, 31, 97, 776, 496); err != nil {
		t.Fatalf("host-side PTY resize: %v", err)
	}
	if err := runtime.memory.Write(address, make([]byte, 8)); err != nil {
		t.Fatal(err)
	}
	result, err = runtime.Call(runtime.stub("ioctl"), []uint64{uint64(fd), guestTIOCGWINSZ, address}, nil)
	if err != nil || result != 0 {
		t.Fatalf("ioctl(TIOCGWINSZ) after host-side resize=%#x, err=%v", result, err)
	}
	if err := runtime.memory.Read(address, got); err != nil || binary.LittleEndian.Uint16(got[0:2]) != 31 ||
		binary.LittleEndian.Uint16(got[2:4]) != 97 || binary.LittleEndian.Uint16(got[4:6]) != 776 ||
		binary.LittleEndian.Uint16(got[6:8]) != 496 {
		t.Fatalf("ioctl(TIOCGWINSZ) did not observe frontend resize: %v, err=%v", got, err)
	}
	if err := runtime.SetVirtualPTYWindowSize(0xffffffff, 1, 1, 0, 0); err == nil {
		t.Fatal("host-side PTY resize accepted a closed guest fd")
	}
	result, err = runtime.Call(runtime.stub("ioctl"), []uint64{uint64(fd), 0x1234, address}, nil)
	if err != nil || result != 0xffffffff {
		t.Fatalf("unsupported PTY ioctl=%#x, want -1; err=%v", result, err)
	}
	errnoPointer, err := runtime.Call(runtime.stub("__errno"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	errno, err := runtime.memory.ReadUint(errnoPointer, 4)
	if err != nil || errno != 25 { // ENOTTY
		t.Fatalf("unsupported ioctl errno=%d, want ENOTTY (25); err=%v", errno, err)
	}
	result, err = runtime.Call(runtime.stub("ioctl"), []uint64{uint64(fd), guestTIOCSWINSZ, 0xfffffffffffffff0}, nil)
	if err != nil || result != 0xffffffff {
		t.Fatalf("ioctl(TIOCSWINSZ, invalid pointer)=%#x, want -1; err=%v", result, err)
	}
	errno, err = runtime.memory.ReadUint(errnoPointer, 4)
	if err != nil || errno != 14 { // EFAULT
		t.Fatalf("invalid ioctl pointer errno=%d, want EFAULT (14); err=%v", errno, err)
	}
	result, err = runtime.Call(runtime.stub("ioctl"), []uint64{0xffffffff, guestTIOCSWINSZ, address}, nil)
	if err != nil || result != 0xffffffff {
		t.Fatalf("ioctl(invalid fd)=%#x, want -1; err=%v", result, err)
	}
	errno, err = runtime.memory.ReadUint(errnoPointer, 4)
	if err != nil || errno != 9 { // EBADF
		t.Fatalf("invalid ioctl fd errno=%d, want EBADF (9); err=%v", errno, err)
	}
	termiosAddress, err := runtime.allocate(guestTermiosSize)
	if err != nil {
		t.Fatal(err)
	}
	termios := make([]byte, guestTermiosSize)
	binary.LittleEndian.PutUint32(termios[0:4], 0x200)
	if err := runtime.memory.Write(termiosAddress, termios); err != nil {
		t.Fatal(err)
	}
	result, err = runtime.Call(runtime.stub("ioctl"), []uint64{uint64(fd), guestTCSETS, termiosAddress}, nil)
	if err != nil || result != 0 || runtime.fileDescriptors[fd].pty.inputFlags != 0x200 {
		t.Fatalf("ioctl(TCSETS)=%#x input flags=%#x err=%v", result,
			runtime.fileDescriptors[fd].pty.inputFlags, err)
	}
	if err := runtime.memory.Write(termiosAddress, make([]byte, guestTermiosSize)); err != nil {
		t.Fatal(err)
	}
	result, err = runtime.Call(runtime.stub("ioctl"), []uint64{uint64(fd), guestTCGETS, termiosAddress}, nil)
	if err != nil || result != 0 {
		t.Fatalf("ioctl(TCGETS)=%#x, err=%v", result, err)
	}
	if err := runtime.memory.Read(termiosAddress, termios); err != nil || binary.LittleEndian.Uint32(termios[0:4]) != 0x200 {
		t.Fatalf("ioctl(TCGETS) flags=%#x, err=%v", binary.LittleEndian.Uint32(termios[0:4]), err)
	}
}

func TestBionicPTYReadWriteQueuesAreBoundedAndGuestOwned(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	masterFD, slaveFD, err := runtime.OpenVirtualPTYPair()
	if err != nil {
		t.Fatal(err)
	}
	buffer := probeStack
	input := []byte("ls -la\r")
	if err := runtime.memory.Write(buffer, input); err != nil {
		t.Fatal(err)
	}
	result, err := runtime.Call(runtime.stub("write"), []uint64{uint64(masterFD), buffer, uint64(len(input))}, nil)
	if err != nil || result != uint64(len(input)) {
		t.Fatalf("write(master)=%d, err=%v", result, err)
	}
	result, err = runtime.Call(runtime.stub("read"), []uint64{uint64(slaveFD), buffer, uint64(len(input))}, nil)
	got := make([]byte, len(input))
	if err != nil || result != uint64(len(input)) || runtime.memory.Read(buffer, got) != nil || !bytes.Equal(got, input) {
		t.Fatalf("slave read=%q (%d bytes), want %q; err=%v", got, result, input, err)
	}
	output := []byte("Termux virtual\r\n")
	if err := runtime.memory.Write(buffer, output); err != nil {
		t.Fatal(err)
	}
	result, err = runtime.Call(runtime.stub("write"), []uint64{uint64(slaveFD), buffer, uint64(len(output))}, nil)
	if err != nil || result != uint64(len(output)) {
		t.Fatalf("write(slave)=%d, err=%v", result, err)
	}
	result, err = runtime.Call(runtime.stub("read"), []uint64{uint64(masterFD), buffer, uint64(len(output))}, nil)
	got = make([]byte, len(output))
	if err != nil || result != uint64(len(output)) || runtime.memory.Read(buffer, got) != nil || !bytes.Equal(got, output) {
		t.Fatalf("master read=%q (%d bytes), want %q; err=%v", got, result, output, err)
	}
	result, err = runtime.Call(runtime.stub("read"), []uint64{uint64(masterFD), buffer, 1}, nil)
	if err != nil || result != 0xffffffff {
		t.Fatalf("empty PTY read=%#x, want -1; err=%v", result, err)
	}
	errnoPointer, err := runtime.Call(runtime.stub("__errno"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	errno, err := runtime.memory.ReadUint(errnoPointer, 4)
	if err != nil || errno != 11 { // EAGAIN
		t.Fatalf("empty PTY read errno=%d, want EAGAIN (11); err=%v", errno, err)
	}
	result, err = runtime.Call(runtime.stub("write"), []uint64{uint64(masterFD), 0xfffffffffffffff0, 1}, nil)
	if err != nil || result != 0xffffffff {
		t.Fatalf("write(invalid guest pointer)=%#x, want -1; err=%v", result, err)
	}
	errno, err = runtime.memory.ReadUint(errnoPointer, 4)
	if err != nil || errno != 14 { // EFAULT
		t.Fatalf("invalid PTY write errno=%d, want EFAULT (14); err=%v", errno, err)
	}
	if err := runtime.memory.Write(buffer, []byte("x")); err != nil {
		t.Fatal(err)
	}
	payload := bytes.Repeat([]byte("x"), maxGuestPTYQueueBytes/2+1)
	if err := runtime.memory.Write(buffer, payload); err != nil {
		t.Fatal(err)
	}
	result, err = runtime.Call(runtime.stub("write"), []uint64{uint64(masterFD), buffer, uint64(len(payload))}, nil)
	if err != nil || result != uint64(len(payload)) {
		t.Fatalf("first bounded PTY write=%d, want %d; err=%v", result, len(payload), err)
	}
	result, err = runtime.Call(runtime.stub("write"), []uint64{uint64(masterFD), buffer, uint64(len(payload))}, nil)
	wantPartial := uint64(maxGuestPTYQueueBytes - len(payload))
	if err != nil || result != wantPartial || len(runtime.fileDescriptors[masterFD].pty.toSlave) != maxGuestPTYQueueBytes {
		t.Fatalf("second bounded PTY write=%d, queue=%d, want partial %d and queue %d; err=%v",
			result, len(runtime.fileDescriptors[masterFD].pty.toSlave), wantPartial, maxGuestPTYQueueBytes, err)
	}
	result, err = runtime.Call(runtime.stub("write"), []uint64{uint64(masterFD), buffer, 1}, nil)
	if err != nil || result != 0xffffffff {
		t.Fatalf("full PTY write=%#x, want -1; err=%v", result, err)
	}
	errno, err = runtime.memory.ReadUint(errnoPointer, 4)
	if err != nil || errno != 11 {
		t.Fatalf("full PTY write errno=%d, want EAGAIN (11); err=%v", errno, err)
	}
	result, err = runtime.Call(runtime.stub("read"), []uint64{uint64(slaveFD), 0xfffffffffffffff0, 1}, nil)
	if err != nil || result != 0xffffffff {
		t.Fatalf("read(invalid guest pointer)=%#x, want -1; err=%v", result, err)
	}
	errno, err = runtime.memory.ReadUint(errnoPointer, 4)
	if err != nil || errno != 14 || len(runtime.fileDescriptors[masterFD].pty.toSlave) != maxGuestPTYQueueBytes {
		t.Fatalf("invalid PTY read errno=%d, queued bytes=%d; want EFAULT (14) and unchanged queue; err=%v",
			errno, len(runtime.fileDescriptors[masterFD].pty.toSlave), err)
	}
	for _, call := range []struct {
		name string
		args []uint64
	}{
		{name: "read", args: []uint64{3, buffer, 1}},
		{name: "write", args: []uint64{3, buffer, 1}},
	} {
		result, err = runtime.Call(runtime.stub(call.name), call.args, nil)
		if err != nil || result != 0xffffffff {
			t.Fatalf("%s(closed fd)=%#x, want -1; err=%v", call.name, result, err)
		}
		errno, err = runtime.memory.ReadUint(errnoPointer, 4)
		if err != nil || errno != 9 { // EBADF
			t.Fatalf("%s(closed fd) errno=%d, want EBADF (9); err=%v", call.name, errno, err)
		}
	}
	regularFD, err := runtime.OpenVirtualFileDescriptor("regular")
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range []struct {
		name string
		args []uint64
	}{
		{name: "read", args: []uint64{uint64(regularFD), buffer, 1}},
		{name: "write", args: []uint64{uint64(regularFD), buffer, 1}},
	} {
		result, err = runtime.Call(runtime.stub(call.name), call.args, nil)
		if err != nil || result != 0xffffffff {
			t.Fatalf("%s(non-PTY fd)=%#x, want -1; err=%v", call.name, result, err)
		}
		errno, err = runtime.memory.ReadUint(errnoPointer, 4)
		if err != nil || errno != 95 { // ENOTSUP
			t.Fatalf("%s(non-PTY fd) errno=%d, want ENOTSUP (95); err=%v", call.name, errno, err)
		}
	}
}

func TestBionicWaitpidReapsRegisteredGuestChild(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := runtime.RegisterVirtualChild(37)
	if err != nil {
		t.Fatal(err)
	}
	statusPointer := probeStack
	result, err := runtime.Call(runtime.stub("waitpid"), []uint64{uint64(pid), statusPointer, 0}, nil)
	if err != nil || result != uint64(pid) {
		t.Fatalf("waitpid(%d)=%d, want pid; err=%v", pid, result, err)
	}
	status, err := runtime.memory.ReadUint(statusPointer, 4)
	if err != nil || status != 37<<8 {
		t.Fatalf("waitpid status=%#x, want exit 37 encoded as %#x; err=%v", status, 37<<8, err)
	}
	if _, exists := runtime.processes[pid]; exists {
		t.Fatalf("waitpid did not reap guest process %d", pid)
	}

	pid, err = runtime.RegisterVirtualChild(9)
	if err != nil {
		t.Fatal(err)
	}
	result, err = runtime.Call(runtime.stub("waitpid"), []uint64{uint64(pid), 0xfffffffffffffff0, 0}, nil)
	if err != nil || result != 0xffffffff {
		t.Fatalf("waitpid(invalid status)=%#x, want -1; err=%v", result, err)
	}
	errnoPointer, err := runtime.Call(runtime.stub("__errno"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	errno, err := runtime.memory.ReadUint(errnoPointer, 4)
	if err != nil || errno != 14 {
		t.Fatalf("waitpid invalid status errno=%d, want EFAULT (14); err=%v", errno, err)
	}
	if _, exists := runtime.processes[pid]; !exists {
		t.Fatalf("waitpid with invalid status reaped guest process %d", pid)
	}
	result, err = runtime.Call(runtime.stub("waitpid"), []uint64{uint64(pid), 0, uint64(guestWaitNoHang)}, nil)
	if err != nil || result != uint64(pid) {
		t.Fatalf("waitpid(WNOHANG)=%d, want completed pid %d; err=%v", result, pid, err)
	}
	result, err = runtime.Call(runtime.stub("waitpid"), []uint64{uint64(pid), 0, 0}, nil)
	if err != nil || result != 0xffffffff {
		t.Fatalf("waitpid(reaped child)=%#x, want -1; err=%v", result, err)
	}
	errno, err = runtime.memory.ReadUint(errnoPointer, 4)
	if err != nil || errno != 10 { // ECHILD
		t.Fatalf("waitpid reaped child errno=%d, want ECHILD (10); err=%v", errno, err)
	}
}

func TestGuestCallPlacesAAPCS64OverflowArgumentsOnGuestStack(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	entry := probeStubBase + 0xf0000
	// ldr x0, [sp]; ret — return the ninth integer/pointer argument.
	if err := runtime.memory.WriteUint(entry, 4, 0xf94003e0); err != nil {
		t.Fatal(err)
	}
	if err := runtime.memory.WriteUint(entry+4, 4, 0xd65f03c0); err != nil {
		t.Fatal(err)
	}
	arguments := []uint64{1, 2, 3, 4, 5, 6, 7, 8, 9}
	result, err := runtime.Call(entry, arguments, nil)
	if err != nil || result != 9 {
		t.Fatalf("guest call returned %#x, want ninth AAPCS64 argument 9; err=%v", result, err)
	}
}

func TestBionicStrdupUsesOnlyGuestHeapAndMemory(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	input := probeStack + 0x200
	if err := writeCString(runtime.memory, input, "termux-shell"); err != nil {
		t.Fatal(err)
	}
	copyPointer, err := runtime.Call(runtime.stub("strdup"), []uint64{input}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readCString(runtime.memory, copyPointer)
	if err != nil || got != "termux-shell" || copyPointer == input {
		t.Fatalf("strdup returned %q at %#x, want a copied guest string; err=%v", got, copyPointer, err)
	}
	if _, allocated := runtime.heapAllocs[copyPointer]; !allocated {
		t.Fatalf("strdup result %#x is not owned by the bounded guest heap", copyPointer)
	}
	if _, err := runtime.Call(runtime.stub("free"), []uint64{copyPointer}, nil); err != nil {
		t.Fatal(err)
	}
	if _, allocated := runtime.heapAllocs[copyPointer]; allocated {
		t.Fatalf("free did not release guest strdup allocation %#x", copyPointer)
	}
	result, err := runtime.Call(runtime.stub("strdup"), []uint64{probeStop + 0x1000}, nil)
	if err != nil || result != 0 {
		t.Fatalf("strdup(invalid pointer)=%#x, want null; err=%v", result, err)
	}
	errnoPointer, err := runtime.Call(runtime.stub("__errno"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	errno, err := runtime.memory.ReadUint(errnoPointer, 4)
	if err != nil || errno != 14 {
		t.Fatalf("strdup(invalid pointer) errno=%d, want EFAULT (14); err=%v", errno, err)
	}
}

func TestBionicVirtualPTMXOpensSlaveWithoutHostDescriptors(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	const pathBuffer = probeStack + 0x300
	if err := writeCString(runtime.memory, pathBuffer, "/dev/ptmx"); err != nil {
		t.Fatal(err)
	}
	masterResult, err := runtime.Call(runtime.stub("__open_2"), []uint64{pathBuffer, 0x802}, nil)
	if err != nil || masterResult < 64 {
		t.Fatalf("open(/dev/ptmx)=%d, want guest fd; err=%v", masterResult, err)
	}
	masterFD := int(masterResult)
	master := runtime.fileDescriptors[masterFD]
	if master.pty == nil || !master.pty.slaveLocked {
		t.Fatal("new PTMX master lacks a locked guest PTY slave")
	}
	ptyNumberPointer := pathBuffer + 0x100
	result, err := runtime.Call(runtime.stub("ioctl"), []uint64{masterResult, guestTIOCGPTN, ptyNumberPointer}, nil)
	if err != nil || result != 0 {
		t.Fatalf("ioctl(TIOCGPTN)=%d; err=%v", result, err)
	}
	ptyNumber, err := runtime.memory.ReadUint(ptyNumberPointer, 4)
	if err != nil || ptyNumber != uint64(master.pty.number) {
		t.Fatalf("TIOCGPTN=%d, want %d; err=%v", ptyNumber, master.pty.number, err)
	}
	ptsNamePointer := pathBuffer + 0x200
	result, err = runtime.Call(runtime.stub("ptsname_r"), []uint64{masterResult, ptsNamePointer, 64}, nil)
	if err != nil || result != 0 {
		t.Fatalf("ptsname_r=%d; err=%v", result, err)
	}
	ptsName, err := readCString(runtime.memory, ptsNamePointer)
	if err != nil || ptsName != fmt.Sprintf("/dev/pts/%d", ptyNumber) {
		t.Fatalf("ptsname_r returned %q, want /dev/pts/%d; err=%v", ptsName, ptyNumber, err)
	}
	if err := writeCString(runtime.memory, pathBuffer, ptsName); err != nil {
		t.Fatal(err)
	}
	result, err = runtime.Call(runtime.stub("__open_2"), []uint64{pathBuffer, 2}, nil)
	if err != nil || result != 0xffffffff {
		t.Fatalf("opening locked slave returned %#x, want -1; err=%v", result, err)
	}
	errnoPointer, err := runtime.Call(runtime.stub("__errno"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	errno, err := runtime.memory.ReadUint(errnoPointer, 4)
	if err != nil || errno != 13 { // EACCES
		t.Fatalf("opening locked slave errno=%d, want EACCES (13); err=%v", errno, err)
	}
	if _, err := runtime.Call(runtime.stub("grantpt"), []uint64{masterResult}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.Call(runtime.stub("unlockpt"), []uint64{masterResult}, nil); err != nil {
		t.Fatal(err)
	}
	slaveResult, err := runtime.Call(runtime.stub("__open_2"), []uint64{pathBuffer, 2}, nil)
	if err != nil || slaveResult < 64 {
		t.Fatalf("open(%s)=%d, want guest slave fd; err=%v", ptsName, slaveResult, err)
	}
	buffer := pathBuffer + 0x400
	input := []byte("echo virtual\r")
	if err := runtime.memory.Write(buffer, input); err != nil {
		t.Fatal(err)
	}
	result, err = runtime.Call(runtime.stub("write"), []uint64{masterResult, buffer, uint64(len(input))}, nil)
	if err != nil || result != uint64(len(input)) {
		t.Fatalf("PTMX write=%d, want %d; err=%v", result, len(input), err)
	}
	result, err = runtime.Call(runtime.stub("read"), []uint64{slaveResult, buffer, uint64(len(input))}, nil)
	output := make([]byte, len(input))
	if err != nil || result != uint64(len(input)) || runtime.memory.Read(buffer, output) != nil || !bytes.Equal(output, input) {
		t.Fatalf("PTY slave read=%q (%d), want %q; err=%v", output, result, input, err)
	}
}

func TestVirtualPTYOutputDrainsBoundedGuestQueue(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	masterFD, slaveFD, err := runtime.OpenVirtualPTYPair()
	if err != nil {
		t.Fatal(err)
	}
	const payload = "browser terminal output"
	buffer := probeStack
	if err := runtime.memory.Write(buffer, []byte(payload)); err != nil {
		t.Fatal(err)
	}
	if result, err := runtime.Call(runtime.stub("write"),
		[]uint64{uint64(slaveFD), buffer, uint64(len(payload))}, nil); err != nil || result != uint64(len(payload)) {
		t.Fatalf("write(slave)=%d, err=%v", result, err)
	}
	first, err := runtime.ReadVirtualPTYOutput(masterFD, 7)
	if err != nil || string(first) != "browser" {
		t.Fatalf("first host PTY drain=%q, err=%v", first, err)
	}
	second, err := runtime.ReadVirtualPTYOutput(masterFD, maxGuestPTYQueueBytes)
	if err != nil || string(second) != " terminal output" {
		t.Fatalf("second host PTY drain=%q, err=%v", second, err)
	}
	empty, err := runtime.ReadVirtualPTYOutput(masterFD, 1)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty host PTY drain=%q, err=%v", empty, err)
	}
	if _, err := runtime.ReadVirtualPTYOutput(masterFD, maxGuestPTYQueueBytes+1); err == nil {
		t.Fatal("host PTY drain accepted a length above the bounded guest queue")
	}
}

func TestVirtualShellPTYKeepsRunningChildUntilExitAndWaitpidReapsIt(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	masterFD, _, err := runtime.OpenVirtualPTYPair()
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.SetNextVirtualSubprocess(VirtualSubprocessRequest{
		Executable: "/system/bin/sh", WorkingDirectory: "/home/user",
		Arguments: []string{"sh", "-l"}, Environment: []string{"HOME=/home/user"},
	}); err != nil {
		t.Fatal(err)
	}
	runtime.subprocessPTYMasterFD = masterFD
	pidValue, err := runtime.Call(runtime.stub("fork"), nil, nil)
	if err != nil || pidValue < 1 {
		t.Fatalf("virtual fork returned pid=%d, err=%v", pidValue, err)
	}
	pid := int(pidValue)
	if !runtime.VirtualChildRunning(pid) {
		t.Fatalf("interactive child %d was not left running", pid)
	}
	const statusPointer = probeStack + 0x300
	if err := runtime.memory.WriteUint(statusPointer, 4, 0xa5a5a5a5); err != nil {
		t.Fatal(err)
	}
	result, err := runtime.Call(runtime.stub("waitpid"), []uint64{uint64(pid), statusPointer, uint64(guestWaitNoHang)}, nil)
	if err != nil || result != 0 {
		t.Fatalf("waitpid(WNOHANG)=%d, err=%v; want 0 while shell runs", result, err)
	}
	status, err := runtime.memory.ReadUint(statusPointer, 4)
	if err != nil || status != 0xa5a5a5a5 || !runtime.VirtualChildRunning(pid) {
		t.Fatalf("nonblocking wait changed status to %#x or reaped pid %d; err=%v", status, pid, err)
	}
	input := []byte("exit 3\r")
	if accepted, writeErr := runtime.WriteVirtualPTYInput(masterFD, input); writeErr != nil || accepted != len(input) {
		t.Fatalf("virtual PTY accepted %d/%d bytes, err=%v", accepted, len(input), writeErr)
	}
	result, err = runtime.Call(runtime.stub("waitpid"), []uint64{uint64(pid), statusPointer, 0}, nil)
	status, readErr := runtime.memory.ReadUint(statusPointer, 4)
	if err != nil || result != uint64(pid) || readErr != nil || status != 3<<8 || runtime.VirtualChildRunning(pid) {
		t.Fatalf("waitpid after shell exit=(%d,%#x), err=%v readErr=%v; want (%d,%#x) and reaped",
			result, status, err, readErr, pid, uint64(3<<8))
	}
	result, err = runtime.Call(runtime.stub("waitpid"), []uint64{uint64(pid), statusPointer, 0}, nil)
	if err != nil || result != 0xffffffff {
		t.Fatalf("second waitpid returned %#x, err=%v; want -1/ECHILD", result, err)
	}
}

func TestBionicCloseReleasesPTYAfterBothEndpointsClose(t *testing.T) {
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	masterFD, slaveFD, err := runtime.OpenVirtualPTYPair()
	if err != nil {
		t.Fatal(err)
	}
	ptyNumber := runtime.fileDescriptors[masterFD].pty.number
	close := func(fd int) {
		t.Helper()
		if result, callErr := runtime.Call(runtime.stub("close"), []uint64{uint64(fd)}, nil); callErr != nil || result != 0 {
			t.Fatalf("close(%d)=%d, err=%v", fd, result, callErr)
		}
	}
	close(masterFD)
	if runtime.ptys[ptyNumber] == nil {
		t.Fatal("closing the master removed a PTY while its slave endpoint was open")
	}
	close(slaveFD)
	if runtime.ptys[ptyNumber] != nil {
		t.Fatal("closing both endpoints left the guest PTY allocated")
	}
}

// TestRealTermuxARM64JNILibraryLoads verifies a published APK's actual JNI DSO. The APK is kept
// outside the repository; set APKC_TERMUX_ELF_FIXTURE to the extracted libtermux.so to run this
// integration check natively or under Go/WASM/Node.
func TestRealTermuxARM64JNILibraryLoads(t *testing.T) {
	path := os.Getenv("APKC_TERMUX_ELF_FIXTURE")
	if path == "" {
		t.Skip("set APKC_TERMUX_ELF_FIXTURE to lib/arm64-v8a/libtermux.so from Termux 0.118.3")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != termuxJNIAndroidARM64SHA256 {
		t.Fatalf("unexpected Termux JNI DSO SHA-256 %s", got)
	}
	runtime, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	sectionless := withoutELFSectionHeaders(data)
	image, version, err := runtime.LoadLibrary("libtermux.so", sectionless)
	if err != nil {
		t.Fatal(err)
	}
	if version != 0 {
		t.Fatalf("libtermux.so has no JNI_OnLoad and should report version zero, got %#x", version)
	}
	if image.SONAME != "libtermux.so" || !equalStrings(image.Needed, []string{"libc.so", "libm.so", "libstdc++.so", "libdl.so"}) {
		t.Fatalf("sectionless Termux DSO metadata: SONAME=%q NEEDED=%v", image.SONAME, image.Needed)
	}
	if image.Relocations.Relative != 3 || image.Relocations.GlobDat != 1 || image.Relocations.JumpSlot != 32 {
		t.Fatalf("unexpected Termux relocations: %+v", image.Relocations)
	}
	if !contieneImport(image.Imports, "stderr") {
		t.Fatalf("the Bionic stderr data import was not recorded: %v", image.Imports)
	}
	const stderrRelocationOffset = 0x2a98
	offset := uint64(stderrRelocationOffset) - image.MinVAddr
	if offset+8 > uint64(len(image.Memory)) {
		t.Fatalf("stderr relocation offset %#x lies outside guest image", stderrRelocationOffset)
	}
	if got := binary.LittleEndian.Uint64(image.Memory[offset : offset+8]); got != probePlatformGlobalBase+16 {
		t.Fatalf("relocated stderr=%#x, want guest data cell %#x", got, probePlatformGlobalBase+16)
	}
	wanted := []struct{ method, symbol string }{
		{"close", "Java_com_termux_terminal_JNI_close"},
		{"createSubprocess", "Java_com_termux_terminal_JNI_createSubprocess"},
		{"setPtyUTF8Mode", "Java_com_termux_terminal_JNI_setPtyUTF8Mode"},
		{"setPtyWindowSize", "Java_com_termux_terminal_JNI_setPtyWindowSize"},
		{"waitFor", "Java_com_termux_terminal_JNI_waitFor"},
	}
	for _, method := range wanted {
		resolved, ok, err := runtime.ResolveJavaNativeMethod("com/termux/terminal/JNI", method.method,
			"()V", []string{method.symbol})
		if err != nil || !ok || resolved.Entry == 0 || resolved.Library != "libtermux.so" {
			t.Fatalf("resolve Termux JNI %s: method=%+v ok=%v err=%v", method.method, resolved, ok, err)
		}
	}
	closeMethod, ok, err := runtime.ResolveJavaNativeMethod("com/termux/terminal/JNI", "close", "(I)V",
		[]string{"Java_com_termux_terminal_JNI_close"})
	if err != nil || !ok {
		t.Fatalf("resolve Termux JNI close: ok=%v err=%v", ok, err)
	}
	fd, err := runtime.OpenVirtualFileDescriptor("termux-pty")
	if err != nil {
		t.Fatal(err)
	}
	class := runtime.ClassRef("com/termux/terminal/JNI")
	_, err = runtime.Call(closeMethod.Entry, []uint64{runtime.JNIEnvHandle(), class, uint64(fd)}, nil)
	if err != nil || runtime.VirtualFileDescriptorOpen(fd) {
		t.Fatalf("Termux JNI_close should close virtual guest fd %d; open=%v err=%v",
			fd, runtime.VirtualFileDescriptorOpen(fd), err)
	}
	if runtime.InstructionCount() == 0 {
		t.Fatal("Termux JNI_close did not execute guest instructions")
	}
	closeInstructionCount := runtime.InstructionCount()
	ptyMethod, ok, err := runtime.ResolveJavaNativeMethod("com/termux/terminal/JNI", "setPtyWindowSize",
		"(IIIII)V", []string{"Java_com_termux_terminal_JNI_setPtyWindowSize"})
	if err != nil || !ok {
		t.Fatalf("resolve Termux JNI setPtyWindowSize: ok=%v err=%v", ok, err)
	}
	ptyFD, childFD, err := runtime.OpenVirtualPTYPair()
	if err != nil {
		t.Fatal(err)
	}
	_, err = runtime.Call(ptyMethod.Entry,
		[]uint64{runtime.JNIEnvHandle(), class, uint64(ptyFD), 37, 113, 452, 296}, nil)
	if err != nil {
		t.Fatalf("Termux JNI_setPtyWindowSize: %v", err)
	}
	rows, columns, xPixels, yPixels, ok := runtime.VirtualPTYWindowSize(ptyFD)
	if !ok || rows != 37 || columns != 113 || xPixels != 51076 || yPixels != 10952 {
		t.Fatalf("Termux JNI_setPtyWindowSize stored (%d,%d,%d,%d), ok=%v",
			rows, columns, xPixels, yPixels, ok)
	}
	utf8Method, ok, err := runtime.ResolveJavaNativeMethod("com/termux/terminal/JNI", "setPtyUTF8Mode",
		"(I)V", []string{"Java_com_termux_terminal_JNI_setPtyUTF8Mode"})
	if err != nil || !ok {
		t.Fatalf("resolve Termux JNI setPtyUTF8Mode: ok=%v err=%v", ok, err)
	}
	_, err = runtime.Call(utf8Method.Entry,
		[]uint64{runtime.JNIEnvHandle(), class, uint64(ptyFD)}, nil)
	if err != nil {
		t.Fatalf("Termux JNI_setPtyUTF8Mode: %v", err)
	}
	if got := runtime.fileDescriptors[ptyFD].pty.inputFlags; got != guestTermiosIUTF8 {
		t.Fatalf("Termux JNI_setPtyUTF8Mode input flags=%#x, want %#x", got, guestTermiosIUTF8)
	}
	buffer := probeStack
	input := []byte("pwd\r")
	if err := runtime.memory.Write(buffer, input); err != nil {
		t.Fatal(err)
	}
	result, err := runtime.Call(runtime.stub("write"), []uint64{uint64(ptyFD), buffer, uint64(len(input))}, nil)
	if err != nil || result != uint64(len(input)) {
		t.Fatalf("PTY master write=%d, want %d; err=%v", result, len(input), err)
	}
	result, err = runtime.Call(runtime.stub("read"), []uint64{uint64(childFD), buffer, uint64(len(input))}, nil)
	gotInput := make([]byte, len(input))
	if err != nil || result != uint64(len(input)) || runtime.memory.Read(buffer, gotInput) != nil || !bytes.Equal(gotInput, input) {
		t.Fatalf("PTY child read=%q (%d bytes), want %q; err=%v", gotInput, result, input, err)
	}
	t.Logf("Termux 0.118.3 libtermux.so loaded: %d bytes, RELA relative/globdat/jump-slot=%d/%d/%d, JNI exports=%d; JNI_close ran %d instructions and closed fd %d; JNI_setPtyWindowSize stored %dx%d (%dx%d px); JNI_setPtyUTF8Mode set IUTF8; virtual PTY transferred %q",
		len(data), image.Relocations.Relative, image.Relocations.GlobDat, image.Relocations.JumpSlot,
		len(wanted), closeInstructionCount, fd, columns, rows, xPixels, yPixels, gotInput)
}

func contieneImport(imports []string, wanted string) bool {
	for _, name := range imports {
		if name == wanted {
			return true
		}
	}
	return false
}
