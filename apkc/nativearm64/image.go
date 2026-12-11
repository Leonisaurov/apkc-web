// Package nativearm64 implements the pure-Go guest-memory and ELF loading layer used by the
// experimental ARM64 native runtime. It does not load guest code into the host process.
package nativearm64

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
)

const (
	imageBase    uint64 = 0x10000000
	pageSize     uint64 = 0x1000
	maxImageSpan uint64 = 64 << 20
)

// ResolveImport maps a required guest import to a guest address. The runtime normally supplies
// addresses of Go-implemented Bionic/JNI stubs. An import without an explicit mapping is rejected.
type ResolveImport func(name string) (uint64, bool)

// ImportRequirement describes the ELF symbol and provider required by one relocation. Version
// metadata is empty for unversioned symbols. VersionIndex is the ELF index after masking the
// versym hidden bit; Hidden retains that bit for exact version matching.
type ImportRequirement struct {
	Name         string
	Version      string
	Library      string
	VersionIndex uint16
	Hidden       bool
	Flags        uint16
	Type         elf.SymType
	Binding      elf.SymBind
	Visibility   elf.SymVis
}

// ResolveVersionedImport binds one dynamic import using its ELF symbol version and provider.
type ResolveVersionedImport func(ImportRequirement) (uint64, bool)

// SymbolVersion identifies one externally visible dynamic symbol definition in an ELF image.
type SymbolVersion struct {
	Name    string
	Version string
	Index   uint16
	Hidden  bool
}

// DynamicSymbol describes an externally visible ELF definition available to a process linker.
type DynamicSymbol struct {
	Address    uint64
	Type       elf.SymType
	Binding    elf.SymBind
	Visibility elf.SymVis
}

// Relocations is a count of relocation kinds applied while loading an image.
type Relocations struct {
	Relative uint32
	RELR     uint32
	GlobDat  uint32
	JumpSlot uint32
	Abs64    uint32
	TLSDesc  uint32
}

// Image is a relocated ELF image in guest address space.
type Image struct {
	Base               uint64
	MinVAddr           uint64
	MaxVAddr           uint64
	Memory             []byte
	pageProtections    []uint8
	Symbols            map[string]uint64
	ExportedSymbols    map[string]uint64
	DynamicSymbols     map[SymbolVersion]DynamicSymbol
	SONAME             string
	Needed             []string
	RunPath            []string
	RPath              []string
	Imports            []string
	ImportRequirements []ImportRequirement
	Relocations        Relocations
	nativeTLS          *nativeTLSSegment
}

type dynSymbol struct {
	name          string
	value         uint64
	shndx         uint16
	info          byte
	visibility    elf.SymVis
	version       string
	versionLib    string
	versionIdx    uint16
	versionHidden bool
	versionFlags  uint16
}

const shnAbs = 0xfff1

var (
	errNoPTDynamic          = errors.New("ELF has no PT_DYNAMIC segment")
	errNoDynamicSymbolBound = errors.New("ELF has no DT_HASH or DT_GNU_HASH symbol bound")
)

// Load maps PT_LOAD segments and applies the bounded AArch64 RELA and RELR relocations currently
// covered by real AndroidX and Termux fixtures. It intentionally rejects unknown machines,
// imports, or relocation kinds.
func Load(data []byte, resolve ResolveImport) (*Image, error) {
	return LoadAt(data, imageBase, resolve)
}

// LoadAt loads an ET_DYN image at the requested guest base. Callers use distinct bases for each
// loaded DSO or process image; the default Load entry point remains convenient for one image.
func LoadAt(data []byte, base uint64, resolve ResolveImport) (*Image, error) {
	if resolve == nil {
		return LoadAtVersioned(data, base, nil)
	}
	return LoadAtVersioned(data, base, func(requirement ImportRequirement) (uint64, bool) {
		return resolve(requirement.Name)
	})
}

// LoadAtVersioned loads an ET_DYN image and gives the import resolver exact DT_VERNEED metadata.
// Process loaders should use this entry point so a same-named symbol from the wrong version or
// shared library cannot be bound accidentally. LoadAt remains the name-only compatibility API.
func LoadAtVersioned(data []byte, base uint64, resolve ResolveVersionedImport) (*Image, error) {
	return loadAtVersionedWithLimit(data, base, maxImageSpan, resolve)
}

func loadAtVersionedWithLimit(data []byte, base, limit uint64, resolve ResolveVersionedImport) (*Image, error) {
	return loadAtVersionedWithTLS(data, base, limit, resolve, nil)
}

func loadAtVersionedWithTLS(data []byte, base, limit uint64, resolve ResolveVersionedImport, tlsResolver func() uint64) (*Image, error) {
	if base == 0 {
		return nil, fmt.Errorf("ELF guest base cannot be zero")
	}
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("read ELF: %w", err)
	}
	if f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB || f.Machine != elf.EM_AARCH64 {
		return nil, fmt.Errorf("unsupported ELF identity: class=%v data=%v machine=%v", f.Class, f.Data, f.Machine)
	}
	if f.Type != elf.ET_DYN {
		return nil, fmt.Errorf("ELF type %v is not ET_DYN", f.Type)
	}

	tls, err := readNativeTLSSegment(f, uint64(len(data)), tlsResolver != nil)
	if err != nil {
		return nil, err
	}
	low, high, err := imageBounds(f, uint64(len(data)), base, limit)
	if err != nil {
		return nil, err
	}
	protections, err := imagePageProtections(f, low, high)
	if err != nil {
		return nil, err
	}
	img := &Image{
		Base: base, MinVAddr: low, MaxVAddr: high, nativeTLS: tls,
		Memory: make([]byte, high-low), pageProtections: protections, Symbols: map[string]uint64{}, ExportedSymbols: map[string]uint64{},
		DynamicSymbols: map[SymbolVersion]DynamicSymbol{},
	}
	for _, p := range f.Progs {
		if p.Type != elf.PT_LOAD || p.Filesz == 0 {
			continue
		}
		// The source was already bounds-checked; copy directly into the final backing.
		// The zero-initialized allocation supplies BSS without a second buffer.
		if err := img.write(img.Base+p.Vaddr, data[p.Off:p.Off+p.Filesz]); err != nil {
			return nil, err
		}
	}

	dynamic, dynamicErr := readDynamicInfo(f.Progs)
	var symbols []dynSymbol
	var relaTables []relaTable
	var relrData []byte
	if errors.Is(dynamicErr, errNoPTDynamic) {
		symbols, relaTables, err = readSectionELFData(f)
		if err != nil {
			return nil, err
		}
	} else if dynamicErr != nil {
		return nil, dynamicErr
	} else {
		if err := readDynamicLibraryMetadata(img, f.Progs, dynamic); err != nil {
			return nil, err
		}
		symbols, err = readDynamicSymbols(img, dynamic)
		if errors.Is(err, errNoDynamicSymbolBound) && len(f.Sections) != 0 {
			symbols, err = readSectionSymbols(f)
		}
		if err != nil {
			return nil, err
		}
		if err := readDynamicSymbolVersions(img, dynamic, symbols); err != nil {
			return nil, err
		}
		relaTables, relrData, err = dynamicRelocationTables(img, dynamic)
		if err != nil {
			return nil, err
		}
	}
	imports := map[string]bool{}
	importRequirements := map[ImportRequirement]bool{}
	recordDynamicSymbols(img, symbols)

	for _, table := range relaTables {
		for off := 0; off < len(table.data); off += 24 {
			b := table.data
			rOffset := binary.LittleEndian.Uint64(b[off:])
			rInfo := binary.LittleEndian.Uint64(b[off+8:])
			rAddend := int64(binary.LittleEndian.Uint64(b[off+16:]))
			symIndex, kind := uint32(rInfo>>32), uint32(rInfo)
			// Old Android relocation_packer uses R_AARCH64_NONE for alignment.
			// NONE must not access or modify any target address.
			if kind == 0 {
				continue
			}
			if rOffset > math.MaxUint64-img.Base {
				return nil, fmt.Errorf("relocation target %#x overflows guest address", rOffset)
			}
			target := img.Base + rOffset
			var value uint64
			switch kind {
			case 1031: // R_AARCH64_TLSDESC
				if err := applyNativeTLSDescriptor(img, f, target, rOffset, symIndex, symbols, rAddend, tlsResolver); err != nil {
					return nil, err
				}
				img.Relocations.TLSDesc++
				continue
			case 1027: // R_AARCH64_RELATIVE
				value = uint64(int64(img.Base) + rAddend)
				img.Relocations.Relative++
			case 1025, 1026, 257: // GLOB_DAT, JUMP_SLOT, ABS64
				if uint64(symIndex) >= uint64(len(symbols)) {
					return nil, fmt.Errorf("relocation %s refers to dynsym %d of %d", table.name, symIndex, len(symbols))
				}
				sym := symbols[symIndex]
				if elf.SymType(sym.info&15) == elf.STT_TLS {
					return nil, fmt.Errorf("ordinary relocation references TLS symbol %q", sym.name)
				}
				address := uint64(0)
				if sym.shndx == 0 {
					if resolve == nil {
						if sym.version != "" {
							return nil, fmt.Errorf("unresolved ELF import %q version %q from %q", sym.name,
								sym.version, sym.versionLib)
						}
						return nil, fmt.Errorf("unresolved ELF import %q", sym.name)
					}
					var ok bool
					requirement := ImportRequirement{
						Name: sym.name, Version: sym.version, Library: sym.versionLib,
						VersionIndex: sym.versionIdx, Hidden: sym.versionHidden, Flags: sym.versionFlags,
						Type: elf.SymType(sym.info & 0x0f), Binding: sym.binding(), Visibility: sym.visibility,
					}
					address, ok = resolve(requirement)
					if !ok {
						if requirement.Version != "" {
							return nil, fmt.Errorf("unresolved ELF import %q version %q from %q", sym.name,
								requirement.Version, requirement.Library)
						}
						return nil, fmt.Errorf("unresolved ELF import %q", sym.name)
					}
					imports[sym.name] = true
					importRequirements[requirement] = true
				} else {
					address = symbolAddress(img.Base, sym)
				}
				value = uint64(int64(address) + rAddend)
				switch kind {
				case 1025:
					img.Relocations.GlobDat++
				case 1026:
					img.Relocations.JumpSlot++
				case 257:
					img.Relocations.Abs64++
				}
			default:
				return nil, fmt.Errorf("unsupported AArch64 relocation %d in %s", kind, table.name)
			}
			var word [8]byte
			binary.LittleEndian.PutUint64(word[:], value)
			if err := img.write(target, word[:]); err != nil {
				return nil, err
			}
		}
	}
	if len(relrData) != 0 {
		count, err := applyRELR(img, relrData)
		if err != nil {
			return nil, err
		}
		img.Relocations.RELR = count
		img.Relocations.Relative += count
	}
	if err := img.finishNativeTLSTemplate(); err != nil {
		return nil, err
	}
	for name := range imports {
		img.Imports = append(img.Imports, name)
	}
	sort.Strings(img.Imports)
	for requirement := range importRequirements {
		img.ImportRequirements = append(img.ImportRequirements, requirement)
	}
	sort.Slice(img.ImportRequirements, func(a, b int) bool {
		left, right := img.ImportRequirements[a], img.ImportRequirements[b]
		if left.Library != right.Library {
			return left.Library < right.Library
		}
		if left.Version != right.Version {
			return left.Version < right.Version
		}
		return left.Name < right.Name
	})
	return img, nil
}

type dynamicInfo map[elf.DynTag]uint64

type relaTable struct {
	name string
	data []byte
}

// imageBounds validates the complete load layout before allocating any image bytes.
func imageBounds(f *elf.File, fileSize, base, limit uint64) (uint64, uint64, error) {
	var low, high uint64 = math.MaxUint64, 0
	for _, p := range f.Progs {
		if p.Type != elf.PT_LOAD {
			continue
		}
		if p.Filesz > p.Memsz || p.Off > fileSize || p.Filesz > fileSize-p.Off {
			return 0, 0, fmt.Errorf("invalid PT_LOAD file range at %#x", p.Vaddr)
		}
		if p.Align > 1 && (p.Align&(p.Align-1) != 0 || p.Vaddr%p.Align != p.Off%p.Align) {
			return 0, 0, fmt.Errorf("invalid PT_LOAD alignment at %#x", p.Vaddr)
		}
		if p.Memsz == 0 {
			continue
		}
		if p.Memsz > math.MaxUint64-p.Vaddr {
			return 0, 0, fmt.Errorf("PT_LOAD range at %#x overflows guest address space", p.Vaddr)
		}
		start := alignDown(p.Vaddr, pageSize)
		endRaw := p.Vaddr + p.Memsz
		if endRaw > math.MaxUint64-(pageSize-1) {
			return 0, 0, fmt.Errorf("PT_LOAD range at %#x cannot be page-aligned", p.Vaddr)
		}
		end := alignUp(endRaw, pageSize)
		if start < low {
			low = start
		}
		if end > high {
			high = end
		}
	}
	if low == math.MaxUint64 || high <= low {
		return 0, 0, fmt.Errorf("invalid PT_LOAD image span [%#x,%#x)", low, high)
	}
	if high-low > limit {
		return 0, 0, fmt.Errorf("guest ELF memory budget exceeded: requested %d bytes, %d remain", high-low, limit)
	}
	if base > math.MaxUint64-high {
		return 0, 0, fmt.Errorf("ELF guest base %#x plus image span overflows", base)
	}
	return low, high, nil
}

// readDynamicInfo reads PT_DYNAMIC instead of relying on section headers, which Android's linker
// does not require in a shared object shipped in an APK.
func readDynamicInfo(progs []*elf.Prog) (dynamicInfo, error) {
	info := dynamicInfo{}
	found := false
	for _, p := range progs {
		if p.Type != elf.PT_DYNAMIC {
			continue
		}
		found = true
		if p.Filesz > maxImageSpan || p.Filesz%16 != 0 {
			return nil, fmt.Errorf("invalid PT_DYNAMIC size %d", p.Filesz)
		}
		data, err := io.ReadAll(p.Open())
		if err != nil {
			return nil, fmt.Errorf("read PT_DYNAMIC: %w", err)
		}
		if uint64(len(data)) != p.Filesz {
			return nil, fmt.Errorf("truncated PT_DYNAMIC: read %d of %d bytes", len(data), p.Filesz)
		}
		terminated := false
		for off := 0; off < len(data); off += 16 {
			tag := elf.DynTag(int64(binary.LittleEndian.Uint64(data[off:])))
			value := binary.LittleEndian.Uint64(data[off+8:])
			if tag == elf.DT_NULL {
				terminated = true
				break
			}
			// DT_NEEDED may repeat. The loader currently consumes only singleton address/size tags.
			if _, exists := info[tag]; !exists {
				info[tag] = value
			}
		}
		if !terminated {
			return nil, fmt.Errorf("PT_DYNAMIC has no DT_NULL terminator")
		}
	}
	if !found {
		return nil, errNoPTDynamic
	}
	return info, nil
}

func readDynamicSymbols(img *Image, dynamic dynamicInfo) ([]dynSymbol, error) {
	symtab, hasSymtab := dynamic[elf.DT_SYMTAB]
	strtab, hasStrtab := dynamic[elf.DT_STRTAB]
	strsz, hasStrsz := dynamic[elf.DT_STRSZ]
	syment, hasSyment := dynamic[elf.DT_SYMENT]
	if !hasSymtab || !hasStrtab || !hasStrsz || !hasSyment || syment != 24 {
		return nil, fmt.Errorf("ELF has no supported PT_DYNAMIC symbol/string tables")
	}
	count, err := dynamicSymbolCount(img, dynamic)
	if err != nil {
		return nil, err
	}
	if count == 0 || count > maxImageSpan/24 {
		return nil, fmt.Errorf("invalid dynamic symbol count %d", count)
	}
	if strsz == 0 || strsz > maxImageSpan {
		return nil, fmt.Errorf("invalid dynamic string table size %d", strsz)
	}
	symbolData, err := img.readVirtual(symtab, count*24)
	if err != nil {
		return nil, fmt.Errorf("read dynamic symbols: %w", err)
	}
	stringData, err := img.readVirtual(strtab, strsz)
	if err != nil {
		return nil, fmt.Errorf("read dynamic strings: %w", err)
	}
	symbols := make([]dynSymbol, int(count))
	for i := range symbols {
		row := symbolData[i*24 : (i+1)*24]
		nameOff := binary.LittleEndian.Uint32(row)
		if uint64(nameOff) >= uint64(len(stringData)) {
			return nil, fmt.Errorf("dynsym %d has invalid name offset %d", i, nameOff)
		}
		symbols[i] = dynSymbol{
			name:       cString(stringData[nameOff:]),
			shndx:      binary.LittleEndian.Uint16(row[6:]),
			value:      binary.LittleEndian.Uint64(row[8:]),
			info:       row[4],
			visibility: elf.SymVis(row[5] & 0x3),
		}
	}
	return symbols, nil
}

func dynamicSymbolCount(img *Image, dynamic dynamicInfo) (uint64, error) {
	if addr, ok := dynamic[elf.DT_HASH]; ok {
		data, err := img.readVirtual(addr, 8)
		if err != nil {
			return 0, fmt.Errorf("read DT_HASH header: %w", err)
		}
		buckets := uint64(binary.LittleEndian.Uint32(data))
		chains := uint64(binary.LittleEndian.Uint32(data[4:]))
		if buckets > maxImageSpan/4 || chains > maxImageSpan/4 {
			return 0, fmt.Errorf("invalid DT_HASH dimensions buckets=%d chains=%d", buckets, chains)
		}
		if _, err := img.readVirtual(addr, 8+(buckets+chains)*4); err != nil {
			return 0, fmt.Errorf("read DT_HASH table: %w", err)
		}
		return chains, nil
	}
	addr, ok := dynamic[elf.DT_GNU_HASH]
	if !ok {
		return 0, errNoDynamicSymbolBound
	}
	data, err := img.virtualView(addr)
	if err != nil {
		return 0, fmt.Errorf("read DT_GNU_HASH: %w", err)
	}
	if len(data) < 16 {
		return 0, fmt.Errorf("truncated DT_GNU_HASH header")
	}
	buckets := uint64(binary.LittleEndian.Uint32(data))
	symbolOffset := uint64(binary.LittleEndian.Uint32(data[4:]))
	bloomSize := uint64(binary.LittleEndian.Uint32(data[8:]))
	if buckets == 0 || bloomSize == 0 || buckets > maxImageSpan/4 || bloomSize > maxImageSpan/8 {
		return 0, fmt.Errorf("invalid DT_GNU_HASH dimensions buckets=%d bloom=%d", buckets, bloomSize)
	}
	bucketStart := uint64(16) + bloomSize*8
	chainStart := bucketStart + buckets*4
	if chainStart > uint64(len(data)) {
		return 0, fmt.Errorf("truncated DT_GNU_HASH buckets")
	}
	var count uint64 = symbolOffset
	for i := uint64(0); i < buckets; i++ {
		bucket := uint64(binary.LittleEndian.Uint32(data[bucketStart+i*4:]))
		if bucket == 0 {
			continue
		}
		if bucket < symbolOffset {
			return 0, fmt.Errorf("DT_GNU_HASH bucket %d precedes symbol offset %d", bucket, symbolOffset)
		}
		index := bucket
		for {
			chainIndex := index - symbolOffset
			chainOff := chainStart + chainIndex*4
			if chainOff > uint64(len(data)) || uint64(len(data))-chainOff < 4 || index >= maxImageSpan/24 {
				return 0, fmt.Errorf("DT_GNU_HASH chain for symbol %d exceeds loaded image", index)
			}
			chain := binary.LittleEndian.Uint32(data[chainOff:])
			if index+1 > count {
				count = index + 1
			}
			if chain&1 != 0 {
				break
			}
			index++
		}
	}
	return count, nil
}

func dynamicRelocationTables(img *Image, dynamic dynamicInfo) ([]relaTable, []byte, error) {
	if dynamic[elf.DT_REL] != 0 || dynamic[elf.DT_RELSZ] != 0 {
		return nil, nil, fmt.Errorf("unsupported ELF REL relocation table")
	}
	const (
		dtRelrSz         elf.DynTag = 35
		dtRelr           elf.DynTag = 36
		dtRelrEnt        elf.DynTag = 37
		dtAndroidRelr    elf.DynTag = 0x6fffe000
		dtAndroidRelrSz  elf.DynTag = 0x6fffe001
		dtAndroidRelrEnt elf.DynTag = 0x6fffe003
	)
	relrAddress, hasRELR := dynamic[dtRelr]
	relrSize, hasRELRSize := dynamic[dtRelrSz]
	relrEntrySize, hasRELREntrySize := dynamic[dtRelrEnt]
	// Android's original RELR tags describe the same encoding. Do not silently
	// ignore them or apply both streams (which would add the load bias twice).
	androidAddress, hasAndroidAddress := dynamic[dtAndroidRelr]
	androidSize, hasAndroidSize := dynamic[dtAndroidRelrSz]
	androidEntry, hasAndroidEntry := dynamic[dtAndroidRelrEnt]
	if hasAndroidAddress || hasAndroidSize || hasAndroidEntry {
		if !hasAndroidAddress || !hasAndroidSize || !hasAndroidEntry {
			return nil, nil, fmt.Errorf("incomplete Android RELR dynamic table")
		}
		if hasRELR || hasRELRSize || hasRELREntrySize {
			if !hasRELR || !hasRELRSize || !hasRELREntrySize || relrAddress != androidAddress || relrSize != androidSize || relrEntrySize != androidEntry {
				return nil, nil, fmt.Errorf("conflicting ELF and Android RELR dynamic tables")
			}
		}
		relrAddress, relrSize, relrEntrySize = androidAddress, androidSize, androidEntry
		hasRELR, hasRELRSize, hasRELREntrySize = true, true, true
	}
	var relrData []byte
	if hasRELR || hasRELRSize || hasRELREntrySize {
		if !hasRELR || !hasRELRSize || !hasRELREntrySize {
			return nil, nil, fmt.Errorf("incomplete ELF RELR dynamic table")
		}
		if relrEntrySize != 8 {
			return nil, nil, fmt.Errorf("unsupported RELR entry size %d", relrEntrySize)
		}
		if relrSize > maxImageSpan || relrSize%8 != 0 {
			return nil, nil, fmt.Errorf("invalid RELR table size %d", relrSize)
		}
		if relrSize != 0 {
			data, err := img.readVirtual(relrAddress, relrSize)
			if err != nil {
				return nil, nil, fmt.Errorf("read DT_RELR: %w", err)
			}
			relrData = append([]byte(nil), data...)
		}
	}
	// AArch64 uses packed RELA; packed REL has implicit addends and is not supported.
	if _, ok := dynamic[0x6000000f]; ok {
		return nil, nil, fmt.Errorf("unsupported Android APS2 REL table")
	}
	if _, ok := dynamic[0x60000010]; ok {
		return nil, nil, fmt.Errorf("unsupported Android APS2 REL size")
	}
	packedAddr, hasPacked := dynamic[0x60000011]
	packedSize, hasPackedSize := dynamic[0x60000012]
	var packed []byte
	if hasPacked || hasPackedSize {
		if !hasPacked || !hasPackedSize || packedSize < 4 || packedSize > maxImageSpan {
			return nil, nil, fmt.Errorf("invalid Android APS2 RELA metadata")
		}
		data, err := img.readVirtual(packedAddr, packedSize)
		if err != nil {
			return nil, nil, fmt.Errorf("read Android APS2: %w", err)
		}
		packed, err = decodeAndroidAPS2(data)
		if err != nil {
			return nil, nil, err
		}
	}
	type tableSpec struct {
		name           string
		addressTag     elf.DynTag
		sizeTag        elf.DynTag
		entrySizeTag   elf.DynTag
		entrySizeFixed uint64
	}
	specs := []tableSpec{
		{name: "DT_RELA", addressTag: elf.DT_RELA, sizeTag: elf.DT_RELASZ, entrySizeTag: elf.DT_RELAENT, entrySizeFixed: 24},
		{name: "DT_JMPREL", addressTag: elf.DT_JMPREL, sizeTag: elf.DT_PLTRELSZ, entrySizeFixed: 24},
	}
	if pltRel, ok := dynamic[elf.DT_PLTREL]; ok && pltRel != uint64(elf.DT_RELA) {
		if size := dynamic[elf.DT_PLTRELSZ]; size != 0 {
			return nil, nil, fmt.Errorf("unsupported DT_PLTREL format %d", pltRel)
		}
	}
	tables := make([]relaTable, 0, len(specs)+1)
	if len(packed) != 0 {
		tables = append(tables, relaTable{name: "DT_ANDROID_RELA", data: packed})
	}
	for _, spec := range specs {
		address, hasAddress := dynamic[spec.addressTag]
		size, hasSize := dynamic[spec.sizeTag]
		if !hasAddress && !hasSize {
			continue
		}
		if !hasAddress || !hasSize {
			return nil, nil, fmt.Errorf("incomplete %s dynamic relocation table", spec.name)
		}
		entrySize := spec.entrySizeFixed
		if spec.entrySizeTag != 0 {
			var ok bool
			entrySize, ok = dynamic[spec.entrySizeTag]
			if !ok {
				return nil, nil, fmt.Errorf("%s has no entry size", spec.name)
			}
		}
		if entrySize != 24 {
			return nil, nil, fmt.Errorf("unsupported RELA entry size %d in %s", entrySize, spec.name)
		}
		if size > maxImageSpan || size%24 != 0 {
			return nil, nil, fmt.Errorf("invalid RELA table size %d in %s", size, spec.name)
		}
		if size == 0 {
			continue
		}
		data, err := img.readVirtual(address, size)
		if err != nil {
			return nil, nil, fmt.Errorf("read %s: %w", spec.name, err)
		}
		tables = append(tables, relaTable{name: spec.name, data: append([]byte(nil), data...)})
	}
	return tables, relrData, nil
}

// applyRELR applies the ELF RELR compact relative relocation stream. Direct entries name one
// relocation address; bitmap entries name up to 63 subsequent 64-bit words. Every target is
// checked against the mapped guest image before it is read or written.
func applyRELR(img *Image, data []byte) (uint32, error) {
	if uint64(len(data)) > maxImageSpan || len(data)%8 != 0 {
		return 0, fmt.Errorf("invalid RELR table length %d", len(data))
	}
	var cursor uint64
	haveCursor := false
	var count uint32
	for off := 0; off < len(data); off += 8 {
		entry := binary.LittleEndian.Uint64(data[off : off+8])
		if entry&1 == 0 {
			if entry%8 != 0 {
				return 0, fmt.Errorf("unaligned RELR relocation address %#x", entry)
			}
			if err := applyOneRELR(img, entry); err != nil {
				return 0, err
			}
			if entry > math.MaxUint64-8 {
				return 0, fmt.Errorf("RELR relocation cursor overflows after %#x", entry)
			}
			cursor = entry + 8
			haveCursor = true
			count++
			continue
		}
		if !haveCursor {
			return 0, fmt.Errorf("RELR bitmap appears before a direct relocation address")
		}
		for bit := uint64(1); bit < 64; bit++ {
			if entry&(uint64(1)<<bit) == 0 {
				continue
			}
			delta := (bit - 1) * 8
			if cursor > math.MaxUint64-delta {
				return 0, fmt.Errorf("RELR bitmap target overflows guest address")
			}
			if err := applyOneRELR(img, cursor+delta); err != nil {
				return 0, err
			}
			count++
		}
		if cursor > math.MaxUint64-63*8 {
			return 0, fmt.Errorf("RELR relocation cursor overflows after bitmap")
		}
		cursor += 63 * 8
	}
	return count, nil
}

func applyOneRELR(img *Image, vaddr uint64) error {
	if vaddr%8 != 0 {
		return fmt.Errorf("unaligned RELR relocation target %#x", vaddr)
	}
	data, err := img.readVirtual(vaddr, 8)
	if err != nil {
		return fmt.Errorf("read RELR target %#x: %w", vaddr, err)
	}
	if vaddr > math.MaxUint64-img.Base {
		return fmt.Errorf("RELR target %#x overflows guest address", vaddr)
	}
	value := binary.LittleEndian.Uint64(data)
	if value > math.MaxUint64-img.Base {
		return fmt.Errorf("RELR relocated value overflows guest address: %#x", value)
	}
	value += img.Base
	var word [8]byte
	binary.LittleEndian.PutUint64(word[:], value)
	if err := img.write(img.Base+vaddr, word[:]); err != nil {
		return fmt.Errorf("write RELR target %#x: %w", vaddr, err)
	}
	return nil
}

func (i *Image) virtualView(vaddr uint64) ([]byte, error) {
	if vaddr > math.MaxUint64-i.Base {
		return nil, fmt.Errorf("ELF virtual address %#x overflows guest address", vaddr)
	}
	off, err := i.offset(i.Base+vaddr, 0)
	if err != nil {
		return nil, err
	}
	return i.Memory[off:], nil
}

func (i *Image) readVirtual(vaddr, size uint64) ([]byte, error) {
	if size > maxImageSpan || size > uint64(math.MaxInt) {
		return nil, fmt.Errorf("ELF virtual read size %d exceeds bounds", size)
	}
	if vaddr > math.MaxUint64-i.Base {
		return nil, fmt.Errorf("ELF virtual address %#x overflows guest address", vaddr)
	}
	off, err := i.offset(i.Base+vaddr, int(size))
	if err != nil {
		return nil, err
	}
	return i.Memory[off : off+int(size)], nil
}

func readSectionELFData(f *elf.File) ([]dynSymbol, []relaTable, error) {
	hasDynSymbols, hasRelocations := false, false
	for _, section := range f.Sections {
		if section.Name == ".dynsym" {
			hasDynSymbols = true
		}
		switch section.Type {
		case elf.SHT_RELA, elf.SHT_REL, elf.SectionType(19): // SHT_RELR is not in every Go toolchain.
			hasRelocations = true
		}
	}
	if !hasDynSymbols {
		if hasRelocations {
			return nil, nil, fmt.Errorf("ELF has relocation sections but no .dynsym table")
		}
		// A static PIE may have no PT_DYNAMIC, .dynsym, or relocations. It can still be mapped
		// and entered by the process runner without pretending to be a shared library.
		return nil, nil, nil
	}
	symbols, dynsymIndex, err := readSectionSymbolsWithIndex(f)
	if err != nil {
		return nil, nil, err
	}
	tables := make([]relaTable, 0)
	for _, sec := range f.Sections {
		if sec.Type != elf.SHT_RELA || int(sec.Link) != dynsymIndex {
			continue
		}
		if sec.Entsize != 24 {
			return nil, nil, fmt.Errorf("unsupported RELA entry size %d in %s", sec.Entsize, sec.Name)
		}
		data, err := sec.Data()
		if err != nil {
			return nil, nil, fmt.Errorf("read %s: %w", sec.Name, err)
		}
		if len(data)%24 != 0 {
			return nil, nil, fmt.Errorf("truncated RELA table %s: %d trailing byte(s)", sec.Name, len(data)%24)
		}
		tables = append(tables, relaTable{name: sec.Name, data: data})
	}
	return symbols, tables, nil
}

func readSectionSymbols(f *elf.File) ([]dynSymbol, error) {
	symbols, _, err := readSectionSymbolsWithIndex(f)
	return symbols, err
}

func readSectionSymbolsWithIndex(f *elf.File) ([]dynSymbol, int, error) {
	for i, sec := range f.Sections {
		if sec.Name != ".dynsym" {
			continue
		}
		if uint64(sec.Link) >= uint64(len(f.Sections)) || sec.Entsize != 24 {
			return nil, -1, fmt.Errorf("ELF has no supported .dynsym/.dynstr table")
		}
		symbols, err := readDynSymbols(sec, f.Sections[sec.Link])
		return symbols, i, err
	}
	return nil, -1, fmt.Errorf("ELF has no supported .dynsym/.dynstr table")
}

func readDynSymbols(symsec, strsec *elf.Section) ([]dynSymbol, error) {
	symbolData, err := symsec.Data()
	if err != nil {
		return nil, fmt.Errorf("read .dynsym: %w", err)
	}
	stringData, err := strsec.Data()
	if err != nil {
		return nil, fmt.Errorf("read .dynstr: %w", err)
	}
	if len(symbolData)%24 != 0 {
		return nil, fmt.Errorf("truncated .dynsym table")
	}
	symbols := make([]dynSymbol, len(symbolData)/24)
	for i := range symbols {
		row := symbolData[i*24 : (i+1)*24]
		nameOff := binary.LittleEndian.Uint32(row)
		if uint64(nameOff) >= uint64(len(stringData)) {
			return nil, fmt.Errorf("dynsym %d has invalid name offset %d", i, nameOff)
		}
		symbols[i] = dynSymbol{
			name:       cString(stringData[nameOff:]),
			shndx:      binary.LittleEndian.Uint16(row[6:]),
			value:      binary.LittleEndian.Uint64(row[8:]),
			info:       row[4],
			visibility: elf.SymVis(row[5] & 0x3),
		}
	}
	return symbols, nil
}

func symbolAddress(base uint64, sym dynSymbol) uint64 {
	if sym.shndx == shnAbs {
		return sym.value
	}
	return base + sym.value
}

func recordDynamicSymbols(img *Image, symbols []dynSymbol) {
	for _, sym := range symbols {
		if sym.name == "" || sym.shndx == 0 || elf.SymType(sym.info&15) == elf.STT_TLS {
			continue
		}
		address := symbolAddress(img.Base, sym)
		img.Symbols[sym.name] = address
		if !sym.isExternallyVisible() {
			continue
		}
		key := SymbolVersion{Name: sym.name, Version: sym.version, Index: sym.versionIdx, Hidden: sym.versionHidden}
		definition := DynamicSymbol{
			Address: address, Type: elf.SymType(sym.info & 0x0f), Binding: sym.binding(), Visibility: sym.visibility,
		}
		if previous, exists := img.DynamicSymbols[key]; !exists || definition.Binding == elf.STB_GLOBAL && previous.Binding != elf.STB_GLOBAL {
			img.DynamicSymbols[key] = definition
		}
		if !sym.isExportedFunction() {
			continue
		}
		// A strong definition wins over a weak alias if a DSO carries both in .dynsym.
		if previous, exists := img.ExportedSymbols[sym.name]; !exists || sym.binding() == elf.STB_GLOBAL || previous == 0 {
			img.ExportedSymbols[sym.name] = address
		}
	}
}

func (s dynSymbol) binding() elf.SymBind { return elf.SymBind(s.info >> 4) }

func (s dynSymbol) isExternallyVisible() bool {
	if s.binding() != elf.STB_GLOBAL && s.binding() != elf.STB_WEAK {
		return false
	}
	if s.visibility != elf.STV_DEFAULT && s.visibility != elf.STV_PROTECTED {
		return false
	}
	typ := elf.SymType(s.info & 0x0f)
	return typ != elf.STT_FILE && typ != elf.STT_SECTION
}

func (s dynSymbol) isExportedFunction() bool {
	if !s.isExternallyVisible() {
		return false
	}
	typ := elf.SymType(s.info & 0x0f)
	return typ == elf.STT_FUNC || typ == elf.STT_NOTYPE
}

func cString(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

func alignDown(v, a uint64) uint64 { return v &^ (a - 1) }
func alignUp(v, a uint64) uint64   { return (v + a - 1) &^ (a - 1) }

func (i *Image) offset(addr uint64, n int) (int, error) {
	if addr < i.Base+i.MinVAddr || n < 0 {
		return 0, fmt.Errorf("guest address %#x outside loaded ELF", addr)
	}
	off := addr - (i.Base + i.MinVAddr)
	if off > uint64(len(i.Memory)) || uint64(n) > uint64(len(i.Memory))-off {
		return 0, fmt.Errorf("guest range %#x+%d outside loaded ELF", addr, n)
	}
	return int(off), nil
}

func (i *Image) write(addr uint64, data []byte) error {
	off, err := i.offset(addr, len(data))
	if err != nil {
		return err
	}
	copy(i.Memory[off:], data)
	return nil
}

// Read copies bytes from the loaded image's guest address range.
func (i *Image) Read(addr uint64, dst []byte) error {
	off, err := i.offset(addr, len(dst))
	if err != nil {
		return err
	}
	copy(dst, i.Memory[off:off+len(dst)])
	return nil
}

// Write stores bytes in the loaded image's guest address range.
func (i *Image) Write(addr uint64, src []byte) error { return i.write(addr, src) }
