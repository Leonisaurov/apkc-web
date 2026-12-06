package nativearm64

import (
	"debug/elf"
	"encoding/binary"
	"fmt"
	"math"
)

const (
	versionIndexMask  = uint16(0x7fff)
	versionHiddenBit  = uint16(0x8000)
	maxVersionRecords = uint64(maxImageSpan / 16)
)

type elfVersion struct {
	name  string
	file  string
	index uint16
	flags uint16
}

// ResolveDynamicImport matches an import requirement against one already loaded ELF provider.
// Version indices are local to each ELF and are not compared across objects; names, default/hidden
// version state, symbol type, visibility and the provider SONAME determine the match.
func ResolveDynamicImport(requirement ImportRequirement, provider *Image) (DynamicSymbol, bool) {
	if provider == nil || requirement.Name == "" ||
		(requirement.Library != "" && provider.SONAME != requirement.Library) {
		return DynamicSymbol{}, false
	}
	var selected DynamicSymbol
	found := false
	for version, definition := range provider.DynamicSymbols {
		if version.Name != requirement.Name {
			continue
		}
		if requirement.Version != "" {
			if version.Version != requirement.Version {
				continue
			}
		} else if version.Version != "" && version.Hidden {
			continue
		}
		if requirement.Type != elf.STT_NOTYPE && definition.Type != elf.STT_NOTYPE && requirement.Type != definition.Type {
			continue
		}
		if definition.Binding != elf.STB_GLOBAL && definition.Binding != elf.STB_WEAK {
			continue
		}
		if found && selected.Binding == elf.STB_GLOBAL {
			continue
		}
		selected, found = definition, true
	}
	return selected, found
}

func resolvePreloadedDynamicImport(requirement ImportRequirement, provider *Image) (DynamicSymbol, bool) {
	requirement.Library = ""
	if definition, ok := ResolveDynamicImport(requirement, provider); ok {
		return definition, true
	}
	// Android preloads commonly export unversioned interposers for Bionic symbols that the
	// executable imports with a LIBC version. Preserve the import's type/binding checks while
	// allowing that unversioned preload definition to win the normal ELF interposition order.
	if requirement.Version != "" {
		requirement.Version = ""
		return ResolveDynamicImport(requirement, provider)
	}
	return DynamicSymbol{}, false
}

// readDynamicSymbolVersions joins DT_VERSYM entries to the provider/version records in
// DT_VERNEED and DT_VERDEF. It reads PT_LOAD-backed virtual addresses so section headers are not
// required, as is normal for Android runtime ELF files.
func readDynamicSymbolVersions(img *Image, dynamic dynamicInfo, symbols []dynSymbol) error {
	versionAddress, hasVersym := dynamic[elf.DT_VERSYM]
	needAddress, hasVerneed := dynamic[elf.DT_VERNEED]
	needCount, hasVerneedCount := dynamic[elf.DT_VERNEEDNUM]
	defAddress, hasVerdef := dynamic[elf.DT_VERDEF]
	defCount, hasVerdefCount := dynamic[elf.DT_VERDEFNUM]
	if !hasVersym {
		if hasVerneed || hasVerneedCount || hasVerdef || hasVerdefCount {
			return fmt.Errorf("ELF has version records but no DT_VERSYM table")
		}
		return nil
	}
	if versionAddress == 0 {
		return fmt.Errorf("DT_VERSYM has a zero address")
	}
	if len(symbols) == 0 || uint64(len(symbols)) > maxImageSpan/2 {
		return fmt.Errorf("invalid dynamic symbol count %d for DT_VERSYM", len(symbols))
	}
	versionData, err := img.readVirtual(versionAddress, uint64(len(symbols))*2)
	if err != nil {
		return fmt.Errorf("read DT_VERSYM: %w", err)
	}

	stringAddress, hasStringAddress := dynamic[elf.DT_STRTAB]
	stringSize, hasStringSize := dynamic[elf.DT_STRSZ]
	var stringsData []byte
	if hasVerneed || hasVerneedCount || hasVerdef || hasVerdefCount {
		if !hasStringAddress || !hasStringSize || stringSize == 0 || stringSize > maxImageSpan {
			return fmt.Errorf("ELF version records have no bounded DT_STRTAB/DT_STRSZ")
		}
		stringsData, err = img.readVirtual(stringAddress, stringSize)
		if err != nil {
			return fmt.Errorf("read version DT_STRTAB: %w", err)
		}
	}

	needed := map[uint16]elfVersion{}
	if hasVerneed != hasVerneedCount {
		return fmt.Errorf("incomplete DT_VERNEED/DT_VERNEEDNUM metadata")
	}
	if hasVerneed {
		needed, err = readVersionNeeds(img, needAddress, needCount, stringsData)
		if err != nil {
			return err
		}
	}
	defined := map[uint16]elfVersion{}
	if hasVerdef != hasVerdefCount {
		return fmt.Errorf("incomplete DT_VERDEF/DT_VERDEFNUM metadata")
	}
	if hasVerdef {
		defined, err = readVersionDefinitions(img, defAddress, defCount, stringsData)
		if err != nil {
			return err
		}
	}

	for i := range symbols {
		raw := binary.LittleEndian.Uint16(versionData[i*2 : i*2+2])
		index := raw & versionIndexMask
		symbols[i].versionIdx = index
		symbols[i].versionHidden = raw&versionHiddenBit != 0
		if index < 2 {
			continue
		}
		if symbols[i].shndx == 0 {
			version, ok := needed[index]
			if !ok {
				return fmt.Errorf("undefined dynsym %d %q refers to missing DT_VERNEED index %d", i, symbols[i].name, index)
			}
			symbols[i].version = version.name
			symbols[i].versionLib = version.file
			symbols[i].versionFlags = version.flags
			continue
		}
		version, ok := defined[index]
		if !ok {
			return fmt.Errorf("defined dynsym %d %q refers to missing DT_VERDEF index %d", i, symbols[i].name, index)
		}
		symbols[i].version = version.name
	}
	return nil
}

func readVersionNeeds(img *Image, address, count uint64, stringsData []byte) (map[uint16]elfVersion, error) {
	if address == 0 || count == 0 || count > maxVersionRecords {
		return nil, fmt.Errorf("invalid DT_VERNEED address/count %#x/%d", address, count)
	}
	versions := make(map[uint16]elfVersion)
	current := address
	for i := uint64(0); i < count; i++ {
		row, err := img.readVirtual(current, 16)
		if err != nil {
			return nil, fmt.Errorf("read DT_VERNEED entry %d: %w", i, err)
		}
		version, auxiliaryCount := binary.LittleEndian.Uint16(row), binary.LittleEndian.Uint16(row[2:])
		fileOffset, auxiliaryOffset, nextOffset := binary.LittleEndian.Uint32(row[4:]), binary.LittleEndian.Uint32(row[8:]), binary.LittleEndian.Uint32(row[12:])
		if version != 1 || auxiliaryCount == 0 || uint64(auxiliaryCount) > maxVersionRecords {
			return nil, fmt.Errorf("invalid DT_VERNEED entry %d version/count %d/%d", i, version, auxiliaryCount)
		}
		fileName, err := versionString(stringsData, fileOffset, "DT_VERNEED file")
		if err != nil {
			return nil, err
		}
		auxiliary, err := addVersionOffset(current, auxiliaryOffset, "DT_VERNEED auxiliary")
		if err != nil || auxiliaryOffset == 0 {
			return nil, fmt.Errorf("invalid DT_VERNEED auxiliary offset %d", auxiliaryOffset)
		}
		for j := uint16(0); j < auxiliaryCount; j++ {
			aux, err := img.readVirtual(auxiliary, 16)
			if err != nil {
				return nil, fmt.Errorf("read DT_VERNEED auxiliary %d/%d: %w", i, j, err)
			}
			flags := binary.LittleEndian.Uint16(aux[4:])
			index := binary.LittleEndian.Uint16(aux[6:]) & versionIndexMask
			nameOffset, nextAuxiliary := binary.LittleEndian.Uint32(aux[8:]), binary.LittleEndian.Uint32(aux[12:])
			name, err := versionString(stringsData, nameOffset, "DT_VERNEED version")
			if err != nil {
				return nil, err
			}
			if index < 2 {
				return nil, fmt.Errorf("DT_VERNEED version %q has reserved index %d", name, index)
			}
			if previous, exists := versions[index]; exists && (previous.name != name || previous.file != fileName || previous.flags != flags) {
				return nil, fmt.Errorf("conflicting DT_VERNEED records for version index %d", index)
			}
			versions[index] = elfVersion{name: name, file: fileName, index: index, flags: flags}
			if j+1 < auxiliaryCount {
				auxiliary, err = addVersionOffset(auxiliary, nextAuxiliary, "DT_VERNEED next auxiliary")
				if err != nil || nextAuxiliary == 0 {
					return nil, fmt.Errorf("truncated DT_VERNEED auxiliary chain at %d/%d", i, j)
				}
			} else if nextAuxiliary != 0 {
				return nil, fmt.Errorf("DT_VERNEED auxiliary chain exceeds declared count %d", auxiliaryCount)
			}
		}
		if i+1 < count {
			current, err = addVersionOffset(current, nextOffset, "DT_VERNEED next entry")
			if err != nil || nextOffset == 0 {
				return nil, fmt.Errorf("truncated DT_VERNEED entry chain at %d", i)
			}
		} else if nextOffset != 0 {
			return nil, fmt.Errorf("DT_VERNEED entry chain exceeds declared count %d", count)
		}
	}
	return versions, nil
}

func readVersionDefinitions(img *Image, address, count uint64, stringsData []byte) (map[uint16]elfVersion, error) {
	if address == 0 || count == 0 || count > maxVersionRecords {
		return nil, fmt.Errorf("invalid DT_VERDEF address/count %#x/%d", address, count)
	}
	versions := make(map[uint16]elfVersion)
	current := address
	for i := uint64(0); i < count; i++ {
		row, err := img.readVirtual(current, 20)
		if err != nil {
			return nil, fmt.Errorf("read DT_VERDEF entry %d: %w", i, err)
		}
		version, flags := binary.LittleEndian.Uint16(row), binary.LittleEndian.Uint16(row[2:])
		index := binary.LittleEndian.Uint16(row[4:]) & versionIndexMask
		auxiliaryCount := binary.LittleEndian.Uint16(row[6:])
		auxiliaryOffset, nextOffset := binary.LittleEndian.Uint32(row[12:]), binary.LittleEndian.Uint32(row[16:])
		if version != 1 || auxiliaryCount == 0 || uint64(auxiliaryCount) > maxVersionRecords || index < 1 {
			return nil, fmt.Errorf("invalid DT_VERDEF entry %d version/index/count %d/%d/%d", i, version, index, auxiliaryCount)
		}
		auxiliary, err := addVersionOffset(current, auxiliaryOffset, "DT_VERDEF auxiliary")
		if err != nil || auxiliaryOffset == 0 {
			return nil, fmt.Errorf("invalid DT_VERDEF auxiliary offset %d", auxiliaryOffset)
		}
		var nameOffset uint32
		for j := uint16(0); j < auxiliaryCount; j++ {
			aux, err := img.readVirtual(auxiliary, 8)
			if err != nil {
				return nil, fmt.Errorf("read DT_VERDEF auxiliary %d/%d: %w", i, j, err)
			}
			if j == 0 {
				nameOffset = binary.LittleEndian.Uint32(aux)
			}
			nextAuxiliary := binary.LittleEndian.Uint32(aux[4:])
			if j+1 < auxiliaryCount {
				auxiliary, err = addVersionOffset(auxiliary, nextAuxiliary, "DT_VERDEF next auxiliary")
				if err != nil || nextAuxiliary == 0 {
					return nil, fmt.Errorf("truncated DT_VERDEF auxiliary chain at %d/%d", i, j)
				}
			} else if nextAuxiliary != 0 {
				return nil, fmt.Errorf("DT_VERDEF auxiliary chain exceeds declared count %d", auxiliaryCount)
			}
		}
		name, err := versionString(stringsData, nameOffset, "DT_VERDEF version")
		if err != nil {
			return nil, err
		}
		if previous, exists := versions[index]; exists && previous.name != name {
			return nil, fmt.Errorf("conflicting DT_VERDEF records for version index %d", index)
		}
		versions[index] = elfVersion{name: name, index: index, flags: flags}
		if i+1 < count {
			current, err = addVersionOffset(current, nextOffset, "DT_VERDEF next entry")
			if err != nil || nextOffset == 0 {
				return nil, fmt.Errorf("truncated DT_VERDEF entry chain at %d", i)
			}
		} else if nextOffset != 0 {
			return nil, fmt.Errorf("DT_VERDEF entry chain exceeds declared count %d", count)
		}
	}
	return versions, nil
}

func versionString(stringsData []byte, offset uint32, context string) (string, error) {
	if uint64(offset) >= uint64(len(stringsData)) {
		return "", fmt.Errorf("%s string offset %d exceeds DT_STRSZ %d", context, offset, len(stringsData))
	}
	value := cString(stringsData[offset:])
	if value == "" || len(value) == len(stringsData)-int(offset) {
		return "", fmt.Errorf("%s string at offset %d is empty or unterminated", context, offset)
	}
	return value, nil
}

func addVersionOffset(address uint64, offset uint32, context string) (uint64, error) {
	if uint64(offset) > math.MaxUint64-address {
		return 0, fmt.Errorf("%s address overflows", context)
	}
	return address + uint64(offset), nil
}
