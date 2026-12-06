package nativearm64

import (
	"encoding/binary"
	"testing"
)

func TestProcessSocketModelsBoundedUnixSocketWithoutHostNetworking(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x2000, make([]byte, linuxSockaddrUnixSize)); err != nil {
		t.Fatal(err)
	}
	address := make([]byte, linuxSockaddrUnixSize)
	binary.LittleEndian.PutUint16(address[:2], uint16(linuxAFUnix))
	copy(address[2:], "/dev/socket/logdw\x00")
	if err := memory.Write(0x2000, address); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	result := &ProcessResult{}
	cpu.X[8] = linuxSysSocket
	cpu.X[0], cpu.X[1], cpu.X[2] = linuxAFUnix,
		linuxSockDatagram|linuxSockNonblock|linuxSockCloseOnExec, 0
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, nil, "/"); stop || err != nil || cpu.X[0] != 3 {
		t.Fatalf("socket(AF_UNIX, DGRAM|NONBLOCK|CLOEXEC)=%#x stop=%v err=%v; want fd 3",
			cpu.X[0], stop, err)
	}
	file := result.openFiles[3]
	if file == nil || !file.socket || file.socketDomain != linuxAFUnix ||
		file.socketType != linuxSockDatagram || !file.nonblock || !result.fdCloseOnExec[3] {
		t.Fatalf("guest socket descriptor=%+v close-on-exec=%v", file, result.fdCloseOnExec[3])
	}
	cpu.X[8], cpu.X[0], cpu.X[1], cpu.X[2] = linuxSysConnect, 3, 0x2000, 2+uint64(len("/dev/socket/logdw"))+1
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, nil, "/"); stop || err != nil || cpu.X[0] != ^uint64(110) {
		t.Fatalf("connect(guest log socket)=%#x stop=%v err=%v; want -ECONNREFUSED",
			cpu.X[0], stop, err)
	}
	cpu.X[8], cpu.X[0] = linuxSysClose, 3
	if stop, err := handleProcessSyscallWithFilesystem(cpu, result, nil, "/"); stop || err != nil || cpu.X[0] != 0 || processFDOpen(result, 3) {
		t.Fatalf("close(guest socket)=%#x stop=%v err=%v; descriptor still open=%v",
			cpu.X[0], stop, err, processFDOpen(result, 3))
	}
}
