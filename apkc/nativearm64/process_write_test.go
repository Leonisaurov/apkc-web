package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io/fs"
	pathpkg "path"
	"sort"
	"syscall"
	"testing"
)

type testWritableProcessFiles struct {
	files       map[string][]byte
	modes       map[string]uint32
	directories map[string]bool
	links       map[string]string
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
	if target := files.links[path]; target != "" {
		if !pathpkg.IsAbs(target) {
			target = pathpkg.Join(pathpkg.Dir(path), target)
		}
		return files.Stat(pathpkg.Clean(target))
	}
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
	return VirtualPathInfo{IsExecutable: mode&0o100 != 0, Size: uint64(len(contents)), Mode: 0x8000 | mode}, nil
}

func (files *testWritableProcessFiles) Lstat(path string) (VirtualPathInfo, error) {
	if target := files.links[path]; target != "" {
		return VirtualPathInfo{Size: uint64(len(target)), Mode: 0xa000 | 0o777}, nil
	}
	return files.Stat(path)
}

func (files *testWritableProcessFiles) ReadProcessDir(directory string) ([]VirtualProcessDirEntry, error) {
	if !files.directories[directory] {
		return nil, fmt.Errorf("guest path %q: %w", directory, fs.ErrNotExist)
	}
	entriesByName := make(map[string]VirtualProcessDirEntry)
	for child := range files.directories {
		if pathpkg.Dir(child) == directory && child != directory {
			name := pathpkg.Base(child)
			entriesByName[name] = VirtualProcessDirEntry{Name: name, Mode: 0x4000 | 0o755}
		}
	}
	for child := range files.files {
		if pathpkg.Dir(child) == directory {
			name := pathpkg.Base(child)
			mode := files.modes[child]
			if mode == 0 {
				mode = 0o644
			}
			entriesByName[name] = VirtualProcessDirEntry{Name: name, Mode: 0x8000 | mode, Inode: processGuestInode(child)}
		}
	}
	for child := range files.links {
		if pathpkg.Dir(child) == directory {
			name := pathpkg.Base(child)
			entriesByName[name] = VirtualProcessDirEntry{Name: name, Mode: 0xa000 | 0o777, Inode: processGuestInode(child)}
		}
	}
	entries := make([]VirtualProcessDirEntry, 0, len(entriesByName))
	for _, entry := range entriesByName {
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries, nil
}

func (files *testWritableProcessFiles) WriteProcessFile(path string, contents []byte, mode uint32) error {
	files.files[path] = append([]byte(nil), contents...)
	files.modes[path] = mode
	return nil
}

func (files *testWritableProcessFiles) ChmodProcessFile(path string, mode uint32) error {
	if files.directories[path] {
		return fmt.Errorf("guest path %q: %w", path, syscall.EISDIR)
	}
	if _, ok := files.files[path]; !ok {
		return fmt.Errorf("guest path %q: %w", path, fs.ErrNotExist)
	}
	files.modes[path] = mode
	return nil
}

func (files *testWritableProcessFiles) RemoveFile(path string) error {
	if files.directories[path] {
		return fmt.Errorf("guest path %q: %w", path, syscall.EISDIR)
	}
	if files.links[path] != "" {
		delete(files.links, path)
		return nil
	}
	if _, ok := files.files[path]; !ok {
		return fmt.Errorf("guest path %q: %w", path, fs.ErrNotExist)
	}
	delete(files.files, path)
	delete(files.modes, path)
	return nil
}

func (files *testWritableProcessFiles) Symlink(target, linkpath string) error {
	if files.links == nil {
		files.links = make(map[string]string)
	}
	if _, exists := files.files[linkpath]; exists || files.directories[linkpath] || files.links[linkpath] != "" {
		return fmt.Errorf("guest path %q: %w", linkpath, fs.ErrExist)
	}
	if !files.directories[pathpkg.Dir(linkpath)] {
		return fmt.Errorf("guest path %q: %w", pathpkg.Dir(linkpath), fs.ErrNotExist)
	}
	files.links[linkpath] = target
	return nil
}

func (files *testWritableProcessFiles) RenameProcessPath(oldPath, newPath string) error {
	if oldPath == newPath {
		if _, exists := files.files[oldPath]; exists || files.links[oldPath] != "" {
			return nil
		}
		return fmt.Errorf("guest path %q: %w", oldPath, fs.ErrNotExist)
	}
	if files.directories[oldPath] {
		return fmt.Errorf("guest path %q: %w", oldPath, fs.ErrInvalid)
	}
	contents, isFile := files.files[oldPath]
	target, isLink := files.links[oldPath]
	if !isFile && !isLink {
		return fmt.Errorf("guest path %q: %w", oldPath, fs.ErrNotExist)
	}
	if files.directories[newPath] {
		return fmt.Errorf("guest path %q: %w", newPath, syscall.EISDIR)
	}
	if !files.directories[pathpkg.Dir(newPath)] {
		return fmt.Errorf("guest path %q: %w", pathpkg.Dir(newPath), fs.ErrNotExist)
	}
	delete(files.files, newPath)
	delete(files.modes, newPath)
	delete(files.links, newPath)
	if isFile {
		files.files[newPath] = append([]byte(nil), contents...)
		files.modes[newPath] = files.modes[oldPath]
		delete(files.files, oldPath)
		delete(files.modes, oldPath)
	} else {
		files.links[newPath] = target
		delete(files.links, oldPath)
	}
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

func TestProcessOpenAtRejectsWritableDirectoryAsEISDIR(t *testing.T) {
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
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysOpenAt, linuxATFDCWD, pathAddress, linuxOWriteOnly
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app"); stop || err != nil || cpu.X[0] != ^uint64(20) {
		t.Fatalf("openat(directory, O_WRONLY)=%#x stop=%v err=%v; want -EISDIR", cpu.X[0], stop, err)
	}
}

func TestProcessGetdents64UsesBoundedGuestDirectoryEntries(t *testing.T) {
	const (
		pathAddress = uint64(0x1000)
		buffer      = uint64(0x2000)
	)
	memory := NewMemory()
	if err := memory.Map(pathAddress, make([]byte, 0x3000)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(pathAddress, []byte("/data/app\x00")); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(pathAddress+128, []byte("/data/app/file.txt\x00")); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(pathAddress+256, []byte("/data/app/missing\x00")); err != nil {
		t.Fatal(err)
	}
	filesystem := &testWritableProcessFiles{
		files:       map[string][]byte{"/data/app/file.txt": []byte("contents")},
		modes:       map[string]uint32{"/data/app/file.txt": 0o644},
		directories: map[string]bool{"/data/app": true, "/data/app/sub": true},
	}
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	call := func(number uint64, registers ...uint64) uint64 {
		cpu.X[8] = number
		for index := range cpu.X[:6] {
			cpu.X[index] = 0
		}
		for index, value := range registers {
			cpu.X[index] = value
		}
		stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app")
		if stop || err != nil {
			t.Fatalf("syscall %d: stop=%v err=%v", number, stop, err)
		}
		return cpu.X[0]
	}
	directoryFD := call(linuxSysOpenAt, linuxATFDCWD, pathAddress, linuxODirectory, 0)
	if directoryFD != 3 {
		t.Fatalf("openat(directory, O_DIRECTORY)=%d; want fd 3", int64(directoryFD))
	}
	if got := call(linuxSysGetdents64, directoryFD, buffer, 0); got != ^uint64(21) {
		t.Fatalf("getdents64(count=0)=%#x; want -EINVAL", got)
	}
	if got := call(linuxSysGetdents64, directoryFD, buffer, 1); got != ^uint64(21) {
		t.Fatalf("getdents64(count=1)=%#x; want -EINVAL", got)
	}
	if got := call(linuxSysGetdents64, directoryFD, 0x9000, 1024); got != ^uint64(13) {
		t.Fatalf("getdents64(bad buffer)=%#x; want -EFAULT", got)
	}
	bytesRead := call(linuxSysGetdents64, directoryFD, buffer, 1024)
	if bytesRead == 0 || bytesRead > 1024 {
		t.Fatalf("getdents64=%d; want a nonempty bounded buffer", bytesRead)
	}
	data := make([]byte, bytesRead)
	if err := memory.Read(buffer, data); err != nil {
		t.Fatal(err)
	}
	var names []string
	var types []byte
	for offset := 0; offset < len(data); {
		if len(data)-offset < 19 {
			t.Fatalf("truncated dirent header at %d", offset)
		}
		recordSize := int(binary.LittleEndian.Uint16(data[offset+16 : offset+18]))
		if recordSize < 24 || recordSize%8 != 0 || recordSize > len(data)-offset {
			t.Fatalf("invalid dirent record length %d at %d", recordSize, offset)
		}
		nameEnd := bytes.IndexByte(data[offset+19:offset+recordSize], 0)
		if nameEnd < 0 {
			t.Fatalf("unterminated dirent at %d", offset)
		}
		names = append(names, string(data[offset+19:offset+19+nameEnd]))
		types = append(types, data[offset+18])
		offset += recordSize
	}
	wantNames := []string{".", "..", "file.txt", "sub"}
	if !equalStrings(names, wantNames) {
		t.Fatalf("directory entries=%v; want %v", names, wantNames)
	}
	if types[0] != 4 || types[1] != 4 || types[2] != 8 || types[3] != 4 {
		t.Fatalf("dirent types=%v; want directory,directory,regular,directory", types)
	}
	if got := call(linuxSysGetdents64, directoryFD, buffer, 1024); got != 0 {
		t.Fatalf("getdents64 at EOF=%d; want zero", got)
	}
	if got := call(linuxSysLseek, directoryFD, 0, 0); got != 0 {
		t.Fatalf("lseek(directory, 0, SEEK_SET)=%d; want zero", got)
	}
	if got := call(linuxSysGetdents64, directoryFD, buffer, 1024); got != bytesRead {
		t.Fatalf("getdents64 after rewind=%d; want %d", got, bytesRead)
	}
	rewound := make([]byte, bytesRead)
	if err := memory.Read(buffer, rewound); err != nil || !bytes.Equal(rewound, data) {
		t.Fatalf("directory data after rewind differs: err=%v", err)
	}
	plainDirFD := call(linuxSysOpenAt, linuxATFDCWD, pathAddress, 0, 0)
	if plainDirFD != 4 {
		t.Fatalf("openat(directory, O_RDONLY)=%d; want fd 4", int64(plainDirFD))
	}
	if got := call(linuxSysOpenAt, linuxATFDCWD, pathAddress+128, linuxODirectory, 0); got != ^uint64(20) {
		t.Fatalf("openat(regular file, O_DIRECTORY)=%#x; want -ENOTDIR", got)
	}
	if got := call(linuxSysOpenAt, linuxATFDCWD, pathAddress+256, linuxODirectory, 0); got != ^uint64(1) {
		t.Fatalf("openat(missing path, O_DIRECTORY)=%#x; want -ENOENT", got)
	}
	regularFD := call(linuxSysOpenAt, linuxATFDCWD, pathAddress+128, 0, 0)
	if regularFD != 5 {
		t.Fatalf("openat(regular file)=%d; want fd 5", int64(regularFD))
	}
	if got := call(linuxSysGetdents64, regularFD, buffer, 1024); got != ^uint64(19) {
		t.Fatalf("getdents64(regular fd)=%#x; want -ENOTDIR", got)
	}
	if got := call(linuxSysGetdents64, 1000, buffer, 1024); got != ^uint64(8) {
		t.Fatalf("getdents64(invalid fd)=%#x; want -EBADF", got)
	}
}

func TestProcessGetrandomWritesBoundedGuestRandomBytes(t *testing.T) {
	const destination = uint64(0x1000)
	memory := NewMemory()
	if err := memory.Map(destination, make([]byte, processMaxWriteBytes)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	if got := processGetrandom(cpu, destination, 32, 0); got != 32 {
		t.Fatalf("getrandom=%d; want 32", got)
	}
	data := make([]byte, 32)
	if err := memory.Read(destination, data); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(data, make([]byte, len(data))) {
		t.Fatal("getrandom wrote an all-zero buffer")
	}
	if got := processGetrandom(cpu, destination, uint64(processMaxWriteBytes+1), 0); got != processMaxWriteBytes {
		t.Fatalf("oversized getrandom returned %d; want bounded short read %d", got, processMaxWriteBytes)
	}
	if got := processGetrandom(cpu, destination, 1, 8); got != ^uint64(21) {
		t.Fatalf("getrandom(unknown flags)=%#x; want -EINVAL", got)
	}
	if got := processGetrandom(cpu, 0x20000, 1, 0); got != ^uint64(13) {
		t.Fatalf("getrandom(bad buffer)=%#x; want -EFAULT", got)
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
