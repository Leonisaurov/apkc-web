package nativearm64

import (
	"encoding/binary"
	"fmt"
)

const (
	maxEmutlsObjects = 1024
	maxEmutlsBytes   = 4 << 20
	maxEmutlsObject  = 1 << 20
	maxEmutlsAlign   = 4096
)

type emutlsKey struct{ descriptor, thread uint64 }
type emutlsAllocation struct{ raw, address, size, charge uint64 }

func guestRealBionicThreadImport(symbol string) bool {
	switch symbol {
	case "syscall", "pthread_once", "pthread_cond_init", "pthread_cond_destroy", "pthread_cond_signal", "pthread_cond_broadcast":
		return true
	default:
		return false
	}
}

// guestEmutlsGetAddress implements the compiler-rt/GCC emulated-TLS control
// object ABI for the existing cooperative JNI guest. The four 64-bit fields
// are size, alignment, runtime-managed index, and template pointer. Keep the
// index out of guest memory so this fallback never publishes host pointers.
// Native ELF PT_TLS/TLSDESC and concurrent pthread scheduling are separate.
func (r *Guest) guestEmutlsGetAddress(c *CPU) error {
	descriptor := c.X[0]
	if descriptor == 0 || descriptor%8 != 0 || c.TLS == 0 {
		return fmt.Errorf("invalid guest emutls descriptor/thread %#x/%#x", descriptor, c.TLS)
	}
	// This is a single cooperative guest thread, not arbitrary TPIDR_EL0 values.
	if c.TLS != probeTLS && (r.bionicStackPointer == 0 || c.TLS != processTLSBase) {
		return fmt.Errorf("guest emutls thread %#x is not registered", c.TLS)
	}
	var raw [32]byte
	if err := c.Memory.Read(descriptor, raw[:]); err != nil {
		return fmt.Errorf("read emutls control: %w", err)
	}
	size, align, template := binary.LittleEndian.Uint64(raw[:8]), binary.LittleEndian.Uint64(raw[8:16]), binary.LittleEndian.Uint64(raw[24:])
	if size == 0 || size > maxEmutlsObject || align == 0 || align > maxEmutlsAlign || align&(align-1) != 0 {
		return fmt.Errorf("invalid guest emutls size/alignment %d/%d", size, align)
	}
	key := emutlsKey{descriptor, c.TLS}
	if existing, ok := r.emulatedTLS[key]; ok {
		if existing.size != size || existing.address%align != 0 {
			return fmt.Errorf("guest emutls descriptor changed after allocation")
		}
		c.X[0] = existing.address
		return nil
	}
	if len(r.emulatedTLS) >= maxEmutlsObjects {
		return fmt.Errorf("guest emutls object limit")
	}
	if align < 16 {
		align = 16
	}
	charge := size + align - 1
	if charge > maxEmutlsBytes-r.emulatedTLSBytes {
		return fmt.Errorf("guest emutls memory limit")
	}
	allocation, err := r.allocate(charge)
	if err != nil {
		return fmt.Errorf("guest emutls allocation: %w", err)
	}
	address := alignUp(allocation, align)
	if template == 0 {
		err = r.clearAllocation(address, size)
	} else {
		err = r.copyAllocation(address, template, size)
	}
	if err != nil {
		r.release(allocation)
		return fmt.Errorf("initialize guest emutls: %w", err)
	}
	if r.emulatedTLS == nil {
		r.emulatedTLS = map[emutlsKey]emutlsAllocation{}
	}
	r.emulatedTLS[key] = emutlsAllocation{raw: allocation, address: address, size: size, charge: charge}
	r.emulatedTLSBytes += charge
	c.X[0] = address
	return nil
}

func (r *Guest) releaseEmutlsImage(image *Image) {
	if image == nil {
		return
	}
	for key, obj := range r.emulatedTLS {
		if key.descriptor >= image.Base+image.MinVAddr && key.descriptor < image.Base+image.MaxVAddr {
			r.release(obj.raw)
			r.emulatedTLSBytes -= obj.charge
			delete(r.emulatedTLS, key)
		}
	}
}
