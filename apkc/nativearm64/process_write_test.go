package nativearm64

import (
	"bytes"
	"fmt"
	"io/fs"
	"testing"
)

type testWritableProcessFiles struct {
	files       map[string][]byte
	modes       map[string]uint32
	directories map[string]bool
}

func (files *testWritableProcessFiles) ReadFile(path string) ([]byte, error) {
	return files.ReadProcessFile(path)
}

func (files *testWritableProcessFiles) ReadProcessFile(path string) ([]byte, error) {
	contents, ok := files.files[path]
	if !ok {
		return nil, fmt.Errorf("guest path %q: %w", path, fs.ErrNotExist)
	}
	return append([]byte(nil), contents...), nil
}

func (files *testWritableProcessFiles) Stat(path string) (VirtualPathInfo, error) {
	if files.directories[path] {
		return VirtualPathInfo{IsDir: true, Mode: 0x4000 | 0o755}, nil
	}
	contents, ok := files.files[path]
	if !ok {
		return VirtualPathInfo{}, fmt.Errorf("guest path %q: %w", path, fs.ErrNotExist)
	}
	mode := files.modes[path]
	if mode == 0 {
		mode = 0o644
	}
	return VirtualPathInfo{Size: uint64(len(contents)), Mode: 0x8000 | mode}, nil
}

func (files *testWritableProcessFiles) WriteProcessFile(path string, contents []byte, mode uint32) error {
	files.files[path] = append([]byte(nil), contents...)
	files.modes[path] = mode
	return nil
}

func TestProcessOpenAtKeepsReadOnlyGuestFilesystemReadOnly(t *testing.T) {
	const pathAddress = uint64(0x1000)
	memory := NewMemory()
	if err := memory.Map(pathAddress, make([]byte, 0x1000)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(pathAddress, []byte("/data/app/files/notes.txt\x00")); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	filesystem := testVirtualFiles{"/data/app/files/notes.txt": []byte("read-only")}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysOpenAt, linuxATFDCWD, pathAddress, linuxOWriteOnly
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil || cpu.X[0] != ^uint64(29) {
		t.Fatalf("write open on read-only VFS=%#x stop=%v err=%v; want -EROFS", cpu.X[0], stop, err)
	}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysOpenAt, linuxATFDCWD, pathAddress, 0
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil || cpu.X[0] != 3 {
		t.Fatalf("read open on read-only VFS=%#x stop=%v err=%v; want fd 3", cpu.X[0], stop, err)
	}
}

func TestProcessOpenAtReportsDirectoryAsEISDIR(t *testing.T) {
	const pathAddress = uint64(0x1000)
	memory := NewMemory()
	if err := memory.Map(pathAddress, make([]byte, 0x1000)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(pathAddress, []byte("/data/app/files\x00")); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	filesystem := &testWritableProcessFiles{
		files: make(map[string][]byte), modes: make(map[string]uint32),
		directories: map[string]bool{"/data/app/files": true},
	}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysOpenAt, linuxATFDCWD, pathAddress, 0
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app"); stop || err != nil || cpu.X[0] != ^uint64(20) {
		t.Fatalf("openat(directory)=%#x stop=%v err=%v; want -EISDIR", cpu.X[0], stop, err)
	}
}

func TestProcessOpenWriteCreateTruncateAppendAndAccessModes(t *testing.T) {
	const (
		pathAddress = uint64(0x1000)
		buffer      = uint64(0x2000)
	)
	memory := NewMemory()
	if err := memory.Map(pathAddress, make([]byte, 0x2000)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(pathAddress, []byte("/data/app/files/out.txt\x00")); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(buffer, []byte("new")); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	filesystem := &testWritableProcessFiles{
		files: map[string][]byte{"/data/app/files/out.txt": []byte("old")},
		modes: make(map[string]uint32),
	}
	result := &ProcessResult{}
	call := func(number uint64, registers ...uint64) uint64 {
		cpu.X[8] = number
		for index := range cpu.X[:6] {
			cpu.X[index] = 0
		}
		for index, value := range registers {
			cpu.X[index] = value
		}
		if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil {
			t.Fatalf("syscall %d stop=%v err=%v", number, stop, err)
		}
		return cpu.X[0]
	}

	fd := call(linuxSysOpenAt, linuxATFDCWD, pathAddress, linuxOWriteOnly|linuxOTrunc, 0)
	if fd != 3 || len(filesystem.files["/data/app/files/out.txt"]) != 0 {
		t.Fatalf("truncate open fd=%d contents=%q", fd, filesystem.files["/data/app/files/out.txt"])
	}
	if got := call(linuxSysRead, fd, buffer, 1); got != ^uint64(8) {
		t.Fatalf("read from write-only fd = %#x, want -EBADF", got)
	}
	if got := call(linuxSysWrite, fd, buffer, 3); got != 3 {
		t.Fatalf("write returned %#x, want 3", got)
	}
	if got := call(linuxSysClose, fd); got != 0 {
		t.Fatalf("close returned %#x, want 0", got)
	}
	if got := string(filesystem.files["/data/app/files/out.txt"]); got != "new" {
		t.Fatalf("written contents=%q, want new", got)
	}

	fd = call(linuxSysOpenAt, linuxATFDCWD, pathAddress, linuxOWriteOnly|linuxOAppend, 0)
	if fd != 3 {
		t.Fatalf("append open fd=%d, want 3", fd)
	}
	if got := call(linuxSysWrite, fd, buffer, 3); got != 3 {
		t.Fatalf("append write returned %#x, want 3", got)
	}
	if got := string(filesystem.files["/data/app/files/out.txt"]); got != "newnew" {
		t.Fatalf("append contents=%q, want newnew", got)
	}
	if got := call(linuxSysClose, fd); got != 0 {
		t.Fatalf("close returned %#x, want 0", got)
	}

	if got := call(linuxSysOpenAt, linuxATFDCWD, pathAddress, linuxOReadWrite|linuxOCreate|linuxOExcl, 0o600); got != ^uint64(16) {
		t.Fatalf("exclusive create existing file = %#x, want -EEXIST", got)
	}
	if got := call(linuxSysOpenAt, linuxATFDCWD, pathAddress, linuxOReadWrite|linuxOCreate, 0o600); got != 3 {
		t.Fatalf("open existing file read/write = %#x, want fd 3", got)
	}
	fd = cpu.X[0]
	if got := call(linuxSysRead, fd, buffer, 3); got != 3 {
		t.Fatalf("read from read/write fd = %#x, want 3", got)
	}
	readback := make([]byte, 3)
	if err := memory.Read(buffer, readback); err != nil || string(readback) != "new" {
		t.Fatalf("read/write fd read %q, err=%v; want new", readback, err)
	}
	if err := memory.Write(buffer, []byte("XYZ")); err != nil {
		t.Fatal(err)
	}
	if got := call(linuxSysLseek, fd, 0, 0); got != 0 {
		t.Fatalf("rewind read/write fd=%#x, want 0", got)
	}
	if got := call(linuxSysWrite, fd, buffer, 3); got != 3 {
		t.Fatalf("write to read/write fd = %#x, want 3", got)
	}
	if got := call(linuxSysClose, fd); got != 0 {
		t.Fatalf("close read/write fd returned %#x, want 0", got)
	}
	if got := string(filesystem.files["/data/app/files/out.txt"]); got != "XYZnew" {
		t.Fatalf("read/write fd changed contents to %q, want XYZnew", got)
	}

	const createdPathAddress = uint64(0x1100)
	if err := memory.Write(createdPathAddress, []byte("/data/app/files/new.txt\x00")); err != nil {
		t.Fatal(err)
	}
	fd = call(linuxSysOpenAt, linuxATFDCWD, createdPathAddress, linuxOWriteOnly|linuxOCreate|linuxOExcl, 0o666)
	if fd != 3 {
		t.Fatalf("exclusive create missing file = %#x, want fd 3", fd)
	}
	if got := filesystem.modes["/data/app/files/new.txt"]; got != 0o644 {
		t.Fatalf("created mode=%#o, want 0644 after the default umask", got)
	}
	if got := call(linuxSysClose, fd); got != 0 {
		t.Fatalf("close created fd returned %#x, want 0", got)
	}
	if !bytes.Equal(filesystem.files["/data/app/files/new.txt"], nil) {
		t.Fatalf("new file contents=%q, want empty", filesystem.files["/data/app/files/new.txt"])
	}
}

func TestProcessWriteKeepsOpenDescriptorsCoherent(t *testing.T) {
	const (
		pathAddress = uint64(0x1000)
		buffer      = uint64(0x2000)
	)
	memory := NewMemory()
	if err := memory.Map(pathAddress, make([]byte, 0x2000)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(pathAddress, []byte("/data/app/files/shared.txt\x00")); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(buffer, []byte("AB")); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	filesystem := &testWritableProcessFiles{
		files: map[string][]byte{"/data/app/files/shared.txt": []byte("old")},
		modes: make(map[string]uint32),
	}
	result := &ProcessResult{}
	call := func(number uint64, registers ...uint64) uint64 {
		cpu.X[8] = number
		for index := range cpu.X[:6] {
			cpu.X[index] = 0
		}
		for index, value := range registers {
			cpu.X[index] = value
		}
		if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil {
			t.Fatalf("syscall %d stop=%v err=%v", number, stop, err)
		}
		return cpu.X[0]
	}

	first := call(linuxSysOpenAt, linuxATFDCWD, pathAddress, linuxOReadWrite|linuxOAppend, 0)
	second := call(linuxSysOpenAt, linuxATFDCWD, pathAddress, linuxOReadWrite|linuxOAppend, 0)
	if first != 3 || second != 4 {
		t.Fatalf("append descriptors = %d, %d; want 3, 4", first, second)
	}
	if got := call(linuxSysWrite, first, buffer, 1); got != 1 {
		t.Fatalf("first append = %#x, want 1", got)
	}
	if got := call(linuxSysWrite, second, buffer+1, 1); got != 1 {
		t.Fatalf("second append = %#x, want 1", got)
	}
	if got := string(filesystem.files["/data/app/files/shared.txt"]); got != "oldAB" {
		t.Fatalf("concurrent append handles left %q; want oldAB", got)
	}
	if got, want := result.openFileBytes, uint64(10); got != want {
		t.Fatalf("open file cache bytes=%d; want %d for two shared descriptors", got, want)
	}

	reader := call(linuxSysOpenAt, linuxATFDCWD, pathAddress, 0, 0)
	truncater := call(linuxSysOpenAt, linuxATFDCWD, pathAddress, linuxOWriteOnly|linuxOTrunc, 0)
	if reader != 5 || truncater != 6 {
		t.Fatalf("read/truncate descriptors = %d, %d; want 5, 6", reader, truncater)
	}
	if got := call(linuxSysRead, reader, buffer+16, 2); got != 0 {
		t.Fatalf("read after another descriptor truncated file = %#x; want EOF", got)
	}
	if got := call(linuxSysWrite, truncater, buffer, 2); got != 2 {
		t.Fatalf("write after truncate = %#x; want 2", got)
	}
	if got := call(linuxSysLseek, reader, 0, 0); got != 0 {
		t.Fatalf("rewind shared reader=%#x; want 0", got)
	}
	if got := call(linuxSysRead, reader, buffer+16, 2); got != 2 {
		t.Fatalf("read after another descriptor wrote file = %#x; want 2", got)
	}
	readback := make([]byte, 2)
	if err := memory.Read(buffer+16, readback); err != nil || string(readback) != "AB" {
		t.Fatalf("shared file readback=%q, err=%v; want AB", readback, err)
	}
}

func TestProcessOpenWriteRespectsExistingFileMode(t *testing.T) {
	const (
		pathAddress = uint64(0x1000)
		guestPath   = "/data/app/files/read-only.txt"
	)
	memory := NewMemory()
	if err := memory.Map(pathAddress, make([]byte, 0x1000)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(pathAddress, []byte(guestPath+"\x00")); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	filesystem := &testWritableProcessFiles{
		files: map[string][]byte{guestPath: []byte("keep")},
		modes: map[string]uint32{guestPath: 0o444},
	}
	result := &ProcessResult{}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysOpenAt, linuxATFDCWD, pathAddress, linuxOWriteOnly
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil || cpu.X[0] != ^uint64(13) {
		t.Fatalf("write-open mode 0444 = %#x, stop=%v err=%v; want -EACCES", cpu.X[0], stop, err)
	}
	if got := string(filesystem.files[guestPath]); got != "keep" {
		t.Fatalf("rejected write-open changed file to %q", got)
	}
}
