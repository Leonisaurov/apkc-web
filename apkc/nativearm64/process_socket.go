package nativearm64

import (
	"encoding/binary"
	"math"
)

const (
	linuxAFUnix           = uint64(1)
	linuxSockStream       = uint64(1)
	linuxSockDatagram     = uint64(2)
	linuxSockSeqPacket    = uint64(5)
	linuxSockTypeMask     = uint64(0xf)
	linuxSockNonblock     = uint64(0x800)
	linuxSockCloseOnExec  = uint64(0x80000)
	linuxSockaddrUnixSize = 110
)

func processSocket(result *ProcessResult, domain, socketType, protocol uint64) uint64 {
	if result == nil {
		return ^uint64(13) // -EFAULT
	}
	if domain != linuxAFUnix {
		return ^uint64(96) // -EAFNOSUPPORT: this profile has no network socket provider.
	}
	baseType := socketType & linuxSockTypeMask
	if baseType != linuxSockStream && baseType != linuxSockDatagram && baseType != linuxSockSeqPacket {
		return ^uint64(93) // -ESOCKTNOSUPPORT
	}
	if socketType & ^(linuxSockTypeMask|linuxSockNonblock|linuxSockCloseOnExec) != 0 {
		return ^uint64(21) // -EINVAL
	}
	if protocol != 0 {
		return ^uint64(92) // -EPROTONOSUPPORT
	}
	if len(result.openFiles) >= processMaxOpenFiles {
		return ^uint64(23) // -EMFILE
	}
	file := &processGuestFile{socket: true, socketDomain: domain, socketType: baseType,
		readable: true, writable: true, nonblock: socketType&linuxSockNonblock != 0,
		mode: 0xc000 | 0o600}
	fd := processAllocateOpenFile(result, file)
	if socketType&linuxSockCloseOnExec != 0 {
		processSetCloseOnExec(result, fd, true)
	}
	return fd
}

func processSocketConnect(cpu *CPU, result *ProcessResult, fd, address, addressLength uint64) uint64 {
	_, file, ok := processResolveFD(result, fd)
	if !ok {
		return ^uint64(8) // -EBADF
	}
	if file == nil || !file.socket {
		return ^uint64(87) // -ENOTSOCK
	}
	if address == 0 {
		return ^uint64(13) // -EFAULT
	}
	if addressLength < 2 || addressLength > linuxSockaddrUnixSize || addressLength > math.MaxInt32 {
		return ^uint64(21) // -EINVAL
	}
	addressBytes := make([]byte, int(addressLength))
	if err := cpu.Memory.Read(address, addressBytes); err != nil {
		return ^uint64(13) // -EFAULT
	}
	family := uint64(binary.LittleEndian.Uint16(addressBytes[:2]))
	if family != file.socketDomain {
		return ^uint64(96) // -EAFNOSUPPORT
	}
	// The guest profile has no logd, netd, or abstract UNIX socket services. Keep the
	// descriptor in the guest and report the absent endpoint without touching host sockets.
	return ^uint64(110) // -ECONNREFUSED
}

func processSocketName(cpu *CPU, result *ProcessResult, fd, address, addressLength uint64, peer bool) uint64 {
	_, file, ok := processResolveFD(result, fd)
	if !ok {
		return ^uint64(8) // -EBADF
	}
	if file == nil || !file.socket {
		return ^uint64(87) // -ENOTSOCK
	}
	if peer {
		// The bounded guest profile can create AF_UNIX sockets but has no local socket service or
		// connectable peer. Match Linux's result for a valid, unconnected descriptor.
		return ^uint64(106) // -ENOTCONN
	}
	if addressLength == 0 {
		return ^uint64(13) // -EFAULT
	}
	providedLength, err := cpu.Memory.ReadUint(addressLength, 4)
	if err != nil {
		return ^uint64(13) // -EFAULT
	}
	const familyLength = uint64(2)
	if providedLength != 0 {
		if address == 0 {
			return ^uint64(13) // -EFAULT
		}
		family := make([]byte, familyLength)
		binary.LittleEndian.PutUint16(family, uint16(file.socketDomain))
		if err := cpu.Memory.Write(address, family[:min(providedLength, familyLength)]); err != nil {
			return ^uint64(13) // -EFAULT
		}
	}
	if err := cpu.Memory.WriteUint(addressLength, 4, familyLength); err != nil {
		return ^uint64(13) // -EFAULT
	}
	return 0
}
