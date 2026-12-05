package nativearm64

import (
	"encoding/binary"
	"testing"
)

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
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3] = linuxSysNewfstatAt, linuxATFDCWD, pathAddress, statBuffer, 0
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
	cpu.X[0], cpu.X[3] = linuxATFDCWD, linuxATSymlinkNoFollow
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

func TestProcessSyscallMmapFixedReplacesAndNoReplaceRejects(t *testing.T) {
	const base = uint64(0x73000000)
	memory := NewMemory()
	if err := memory.Map(base, []byte("old mapping")); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[3] = linuxSysMmap, base, 0x1000, 0x32 // MAP_FIXED | PRIVATE | ANONYMOUS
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
