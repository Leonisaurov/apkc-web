package nativearm64

import (
	"debug/elf"
	"fmt"
	"math"
)

const (
	guestRead    uint8 = 1
	guestWrite   uint8 = 2
	guestExecute uint8 = 4
	guestAll           = guestRead | guestWrite | guestExecute
	// A fully heterogeneous 8 GiB guest reservation requires at most 2 MiB of metadata.
	maxProtectionPages = 2 << 20
)

// imagePageProtections records permissions on page-aligned PT_LOAD intervals. Gaps remain
// inaccessible. GNU_RELRO is sealed after relocation and before the first guest instruction.
func imagePageProtections(f *elf.File, low, high uint64) ([]uint8, error) {
	if low%pageSize != 0 || high%pageSize != 0 || high <= low || (high-low)/pageSize > maxProtectionPages {
		return nil, fmt.Errorf("invalid ELF protection span")
	}
	p := make([]uint8, (high-low)/pageSize)
	mapped := make([]bool, len(p))
	for _, seg := range f.Progs {
		if seg.Type != elf.PT_LOAD || seg.Memsz == 0 {
			continue
		}
		start, end := alignDown(seg.Vaddr, pageSize), alignUp(seg.Vaddr+seg.Memsz, pageSize)
		if start < low || end > high || start >= end {
			return nil, fmt.Errorf("invalid PT_LOAD protection interval")
		}
		var flags uint8
		if seg.Flags&elf.PF_R != 0 {
			flags |= guestRead
		}
		if seg.Flags&elf.PF_W != 0 {
			flags |= guestWrite
		}
		if seg.Flags&elf.PF_X != 0 {
			flags |= guestExecute
		}
		for i := (start - low) / pageSize; i < (end-low)/pageSize; i++ {
			p[i] |= flags
			mapped[i] = true
		}
	}
	for _, seg := range f.Progs {
		if seg.Type != elf.PT_GNU_RELRO || seg.Memsz == 0 {
			continue
		}
		if seg.Vaddr > math.MaxUint64-seg.Memsz || seg.Vaddr+seg.Memsz > math.MaxUint64-(pageSize-1) {
			return nil, fmt.Errorf("invalid GNU_RELRO range")
		}
		start, end := alignDown(seg.Vaddr, pageSize), alignUp(seg.Vaddr+seg.Memsz, pageSize)
		if start < low || end > high || start >= end {
			return nil, fmt.Errorf("GNU_RELRO outside ELF image")
		}
		for i := (start - low) / pageSize; i < (end-low)/pageSize; i++ {
			if !mapped[i] {
				return nil, fmt.Errorf("GNU_RELRO includes unmapped ELF page")
			}
			p[i] &^= guestWrite
		}
	}
	return p, nil
}

// MapImage installs an already relocated ELF with its declared page permissions. Plain Map
// remains available for explicitly created internal/test memory without ELF metadata.
func (m *Memory) MapImage(image *Image) error {
	if image == nil || image.MinVAddr > math.MaxUint64-image.Base || len(image.pageProtections) != len(image.Memory)/int(pageSize) || len(image.Memory)%int(pageSize) != 0 || (image.Base+image.MinVAddr)%pageSize != 0 {
		return fmt.Errorf("missing or invalid ELF page protections")
	}
	if err := m.Map(image.Base+image.MinVAddr, image.Memory); err != nil {
		return err
	}
	m.regions[len(m.regions)-1].pageProtections = append([]uint8(nil), image.pageProtections...)
	return nil
}

func (r *memoryRegion) checkProtection(offset, size uint64, required uint8) error {
	if size == 0 {
		return nil
	}
	if r.pageProtections == nil {
		if r.protection&required == required {
			return nil
		}
		return fmt.Errorf("guest memory protection denies %#x at %#x", required, r.base+offset)
	}
	start := (r.base%pageSize + offset) / pageSize
	end := (r.base%pageSize + offset + size - 1) / pageSize
	for i := start; i <= end; i++ {
		if r.pageProtections[i]&required != required {
			return fmt.Errorf("guest page protection denies %#x at %#x", required, alignDown(r.base, pageSize)+i*pageSize)
		}
	}
	return nil
}

func (r memoryRegion) clippedProtections(base, end uint64) []uint8 {
	if r.pageProtections == nil {
		return nil
	}
	start := (alignDown(base, pageSize) - alignDown(r.base, pageSize)) / pageSize
	last := (alignDown(end-1, pageSize)-alignDown(r.base, pageSize))/pageSize + 1
	return append([]uint8(nil), r.pageProtections[start:last]...)
}

// Protect applies Linux page permissions to already mapped memory. Validate the entire range
// and metadata cost before changing anything. Uniform regions remain compact.
func (m *Memory) Protect(base, size uint64, permission uint8) error {
	if size == 0 || base&^uint64(0x00ffffffffffffff) != 0 || base%pageSize != 0 || size%pageSize != 0 || permission&^guestAll != 0 || size > math.MaxUint64-base || !m.Covers(base, size) {
		return fmt.Errorf("invalid guest protection range")
	}
	end := base + size
	for _, r := range m.regions {
		re := r.base + r.size
		if r.base >= end || re <= base || base <= r.base && re <= end {
			continue
		}
		if (r.base%pageSize+r.size-1)/pageSize+1 > maxProtectionPages {
			return fmt.Errorf("guest protection metadata budget exceeded")
		}
	}
	for i := range m.regions {
		r := &m.regions[i]
		re := r.base + r.size
		if r.base >= end || re <= base {
			continue
		}
		if base <= r.base && re <= end {
			r.protection = permission
			r.pageProtections = nil
			continue
		}
		if r.pageProtections == nil {
			r.pageProtections = make([]uint8, (r.base%pageSize+r.size-1)/pageSize+1)
			for j := range r.pageProtections {
				r.pageProtections[j] = r.protection
			}
		}
		lo, hi := base, end
		if lo < r.base {
			lo = r.base
		}
		if hi > re {
			hi = re
		}
		first := (lo - alignDown(r.base, pageSize)) / pageSize
		last := (hi - 1 - alignDown(r.base, pageSize)) / pageSize
		for j := first; j <= last; j++ {
			r.pageProtections[j] = permission
		}
	}
	return nil
}
