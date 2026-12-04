package nativearm64

import (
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
	image, version, err := runtime.LoadLibrary("libtermux.so", data)
	if err != nil {
		t.Fatal(err)
	}
	if version != 0 {
		t.Fatalf("libtermux.so has no JNI_OnLoad and should report version zero, got %#x", version)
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
	ptyFD, err := runtime.OpenVirtualPTY()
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
	t.Logf("Termux 0.118.3 libtermux.so loaded: %d bytes, RELA relative/globdat/jump-slot=%d/%d/%d, JNI exports=%d; JNI_close ran %d instructions and closed fd %d; JNI_setPtyWindowSize stored %dx%d (%dx%d px); JNI_setPtyUTF8Mode set IUTF8",
		len(data), image.Relocations.Relative, image.Relocations.GlobDat, image.Relocations.JumpSlot,
		len(wanted), closeInstructionCount, fd, columns, rows, xPixels, yPixels)
}

func contieneImport(imports []string, wanted string) bool {
	for _, name := range imports {
		if name == wanted {
			return true
		}
	}
	return false
}
