// Package nativearm64 implements the pure-Go guest-memory and ELF loading layer used by the
// experimental ARM64 native runtime. It does not load guest code into the host process.
package nativearm64

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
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

// Relocations is a count of relocation kinds applied while loading an image.
type Relocations struct {
	Relative uint32
	GlobDat  uint32
	JumpSlot uint32
	Abs64    uint32
}

// Image is a relocated ELF shared object in guest address space.
type Image struct {
	Base            uint64
	MinVAddr        uint64
	MaxVAddr        uint64
	Memory          []byte
	Symbols         map[string]uint64
	ExportedSymbols map[string]uint64
	Imports         []string
	Relocations     Relocations
}

type dynSymbol struct {
	name       string
	value      uint64
	shndx      uint16
	info       byte
	visibility elf.SymVis
}

const shnAbs = 0xfff1

// Load maps PT_LOAD segments and applies the AArch64 relocations currently needed by the real
// AndroidX fixture. It intentionally rejects unknown machines, imports, or relocation kinds.
func Load(data []byte, resolve ResolveImport) (*Image, error) {
	return LoadAt(data, imageBase, resolve)
}

// LoadAt loads a shared object at the requested guest base. Callers use distinct bases for each
// loaded DSO; the default Load entry point remains convenient for a single image and fixtures.
func LoadAt(data []byte, base uint64, resolve ResolveImport) (*Image, error) {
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

	var low, high uint64 = math.MaxUint64, 0
	for _, p := range f.Progs {
		if p.Type != elf.PT_LOAD {
			continue
		}
		if p.Memsz > math.MaxUint64-p.Vaddr {
			return nil, fmt.Errorf("PT_LOAD range at %#x overflows guest address space", p.Vaddr)
		}
		start := alignDown(p.Vaddr, pageSize)
		endRaw := p.Vaddr + p.Memsz
		if endRaw > math.MaxUint64-(pageSize-1) {
			return nil, fmt.Errorf("PT_LOAD range at %#x cannot be page-aligned", p.Vaddr)
		}
		end := alignUp(endRaw, pageSize)
		if start < low {
			low = start
		}
		if end > high {
			high = end
		}
	}
	if low == math.MaxUint64 || high <= low || high-low > maxImageSpan {
		return nil, fmt.Errorf("invalid PT_LOAD image span [%#x,%#x)", low, high)
	}
	if base > math.MaxUint64-high {
		return nil, fmt.Errorf("ELF guest base %#x plus image span overflows", base)
	}
	img := &Image{
		Base: base, MinVAddr: low, MaxVAddr: high,
		Memory: make([]byte, high-low), Symbols: map[string]uint64{}, ExportedSymbols: map[string]uint64{},
	}
	for _, p := range f.Progs {
		if p.Type != elf.PT_LOAD {
			continue
		}
		b, err := io.ReadAll(p.Open())
		if err != nil {
			return nil, fmt.Errorf("read PT_LOAD at %#x: %w", p.Vaddr, err)
		}
		if uint64(len(b)) != p.Filesz || p.Filesz > p.Memsz {
			return nil, fmt.Errorf("invalid PT_LOAD sizes at %#x", p.Vaddr)
		}
		if err := img.write(img.Base+p.Vaddr, b); err != nil {
			return nil, err
		}
	}

	dynsymIndex := -1
	var dynsym, dynstr *elf.Section
	for i, s := range f.Sections {
		if s.Name == ".dynsym" {
			dynsymIndex, dynsym = i, s
			if uint64(s.Link) < uint64(len(f.Sections)) {
				dynstr = f.Sections[s.Link]
			}
			break
		}
	}
	if dynsym == nil || dynstr == nil || dynsym.Entsize != 24 {
		return nil, fmt.Errorf("ELF has no supported .dynsym/.dynstr table")
	}
	symbols, err := readDynSymbols(dynsym, dynstr)
	if err != nil {
		return nil, err
	}
	imports := map[string]bool{}
	for _, sym := range symbols {
		if sym.name == "" || sym.shndx == 0 {
			continue
		}
		address := symbolAddress(img.Base, sym)
		img.Symbols[sym.name] = address
		if !sym.isExportedFunction() {
			continue
		}
		// A strong definition wins over a weak alias if a DSO carries both in .dynsym.
		if previous, exists := img.ExportedSymbols[sym.name]; !exists || sym.binding() == elf.STB_GLOBAL {
			img.ExportedSymbols[sym.name] = address
		} else if previous == 0 {
			img.ExportedSymbols[sym.name] = address
		}
	}

	for _, sec := range f.Sections {
		if sec.Type != elf.SHT_RELA || uint64(sec.Link) != uint64(dynsymIndex) {
			continue
		}
		if sec.Entsize != 24 {
			return nil, fmt.Errorf("unsupported RELA entry size %d in %s", sec.Entsize, sec.Name)
		}
		b, err := sec.Data()
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", sec.Name, err)
		}
		if len(b)%24 != 0 {
			return nil, fmt.Errorf("truncated RELA table %s: %d trailing byte(s)", sec.Name, len(b)%24)
		}
		for off := 0; off < len(b); off += 24 {
			rOffset := binary.LittleEndian.Uint64(b[off:])
			rInfo := binary.LittleEndian.Uint64(b[off+8:])
			rAddend := int64(binary.LittleEndian.Uint64(b[off+16:]))
			symIndex, kind := uint32(rInfo>>32), uint32(rInfo)
			target := img.Base + rOffset
			var value uint64
			switch kind {
			case 1027: // R_AARCH64_RELATIVE
				value = uint64(int64(img.Base) + rAddend)
				img.Relocations.Relative++
			case 1025, 1026, 257: // GLOB_DAT, JUMP_SLOT, ABS64
				if uint64(symIndex) >= uint64(len(symbols)) {
					return nil, fmt.Errorf("relocation %s refers to dynsym %d of %d", sec.Name, symIndex, len(symbols))
				}
				sym := symbols[symIndex]
				address := uint64(0)
				if sym.shndx == 0 {
					if resolve == nil {
						return nil, fmt.Errorf("unresolved ELF import %q", sym.name)
					}
					var ok bool
					address, ok = resolve(sym.name)
					if !ok {
						return nil, fmt.Errorf("unresolved ELF import %q", sym.name)
					}
					imports[sym.name] = true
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
				return nil, fmt.Errorf("unsupported AArch64 relocation %d in %s", kind, sec.Name)
			}
			var word [8]byte
			binary.LittleEndian.PutUint64(word[:], value)
			if err := img.write(target, word[:]); err != nil {
				return nil, err
			}
		}
	}
	for name := range imports {
		img.Imports = append(img.Imports, name)
	}
	sort.Strings(img.Imports)
	return img, nil
}

func symbolAddress(base uint64, sym dynSymbol) uint64 {
	if sym.shndx == shnAbs {
		return sym.value
	}
	return base + sym.value
}

func readDynSymbols(symsec, strsec *elf.Section) ([]dynSymbol, error) {
	symbols, err := symsec.Data()
	if err != nil {
		return nil, fmt.Errorf("read .dynsym: %w", err)
	}
	strings, err := strsec.Data()
	if err != nil {
		return nil, fmt.Errorf("read .dynstr: %w", err)
	}
	if len(symbols)%24 != 0 {
		return nil, fmt.Errorf("truncated .dynsym table")
	}
	out := make([]dynSymbol, len(symbols)/24)
	for i := range out {
		row := symbols[i*24 : (i+1)*24]
		nameOff := binary.LittleEndian.Uint32(row)
		shndx := binary.LittleEndian.Uint16(row[6:])
		value := binary.LittleEndian.Uint64(row[8:])
		if uint64(nameOff) >= uint64(len(strings)) {
			return nil, fmt.Errorf("dynsym %d has invalid name offset %d", i, nameOff)
		}
		name := cString(strings[nameOff:])
		out[i] = dynSymbol{name: name, value: value, shndx: shndx, info: row[4], visibility: elf.SymVis(row[5] & 0x3)}
	}
	return out, nil
}

func (s dynSymbol) binding() elf.SymBind { return elf.SymBind(s.info >> 4) }

func (s dynSymbol) isExportedFunction() bool {
	if s.binding() != elf.STB_GLOBAL && s.binding() != elf.STB_WEAK {
		return false
	}
	if s.visibility != elf.STV_DEFAULT && s.visibility != elf.STV_PROTECTED {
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
