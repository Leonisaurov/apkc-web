package nativearm64

import (
	"debug/elf"
	"encoding/binary"
	"fmt"
	"io"
	"strings"
)

// readDynamicLibraryMetadata preserves the dependency and search-path tags needed by a process
// linker. DT_NEEDED may repeat, so collect it from PT_DYNAMIC directly instead of the singleton
// dynamicInfo map. All string data comes from the loaded image's bounded DT_STRTAB.
func readDynamicLibraryMetadata(img *Image, progs []*elf.Prog, dynamic dynamicInfo) error {
	var neededOffsets []uint64
	var sonameOffset, runpathOffset, rpathOffset uint64
	hasSONAME, hasRUNPATH, hasRPATH := false, false, false
	for _, program := range progs {
		if program.Type != elf.PT_DYNAMIC {
			continue
		}
		if program.Filesz > maxImageSpan || program.Filesz%16 != 0 {
			return fmt.Errorf("invalid PT_DYNAMIC size %d while reading library metadata", program.Filesz)
		}
		entries, err := io.ReadAll(program.Open())
		if err != nil || uint64(len(entries)) != program.Filesz {
			return fmt.Errorf("read PT_DYNAMIC library metadata: truncated segment")
		}
		terminated := false
		for offset := 0; offset < len(entries); offset += 16 {
			tag := elf.DynTag(int64(binary.LittleEndian.Uint64(entries[offset:])))
			value := binary.LittleEndian.Uint64(entries[offset+8:])
			if tag == elf.DT_NULL {
				terminated = true
				break
			}
			switch tag {
			case elf.DT_NEEDED:
				neededOffsets = append(neededOffsets, value)
			case elf.DT_SONAME:
				if !hasSONAME {
					sonameOffset, hasSONAME = value, true
				}
			case elf.DT_RUNPATH:
				if !hasRUNPATH {
					runpathOffset, hasRUNPATH = value, true
				}
			case elf.DT_RPATH:
				if !hasRPATH {
					rpathOffset, hasRPATH = value, true
				}
			}
		}
		if !terminated {
			return fmt.Errorf("PT_DYNAMIC has no DT_NULL terminator while reading library metadata")
		}
	}
	if len(neededOffsets) == 0 && !hasSONAME && !hasRUNPATH && !hasRPATH {
		return nil
	}
	stringAddress, hasStringAddress := dynamic[elf.DT_STRTAB]
	stringSize, hasStringSize := dynamic[elf.DT_STRSZ]
	if !hasStringAddress || !hasStringSize || stringAddress == 0 || stringSize == 0 || stringSize > maxImageSpan {
		return fmt.Errorf("ELF dynamic library metadata has no bounded DT_STRTAB/DT_STRSZ")
	}
	stringData, err := img.readVirtual(stringAddress, stringSize)
	if err != nil {
		return fmt.Errorf("read dynamic library DT_STRTAB: %w", err)
	}
	readString := func(offset uint64, tag string) (string, error) {
		if offset >= uint64(len(stringData)) {
			return "", fmt.Errorf("%s string offset %d exceeds DT_STRSZ %d", tag, offset, len(stringData))
		}
		value := cString(stringData[offset:])
		if value == "" || len(value) == len(stringData)-int(offset) {
			return "", fmt.Errorf("%s string at offset %d is empty or unterminated", tag, offset)
		}
		return value, nil
	}
	for _, offset := range neededOffsets {
		name, err := readString(offset, "DT_NEEDED")
		if err != nil {
			return err
		}
		img.Needed = append(img.Needed, name)
	}
	if hasSONAME {
		img.SONAME, err = readString(sonameOffset, "DT_SONAME")
		if err != nil {
			return err
		}
	}
	if hasRUNPATH {
		path, err := readString(runpathOffset, "DT_RUNPATH")
		if err != nil {
			return err
		}
		img.RunPath = strings.Split(path, ":")
	}
	if hasRPATH {
		path, err := readString(rpathOffset, "DT_RPATH")
		if err != nil {
			return err
		}
		img.RPath = strings.Split(path, ":")
	}
	return nil
}
