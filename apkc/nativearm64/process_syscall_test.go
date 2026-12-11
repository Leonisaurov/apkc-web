package nativearm64

import (
	"bytes"
	"encoding/binary"
	"io/fs"
	"math"
	"testing"
)

type testProcessDirectoryMutationFS struct {
	directories map[string]bool
	created     []string
}

type testProcessAccessFS map[string]VirtualPathInfo

func (filesystem testProcessAccessFS) Stat(path string) (VirtualPathInfo, error) {
	info, exists := filesystem[path]
	if !exists {
		return VirtualPathInfo{}, fs.ErrNotExist
	}
	return info, nil
}

func (filesystem testProcessAccessFS) Lstat(path string) (VirtualPathInfo, error) {
	return filesystem.Stat(path)
}

func (filesystem testProcessAccessFS) ReadFile(path string) ([]byte, error) {
	if _, exists := filesystem[path]; !exists {
		return nil, fs.ErrNotExist
	}
	return nil, nil
}

func (filesystem *testProcessDirectoryMutationFS) Stat(path string) (VirtualPathInfo, error) {
	if filesystem.directories[path] {
		return VirtualPathInfo{IsDir: true}, nil
	}
	return VirtualPathInfo{}, fs.ErrNotExist
}

func (filesystem *testProcessDirectoryMutationFS) ReadFile(path string) ([]byte, error) {
	return nil, fs.ErrNotExist
}

func (filesystem *testProcessDirectoryMutationFS) ReadProcessDir(path string) ([]VirtualProcessDirEntry, error) {
	if !filesystem.directories[path] {
		return nil, fs.ErrNotExist
	}
	return nil, nil
}

func (filesystem *testProcessDirectoryMutationFS) MkdirAll(path string) error {
	filesystem.created = append(filesystem.created, path)
	return nil
}

func TestProcessSyscallsReadGuestFilesWithRelativePaths(t *testing.T) {
	const (
		pathAddress = uint64(0x1000)
		buffer      = uint64(0x2000)
		statBuffer  = uint64(0x2800)
	)
	memory := NewMemory()
	if err := memory.Map(pathAddress, make([]byte, 0x2000)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(pathAddress, []byte("notes.txt\x00")); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	filesystem := testVirtualFiles{"/data/app/files/notes.txt": []byte("hello guest")}
	result := &ProcessResult{}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysOpenAt, ^uint64(99), pathAddress, 0x80000 // AT_FDCWD | O_CLOEXEC
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil {
		t.Fatalf("openat stop=%v err=%v", stop, err)
	}
	fd := cpu.X[0]
	if fd != 3 || len(result.MissingPaths) != 0 || result.openFiles[fd].path != "/data/app/files/notes.txt" {
		t.Fatalf("openat fd=%d file=%+v missing=%q", fd, result.openFiles[fd], result.MissingPaths)
	}
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysFstat, fd, statBuffer
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("fstat result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	stat := make([]byte, 128)
	if err := memory.Read(statBuffer, stat); err != nil {
		t.Fatal(err)
	}
	if gotSize := binary.LittleEndian.Uint64(stat[48:]); gotSize != uint64(len("hello guest")) {
		t.Fatalf("fstat st_size=%d, want %d", gotSize, len("hello guest"))
	}
	if inode := binary.LittleEndian.Uint64(stat[8:]); inode != processGuestInode("/data/app/files/notes.txt") {
		t.Fatalf("fstat st_ino=%d, want stable guest inode %d", inode, processGuestInode("/data/app/files/notes.txt"))
	}
	if mode := binary.LittleEndian.Uint32(stat[16:]); mode&0xf000 != 0x8000 {
		t.Fatalf("fstat st_mode=%#o, want regular file", mode)
	}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysRead, fd, buffer, 5
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil || cpu.X[0] != 5 {
		t.Fatalf("first read count=%d stop=%v err=%v", cpu.X[0], stop, err)
	}
	first := make([]byte, 5)
	if err := memory.Read(buffer, first); err != nil || string(first) != "hello" {
		t.Fatalf("first read data=%q err=%v", first, err)
	}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysLseek, fd, 0, 0 // rewind
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("lseek result=%d stop=%v err=%v", cpu.X[0], stop, err)
	}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysRead, fd, buffer, 64
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil || cpu.X[0] != uint64(len("hello guest")) {
		t.Fatalf("full read count=%d stop=%v err=%v", cpu.X[0], stop, err)
	}
	full := make([]byte, len("hello guest"))
	if err := memory.Read(buffer, full); err != nil || string(full) != "hello guest" {
		t.Fatalf("full read data=%q err=%v", full, err)
	}
	cpu.X[8], cpu.X[0] = linuxSysClose, fd
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("close result=%d stop=%v err=%v", cpu.X[0], stop, err)
	}
	if result.openFileBytes != 0 {
		t.Fatalf("close retained %d bytes in the process file cache", result.openFileBytes)
	}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysRead, fd, buffer, 1
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil || cpu.X[0] != ^uint64(8) {
		t.Fatalf("read after close result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysFstat, fd, statBuffer
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil || cpu.X[0] != ^uint64(8) {
		t.Fatalf("fstat after close result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallsStatFSUseGuestNamespace(t *testing.T) {
	const (
		pathAddress = uint64(0x1000)
		statAddress = uint64(0x2000)
	)
	memory := NewMemory()
	if err := memory.Map(pathAddress, make([]byte, 0x2000)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(pathAddress, []byte("/data/data/com.example\x00")); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	filesystem := testProcessAccessFS{
		"/data/data/com.example": {IsDir: true, Mode: 0x4000 | 0o700},
	}
	result := &ProcessResult{}
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysStatFS, pathAddress, statAddress
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/"); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("statfs result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	stat := make([]byte, 120)
	if err := memory.Read(statAddress, stat); err != nil {
		t.Fatal(err)
	}
	if got := binary.LittleEndian.Uint64(stat[0:]); got != 0xef53 {
		t.Fatalf("statfs f_type=%#x, want Android app-data ext4 magic 0xef53", got)
	}
	if got := binary.LittleEndian.Uint64(stat[8:]); got != 4096 {
		t.Fatalf("statfs f_bsize=%d, want 4096", got)
	}
	if got := binary.LittleEndian.Uint64(stat[64:]); got != 255 {
		t.Fatalf("statfs f_namelen=%d, want 255", got)
	}

	if err := memory.Write(pathAddress, []byte("/data/data/missing\x00")); err != nil {
		t.Fatal(err)
	}
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysStatFS, pathAddress, statAddress
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/"); stop || err != nil || cpu.X[0] != ^uint64(1) {
		t.Fatalf("statfs missing guest path result=%#x stop=%v err=%v; want -ENOENT", cpu.X[0], stop, err)
	}

	fd := processAllocateOpenFile(result, &processGuestFile{path: "/data/data/com.example/file", readable: true})
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysFstatFS, fd, statAddress
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/"); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("fstatfs result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if _, err := memory.ReadUint(statAddress, 8); err != nil {
		t.Fatal(err)
	}
	socketFD := processAllocateOpenFile(result, &processGuestFile{socket: true})
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysFstatFS, socketFD, statAddress
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/"); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("fstatfs socket result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if got, err := memory.ReadUint(statAddress, 8); err != nil || got != linuxSockfsMagic {
		t.Fatalf("fstatfs socket type=%#x err=%v; want SOCKFS", got, err)
	}
	result.terminal = true
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysFstatFS, 0, statAddress
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/"); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("fstatfs terminal stdin result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if got, err := memory.ReadUint(statAddress, 8); err != nil || got != linuxDevptsMagic {
		t.Fatalf("fstatfs terminal type=%#x err=%v; want DEVPTS", got, err)
	}
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysFstatFS, 99, statAddress
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/"); stop || err != nil || cpu.X[0] != ^uint64(8) {
		t.Fatalf("fstatfs invalid fd result=%#x stop=%v err=%v; want -EBADF", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallNewfstatAtUsesGuestFilesystemAndPath(t *testing.T) {
	const (
		pathAddress = uint64(0x1000)
		statBuffer  = uint64(0x2000)
	)
	memory := NewMemory()
	if err := memory.Map(pathAddress, make([]byte, 0x2000)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(pathAddress, []byte("data.db\x00")); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	filesystem := testVirtualFiles{"/data/app/files/data.db": []byte("database")}
	result := &ProcessResult{}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3] = linuxSysNewfstatAt, linuxATFDCWDTruncated, pathAddress, statBuffer, 0
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("newfstatat result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	stat := make([]byte, 128)
	if err := memory.Read(statBuffer, stat); err != nil {
		t.Fatal(err)
	}
	if size := binary.LittleEndian.Uint64(stat[48:]); size != 8 {
		t.Fatalf("newfstatat st_size=%d, want 8", size)
	}
	if inode := binary.LittleEndian.Uint64(stat[8:]); inode != processGuestInode("/data/app/files/data.db") {
		t.Fatalf("newfstatat st_ino=%d, want stable guest inode %d", inode, processGuestInode("/data/app/files/data.db"))
	}
	if mode := binary.LittleEndian.Uint32(stat[16:]); mode&0xf000 != 0x8000 {
		t.Fatalf("newfstatat st_mode=%#o, want regular file", mode)
	}
	cpu.X[0], cpu.X[3] = linuxATFDCWDTruncated, linuxATSymlinkNoFollow
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/data/app/files"); stop || err != nil || cpu.X[0] != ^uint64(95) {
		t.Fatalf("newfstatat without Lstat capability result=%#x stop=%v err=%v; want -EOPNOTSUPP",
			cpu.X[0], stop, err)
	}
}

func TestProcessSyscallClockGetTimeUsesBoundedGuestTicks(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x1000, make([]byte, 16)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.Steps = linuxSysClockGetTime, 6, 0x1000, 1234
	if stop, err := handleProcessSyscall(cpu, &ProcessResult{}); stop || err != nil {
		t.Fatalf("clock_gettime stop=%v err=%v", stop, err)
	}
	if cpu.X[0] != 0 {
		t.Fatalf("clock_gettime result=%#x, want zero", cpu.X[0])
	}
	seconds, err := memory.ReadUint(0x1000, 8)
	if err != nil {
		t.Fatal(err)
	}
	nanoseconds, err := memory.ReadUint(0x1008, 8)
	if err != nil || seconds != 0 || nanoseconds != 1_234_000 {
		t.Fatalf("timespec=(%d,%d), err=%v", seconds, nanoseconds, err)
	}
}

func TestProcessSyscallOpenAtReturnsGuestNamespaceErrors(t *testing.T) {
	const path = "/proc/sys/vm/overcommit_memory\x00"
	memory := NewMemory()
	if err := memory.Map(0x1000, []byte(path)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysOpenAt, 0xffffff9c, 0x1000, 0
	result := &ProcessResult{}
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil {
		t.Fatalf("openat stop=%v err=%v", stop, err)
	}
	if cpu.X[0] != ^uint64(1) || len(result.MissingPaths) != 1 || result.MissingPaths[0] != path[:len(path)-1] {
		t.Fatalf("openat result=%#x missing=%q", cpu.X[0], result.MissingPaths)
	}
	cpu.X[1] = 0xfffffffffffffff0
	cpu.X[2] = 0
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(13) {
		t.Fatalf("invalid openat path result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	cpu.X[1], cpu.X[2] = 0x1000, 0x41 // O_WRONLY | O_CREAT in an empty read-only namespace
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(29) {
		t.Fatalf("write openat result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallMkdirAtMutatesOnlyGuestDirectories(t *testing.T) {
	const workingDirectory = "/data/data/com.termux/files/usr"
	memory := NewMemory()
	if err := memory.Map(0x1000, []byte("lib\x00")); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	filesystem := &testVirtualGuestMutationFiles{}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysMkdirAt, linuxATFDCWDTruncated, 0x1000, 0o755
	if stop, err := handleProcessSyscallWithFilesystem(cpu, &ProcessResult{}, filesystem, workingDirectory); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("mkdirat result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if len(filesystem.directories) != 1 || filesystem.directories[0] != workingDirectory+"/lib" {
		t.Fatalf("mkdirat guest directories=%v", filesystem.directories)
	}
	cpu.X[1] = 0xfffffffffffffff0
	if stop, err := handleProcessSyscallWithFilesystem(cpu, &ProcessResult{}, filesystem, workingDirectory); stop || err != nil || cpu.X[0] != ^uint64(13) {
		t.Fatalf("mkdirat invalid string result=%#x stop=%v err=%v; want -EFAULT", cpu.X[0], stop, err)
	}
	cpu.X[1] = 0x1000
	cpu.X[0] = 3
	if stop, err := handleProcessSyscallWithFilesystem(cpu, &ProcessResult{}, filesystem, workingDirectory); stop || err != nil || cpu.X[0] != ^uint64(8) {
		t.Fatalf("mkdirat invalid dirfd result=%#x stop=%v err=%v; want -EBADF", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallMkdirAtResolvesRelativeDirectoryDescriptor(t *testing.T) {
	const (
		pathAddress = uint64(0x1000)
		nameAddress = uint64(0x1100)
		root        = "/data/data/com.termux/files/usr"
	)
	memory := NewMemory()
	if err := memory.Map(pathAddress, make([]byte, 0x1000)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(pathAddress, []byte(root+"/lib\x00")); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(nameAddress, []byte("termux-exec\x00")); err != nil {
		t.Fatal(err)
	}
	filesystem := &testProcessDirectoryMutationFS{directories: map[string]bool{root + "/lib": true}}
	result := &ProcessResult{WorkingDirectory: root}
	cpu := NewCPU(memory)
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysOpenAt, linuxATFDCWDTruncated, pathAddress,
		linuxOLargeFile|linuxOPath|linuxODirectory
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, root); stop || err != nil || cpu.X[0] < 3 {
		t.Fatalf("openat directory fd=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	directoryFD := cpu.X[0]
	if !result.openFiles[directoryFD].pathOnly || !result.openFiles[directoryFD].directory {
		t.Fatalf("openat O_PATH directory fd=%d metadata=%+v", directoryFD, result.openFiles[directoryFD])
	}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysMkdirAt, directoryFD, nameAddress, 0o755
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, root); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("mkdirat relative to fd=%d returned %#x stop=%v err=%v", directoryFD, cpu.X[0], stop, err)
	}
	if len(filesystem.created) != 1 || filesystem.created[0] != root+"/lib/termux-exec" {
		t.Fatalf("mkdirat relative path resolved to %v", filesystem.created)
	}
	result.openFiles[directoryFD].directory = false
	cpu.X[0] = directoryFD
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, root); stop || err != nil || cpu.X[0] != ^uint64(19) {
		t.Fatalf("mkdirat with regular-file dirfd returned %#x stop=%v err=%v; want -ENOTDIR", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallChdirUpdatesGuestWorkingDirectory(t *testing.T) {
	const root = "/data/data/com.termux/files/usr"
	const destination = root + "/lib"
	memory := NewMemory()
	if err := memory.Map(0x1000, []byte("lib\x00")); err != nil {
		t.Fatal(err)
	}
	filesystem := &testVirtualWorkingDirFiles{directories: map[string]bool{destination: true}}
	cpu := NewCPU(memory)
	result := &ProcessResult{WorkingDirectory: root}
	cpu.X[8], cpu.X[0] = linuxSysChdir, 0x1000
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/"); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("chdir result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if result.WorkingDirectory != destination {
		t.Fatalf("chdir working directory=%q; want %q", result.WorkingDirectory, destination)
	}
	resolved, errno := processResolveAtPath("file", result.WorkingDirectory, linuxATFDCWD)
	if errno != 0 || resolved != destination+"/file" {
		t.Fatalf("relative path after chdir = %q errno=%#x", resolved, errno)
	}
}

func TestProcessSyscallFchdirUpdatesGuestWorkingDirectoryFromDirectoryFD(t *testing.T) {
	const (
		root        = "/data/data/com.termux/files/usr"
		destination = root + "/lib"
	)
	result := &ProcessResult{
		WorkingDirectory: root,
		openFiles: map[uint64]*processGuestFile{
			4: {path: destination, directory: true},
			5: {path: root + "/file", directory: false},
		},
	}
	cpu := NewCPU(NewMemory())
	cpu.X[8], cpu.X[0] = linuxSysFchdir, 4
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, nil, root); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("fchdir directory fd result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if result.WorkingDirectory != destination {
		t.Fatalf("fchdir working directory=%q; want %q", result.WorkingDirectory, destination)
	}
	cpu.X[0] = 5
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, nil, root); stop || err != nil || cpu.X[0] != ^uint64(19) {
		t.Fatalf("fchdir regular-file fd result=%#x stop=%v err=%v; want -ENOTDIR", cpu.X[0], stop, err)
	}
	cpu.X[0] = 99
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, nil, root); stop || err != nil || cpu.X[0] != ^uint64(8) {
		t.Fatalf("fchdir invalid fd result=%#x stop=%v err=%v; want -EBADF", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallIoctlReportsNonTerminalStreams(t *testing.T) {
	result := &ProcessResult{}
	cpu := NewCPU(NewMemory())
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysIoctl, 0, 0x5401, 0x1000 // TCGETS on stdin
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(24) {
		t.Fatalf("ioctl(TCGETS, stdin) returned %#x stop=%v err=%v; want -ENOTTY", cpu.X[0], stop, err)
	}
	cpu.X[0] = 4
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(8) {
		t.Fatalf("ioctl on invalid fd returned %#x stop=%v err=%v; want -EBADF", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallLseekReportsStandardStreamsUnseekable(t *testing.T) {
	result := &ProcessResult{}
	cpu := NewCPU(NewMemory())
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysLseek, 0, 0, 1
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("lseek(stdin,0,SEEK_CUR) returned %#x stop=%v err=%v; want 0", cpu.X[0], stop, err)
	}
	cpu.X[2] = 0 // SEEK_SET
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("lseek(stdin,0,SEEK_SET) returned %#x stop=%v err=%v; want 0", cpu.X[0], stop, err)
	}
	cpu.X[2] = 1 // SEEK_CUR
	cpu.X[1] = 1
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(28) {
		t.Fatalf("lseek(stdin,1,SEEK_CUR) returned %#x stop=%v err=%v; want -ESPIPE", cpu.X[0], stop, err)
	}
	result.closedFDs = map[uint64]bool{0: true}
	cpu.X[1] = 0
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(8) {
		t.Fatalf("lseek(closed stdin) returned %#x stop=%v err=%v; want -EBADF", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallReportsGuestUIDAndGID(t *testing.T) {
	result := &ProcessResult{GuestUID: 10042, GuestGID: 10043}
	cpu := NewCPU(NewMemory())
	for _, test := range []struct {
		syscall uint64
		want    uint64
	}{
		{linuxSysGetUID, 10042},
		{linuxSysGetEUID, 10042},
		{linuxSysGetGID, 10043},
		{linuxSysGetEGID, 10043},
	} {
		cpu.X[8] = test.syscall
		if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != test.want {
			t.Errorf("syscall %d returned %#x stop=%v err=%v; want %d", test.syscall, cpu.X[0], stop, err, test.want)
		}
	}
}

func TestProcessSyscallGetrandomUsesArm64Number(t *testing.T) {
	const address = uint64(0x1000)
	memory := NewMemory()
	if err := memory.Map(address, make([]byte, 16)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.X[8], cpu.X[0], cpu.X[1] = 278, address, 16
	if stop, err := handleProcessSyscall(cpu, &ProcessResult{}); stop || err != nil || cpu.X[0] != 16 {
		t.Fatalf("getrandom syscall result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	bytes := make([]byte, 16)
	if err := memory.Read(address, bytes); err != nil {
		t.Fatal(err)
	}
	allZero := true
	for _, value := range bytes {
		if value != 0 {
			allZero = false
			break
		}
	}
	if allZero {
		t.Fatal("getrandom syscall wrote an all-zero buffer")
	}
}

func TestProcessSyscallGetTimeOfDayUsesVirtualTime(t *testing.T) {
	const address = uint64(0x1000)
	memory := NewMemory()
	if err := memory.Map(address, make([]byte, 32)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.Steps = 1
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysGetTimeOfDay, address, address+16
	if stop, err := handleProcessSyscall(cpu, &ProcessResult{}); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("gettimeofday result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	timeval := make([]byte, 16)
	if err := memory.Read(address, timeval); err != nil {
		t.Fatal(err)
	}
	if seconds, microseconds := binary.LittleEndian.Uint64(timeval[:8]), binary.LittleEndian.Uint64(timeval[8:]); seconds != 1_700_000_000 || microseconds != 1 {
		t.Fatalf("gettimeofday returned %d.%06d; want 1700000000.000001", seconds, microseconds)
	}
	timezone := make([]byte, 8)
	if err := memory.Read(address+16, timezone); err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint64(timezone) != 0 {
		t.Fatalf("gettimeofday timezone bytes=%x; want zero UTC metadata", timezone)
	}
	cpu.X[0], cpu.X[1] = 0x3000, 0
	if stop, err := handleProcessSyscall(cpu, &ProcessResult{}); stop || err != nil || cpu.X[0] != ^uint64(13) {
		t.Fatalf("gettimeofday invalid timeval result=%#x stop=%v err=%v; want -EFAULT", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallUnameWritesAArch64Identity(t *testing.T) {
	const address = uint64(0x1000)
	memory := NewMemory()
	if err := memory.Map(address, make([]byte, 6*65)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.X[8], cpu.X[0] = linuxSysUname, address
	if stop, err := handleProcessSyscall(cpu, &ProcessResult{}); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("uname result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	data := make([]byte, 6*65)
	if err := memory.Read(address, data); err != nil {
		t.Fatal(err)
	}
	fields := []string{"Linux", "localhost", "5.10.0-apkc", "#1 SMP PREEMPT", "aarch64", "localdomain"}
	for index, want := range fields {
		field := data[index*65 : (index+1)*65]
		if got := string(field[:bytes.IndexByte(field, 0)]); got != want {
			t.Fatalf("uname field %d=%q, want %q", index, got, want)
		}
	}
	cpu.X[0] = 0x3000
	cpu.X[8] = linuxSysUname
	if stop, err := handleProcessSyscall(cpu, &ProcessResult{}); stop || err != nil || cpu.X[0] != ^uint64(13) {
		t.Fatalf("uname invalid pointer result=%#x stop=%v err=%v; want -EFAULT", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallGetcwdReturnsBoundedGuestPath(t *testing.T) {
	const address = uint64(0x1000)
	memory := NewMemory()
	if err := memory.Map(address, make([]byte, 128)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	result := &ProcessResult{WorkingDirectory: "/data/data/com.termux/files/usr"}
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysGetcwd, address, 64
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil {
		t.Fatalf("getcwd stop=%v err=%v", stop, err)
	}
	data := make([]byte, 64)
	if err := memory.Read(address, data); err != nil {
		t.Fatal(err)
	}
	want := result.WorkingDirectory + "\x00"
	if got := string(data[:len(want)]); got != want || cpu.X[0] != uint64(len(want)) {
		t.Fatalf("getcwd path=%q result=%d, want %q and %d", got, cpu.X[0], want, len(want))
	}
	cpu.X[0], cpu.X[1] = address, 4
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(34) {
		t.Fatalf("short getcwd buffer result=%#x stop=%v err=%v; want -ERANGE", cpu.X[0], stop, err)
	}
	cpu.X[0], cpu.X[1] = 0x3000, 64
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(13) {
		t.Fatalf("invalid getcwd buffer result=%#x stop=%v err=%v; want -EFAULT", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallFutexModelsSingleThreadWakeAndWaitErrors(t *testing.T) {
	const address = uint64(0x1000)
	memory := NewMemory()
	if err := memory.Map(address, make([]byte, 16)); err != nil {
		t.Fatal(err)
	}
	if err := memory.WriteUint(address, 4, 7); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	invoke := func(pointer, operation, value uint64) int64 {
		t.Helper()
		cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysFutex, pointer, operation, value
		stop, err := handleProcessSyscall(cpu, &ProcessResult{GuestPID: 1000})
		if err != nil || stop {
			t.Fatalf("futex(%#x, %#x, %#x) stop=%v err=%v", pointer, operation, value, stop, err)
		}
		return int64(cpu.X[0])
	}
	if got := invoke(address, 0x81, ^uint64(0)); got != 0 {
		t.Fatalf("FUTEX_WAKE_PRIVATE with no waiters=%d; want 0", got)
	}
	if got := invoke(address, 0x80, 8); got != -11 {
		t.Fatalf("FUTEX_WAIT_PRIVATE with different value=%d; want -EAGAIN", got)
	}
	if got := invoke(address, 0x80, 7); got != -38 {
		t.Fatalf("FUTEX_WAIT_PRIVATE with matching value=%d; want bounded -ENOSYS", got)
	}
	if got := invoke(address+1, 0x81, 0); got != -22 {
		t.Fatalf("misaligned FUTEX_WAKE_PRIVATE=%d; want -EINVAL", got)
	}
}

func TestProcessSyscallsReturnVirtualProcessIDs(t *testing.T) {
	cpu := NewCPU(NewMemory())
	result := &ProcessResult{GuestPID: 4242, GuestPPID: 123}
	for _, test := range []struct {
		number uint64
		pid    uint64
		want   uint64
	}{{linuxSysGetpid, 0, 4242}, {linuxSysGetppid, 0, 123},
		{linuxSysGetpgid, 0, 4242}, {linuxSysGetpgid, 4242, 4242}} {
		cpu.X[8], cpu.X[0] = test.number, test.pid
		if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != test.want {
			t.Errorf("syscall %d result=%d stop=%v err=%v; want %d", test.number, cpu.X[0], stop, err, test.want)
		}
	}
	cpu.X[8], cpu.X[0] = linuxSysGetpgid, 9999
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(2) {
		t.Fatalf("getpgid of unknown process result=%#x stop=%v err=%v; want -ESRCH", cpu.X[0], stop, err)
	}
	cpu.X[8] = linuxSysGetpid
	if stop, err := handleProcessSyscall(cpu, &ProcessResult{}); stop || err != nil || cpu.X[0] != 1000 {
		t.Fatalf("default getpid result=%d stop=%v err=%v; want deterministic PID 1000", cpu.X[0], stop, err)
	}
}

func TestProcessTerminalIoctlsAndPTYFileDescriptorReadlink(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x1000, make([]byte, 256)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	result := &ProcessResult{GuestPID: 1234, terminal: true, terminalRows: 37, terminalColumns: 91}
	if got := processIoctl(cpu, result, 1, 0x5413, 0x1000); got != 0 {
		t.Fatalf("TIOCGWINSZ returned %#x; want success", got)
	}
	rows, _ := memory.ReadUint(0x1000, 2)
	columns, _ := memory.ReadUint(0x1002, 2)
	if rows != 37 || columns != 91 {
		t.Fatalf("PTY window=%dx%d; want 37x91", rows, columns)
	}
	if got := processIoctl(cpu, result, 1, 0x5401, 0x1010); got != 0 {
		t.Fatalf("TCGETS returned %#x; want success", got)
	}
	if got := processIoctl(cpu, result, 1, 0x5413, 0x2000); got != ^uint64(14) {
		t.Fatalf("TIOCGWINSZ invalid pointer returned %#x; want -EFAULT", got)
	}
	if got := processIoctl(cpu, &ProcessResult{}, 1, 0x5401, 0x1010); got != ^uint64(24) {
		t.Fatalf("non-terminal TCGETS returned %#x; want -ENOTTY", got)
	}
	if err := memory.Write(0x1080, []byte("/proc/self/fd/1\x00")); err != nil {
		t.Fatal(err)
	}
	got := processReadlinkAt(cpu, result, nil, "/", linuxATFDCWD, "/proc/self/fd/1", 0x10c0, 64)
	if got != uint64(len("/dev/pts/0")) {
		t.Fatalf("PTY fd readlink returned %d; want %d", got, len("/dev/pts/0"))
	}
	link := make([]byte, got)
	if err := memory.Read(0x10c0, link); err != nil || string(link) != "/dev/pts/0" {
		t.Fatalf("PTY fd readlink=%q error=%v", link, err)
	}
}

func TestProcessDupAndDup3PreserveSharedGuestDescriptors(t *testing.T) {
	result := &ProcessResult{}
	stderrFD := processDup(result, 2)
	if stderrFD != 3 || processWriteBytes(result, nil, stderrFD, []byte("first")) != 5 {
		t.Fatalf("dup(2) fd=%d stdout=%q stderr=%q", stderrFD, result.Stdout, result.Stderr)
	}
	if got := processDup3(result, stderrFD, 1, 0); got != 1 {
		t.Fatalf("dup3 stderr to stdout returned %#x", got)
	}
	processMarkFDClosed(result, stderrFD)
	if wrote := processWriteBytes(result, nil, 1, []byte(" second")); wrote != 7 || string(result.Stderr) != "first second" {
		t.Fatalf("duplicated stderr did not survive closing source: wrote=%d stdout=%q stderr=%q",
			wrote, result.Stdout, result.Stderr)
	}

	files := &testWritableProcessFiles{files: map[string][]byte{}, modes: map[string]uint32{}}
	outputFile := &processGuestFile{path: "/out", mode: 0o666, writable: true}
	result = &ProcessResult{openFiles: map[uint64]*processGuestFile{3: outputFile}}
	if got := processDup3(result, 3, 1, 0); got != 1 {
		t.Fatalf("dup3 guest file to stdout returned %#x", got)
	}
	processMarkFDClosed(result, 3)
	if wrote := processWriteBytes(result, files, 1, []byte("redirected")); wrote != 10 ||
		string(files.files["/out"]) != "redirected" {
		t.Fatalf("redirected write=%d file=%q", wrote, files.files["/out"])
	}
}

func TestProcessSyscallGetrlimitWritesBoundedGuestStructure(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x1000, make([]byte, 16)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysGetrlimit, 6, 0x1000
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("getrlimit stop=%v err=%v result=%#x; want success", stop, err, cpu.X[0])
	}
	soft, softErr := memory.ReadUint(0x1000, 8)
	hard, hardErr := memory.ReadUint(0x1008, 8)
	if softErr != nil || hardErr != nil || soft != math.MaxUint64 || hard != math.MaxUint64 {
		t.Fatalf("getrlimit values soft=%#x hard=%#x errors=(%v,%v); want RLIM_INFINITY", soft, hard, softErr, hardErr)
	}
	cpu.X[0], cpu.X[1] = 6, 0x2000
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(13) {
		t.Fatalf("getrlimit invalid pointer result=%#x stop=%v err=%v; want -EFAULT", cpu.X[0], stop, err)
	}
	cpu.X[0], cpu.X[1] = 16, 0x1000
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(21) {
		t.Fatalf("getrlimit invalid resource result=%#x stop=%v err=%v; want -EINVAL", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallFaccessatChecksGuestModeAndOwnership(t *testing.T) {
	const pathAddress = uint64(0x1000)
	memory := NewMemory()
	if err := memory.Map(pathAddress, make([]byte, 128)); err != nil {
		t.Fatal(err)
	}
	filesystem := testProcessAccessFS{
		"/app/owner-executable": {Mode: 0x8000 | 0o700, UID: 10000, GID: 10000},
		"/app/group-readable":   {Mode: 0x8000 | 0o640, UID: 20000, GID: 10000},
		"/app/other-readable":   {Mode: 0x8000 | 0o604, UID: 20000, GID: 20000},
	}
	result := &ProcessResult{GuestUID: 10000, GuestGID: 10000}
	cpu := NewCPU(memory)
	invoke := func(number uint64, guestPath string, mode, flags uint64) uint64 {
		if err := memory.Write(pathAddress, append([]byte(guestPath), 0)); err != nil {
			t.Fatal(err)
		}
		cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3] =
			number, linuxATFDCWDTruncated, pathAddress, mode, flags
		if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/app"); stop || err != nil {
			t.Fatalf("faccessat syscall %d stop=%v error=%v", number, stop, err)
		}
		return cpu.X[0]
	}
	for _, test := range []struct {
		name, path string
		number     uint64
		mode       uint64
		flags      uint64
		want       uint64
	}{
		{name: "owner execute", path: "/app/owner-executable", number: linuxSysFaccessat, mode: 1, want: 0},
		{name: "group read", path: "/app/group-readable", number: linuxSysFaccessat, mode: 4, want: 0},
		{name: "other read", path: "/app/other-readable", number: linuxSysFaccessat2, mode: 4, want: 0},
		{name: "permission denied", path: "/app/group-readable", number: linuxSysFaccessat, mode: 1, want: ^uint64(13)},
		{name: "missing path", path: "/app/missing", number: linuxSysFaccessat, mode: 1, want: ^uint64(1)},
		{name: "invalid flags", path: "/app/group-readable", number: linuxSysFaccessat2, mode: 4, flags: 1, want: ^uint64(21)},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := invoke(test.number, test.path, test.mode, test.flags); got != test.want {
				t.Fatalf("faccessat result=%#x, want %#x", got, test.want)
			}
		})
	}
}

func TestProcessSyscallWritevCombinesGuestVectors(t *testing.T) {
	const vectorsAddress = uint64(0x1000)
	const firstDataAddress = uint64(0x3000)
	const secondDataAddress = uint64(0x4000)
	memory := NewMemory()
	for _, region := range []struct {
		address uint64
		size    int
	}{{vectorsAddress, 64}, {firstDataAddress, 64}, {secondDataAddress, 64}} {
		if err := memory.Map(region.address, make([]byte, region.size)); err != nil {
			t.Fatal(err)
		}
	}
	first, second := []byte("Termux "), []byte("ready\n")
	if err := memory.Write(firstDataAddress, first); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(secondDataAddress, second); err != nil {
		t.Fatal(err)
	}
	vectors := make([]byte, 32)
	binary.LittleEndian.PutUint64(vectors[0:8], firstDataAddress)
	binary.LittleEndian.PutUint64(vectors[8:16], uint64(len(first)))
	binary.LittleEndian.PutUint64(vectors[16:24], secondDataAddress)
	binary.LittleEndian.PutUint64(vectors[24:32], uint64(len(second)))
	if err := memory.Write(vectorsAddress, vectors); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysWritev, 2, vectorsAddress, 2
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 13 {
		t.Fatalf("writev result=%d stop=%v err=%v; want 13", cpu.X[0], stop, err)
	}
	if string(result.Stderr) != string(first)+string(second) {
		t.Fatalf("writev stderr=%q; want %q", result.Stderr, string(first)+string(second))
	}
	cpu.X[0], cpu.X[1], cpu.X[2] = 2, 0x9000, 1
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(14) {
		t.Fatalf("writev invalid vector result=%#x stop=%v err=%v; want -EFAULT", cpu.X[0], stop, err)
	}
	cpu.X[0], cpu.X[1], cpu.X[2] = 2, vectorsAddress, processMaxIOVecs+1
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(22) {
		t.Fatalf("writev oversized vector count result=%#x stop=%v err=%v; want -EINVAL", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallFadvise64ValidatesRegularGuestFiles(t *testing.T) {
	result := &ProcessResult{openFiles: map[uint64]*processGuestFile{
		3: {path: "/data/data/com.termux/files/usr/lib/file", readable: true},
		4: {path: "/data/data/com.termux/files/usr/lib", directory: true},
	}}
	cpu := NewCPU(NewMemory())
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3] = linuxSysFadvise64, 3, 0, 0, 2
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("fadvise64 sequential hint returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	cpu.X[0], cpu.X[3] = 3, 6
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(21) {
		t.Fatalf("fadvise64 invalid advice returned %#x stop=%v err=%v; want -EINVAL", cpu.X[0], stop, err)
	}
	cpu.X[0], cpu.X[3] = 4, 2
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(28) {
		t.Fatalf("fadvise64 directory fd returned %#x stop=%v err=%v; want -ESPIPE", cpu.X[0], stop, err)
	}
	cpu.X[0] = 99
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(8) {
		t.Fatalf("fadvise64 invalid fd returned %#x stop=%v err=%v; want -EBADF", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallRtSigprocmaskTracksOneThreadSignalMask(t *testing.T) {
	const (
		setAddress = uint64(0x1000)
		oldAddress = uint64(0x1008)
	)
	memory := NewMemory()
	if err := memory.Map(setAddress, make([]byte, 24)); err != nil {
		t.Fatal(err)
	}
	requested := uint64(1<<1 | 1<<8 | 1<<18) // SIGINT, SIGKILL, SIGSTOP
	if err := memory.WriteUint(setAddress, 8, requested); err != nil {
		t.Fatal(err)
	}
	result := &ProcessResult{signalMask: 1 << 2}
	cpu := NewCPU(memory)
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3] = linuxSysRtSigprocmask, 0, setAddress, oldAddress, 8
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("rt_sigprocmask block result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if result.signalMask != ((1 << 2) | (1 << 1)) {
		t.Fatalf("blocked signal mask=%#x; want SIGQUIT and SIGINT only", result.signalMask)
	}
	oldMask, err := memory.ReadUint(oldAddress, 8)
	if err != nil || oldMask != 1<<2 {
		t.Fatalf("old signal mask=%#x err=%v; want prior SIGQUIT mask", oldMask, err)
	}
	cpu.X[0], cpu.X[2] = 1, 0 // SIG_UNBLOCK, no old-mask output
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 || result.signalMask != 1<<2 {
		t.Fatalf("rt_sigprocmask unblock mask=%#x result=%#x stop=%v err=%v", result.signalMask, cpu.X[0], stop, err)
	}
	cpu.X[3] = 16
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(21) {
		t.Fatalf("rt_sigprocmask invalid sigsetsize result=%#x stop=%v err=%v; want -EINVAL", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallSigaltstackQueriesReplacesAndDisablesStack(t *testing.T) {
	const base = uint64(0x77000000)
	const (
		queryAddress   = base
		requestAddress = base + 0x40
		oldAddress     = base + 0x80
	)
	memory := NewMemory()
	if err := memory.Map(base, make([]byte, 0x100)); err != nil {
		t.Fatal(err)
	}
	result := &ProcessResult{signalStack: processSignalStack{
		sp:   processAltSignalStackBase + processAltSignalStackGuard,
		size: processAltSignalStackSize - processAltSignalStackGuard,
	}}
	cpu := NewCPU(memory)
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysSigaltstack, 0, queryAddress
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("sigaltstack initial query returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if sp, _ := memory.ReadUint(queryAddress, 8); sp != result.signalStack.sp {
		t.Fatalf("initial alternate stack pointer=%#x, want %#x", sp, result.signalStack.sp)
	}
	if flags, _ := memory.ReadUint(queryAddress+8, 4); flags != 0 {
		t.Fatalf("initial alternate stack flags=%#x, want enabled", flags)
	}
	if size, _ := memory.ReadUint(queryAddress+16, 8); size != result.signalStack.size {
		t.Fatalf("initial alternate stack size=%#x, want %#x", size, result.signalStack.size)
	}

	request := make([]byte, linuxSignalStackBytes)
	binary.LittleEndian.PutUint64(request[0:8], 0x4000)
	binary.LittleEndian.PutUint64(request[16:24], 8192)
	if err := memory.Write(requestAddress, request); err != nil {
		t.Fatal(err)
	}
	cpu.X[0], cpu.X[1] = requestAddress, oldAddress
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("sigaltstack replacement returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if oldSP, _ := memory.ReadUint(oldAddress, 8); oldSP != processAltSignalStackBase+processAltSignalStackGuard {
		t.Fatalf("replaced stack's prior pointer=%#x", oldSP)
	}
	if result.signalStack.sp != 0x4000 || result.signalStack.size != 8192 || result.signalStack.flags != 0 {
		t.Fatalf("replacement stack state=%+v", result.signalStack)
	}

	clear(request)
	binary.LittleEndian.PutUint32(request[8:12], linuxSSDisable)
	if err := memory.Write(requestAddress, request); err != nil {
		t.Fatal(err)
	}
	cpu.X[0], cpu.X[1] = requestAddress, oldAddress
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("sigaltstack disable returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if oldSP, _ := memory.ReadUint(oldAddress, 8); oldSP != 0x4000 {
		t.Fatalf("disabled stack's prior pointer=%#x, want 0x4000", oldSP)
	}
	if result.signalStack != (processSignalStack{flags: linuxSSDisable}) {
		t.Fatalf("disabled stack state=%+v", result.signalStack)
	}
}

func TestProcessSyscallSigaltstackRejectsInvalidConfiguration(t *testing.T) {
	const base = uint64(0x77001000)
	memory := NewMemory()
	if err := memory.Map(base, make([]byte, 0x100)); err != nil {
		t.Fatal(err)
	}
	result := &ProcessResult{}
	cpu := NewCPU(memory)
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysSigaltstack, 0x9000, 0
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(13) {
		t.Fatalf("bad sigaltstack input pointer returned %#x stop=%v err=%v; want -EFAULT", cpu.X[0], stop, err)
	}

	request := make([]byte, linuxSignalStackBytes)
	binary.LittleEndian.PutUint64(request[0:8], 0x4000)
	binary.LittleEndian.PutUint64(request[16:24], linuxMinSignalStackSize-1)
	if err := memory.Write(base, request); err != nil {
		t.Fatal(err)
	}
	cpu.X[0] = base
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(12) {
		t.Fatalf("undersized sigaltstack returned %#x stop=%v err=%v; want -ENOMEM", cpu.X[0], stop, err)
	}

	binary.LittleEndian.PutUint64(request[16:24], linuxMinSignalStackSize)
	binary.LittleEndian.PutUint32(request[8:12], 1) // SS_ONSTACK cannot be installed by a guest.
	if err := memory.Write(base, request); err != nil {
		t.Fatal(err)
	}
	cpu.X[0] = base
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(22) {
		t.Fatalf("SS_ONSTACK install returned %#x stop=%v err=%v; want -EINVAL", cpu.X[0], stop, err)
	}

	binary.LittleEndian.PutUint32(request[8:12], 0)
	binary.LittleEndian.PutUint64(request[0:8], processGuestAddressLimit-4096)
	if err := memory.Write(base, request); err != nil {
		t.Fatal(err)
	}
	cpu.X[0] = base
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(13) {
		t.Fatalf("out-of-range sigaltstack returned %#x stop=%v err=%v; want -EFAULT", cpu.X[0], stop, err)
	}
	binary.LittleEndian.PutUint64(request[0:8], 0x4000)
	if err := memory.Write(base, request); err != nil {
		t.Fatal(err)
	}
	cpu.X[0], cpu.X[1] = base, 0x9000
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(13) {
		t.Fatalf("bad old sigaltstack pointer returned %#x stop=%v err=%v; want -EFAULT", cpu.X[0], stop, err)
	}
	if result.signalStack != (processSignalStack{}) {
		t.Fatalf("failed sigaltstack output pointer changed state: %+v", result.signalStack)
	}
}

func TestProcessSyscallRtSigactionStoresAndQueriesGuestActions(t *testing.T) {
	const base = uint64(0x77000000)
	const (
		actionAddress    = base
		oldActionAddress = base + 0x40
		queryAddress     = base + 0x80
	)
	memory := NewMemory()
	if err := memory.Map(base, make([]byte, 0x100)); err != nil {
		t.Fatal(err)
	}
	requestedMask := uint64(1<<1 | 1<<8 | 1<<18) // SIGINT, SIGKILL, SIGSTOP
	for offset, value := range map[uint64]uint64{
		actionAddress: 0x12345678, actionAddress + 8: 0x10000000,
		actionAddress + 16: 0x87654321, actionAddress + 24: requestedMask,
	} {
		if err := memory.WriteUint(offset, 8, value); err != nil {
			t.Fatal(err)
		}
	}
	result := &ProcessResult{}
	cpu := NewCPU(memory)
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3] = linuxSysRtSigaction, 17, actionAddress, oldActionAddress, 8
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("rt_sigaction set returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if oldHandler, _ := memory.ReadUint(oldActionAddress, 8); oldHandler != 0 {
		t.Fatalf("first old rt_sigaction handler=%#x, want SIG_DFL (0)", oldHandler)
	}
	wantMask := uint64(1 << 1)
	if action, ok := result.signalActions[17]; !ok || action.handler != 0x12345678 || action.flags != 0x10000000 ||
		action.restorer != 0x87654321 || action.mask != wantMask {
		t.Fatalf("stored rt_sigaction=%+v ok=%v", action, ok)
	}
	cpu.X[0], cpu.X[1], cpu.X[2] = 17, 0, queryAddress
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("rt_sigaction query returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if handler, _ := memory.ReadUint(queryAddress, 8); handler != 0x12345678 {
		t.Fatalf("queried rt_sigaction handler=%#x", handler)
	}
	if mask, _ := memory.ReadUint(queryAddress+24, 8); mask != wantMask {
		t.Fatalf("queried rt_sigaction mask=%#x, want %#x", mask, wantMask)
	}
	cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3] = 9, actionAddress, 0, 8
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(22) {
		t.Fatalf("SIGKILL handler install returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	cpu.X[0], cpu.X[1], cpu.X[3] = 17, 0x5000, 8
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(13) {
		t.Fatalf("rt_sigaction bad pointer returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	cpu.X[3] = 16
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(21) {
		t.Fatalf("rt_sigaction invalid sigsetsize returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallFcntlTracksFlagsAndDuplicatesGuestFiles(t *testing.T) {
	file := &processGuestFile{data: []byte("guest data"), readable: true}
	result := &ProcessResult{openFiles: map[uint64]*processGuestFile{3: file}, openFileBytes: uint64(len(file.data))}
	cpu := NewCPU(NewMemory())
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysFcntl, 3, linuxFLGet
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("F_GETFL returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	cpu.X[1], cpu.X[2] = linuxFDSet, linuxFDCloseOnExec
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("F_SETFD returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	cpu.X[0], cpu.X[1], cpu.X[2] = 3, linuxFDupCloseOnExec, 4
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 4 || result.openFiles[4] != file {
		t.Fatalf("F_DUPFD_CLOEXEC returned %#x stop=%v err=%v files=%v", cpu.X[0], stop, err, result.openFiles)
	}
	cpu.X[0], cpu.X[1] = 4, linuxFDGet
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != linuxFDCloseOnExec {
		t.Fatalf("duplicate F_GETFD returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	cpu.X[8], cpu.X[0] = linuxSysClose, 3
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 || result.openFileBytes != uint64(len(file.data)) {
		t.Fatalf("close of one duplicate returned %#x stop=%v err=%v openBytes=%d", cpu.X[0], stop, err, result.openFileBytes)
	}
	cpu.X[0] = 4
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 || result.openFileBytes != 0 {
		t.Fatalf("close of final duplicate returned %#x stop=%v err=%v openBytes=%d", cpu.X[0], stop, err, result.openFileBytes)
	}
}

func TestProcessSyscallAnonymousMmapIsBoundedAndGuestOwned(t *testing.T) {
	memory := NewMemory()
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	cpu.X[8], cpu.X[1], cpu.X[2], cpu.X[3], cpu.X[4] = linuxSysMmap, 0x2001, 3, 0x22, ^uint64(0)
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil {
		t.Fatalf("mmap stop=%v err=%v", stop, err)
	}
	base := cpu.X[0]
	if base != processMmapBase || result.mmapBytes != 0x3000 {
		t.Fatalf("mmap base=%#x length=%#x", base, result.mmapBytes)
	}
	if err := memory.WriteUint(base, 8, 0x1234); err != nil {
		t.Fatal(err)
	}
	if value, err := memory.ReadUint(base, 8); err != nil || value != 0x1234 {
		t.Fatalf("guest mmap readback=%#x, err=%v", value, err)
	}
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysMunmap, base+pageSize, pageSize
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("munmap result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if _, err := memory.ReadUint(base+pageSize, 1); err == nil {
		t.Fatal("munmap left the selected guest page mapped")
	}
	if result.mmapBytes != 2*pageSize {
		t.Fatalf("munmap tracked %d bytes, want %d", result.mmapBytes, 2*pageSize)
	}
	if _, err := memory.ReadUint(base+2*pageSize, 1); err != nil {
		t.Fatalf("munmap damaged the page after the range: %v", err)
	}
	cpu.X[1] = processMaxMmapBytes + 1
	cpu.X[8] = linuxSysMmap
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(11) {
		t.Fatalf("oversized mmap result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	cpu.X[1], cpu.X[3] = 0x1000, 0x02 // file-backed MAP_PRIVATE is not provided
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(21) {
		t.Fatalf("file-backed mmap result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallMprotectValidatesGuestPages(t *testing.T) {
	const base = uint64(0x74000000)
	memory := NewMemory()
	if err := memory.Map(base, make([]byte, 2*pageSize)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysMprotect, base, pageSize+1, 0x1|0x4
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("mprotect mapped range returned %#x, stop=%v err=%v", cpu.X[0], stop, err)
	}
	cpu.X[0], cpu.X[1], cpu.X[2] = base+1, pageSize, 0x1
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(21) {
		t.Fatalf("unaligned mprotect returned %#x, stop=%v err=%v; want -EINVAL", cpu.X[0], stop, err)
	}
	cpu.X[0], cpu.X[1], cpu.X[2] = base, pageSize, 0x8
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(21) {
		t.Fatalf("unknown mprotect flags returned %#x, stop=%v err=%v; want -EINVAL", cpu.X[0], stop, err)
	}
	cpu.X[0], cpu.X[1], cpu.X[2] = base+2*pageSize, pageSize, 0x1
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(12) {
		t.Fatalf("unmapped mprotect returned %#x, stop=%v err=%v; want -ENOMEM", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallMmapFixedReplacesAndNoReplaceRejects(t *testing.T) {
	const base = uint64(0x73000000)
	memory := NewMemory()
	if err := memory.Map(base, []byte("old mapping")); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3] = linuxSysMmap, base, 0x1000, 3, 0x32 // MAP_FIXED | PRIVATE | ANONYMOUS
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != base {
		t.Fatalf("fixed mmap result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if value, err := memory.ReadUint(base, 8); err != nil || value != 0 {
		t.Fatalf("fixed mmap did not replace the old bytes: %#x err=%v", value, err)
	}
	if result.mmapBytes != pageSize {
		t.Fatalf("fixed mmap tracks %d bytes, want %d", result.mmapBytes, pageSize)
	}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[3] = linuxSysMmap, base, 0x1000, linuxMAPPrivate|linuxMAPAnonymous|linuxMAPFixedNoReplace
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(16) {
		t.Fatalf("MAP_FIXED_NOREPLACE result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if result.mmapBytes != pageSize {
		t.Fatalf("rejected MAP_FIXED_NOREPLACE changed usage to %d bytes", result.mmapBytes)
	}
}

func TestProcessSyscallMmapFixedReclaimsOnlyReplacedBytes(t *testing.T) {
	memory := NewMemory()
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	cpu.X[8], cpu.X[1], cpu.X[3] = linuxSysMmap, 2*pageSize, linuxMAPPrivate|linuxMAPAnonymous
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil {
		t.Fatalf("initial mmap stop=%v err=%v", stop, err)
	}
	base := cpu.X[0]
	if result.mmapBytes != 2*pageSize {
		t.Fatalf("initial mmap tracks %d bytes, want %d", result.mmapBytes, 2*pageSize)
	}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[3] = linuxSysMmap, base, pageSize, linuxMAPPrivate|linuxMAPAnonymous|linuxMAPFixed
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != base {
		t.Fatalf("partial MAP_FIXED result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if result.mmapBytes != 2*pageSize {
		t.Fatalf("partial replacement tracks %d bytes, want %d", result.mmapBytes, 2*pageSize)
	}
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysMunmap, base, 2*pageSize
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("final munmap result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if result.mmapBytes != 0 || len(result.mmapRegions) != 0 {
		t.Fatalf("munmap left %d bytes in %d tracked mappings", result.mmapBytes, len(result.mmapRegions))
	}
}

func TestProcessSyscallMmapFixedNoReplaceTracksMapping(t *testing.T) {
	const base = uint64(0x74000000)
	memory := NewMemory()
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[3] = linuxSysMmap, base, pageSize, linuxMAPPrivate|linuxMAPAnonymous|linuxMAPFixedNoReplace
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != base {
		t.Fatalf("MAP_FIXED_NOREPLACE result=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if result.mmapBytes != pageSize || len(result.mmapRegions) != 1 {
		t.Fatalf("MAP_FIXED_NOREPLACE tracks %d bytes in %d regions", result.mmapBytes, len(result.mmapRegions))
	}
}

func TestProcessSyscallMmapReservesBionicAllocatorArenaLazily(t *testing.T) {
	const length = uint64(4 << 30)
	memory := NewMemory()
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	cpu.X[8], cpu.X[1], cpu.X[2], cpu.X[3] = linuxSysMmap, length, 0x3, linuxMAPPrivate|linuxMAPAnonymous
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil {
		t.Fatalf("4 GiB anonymous mmap stop=%v err=%v", stop, err)
	}
	base := cpu.X[0]
	if base != processMmapBase || result.mmapBytes != length || !memory.Covers(base, length) {
		t.Fatalf("mmap base=%#x virtualBytes=%d covered=%v", base, result.mmapBytes, memory.Covers(base, length))
	}
	if memory.sparseBytes != 0 {
		t.Fatalf("mmap eagerly committed %d guest bytes", memory.sparseBytes)
	}
	if err := memory.WriteUint(base+length-pageSize, 8, 0x12345678); err != nil {
		t.Fatalf("write near the end of reserved allocator arena: %v", err)
	}
	if value, err := memory.ReadUint(base+length-pageSize, 8); err != nil || value != 0x12345678 {
		t.Fatalf("allocator arena readback=%#x err=%v", value, err)
	}
	if memory.sparseBytes != pageSize {
		t.Fatalf("allocator arena write committed %d bytes, want one page", memory.sparseBytes)
	}
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysMunmap, base, length
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("munmap 4 GiB allocator arena=%#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if result.mmapBytes != 0 || memory.sparseBytes != 0 || memory.Covers(base, length) {
		t.Fatalf("munmap retained virtual=%d resident=%d covered=%v", result.mmapBytes, memory.sparseBytes, memory.Covers(base, length))
	}
}

func TestProcessSyscallUtimensAtUpdatesDescriptorTimes(t *testing.T) {
	const memoryBase = uint64(0x76000000)
	memory := NewMemory()
	if err := memory.Map(memoryBase, make([]byte, 0x2000)); err != nil {
		t.Fatal(err)
	}
	var timespec [32]byte
	binary.LittleEndian.PutUint64(timespec[0:8], 123)
	binary.LittleEndian.PutUint64(timespec[8:16], 456)
	binary.LittleEndian.PutUint64(timespec[16:24], 789)
	binary.LittleEndian.PutUint64(timespec[24:32], 123456)
	if err := memory.Write(memoryBase, timespec[:]); err != nil {
		t.Fatal(err)
	}
	file := &processGuestFile{path: "/data/data/com.termux/files/usr/lib/copied.so", mode: 0x8000 | 0o600}
	result := &ProcessResult{openFiles: map[uint64]*processGuestFile{3: file}}
	cpu := NewCPU(memory)
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3] = linuxSysUtimensAt, 3, 0, memoryBase, 0
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("utimensat descriptor call returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if file.times.atimeSec != 123 || file.times.atimeNsec != 456 || file.times.mtimeSec != 789 || file.times.mtimeNsec != 123456 {
		t.Fatalf("descriptor timestamp metadata=%+v", file.times)
	}
	if result.statTimes[file.path] != file.times {
		t.Fatalf("path timestamp metadata=%+v want %+v", result.statTimes[file.path], file.times)
	}
	const statAddress = memoryBase + 0x100
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysFstat, 3, statAddress
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("fstat after utimensat returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if mtime, _ := memory.ReadUint(statAddress+88, 8); int64(mtime) != 789 {
		t.Fatalf("fstat mtime=%d, want 789", int64(mtime))
	}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysUtimensAt, 3, 0, memoryBase
	binary.LittleEndian.PutUint64(timespec[8:16], 1_000_000_000)
	if err := memory.Write(memoryBase, timespec[:]); err != nil {
		t.Fatal(err)
	}
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(22) {
		t.Fatalf("invalid utimensat nanoseconds returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	cpu.X[0] = 99
	if stop, err := handleProcessSyscall(cpu, result); stop || err != nil || cpu.X[0] != ^uint64(8) {
		t.Fatalf("utimensat invalid descriptor returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallFchmodPersistsGuestFileMode(t *testing.T) {
	const filename = "/data/data/com.termux/files/usr/lib/copied.so"
	filesystem := &testWritableProcessFiles{
		files: map[string][]byte{filename: []byte("binary payload")},
		modes: map[string]uint32{filename: 0o600},
	}
	file := &processGuestFile{path: filename, data: []byte("binary payload"), mode: 0x8000 | 0o600, writable: true}
	result := &ProcessResult{openFiles: map[uint64]*processGuestFile{4: file}}
	cpu := NewCPU(NewMemory())
	cpu.X[8], cpu.X[0], cpu.X[1] = linuxSysFchmod, 4, 0x8000|0o755
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/"); stop || err != nil || cpu.X[0] != 0 {
		t.Fatalf("fchmod returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	if filesystem.modes[filename] != 0o755 || file.mode != 0x8000|0o755 || string(filesystem.files[filename]) != "binary payload" {
		t.Fatalf("fchmod file mode=%#o metadata=%#o data=%q", filesystem.modes[filename], file.mode, filesystem.files[filename])
	}
	cpu.X[0] = 99
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/"); stop || err != nil || cpu.X[0] != ^uint64(9) {
		t.Fatalf("fchmod invalid descriptor returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
	result.openFiles[4].pathOnly = true
	cpu.X[0] = 4
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, filesystem, "/"); stop || err != nil || cpu.X[0] != ^uint64(9) {
		t.Fatalf("fchmod O_PATH descriptor returned %#x stop=%v err=%v", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallGettidUsesSingleGuestThreadID(t *testing.T) {
	cpu := NewCPU(NewMemory())
	cpu.X[8] = linuxSysGettid
	result := &ProcessResult{GuestPID: 4321}
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, nil, "/"); stop || err != nil || cpu.X[0] != 4321 {
		t.Fatalf("gettid returned %#x stop=%v err=%v; want guest TID 4321", cpu.X[0], stop, err)
	}
}

func TestProcessSyscallSetTidAddressClearsGuestTIDOnExit(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x1000, make([]byte, 4)); err != nil {
		t.Fatal(err)
	}
	if err := memory.WriteUint(0x1000, 4, 4321); err != nil {
		t.Fatal(err)
	}
	result := &ProcessResult{GuestPID: 4321}
	cpu := NewCPU(memory)
	cpu.X[8], cpu.X[0] = linuxSysSetTidAddress, 0x1000
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, nil, "/"); stop || err != nil ||
		cpu.X[0] != 4321 || result.clearTIDAddress != 0x1000 {
		t.Fatalf("set_tid_address returned %#x stop=%v target=%#x err=%v",
			cpu.X[0], stop, result.clearTIDAddress, err)
	}
	if got, err := memory.ReadUint(0x1000, 4); err != nil || got != 4321 {
		t.Fatalf("set_tid_address changed the word before exit: value=%d err=%v", got, err)
	}
	cpu.X[8], cpu.X[0] = linuxSysExit, 0
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, nil, "/"); !stop || err != nil ||
		result.ExitCode != 0 || result.clearTIDAddress != 0 {
		t.Fatalf("exit after set_tid_address stop=%v code=%d target=%#x err=%v",
			stop, result.ExitCode, result.clearTIDAddress, err)
	}
	if got, err := memory.ReadUint(0x1000, 4); err != nil || got != 0 {
		t.Fatalf("exit did not clear guest TID: value=%d err=%v", got, err)
	}
}

func TestProcessSyscallTgkillTerminatesGuestOnDefaultAbort(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x1000, make([]byte, 4)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysTgkill, 4321, 4321, 6
	result := &ProcessResult{GuestPID: 4321, clearTIDAddress: 0x1000}
	stop, err := handleProcessSyscallWithFilesystem(cpu, result, nil, "/")
	if err != nil || !stop || cpu.X[0] != 0 || result.ExitCode != 134 {
		t.Fatalf("tgkill(SIGABRT) returned %#x stop=%v exit=%d err=%v; want process exit 134",
			cpu.X[0], stop, result.ExitCode, err)
	}
	if got, readErr := memory.ReadUint(0x1000, 4); readErr != nil || got != 0 {
		t.Fatalf("tgkill(SIGABRT) did not clear set_tid_address: value=%d err=%v", got, readErr)
	}
}
