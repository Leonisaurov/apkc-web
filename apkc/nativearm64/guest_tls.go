package nativearm64

import "fmt"

// API29+ local TLSDESC is intentionally isolated from API26 Bionic profiles
// and from process ELF linking. Only the existing cooperative JNI thread is
// supported; no initial-exec/static TLS, external TLS or thread scheduling.
const guestTLSDescName = "__apkc_native_tlsdesc"

type nativeTLSAllocation struct{ address, size uint64 }

func (r *Guest) nativeTLSResolver() func() uint64 {
	if r.api < 29 || r.systemProfile != nil {
		return nil
	}
	return func() uint64 { return r.stub(guestTLSDescName) }
}
func (r *Guest) guestNativeTLSDescriptor(c *CPU) error {
	if r.api < 29 || r.systemProfile != nil || c.TLS != probeTLS {
		return fmt.Errorf("native TLSDESC needs registered API29+ JNI thread")
	}
	descriptor := c.X[0]
	var owner *Image
	var off uint64
	for _, img := range r.loaded {
		if img.nativeTLS != nil {
			if value, ok := img.nativeTLS.descriptors[descriptor]; ok {
				owner = img
				off = value
				break
			}
		}
	}
	if owner == nil {
		return fmt.Errorf("unknown native TLSDESC %#x", descriptor)
	}
	entry, e := c.Memory.ReadUint(descriptor, 8)
	if e != nil {
		return e
	}
	value, e := c.Memory.ReadUint(descriptor+8, 8)
	if e != nil {
		return e
	}
	if entry != r.stubs[guestTLSDescName] || value != off {
		return fmt.Errorf("modified native TLSDESC %#x", descriptor)
	}
	block, ok := r.nativeTLSBlocks[owner.Base]
	if !ok {
		tls := owner.nativeTLS
		size := alignUp(tls.memsz, pageSize)
		address := nativeTLSRegionBase
		for address-nativeTLSRegionBase+size <= nativeTLSRegionSize {
			if r.memory.checkMapRange(address, size) == nil {
				break
			}
			address += pageSize
		}
		if address-nativeTLSRegionBase+size > nativeTLSRegionSize {
			return fmt.Errorf("native TLS region limit")
		}
		raw := make([]byte, size)
		copy(raw, tls.template)
		if e = r.memory.Map(address, raw); e != nil {
			return e
		}
		if e = r.memory.Protect(address, size, guestRead|guestWrite); e != nil {
			_ = r.memory.Unmap(address, size)
			return e
		}
		if r.nativeTLSBlocks == nil {
			r.nativeTLSBlocks = map[uint64]nativeTLSAllocation{}
		}
		block = nativeTLSAllocation{address: address, size: size}
		r.nativeTLSBlocks[owner.Base] = block
	}
	// The AArch64 TLSDESC resolver preserves every register except X0; the
	// compiled caller adds TPIDR_EL0 to this offset. Do not route through malloc.
	c.X[0] = block.address + off - c.TLS
	return nil
}
func (r *Guest) releaseNativeTLSImage(img *Image) {
	if img == nil {
		return
	}
	if block, ok := r.nativeTLSBlocks[img.Base]; ok {
		_ = r.memory.Unmap(block.address, block.size)
		delete(r.nativeTLSBlocks, img.Base)
	}
}
