package nativearm64

import (
	"debug/elf"
	"encoding/binary"
	"fmt"
	"math"
)

// Initial support for local-module ELF TLSDESC, independent of Bionic's API26
// pthread layout. Do not treat STT_TLS values as ordinary virtual addresses.
const (
	maxNativeTLSModule      = 1 << 20
	maxNativeTLSDescriptors = 4096
	nativeTLSRegionBase     = uint64(0x2c000000)
	nativeTLSRegionSize     = uint64(4 << 20)
)

type nativeTLSSegment struct {
	vaddr, filesz, memsz, alignment uint64
	template                        []byte
	descriptors                     map[uint64]uint64 // relocated descriptor address -> module offset
}

func readNativeTLSSegment(f *elf.File, fileSize uint64, enabled bool) (*nativeTLSSegment, error) {
	var result *nativeTLSSegment
	for _, p := range f.Progs {
		if p.Type != elf.PT_TLS {
			continue
		}
		if result != nil {
			return nil, fmt.Errorf("multiple PT_TLS segments")
		}
		if !enabled {
			return nil, fmt.Errorf("PT_TLS requires native TLS support (local TLSDESC in API29+ JNI guest only)")
		}
		alignment := p.Align
		if alignment == 0 {
			alignment = 1
		}
		if p.Memsz == 0 || p.Memsz > maxNativeTLSModule || p.Filesz > p.Memsz || p.Off > fileSize || p.Filesz > fileSize-p.Off || p.Vaddr > math.MaxUint64-p.Memsz || alignment > pageSize || alignment&(alignment-1) != 0 || p.Vaddr%alignment != 0 || p.Off%alignment != 0 {
			return nil, fmt.Errorf("invalid/unsupported PT_TLS range or alignment")
		}
		covered := p.Filesz == 0
		for _, load := range f.Progs {
			if load.Type != elf.PT_LOAD || p.Vaddr < load.Vaddr || p.Off < load.Off {
				continue
			}
			delta := p.Vaddr - load.Vaddr
			if delta == p.Off-load.Off && delta <= load.Filesz && p.Filesz <= load.Filesz-delta {
				covered = true
				break
			}
		}
		if !covered {
			return nil, fmt.Errorf("PT_TLS template not covered by PT_LOAD file bytes")
		}
		result = &nativeTLSSegment{vaddr: p.Vaddr, filesz: p.Filesz, memsz: p.Memsz, alignment: alignment, descriptors: map[uint64]uint64{}}
	}
	return result, nil
}

func applyNativeTLSDescriptor(img *Image, f *elf.File, target, offset uint64, symIndex uint32, syms []dynSymbol, addend int64, resolver func() uint64) error {
	tls := img.nativeTLS
	if tls == nil || resolver == nil {
		return fmt.Errorf("TLSDESC requires supported PT_TLS")
	}
	if len(tls.descriptors) >= maxNativeTLSDescriptors {
		return fmt.Errorf("TLSDESC count limit")
	}
	if target%8 != 0 {
		return fmt.Errorf("unaligned TLSDESC")
	}
	writable := false
	for _, p := range f.Progs {
		if p.Type == elf.PT_LOAD && p.Flags&elf.PF_W != 0 && offset >= p.Vaddr {
			d := offset - p.Vaddr
			if d <= p.Memsz && p.Memsz-d >= 16 {
				writable = true
				break
			}
		}
	}
	if !writable {
		return fmt.Errorf("TLSDESC outside writable PT_LOAD")
	}
	if _, ok := tls.descriptors[target]; ok {
		return fmt.Errorf("duplicate TLSDESC target")
	}
	var value uint64
	if symIndex != 0 {
		if uint64(symIndex) >= uint64(len(syms)) {
			return fmt.Errorf("invalid TLSDESC symbol index")
		}
		sym := syms[symIndex]
		if sym.shndx == 0 || sym.shndx == shnAbs || elf.SymType(sym.info&15) != elf.STT_TLS || (sym.binding() != elf.STB_LOCAL && sym.visibility == elf.STV_DEFAULT) {
			return fmt.Errorf("unsupported external/preemptible TLSDESC symbol %q", sym.name)
		}
		value = sym.value
	}
	if addend < 0 {
		delta := uint64(-(addend + 1)) + 1
		if delta > value {
			return fmt.Errorf("negative TLSDESC module offset")
		}
		value -= delta
	} else {
		if uint64(addend) > math.MaxUint64-value {
			return fmt.Errorf("TLSDESC offset overflow")
		}
		value += uint64(addend)
	}
	if value >= tls.memsz {
		return fmt.Errorf("TLSDESC offset outside PT_TLS")
	}
	var b [16]byte
	binary.LittleEndian.PutUint64(b[:8], resolver())
	binary.LittleEndian.PutUint64(b[8:], value)
	if err := img.write(target, b[:]); err != nil {
		return err
	}
	tls.descriptors[target] = value
	return nil
}

func (i *Image) finishNativeTLSTemplate() error {
	if i.nativeTLS == nil || i.nativeTLS.filesz == 0 {
		return nil
	}
	tls := i.nativeTLS
	b, e := i.readVirtual(tls.vaddr, tls.filesz)
	if e != nil {
		return fmt.Errorf("read relocated TLS template: %w", e)
	}
	tls.template = append([]byte(nil), b...)
	return nil
}
