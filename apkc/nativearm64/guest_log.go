package nativearm64

import (
	"debug/elf"
	"fmt"
)

const (
	guestLogStoreLimit    = 128
	guestLogTagByteLimit  = 256
	guestLogTextByteLimit = 4096
	guestLiblogWrite      = uint64(0x30000100)
	guestLiblogPrint      = uint64(0x30000110)
	guestLiblogBufWrite   = uint64(0x30000120)
)

// GuestSystemLogEntry stores one bounded call to the Go implementation of Android liblog.
// Message is the literal format string for __android_log_print; variadic formatting is not yet
// modeled. These records stay internal to the emulator and are excluded from JSON results.
type GuestSystemLogEntry struct {
	Function   string
	Buffer     int32
	Priority   int32
	Tag        string
	Message    string
	FormatOnly bool
}

type guestSystemLogStore struct {
	entries []GuestSystemLogEntry
}

func (store *guestSystemLogStore) append(entry GuestSystemLogEntry) {
	if store == nil || len(store.entries) >= guestLogStoreLimit {
		return
	}
	if len(entry.Tag) > guestLogTagByteLimit {
		entry.Tag = entry.Tag[:guestLogTagByteLimit]
	}
	if len(entry.Message) > guestLogTextByteLimit {
		entry.Message = entry.Message[:guestLogTextByteLimit]
	}
	store.entries = append(store.entries, entry)
}

func (store *guestSystemLogStore) snapshot() []GuestSystemLogEntry {
	if store == nil || len(store.entries) == 0 {
		return nil
	}
	return append([]GuestSystemLogEntry(nil), store.entries...)
}

func androidGuestLiblog(store *guestSystemLogStore) ProcessBuiltinLibrary {
	names := []struct {
		name    string
		address uint64
	}{
		{name: "__android_log_write", address: guestLiblogWrite},
		{name: "__android_log_print", address: guestLiblogPrint},
		{name: "__android_log_buf_write", address: guestLiblogBufWrite},
	}
	builtin := ProcessBuiltinLibrary{
		SONAME: "liblog.so", Exports: make(map[SymbolVersion]DynamicSymbol, len(names)),
		Functions: make(map[uint64]ImportFunc, len(names)),
	}
	for _, item := range names {
		builtin.Exports[SymbolVersion{Name: item.name}] = DynamicSymbol{
			Address: item.address, Type: elf.STT_FUNC, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT,
		}
		switch item.name {
		case "__android_log_write":
			builtin.Functions[item.address] = func(cpu *CPU) error {
				tag := guestLogString(cpu.Memory, cpu.X[1], guestLogTagByteLimit)
				message := guestLogString(cpu.Memory, cpu.X[2], guestLogTextByteLimit)
				store.append(GuestSystemLogEntry{Function: item.name, Priority: int32(cpu.X[0]), Tag: tag, Message: message})
				cpu.X[0] = 1
				return nil
			}
		case "__android_log_print":
			builtin.Functions[item.address] = func(cpu *CPU) error {
				tag := guestLogString(cpu.Memory, cpu.X[1], guestLogTagByteLimit)
				format := guestLogString(cpu.Memory, cpu.X[2], guestLogTextByteLimit)
				store.append(GuestSystemLogEntry{Function: item.name, Priority: int32(cpu.X[0]), Tag: tag,
					Message: format, FormatOnly: true})
				cpu.X[0] = 1
				return nil
			}
		case "__android_log_buf_write":
			builtin.Functions[item.address] = func(cpu *CPU) error {
				tag := guestLogString(cpu.Memory, cpu.X[2], guestLogTagByteLimit)
				message := guestLogString(cpu.Memory, cpu.X[3], guestLogTextByteLimit)
				store.append(GuestSystemLogEntry{Function: item.name, Buffer: int32(cpu.X[0]),
					Priority: int32(cpu.X[1]), Tag: tag, Message: message})
				cpu.X[0] = 1
				return nil
			}
		}
	}
	return builtin
}

func guestLogString(memory *Memory, address uint64, limit int) string {
	if address == 0 {
		return "<null>"
	}
	value, err := readCStringLimit(memory, address, limit)
	if err != nil {
		return fmt.Sprintf("<invalid guest string at %#x>", address)
	}
	return value
}
