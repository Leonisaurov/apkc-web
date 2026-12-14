package nativearm64

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"

	"github.com/ajinasokan/apkc/internal/arm64asm"
)

// Memory is a bounded guest address space. Regular mappings are byte slices owned by the caller;
// anonymous reservations use zero-filled pages allocated on first write. It never exposes guest
// pointers to the host process.
type Memory struct {
	regions []memoryRegion
	// Hint only: a cached index is always checked against the live mapping.
	regionCache [16]int
	sparseBytes uint64
	sparseLimit uint64
}

type memoryRegion struct {
	base            uint64
	size            uint64
	data            []byte
	pages           map[uint64][]byte
	copyOnWrite     bool
	protection      uint8
	pageProtections []uint8
}

const maxSparseMemoryResidentBytes = uint64(256 << 20)

func NewMemory() *Memory { return &Memory{sparseLimit: maxSparseMemoryResidentBytes} }

// Clone creates a fork-style address-space snapshot. Dense mappings are shared until either
// address space writes them; sparse anonymous pages are copied because their allocation is already
// proportional to bytes the guest touched.
func (m *Memory) Clone() (*Memory, error) {
	if m == nil {
		return nil, fmt.Errorf("cannot clone nil guest memory")
	}
	clone := &Memory{sparseLimit: m.sparseLimit, sparseBytes: m.sparseBytes,
		regions: append([]memoryRegion(nil), m.regions...)}
	for i := range m.regions {
		clone.regions[i].pageProtections = append([]uint8(nil), m.regions[i].pageProtections...)
		if m.regions[i].pages != nil {
			pages := make(map[uint64][]byte, len(m.regions[i].pages))
			for offset, page := range m.regions[i].pages {
				pages[offset] = append([]byte(nil), page...)
			}
			clone.regions[i].pages = pages
			continue
		}
		m.regions[i].copyOnWrite = true
		clone.regions[i].copyOnWrite = true
	}
	return clone, nil
}

func (m *Memory) Map(base uint64, data []byte) error {
	if err := m.checkMap(base, len(data)); err != nil {
		return err
	}
	m.regions = append(m.regions, memoryRegion{base: base, size: uint64(len(data)), data: data, protection: guestAll})
	return nil
}

// Reserve adds a page-aligned zero-filled guest range without allocating its full virtual size.
// Backing pages are materialized only when the guest writes them and remain subject to a strict
// per-process resident-memory limit.
func (m *Memory) Reserve(base, size uint64) error {
	if size == 0 || base%pageSize != 0 || size%pageSize != 0 {
		return fmt.Errorf("invalid sparse guest reservation %#x+%d", base, size)
	}
	if err := m.checkMapRange(base, size); err != nil {
		return err
	}
	m.regions = append(m.regions, memoryRegion{base: base, size: size, pages: make(map[uint64][]byte), protection: guestAll})
	return nil
}

// Grow expands one existing mapping in place from the guest's point of view. It keeps every byte
// already written and checks the enlarged range against all other mappings before publishing it.
func (m *Memory) Grow(base uint64, size int) error {
	if size <= 0 {
		return fmt.Errorf("cannot grow a guest region to %d bytes", size)
	}
	for i := range m.regions {
		region := &m.regions[i]
		if region.base != base {
			continue
		}
		if region.pageProtections != nil {
			return fmt.Errorf("protected guest region cannot grow")
		}
		if region.pages != nil {
			return fmt.Errorf("sparse guest region at %#x cannot grow in place", base)
		}
		if uint64(size) < region.size {
			return fmt.Errorf("guest region at %#x cannot shrink from %d to %d bytes", base, region.size, size)
		}
		if uint64(size) == region.size {
			return nil
		}
		if uint64(size) > math.MaxUint64-base {
			return fmt.Errorf("guest mapping overflows address space")
		}
		end := base + uint64(size)
		for j, other := range m.regions {
			if j == i {
				continue
			}
			otherEnd := other.base + other.size
			if base < otherEnd && other.base < end {
				return fmt.Errorf("grown guest mapping [%#x,%#x) overlaps [%#x,%#x)",
					base, end, other.base, otherEnd)
			}
		}
		grown := make([]byte, size)
		copy(grown, region.data)
		region.data = grown
		region.size = uint64(size)
		return nil
	}
	return fmt.Errorf("guest region at %#x is not mapped", base)
}

// Unmap removes the requested guest range and preserves any mapped bytes on either side. Like
// Linux munmap, removing a range that is already unmapped succeeds; size must be nonzero and the
// address range must not overflow.
func (m *Memory) Unmap(base, size uint64) error {
	if size == 0 || size > math.MaxUint64-base {
		return fmt.Errorf("invalid guest unmap range %#x+%d", base, size)
	}
	end := base + size
	remaining := make([]memoryRegion, 0, len(m.regions)+1)
	for _, region := range m.regions {
		regionEnd := region.base + region.size
		if base >= regionEnd || region.base >= end {
			remaining = append(remaining, region)
			continue
		}
		if region.pages != nil && (base%pageSize != 0 || end%pageSize != 0) {
			return fmt.Errorf("sparse guest unmap range must be page aligned")
		}
		if region.base < base {
			leftEnd := base
			if region.pages == nil {
				left := append([]byte(nil), region.data[:int(leftEnd-region.base)]...)
				remaining = append(remaining, memoryRegion{base: region.base, size: leftEnd - region.base, data: left, protection: region.protection, pageProtections: region.clippedProtections(region.base, leftEnd)})
			} else {
				remaining = append(remaining, memoryRegion{base: region.base, size: leftEnd - region.base,
					pages: selectSparsePages(region.pages, region.base, leftEnd), protection: region.protection, pageProtections: region.clippedProtections(region.base, leftEnd)})
			}
		}
		if regionEnd > end {
			if region.pages == nil {
				right := append([]byte(nil), region.data[int(end-region.base):]...)
				remaining = append(remaining, memoryRegion{base: end, size: regionEnd - end, data: right, protection: region.protection, pageProtections: region.clippedProtections(end, regionEnd)})
			} else {
				remaining = append(remaining, memoryRegion{base: end, size: regionEnd - end,
					pages: selectSparsePages(region.pages, end, regionEnd), protection: region.protection, pageProtections: region.clippedProtections(end, regionEnd)})
			}
		}
	}
	m.regions = remaining
	m.recountSparseBytes()
	return nil
}

func (m *Memory) checkMap(base uint64, size int) error {
	if size <= 0 {
		return fmt.Errorf("cannot map an empty guest region")
	}
	return m.checkMapRange(base, uint64(size))
}

func (m *Memory) checkMapRange(base, size uint64) error {
	if size == 0 || size > math.MaxUint64-base {
		return fmt.Errorf("guest mapping overflows address space")
	}
	end := base + size
	for _, r := range m.regions {
		re := r.base + r.size
		if base < re && r.base < end {
			return fmt.Errorf("guest mapping [%#x,%#x) overlaps [%#x,%#x)", base, end, r.base, re)
		}
	}
	return nil
}

func (m *Memory) region(addr uint64, size int) (*memoryRegion, uint64, error) {
	if size < 0 {
		return nil, 0, fmt.Errorf("negative guest memory size")
	}
	// Android AArch64 enables top-byte-ignore for tagged user pointers.
	addr &= 0x00ffffffffffffff
	// Positive-length nonoverlapping mappings have a unique direct match.
	// Never cache zero-length boundary choices or the Bionic alias fallback.
	// Indices (not pointers) tolerate append, unmap, remap and clone; every
	// hit validates the complete requested range against the current slice.
	slot := (addr>>12 ^ addr>>20) & 15
	if size > 0 {
		i := m.regionCache[slot] - 1
		if i >= 0 && i < len(m.regions) {
			r := &m.regions[i]
			if addr >= r.base {
				off := addr - r.base
				if off <= r.size && uint64(size) <= r.size-off {
					return r, off, nil
				}
			}
		}
	}
	for i := range m.regions {
		r := &m.regions[i]
		if addr < r.base {
			continue
		}
		off := addr - r.base
		if off <= r.size && uint64(size) <= r.size-off {
			if size > 0 {
				m.regionCache[slot] = i + 1
			}
			return r, off, nil
		}
	}
	// The real Bionic allocator used by Termux can form internal heap lookup pointers with bit 54
	// or bit 55 set. Treat each as an alias only when clearing that bit resolves to an existing
	// guest mapping; this never creates a mapping or widens the guest address space.
	for _, tagBit := range []uint{55, 54} {
		if addr&(uint64(1)<<tagBit) == 0 {
			continue
		}
		untagged := addr &^ (uint64(1) << tagBit)
		for i := range m.regions {
			r := &m.regions[i]
			if untagged < r.base {
				continue
			}
			off := untagged - r.base
			if off <= r.size && uint64(size) <= r.size-off {
				return r, off, nil
			}
		}
	}
	return nil, 0, fmt.Errorf("unmapped guest address range %#x+%d", addr, size)
}

// Covers reports whether a guest range is fully backed by existing mappings, including when it
// spans adjacent regions. It does not expose or change the mapped bytes.
func (m *Memory) Covers(addr, size uint64) bool {
	addr &= 0x00ffffffffffffff
	if size == 0 || size > math.MaxUint64-addr {
		return false
	}
	end := addr + size
	for cursor := addr; cursor < end; {
		var coveredUntil uint64
		for _, region := range m.regions {
			regionEnd := region.base + region.size
			if cursor >= region.base && cursor < regionEnd {
				coveredUntil = regionEnd
				break
			}
		}
		if coveredUntil == 0 {
			return false
		}
		if coveredUntil > end {
			coveredUntil = end
		}
		cursor = coveredUntil
	}
	return true
}

func (m *Memory) Read(addr uint64, dst []byte) error {
	return m.readWithProtection(addr, dst, guestRead)
}

func (m *Memory) readWithProtection(addr uint64, dst []byte, permission uint8) error {
	r, off, err := m.region(addr, len(dst))
	if err != nil {
		return err
	}
	if err := r.checkProtection(off, uint64(len(dst)), permission); err != nil {
		return err
	}
	if r.pages == nil {
		copy(dst, r.data[int(off):int(off)+len(dst)])
		return nil
	}
	readSparsePages(r, off, dst)
	return nil
}

func (m *Memory) Write(addr uint64, src []byte) error {
	r, off, err := m.region(addr, len(src))
	if err != nil {
		return err
	}
	if err := r.checkProtection(off, uint64(len(src)), guestWrite); err != nil {
		return err
	}
	if r.pages == nil {
		if r.copyOnWrite {
			data := append([]byte(nil), r.data...)
			r.data = data
			r.copyOnWrite = false
		}
		copy(r.data[int(off):int(off)+len(src)], src)
		return nil
	}
	if err := m.ensureSparsePages(r, off, uint64(len(src))); err != nil {
		return err
	}
	writeSparsePages(r, off, src)
	return nil
}

func readSparsePages(region *memoryRegion, offset uint64, dst []byte) {
	for len(dst) > 0 {
		address := region.base + offset
		pageBase := address &^ (pageSize - 1)
		pageOffset := address - pageBase
		chunkSize := int(pageSize - pageOffset)
		if chunkSize > len(dst) {
			chunkSize = len(dst)
		}
		if page := region.pages[pageBase]; page == nil {
			clear(dst[:chunkSize])
		} else {
			copy(dst[:chunkSize], page[int(pageOffset):int(pageOffset)+chunkSize])
		}
		dst = dst[chunkSize:]
		offset += uint64(chunkSize)
	}
}

func writeSparsePages(region *memoryRegion, offset uint64, src []byte) {
	for len(src) > 0 {
		address := region.base + offset
		pageBase := address &^ (pageSize - 1)
		pageOffset := address - pageBase
		chunkSize := int(pageSize - pageOffset)
		if chunkSize > len(src) {
			chunkSize = len(src)
		}
		copy(region.pages[pageBase][int(pageOffset):int(pageOffset)+chunkSize], src[:chunkSize])
		src = src[chunkSize:]
		offset += uint64(chunkSize)
	}
}

func (m *Memory) ensureSparsePages(region *memoryRegion, offset, size uint64) error {
	if size == 0 {
		return nil
	}
	first := (region.base + offset) &^ (pageSize - 1)
	last := (region.base + offset + size - 1) &^ (pageSize - 1)
	missing := uint64(0)
	for pageBase := first; ; pageBase += pageSize {
		if region.pages[pageBase] == nil {
			missing++
		}
		if pageBase == last {
			break
		}
	}
	if missing > (m.sparseLimit-m.sparseBytes)/pageSize {
		return fmt.Errorf("sparse guest memory exceeds resident limit of %d bytes", m.sparseLimit)
	}
	for pageBase := first; ; pageBase += pageSize {
		if region.pages[pageBase] == nil {
			region.pages[pageBase] = make([]byte, int(pageSize))
			m.sparseBytes += pageSize
		}
		if pageBase == last {
			break
		}
	}
	return nil
}

func selectSparsePages(pages map[uint64][]byte, start, end uint64) map[uint64][]byte {
	selected := make(map[uint64][]byte)
	for address, page := range pages {
		if address >= start && address < end {
			selected[address] = page
		}
	}
	return selected
}

func (m *Memory) recountSparseBytes() {
	m.sparseBytes = 0
	for _, region := range m.regions {
		for range region.pages {
			m.sparseBytes += pageSize
		}
	}
}

func (m *Memory) ReadUint(addr uint64, size int) (uint64, error) {
	var buf [8]byte
	if size < 1 || size > 8 {
		return 0, fmt.Errorf("unsupported guest integer width %d", size)
	}
	if err := m.Read(addr, buf[:size]); err != nil {
		return 0, err
	}
	switch size {
	case 1:
		return uint64(buf[0]), nil
	case 2:
		return uint64(binary.LittleEndian.Uint16(buf[:2])), nil
	case 4:
		return uint64(binary.LittleEndian.Uint32(buf[:4])), nil
	default:
		return binary.LittleEndian.Uint64(buf[:8]), nil
	}
}

func (m *Memory) WriteUint(addr uint64, size int, v uint64) error {
	var buf [8]byte
	switch size {
	case 1:
		buf[0] = byte(v)
	case 2:
		binary.LittleEndian.PutUint16(buf[:2], uint16(v))
	case 4:
		binary.LittleEndian.PutUint32(buf[:4], uint32(v))
	case 8:
		binary.LittleEndian.PutUint64(buf[:8], v)
	default:
		return fmt.Errorf("unsupported guest integer width %d", size)
	}
	return m.Write(addr, buf[:size])
}

// Vector is the low-to-high byte representation of an ARM SIMD register.
type Vector [16]byte

func readVectorLane(vector Vector, offset, width int) uint64 {
	switch width {
	case 1:
		return uint64(vector[offset])
	case 2:
		return uint64(binary.LittleEndian.Uint16(vector[offset : offset+2]))
	case 4:
		return uint64(binary.LittleEndian.Uint32(vector[offset : offset+4]))
	case 8:
		return binary.LittleEndian.Uint64(vector[offset : offset+8])
	default:
		return 0
	}
}

func writeVectorLane(vector *Vector, offset, width int, value uint64) {
	switch width {
	case 1:
		vector[offset] = byte(value)
	case 2:
		binary.LittleEndian.PutUint16(vector[offset:offset+2], uint16(value))
	case 4:
		binary.LittleEndian.PutUint32(vector[offset:offset+4], uint32(value))
	case 8:
		binary.LittleEndian.PutUint64(vector[offset:offset+8], value)
	}
}

// ImportFunc emulates one explicitly approved guest import such as a Bionic or JNI function.
// The callback may update general-purpose and vector registers and guest memory.
type ImportFunc func(*CPU) error

// SyscallHandler handles an SVC instruction in a guest process. It may set x0 to the result and
// return stop=true to end the process. The interpreter never performs host syscalls itself.
type SyscallHandler func(*CPU, uint16) (stop bool, err error)

type decodedInstruction struct {
	word uint32
	op   string
}

const instructionDecodeCacheLimit = 32 * 1024

// CPU is a bounded AArch64 interpreter intended to execute Android guest code in Go, including in
// Go's js/wasm target. It deliberately implements an explicit instruction subset and stops with
// the offending PC/opcode for everything else.
type CPU struct {
	Memory         *Memory
	X              [31]uint64
	V              [32]Vector
	SP             uint64
	PC             uint64
	TLS            uint64
	N, Z, C, VFlag bool
	QC             bool // FPSR cumulative saturation bit (other FPSR flags unmodeled)
	Imports        map[uint64]ImportFunc
	linkedProcess  *LinkedProcess
	Steps          uint64
	MaxSteps       uint64
	decoded        map[uint64]decodedInstruction
	syscallHandler SyscallHandler
	halted         bool
	exclusiveAddr  uint64
	exclusiveSize  uint8
	exclusiveValid bool
	// Optional bounded diagnostic observer; nil in normal execution.
	traceInstruction func(*CPU, uint32, bool)
	// Public JNI diagnostic sampling; zero interval or nil observer disables it.
	progressInterval uint64
	progressObserver func(*CPU)
	// JNI guest scheduler safe point, not used by standalone Linux processes.
	guestSafePoint func(*CPU) error
}

// ScalarFloatArgument is one AAPCS64 scalar argument in the SIMD/FP register bank.
type ScalarFloatArgument struct {
	bits  uint64
	width uint8
}

// Float32Argument constructs a single-precision AAPCS64 argument.
func Float32Argument(value float32) ScalarFloatArgument {
	return ScalarFloatArgument{bits: uint64(math.Float32bits(value)), width: 4}
}

// Float64Argument constructs a double-precision AAPCS64 argument.
func Float64Argument(value float64) ScalarFloatArgument {
	return ScalarFloatArgument{bits: math.Float64bits(value), width: 8}
}

func NewCPU(memory *Memory) *CPU {
	return &CPU{Memory: memory, Imports: make(map[uint64]ImportFunc), MaxSteps: 2_000_000,
		decoded: make(map[uint64]decodedInstruction)}
}

// Run starts guest code at an ELF process entry with the Linux initial stack pointer. SVC
// instructions are dispatched to the caller's explicit Go handler; all other supervisor
// operations remain unsupported.
func (c *CPU) Run(entry, stackPointer uint64, syscalls SyscallHandler) error {
	if c.Memory == nil {
		return fmt.Errorf("AArch64 CPU has no guest memory")
	}
	if syscalls == nil {
		return fmt.Errorf("AArch64 process requires an explicit syscall handler")
	}
	for i := range c.X {
		c.X[i] = 0
	}
	for i := range c.V {
		c.V[i] = Vector{}
	}
	c.N, c.Z, c.C, c.VFlag = false, false, false, false
	c.QC = false
	c.SP, c.PC, c.Steps = stackPointer, entry, 0
	c.exclusiveValid = false
	c.syscallHandler = syscalls
	c.halted = false
	defer func() { c.syscallHandler = nil }()
	return c.runFromState(syscalls)
}

// runFromState continues an explicitly copied CPU state, as used by the cooperative fork model.
func (c *CPU) runFromState(syscalls SyscallHandler) error {
	if c.Memory == nil {
		return fmt.Errorf("AArch64 CPU has no guest memory")
	}
	if syscalls == nil {
		return fmt.Errorf("AArch64 process requires an explicit syscall handler")
	}
	c.syscallHandler = syscalls
	c.halted = false
	defer func() { c.syscallHandler = nil }()
	for c.Steps < c.MaxSteps {
		if c.halted {
			return nil
		}
		if fn := c.Imports[c.PC]; fn != nil {
			if c.traceInstruction != nil {
				c.traceInstruction(c, 0, true)
			}
			if err := fn(c); err != nil {
				return fmt.Errorf("guest import at %#x (lr=%#x x0=%#x x1=%#x x2=%#x x3=%#x sp=%#x): %w",
					c.PC, c.X[30], c.X[0], c.X[1], c.X[2], c.X[3], c.SP, err)
			}
			c.PC = c.X[30]
			c.Steps++
			continue
		}
		if err := c.step(); err != nil {
			return err
		}
		c.Steps++
	}
	return fmt.Errorf("AArch64 instruction limit %d reached at PC=%#x", c.MaxSteps, c.PC)
}

// Call invokes guest code using the AAPCS64 integer argument registers and a caller-owned stack.
// fpArgs supplies the first scalar float arguments in s0-s7. Return is in x0.
func (c *CPU) Call(entry, stop, stackTop uint64, args []uint64, fpArgs []float32) (uint64, error) {
	values := make([]ScalarFloatArgument, len(fpArgs))
	for i, value := range fpArgs {
		values[i] = Float32Argument(value)
	}
	value, _, err := c.CallWithFP(entry, stop, stackTop, args, values)
	return value, err
}

// CallFloat32 invokes guest code and returns the scalar result from s0. Integer arguments still
// use x0-x7 and float arguments use s0-s7 according to AAPCS64.
func (c *CPU) CallFloat32(entry, stop, stackTop uint64, args []uint64, fpArgs []float32) (float32, error) {
	values := make([]ScalarFloatArgument, len(fpArgs))
	for i, value := range fpArgs {
		values[i] = Float32Argument(value)
	}
	_, bits, err := c.CallWithFP(entry, stop, stackTop, args, values)
	return math.Float32frombits(uint32(bits)), err
}

// CallWithFP invokes guest code with mixed single- and double-precision AAPCS64 arguments and
// returns x0 plus the low 64 bits of v0, which hold scalar float/double results.
func (c *CPU) CallWithFP(entry, stop, stackTop uint64, args []uint64, fpArgs []ScalarFloatArgument) (uint64, uint64, error) {
	if c.Memory == nil {
		return 0, 0, fmt.Errorf("AArch64 CPU has no guest memory")
	}
	if len(args) > 8 || len(fpArgs) > 8 {
		return 0, 0, fmt.Errorf("too many AAPCS64 register arguments")
	}
	for i := range c.X {
		c.X[i] = 0
	}
	for i := range c.V {
		c.V[i] = Vector{}
	}
	c.N, c.Z, c.C, c.VFlag = false, false, false, false
	for i, v := range args {
		c.X[i] = v
	}
	for i, v := range fpArgs {
		switch v.width {
		case 4:
			binary.LittleEndian.PutUint32(c.V[i][:4], uint32(v.bits))
		case 8:
			binary.LittleEndian.PutUint64(c.V[i][:8], v.bits)
		default:
			return 0, 0, fmt.Errorf("invalid scalar FP argument width %d", v.width)
		}
	}
	c.SP, c.PC, c.X[30], c.Steps = stackTop, entry, stop, 0
	c.exclusiveValid = false
	var imports uint64
	interval, observe := c.progressInterval, c.progressObserver
	nextSample := interval
	for c.Steps < c.MaxSteps {
		if observe != nil && interval != 0 && c.Steps >= nextSample {
			observe(c)
			nextSample = c.Steps + interval
		}
		if c.guestSafePoint != nil {
			if err := c.guestSafePoint(c); err != nil {
				return 0, 0, err
			}
		}
		if c.PC == stop {
			return c.X[0], binary.LittleEndian.Uint64(c.V[0][:8]), nil
		}
		if fn := c.Imports[c.PC]; fn != nil {
			imports++
			if imports > c.MaxSteps {
				return 0, 0, fmt.Errorf("AArch64 import limit %d reached at PC=%#x", c.MaxSteps, c.PC)
			}
			if c.traceInstruction != nil {
				c.traceInstruction(c, 0, true)
			}
			if err := fn(c); err != nil {
				return 0, 0, fmt.Errorf("guest import at %#x (lr=%#x x0=%#x x1=%#x x2=%#x x3=%#x sp=%#x): %w",
					c.PC, c.X[30], c.X[0], c.X[1], c.X[2], c.X[3], c.SP, err)
			}
			c.PC = c.X[30]
			continue
		}
		if err := c.step(); err != nil {
			return 0, 0, err
		}
		c.Steps++
	}
	return 0, 0, fmt.Errorf("AArch64 instruction limit %d reached at PC=%#x", c.MaxSteps, c.PC)
}

func (c *CPU) step() error {
	var b [4]byte
	if err := c.Memory.readWithProtection(c.PC, b[:], guestExecute); err != nil {
		return fmt.Errorf("fetch at %#x: %w", c.PC, err)
	}
	w := binary.LittleEndian.Uint32(b[:])
	if c.traceInstruction != nil {
		c.traceInstruction(c, w, false)
	}
	pc := c.PC
	op := ""
	if cached, ok := c.decoded[pc]; ok && cached.word == w {
		op = cached.op
	} else {
		inst, decErr := arm64asm.Decode(b[:])
		if decErr != nil {
			return fmt.Errorf("unsupported AArch64 instruction %#08x at %#x: %w", w, pc, decErr)
		}
		op = inst.Op.String()
		if len(c.decoded) < instructionDecodeCacheLimit {
			if c.decoded == nil {
				c.decoded = make(map[uint64]decodedInstruction)
			}
			c.decoded[pc] = decodedInstruction{word: w, op: op}
		}
	}
	c.PC += 4
	if handled, err := c.exec(w, op, pc); handled || err != nil {
		if err != nil {
			return fmt.Errorf("%s %#08x at %#x: %w", op, w, pc, err)
		}
		return nil
	}
	return fmt.Errorf("unsupported AArch64 instruction %s %#08x at %#x", op, w, pc)
}

func (c *CPU) exec(w uint32, op string, pc uint64) (bool, error) {
	rd, rn, rm := int(w&31), int((w>>5)&31), int((w>>16)&31)
	// A64 data processing SIMD/FP has op0[2:0]=111. Avoid running
	// vector decoders for scalar ALU, branches, and load/store instructions.
	// SIMD structure/lane loads remain below in the load/store path.
	if w&0x0e000000 == 0x0e000000 {
		if handled, err := c.execSIMDCopy(w, rd, rn); handled {
			return true, err
		}
		if handled, err := c.execSIMDPermute(w, op, rd, rn, rm); handled {
			return true, err
		}
		if handled, err := c.execSIMDImmediateLogic(w, rd); handled {
			return true, err
		}
		if handled, err := c.execSIMDWidenAddSub(w, rd, rn, rm); handled {
			return true, err
		}
		if handled, err := c.execSIMDPairwiseLong(w, rd, rn); handled {
			return true, err
		}
		if handled, err := c.execSIMDAbsDiff(w, rd, rn, rm); handled {
			return true, err
		}
		if handled, err := c.execSIMDSaturatingNarrow(w, rd, rn); handled {
			return true, err
		}
		if handled, err := c.execSIMDShiftNarrow(w, rd, rn); handled {
			return true, err
		}
		if handled, err := c.execSIMDHalving(w, rd, rn, rm); handled {
			return true, err
		}
		if handled, err := c.execSIMDSaturatingMulHigh(w, op, rd, rn, rm); handled {
			return true, err
		}
		if handled, err := c.execSIMDWidenMultiply(w, rd, rn, rm); handled {
			return true, err
		}
		if handled, err := c.execSIMDInteger(w, rd, rn, rm); handled {
			return true, err
		}
		if handled, err := c.execSIMDLogic(w, rd, rn, rm); handled {
			return true, err
		}
		if handled, err := c.execSIMDExtendedFP(w, op, rd, rn, rm); handled {
			return true, err
		}
		if handled, err := c.execSIMDIntegerUnary(w, rd, rn); handled {
			return true, err
		}
		if handled, err := c.execSIMDFP(w, op, rd, rn, rm); handled {
			return true, err
		}
		if handled, err := c.execSIMDIntegerCompare(w, rd, rn, rm); handled {
			return true, err
		}
	}
	if handled, err := c.execSIMDSingleLane(w, op, rn, rm, rd); handled {
		return true, err
	}
	if handled, err := c.execSIMDMultipleStructures(w, op, rn, rm, rd); handled || err != nil {
		return handled, err
	}
	if op == "LD1R" {
		return c.execSIMDLoadReplicate(w, rn, rd)
	}
	if op == "USHL" || op == "SSHL" {
		return c.execSIMDShiftByVector(w, op, rd, rn, rm)
	}
	if op == "ADDP" {
		return c.execVectorPairwiseAdd(w, rn, rm, rd)
	}
	width := 64
	if w>>31 == 0 {
		width = 32
	}
	mask := uint64(math.MaxUint64)
	if width == 32 {
		mask = math.MaxUint32
	}
	readX := func(r int) uint64 {
		if r == 31 {
			return 0
		}
		return c.X[r]
	}
	readBase := func(r int) uint64 {
		if r == 31 {
			return c.SP
		}
		return c.X[r]
	}
	write := func(r int, v uint64, bits int) {
		if r == 31 {
			return
		}
		if bits == 32 {
			v = uint64(uint32(v))
		}
		c.X[r] = v
	}
	writeSP := func(r int, v uint64, bits int) {
		if r == 31 {
			if bits == 32 {
				c.SP = uint64(uint32(v))
			} else {
				c.SP = v
			}
			return
		}
		write(r, v, bits)
	}
	readV := func(r int, n int) uint64 {
		switch n {
		case 4:
			return uint64(binary.LittleEndian.Uint32(c.V[r][:4]))
		case 8:
			return binary.LittleEndian.Uint64(c.V[r][:8])
		default:
			return 0
		}
	}
	writeV := func(r, n int, v uint64) {
		for i := range c.V[r] {
			c.V[r][i] = 0
		}
		switch n {
		case 4:
			binary.LittleEndian.PutUint32(c.V[r][:4], uint32(v))
		case 8:
			binary.LittleEndian.PutUint64(c.V[r][:8], v)
		}
	}
	if op == "DMB" {
		// All guest loads/stores and host import callbacks complete synchronously
		// on one cooperative CPU. Their program order already satisfies DMB.
		// This is not an implementation of cross-thread/device memory ordering.
		option := (w >> 8) & 15
		if option&3 == 0 {
			return false, fmt.Errorf("unsupported DMB option %#x", option)
		}
		return true, nil
	}
	if op == "HINT" { // BTI and other architectural hints have no guest-state effect here
		return true, nil
	}
	if handled, err := c.execAcquireRelease(w, readBase, write); handled || err != nil {
		return handled, err
	}
	if handled, err := c.execExclusive(w, readBase, write); handled || err != nil {
		return handled, err
	}
	if op == "SVC" {
		if c.syscallHandler == nil {
			return false, fmt.Errorf("SVC without an active guest process")
		}
		stop, err := c.syscallHandler(c, uint16((w>>5)&0xffff))
		c.halted = stop
		return true, err
	}

	// PC-relative control flow and address formation.
	if w&0x7c000000 == 0x14000000 { // B / BL
		if w&(1<<31) != 0 {
			c.X[30] = pc + 4
		}
		c.PC = uint64(int64(pc) + (signExtend(uint64(w&0x03ffffff), 26) << 2))
		return true, nil
	}
	if w&0xff000010 == 0x54000000 { // B.cond
		if c.condition(uint8(w & 15)) {
			c.PC = uint64(int64(pc) + (signExtend(uint64((w>>5)&0x7ffff), 19) << 2))
		}
		return true, nil
	}
	if w&0x7e000000 == 0x34000000 { // CBZ / CBNZ
		v := readX(rd)
		if width == 32 {
			v = uint64(uint32(v))
		}
		nz := w&(1<<24) != 0
		if (v == 0) != nz {
			c.PC = uint64(int64(pc) + (signExtend(uint64((w>>5)&0x7ffff), 19) << 2))
		}
		return true, nil
	}
	if w&0x7e000000 == 0x36000000 { // TBZ / TBNZ
		bit := int(((w >> 31) & 1) << 5)
		bit |= int((w >> 19) & 31)
		set := readX(rd)&(uint64(1)<<bit) != 0
		nonzero := w&(1<<24) != 0
		if set == nonzero {
			c.PC = uint64(int64(pc) + (signExtend(uint64((w>>5)&0x3fff), 14) << 2))
		}
		return true, nil
	}
	if op == "EXTR" || op == "ROR" && w&0x7f800000 == 0x13800000 && rn == rm {
		shift := uint((w >> 10) & 63)
		if width == 32 {
			shift &= 31
			value := uint32(readX(rm))>>shift | uint32(readX(rn))<<(32-shift)
			write(rd, uint64(value), 32)
		} else {
			value := readX(rm)>>shift | readX(rn)<<(64-shift)
			write(rd, value, 64)
		}
		return true, nil
	}
	if w&0xfffffc1f == 0xd65f0000 { // RET
		reg := int((w >> 5) & 31)
		c.PC = readX(reg)
		return true, nil
	}
	if w&0xfffffc1f == 0xd63f0000 || w&0xfffffc1f == 0xd61f0000 { // BLR / BR
		target := readX(rn)
		if w&0xfffffc1f == 0xd63f0000 {
			c.X[30] = pc + 4
		}
		c.PC = target
		return true, nil
	}
	if w&0x9f000000 == 0x90000000 { // ADRP
		imm := (uint64((w>>5)&0x7ffff) << 2) | uint64((w>>29)&3)
		c.X[rd] = uint64(int64(pc&^0xfff) + (signExtend(imm, 21) << 12))
		return true, nil
	}
	if w&0x9f000000 == 0x10000000 { // ADR
		imm := (uint64((w>>5)&0x7ffff) << 2) | uint64((w>>29)&3)
		c.X[rd] = uint64(int64(pc) + signExtend(imm, 21))
		return true, nil
	}

	// Data-processing one-source byte reversals used by Bionic string routines.
	switch w & 0xfffffc00 {
	case 0xdac00000: // RBIT Xd, Xn.
		write(rd, bits.Reverse64(readX(rn)), 64)
		return true, nil
	case 0x5ac00000: // RBIT Wd, Wn.
		write(rd, uint64(bits.Reverse32(uint32(readX(rn)))), 32)
		return true, nil
	case 0xdac00c00: // REV Xd, Xn: reverse all bytes in a 64-bit register.
		write(rd, bits.ReverseBytes64(readX(rn)), 64)
		return true, nil
	case 0xdac00800: // REV32 Xd, Xn: reverse bytes independently in both 32-bit words.
		value := readX(rn)
		result := uint64(bits.ReverseBytes32(uint32(value>>32)))<<32 | uint64(bits.ReverseBytes32(uint32(value)))
		write(rd, result, 64)
		return true, nil
	case 0x5ac00800: // REV Wd, Wn.
		write(rd, uint64(bits.ReverseBytes32(uint32(readX(rn)))), 32)
		return true, nil
	case 0xdac00400: // REV16 Xd, Xn.
		write(rd, reverseBytesInHalfwords(readX(rn), 64), 64)
		return true, nil
	case 0x5ac00400: // REV16 Wd, Wn.
		write(rd, reverseBytesInHalfwords(readX(rn), 32), 32)
		return true, nil
	case 0xdac01000: // CLZ Xd, Xn.
		write(rd, uint64(bits.LeadingZeros64(readX(rn))), 64)
		return true, nil
	case 0x5ac01000: // CLZ Wd, Wn.
		write(rd, uint64(bits.LeadingZeros32(uint32(readX(rn)))), 32)
		return true, nil
	}

	// Integer arithmetic, compares, logical operations and bitfield aliases.
	if w&0x1fe0fc00 == 0x1a000000 { // ADC/ADCS/SBC/SBCS (including NGC/NGCS aliases)
		a, b := readX(rn)&mask, readX(rm)&mask
		if w&(1<<30) != 0 {
			b = (^b) & mask
		}
		carry := uint64(0)
		if c.C {
			carry = 1
		}
		result, cout := bits.Add64(a, b, carry)
		if width == 32 {
			cout = result >> 32
			result &= mask
		}
		if w&(1<<29) != 0 {
			sign := uint64(1) << (width - 1)
			c.N, c.Z, c.C = result&sign != 0, result == 0, cout != 0
			c.VFlag = (^(a ^ b))&(a^result)&sign != 0
		}
		write(rd, result, width)
		return true, nil
	}
	if w&0x1f000000 == 0x11000000 { // ADD/SUB immediate
		imm := uint64((w >> 10) & 0xfff)
		if w&(1<<22) != 0 {
			imm <<= 12
		}
		a := readBase(rn)
		sub, flags := w&(1<<30) != 0, w&(1<<29) != 0
		var result uint64
		if sub {
			result = a - imm
		} else {
			result = a + imm
		}
		if flags {
			c.setAddSubFlags(a, imm, result, sub, width)
		}
		if flags {
			write(rd, result, width)
		} else {
			writeSP(rd, result, width)
		}
		return true, nil
	}
	if w&0x1f200000 == 0x0b200000 { // ADD/SUB extended register
		a := readBase(rn)
		b := readX(rm)
		option := (w >> 13) & 7
		switch option {
		case 0:
			b = uint64(uint8(b))
		case 1:
			b = uint64(uint16(b))
		case 2:
			b = uint64(uint32(b))
		case 3:
		case 4:
			b = uint64(int64(int8(b)))
		case 5:
			b = uint64(int64(int16(b)))
		case 6:
			b = uint64(int64(int32(b)))
		case 7:
			b = uint64(int64(b))
		}
		b <<= (w >> 10) & 7
		sub, flags := w&(1<<30) != 0, w&(1<<29) != 0
		var result uint64
		if sub {
			result = a - b
		} else {
			result = a + b
		}
		if flags {
			c.setAddSubFlags(a, b, result, sub, width)
		}
		if flags {
			write(rd, result, width)
		} else {
			writeSP(rd, result, width)
		}
		return true, nil
	}
	if w&0x1f200000 == 0x0b000000 { // ADD/SUB shifted register
		a, b := readX(rn), readX(rm)
		if width == 32 {
			a, b = uint64(uint32(a)), uint64(uint32(b))
		}
		shift, amount := (w>>22)&3, uint((w>>10)&63)
		if width == 32 && amount >= 32 {
			return true, fmt.Errorf("invalid W-register shift %d", amount)
		}
		switch shift {
		case 0:
			b <<= amount
		case 1:
			b >>= amount
		case 2:
			if width == 32 {
				b = uint64(int64(int32(b)) >> amount)
			} else {
				b = uint64(int64(b) >> amount)
			}
		default:
			return true, fmt.Errorf("unsupported ROR arithmetic shift")
		}
		sub, flags := w&(1<<30) != 0, w&(1<<29) != 0
		var result uint64
		if sub {
			result = a - b
		} else {
			result = a + b
		}
		if flags {
			c.setAddSubFlags(a, b, result, sub, width)
		}
		write(rd, result, width)
		return true, nil
	}
	if w&0x1f800000 == 0x12000000 { // logical immediate
		imm, ok := decodeBitmask(w, width)
		if !ok {
			return true, fmt.Errorf("invalid logical immediate")
		}
		a := readX(rn) & mask
		opc := (w >> 29) & 3
		result := uint64(0)
		switch opc {
		case 0:
			result = a & imm
		case 1:
			result = a | imm
		case 2:
			result = a ^ imm
		case 3:
			result = a & imm
			c.setLogicalFlags(result, width)
		}
		write(rd, result, width)
		return true, nil
	}
	if w&0x1f800000 == 0x13000000 { // SBFM/BFM/UBFM and aliases
		immr, imms := int((w>>16)&63), int((w>>10)&63)
		opc := (w >> 29) & 3
		if int((w>>22)&1) != width/64 || immr >= width || imms >= width || opc == 3 {
			return true, fmt.Errorf("reserved AArch64 bitfield encoding %#08x", w)
		}
		// Extract when S >= R; otherwise insert low source bits into the
		// upper destination field. In both cases the signed result extends
		// from the most significant *destination* bit of the selected field.
		srcLSB, dstLSB, fieldWidth := immr, 0, imms-immr+1
		if imms < immr {
			srcLSB, dstLSB, fieldWidth = 0, width-immr, imms+1
		}
		fieldMask := bitRangeMask(fieldWidth) << dstLSB
		result := ((readX(rn) >> srcLSB) << dstLSB) & fieldMask
		if opc == 1 {
			result |= readX(rd) &^ fieldMask
		} else if opc == 0 {
			result = uint64(signExtend(result, uint(dstLSB+fieldWidth)))
		}
		write(rd, result, width)
		return true, nil
	}
	if w&0x1f800000 == 0x12800000 { // MOVN/MOVZ/MOVK
		imm := uint64((w>>5)&0xffff) << (((w >> 21) & 3) * 16)
		opc := (w >> 29) & 3
		old := readX(rd) & mask
		switch opc {
		case 0:
			write(rd, ^imm, width)
		case 2:
			write(rd, imm, width)
		case 3:
			write(rd, (old&^(uint64(0xffff)<<(((w>>21)&3)*16)))|imm, width)
		default:
			return true, fmt.Errorf("unsupported wide move opcode")
		}
		return true, nil
	}
	if w&0x1f000000 == 0x0a000000 { // logical shifted register (MOV/MVN aliases)
		a, b := readX(rn), readX(rm)
		shift, amount := (w>>22)&3, uint((w>>10)&63)
		switch shift {
		case 0:
			b <<= amount
		case 1:
			b >>= amount
		case 2:
			if width == 32 {
				b = uint64(int64(int32(b)) >> amount)
			} else {
				b = uint64(int64(b) >> amount)
			}
		case 3:
			b = rotateRight(b, amount, width)
		}
		if w&(1<<21) != 0 { // ORN/ MVN
			b = ^b
		}
		opc := (w >> 29) & 3
		var result uint64
		switch opc {
		case 0:
			result = a & b
		case 1:
			result = a | b
		case 2:
			result = a ^ b
		case 3:
			result = a & b
			c.setLogicalFlags(result, width)
		}
		write(rd, result, width)
		return true, nil
	}
	if op == "UMULH" || op == "SMULH" {
		left, right := readX(rn), readX(rm)
		high, _ := bits.Mul64(left, right)
		if op == "SMULH" {
			// The unsigned product has a different high half only when either
			// operand is negative in two's-complement representation.
			if left>>63 != 0 {
				high -= right
			}
			if right>>63 != 0 {
				high -= left
			}
		}
		write(rd, high, 64)
		return true, nil
	}
	// A64 integer multiply-accumulate: MSUB is Ra - Rn*Rm, not its inverse.
	// Long variants take two W registers and a full-width X accumulator.
	switch op {
	case "MADD", "MSUB", "MUL", "MNEG", "SMADDL", "SMSUBL", "SMULL", "SMNEGL", "UMADDL", "UMSUBL", "UMULL", "UMNEGL":
		accumulator := int((w >> 10) & 31)
		left, right := readX(rn), readX(rm)
		switch op {
		case "SMADDL", "SMSUBL", "SMULL", "SMNEGL":
			left, right = uint64(int64(int32(left))), uint64(int64(int32(right)))
			width = 64
		case "UMADDL", "UMSUBL", "UMULL", "UMNEGL":
			left, right = uint64(uint32(left)), uint64(uint32(right))
			width = 64
		default:
			if width == 32 {
				left, right = uint64(uint32(left)), uint64(uint32(right))
			}
		}
		acc := readX(accumulator)
		if width == 32 {
			acc = uint64(uint32(acc))
		}
		value := left * right
		if w&(1<<15) != 0 {
			value = acc - value
		} else {
			value = acc + value
		}
		write(rd, value, width)
		return true, nil
	}
	if op == "UDIV" || op == "SDIV" {
		dividend, divisor := readX(rn), readX(rm)
		if width == 32 {
			dividend, divisor = uint64(uint32(dividend)), uint64(uint32(divisor))
		}
		if divisor == 0 {
			write(rd, 0, width)
			return true, nil
		}
		if op == "SDIV" {
			if width == 32 {
				write(rd, uint64(uint32(int32(dividend)/int32(divisor))), 32)
			} else {
				write(rd, uint64(int64(dividend)/int64(divisor)), 64)
			}
		} else {
			write(rd, dividend/divisor, width)
		}
		return true, nil
	}
	// FPSR: only the cumulative saturation bit is currently modeled.
	if w&0xffffffe0 == 0xd53b4420 { // MRS Xt, FPSR
		var value uint64
		if c.QC {
			value = 1 << 27
		}
		write(rd, value, 64)
		return true, nil
	}
	if w&0xffffffe0 == 0xd51b4420 { // MSR FPSR, Xt
		c.QC = readX(rd)&(1<<27) != 0
		return true, nil
	}
	// NZCV is accessible at EL0. Only bits 31:28 are architecturally defined.
	if w&0xffffffe0 == 0xd53b4200 { // MRS Xt, NZCV
		var value uint64
		if c.N {
			value |= 1 << 31
		}
		if c.Z {
			value |= 1 << 30
		}
		if c.C {
			value |= 1 << 29
		}
		if c.VFlag {
			value |= 1 << 28
		}
		write(rd, value, 64)
		return true, nil
	}
	if w&0xffffffe0 == 0xd51b4200 { // MSR NZCV, Xt
		value := readX(rd)
		c.N, c.Z, c.C, c.VFlag = value&(1<<31) != 0, value&(1<<30) != 0, value&(1<<29) != 0, value&(1<<28) != 0
		return true, nil
	}
	if w&0xffffffe0 == 0xd53bd040 { // MRS TPIDR_EL0
		c.X[rd] = c.TLS
		return true, nil
	}
	if w&0xffffffe0 == 0xd53b00e0 { // MRS DCZID_EL0; report DC ZVA as prohibited
		write(rd, 1<<4, 64)
		return true, nil
	}
	if op == "NOP" {
		return true, nil
	}
	if op == "LSL" || op == "LSR" || op == "ASR" || op == "ROR" {
		value := readX(rn)
		amount := uint(readX(rm) & uint64(width-1))
		if width == 32 {
			value = uint64(uint32(value))
		}
		switch op {
		case "LSL":
			value <<= amount
		case "LSR":
			value >>= amount
		case "ASR":
			if width == 32 {
				value = uint64(int64(int32(value)) >> amount)
			} else {
				value = uint64(int64(value) >> amount)
			}
		case "ROR":
			value = rotateRight(value, amount, width)
		}
		write(rd, value, width)
		return true, nil
	}
	if w&0x7f200000 == 0x6b000000 && w&(1<<29) != 0 { // SUBS alias CMP shifted register
		a, b := readX(rn), readX(rm)
		result := a - b
		c.setAddSubFlags(a, b, result, true, width)
		return true, nil
	}
	if op == "CCMP" || op == "CCMN" { // conditional compare, immediate or register form
		cond := uint8((w >> 12) & 15)
		if c.condition(cond) {
			a, b := readX(rn), uint64((w>>16)&31)
			if w&(1<<11) == 0 { // bit 11 selects the immediate form
				b = readX(rm)
			}
			if op == "CCMP" {
				c.setAddSubFlags(a, b, a-b, true, width)
			} else {
				c.setAddSubFlags(a, b, a+b, false, width)
			}
		} else {
			nzcv := uint8(w & 15)
			c.N = nzcv&8 != 0
			c.Z = nzcv&4 != 0
			c.C = nzcv&2 != 0
			c.VFlag = nzcv&1 != 0
		}
		return true, nil
	}
	if w&0x1fe00800 == 0x1a800000 { // CSEL / CSINC / CSINV / CSNEG and their CSET aliases
		cond := uint8((w >> 12) & 15)
		value := readX(rn)
		if !c.condition(cond) {
			value = readX(rm)
			incrementOrNegate := w&(1<<10) != 0
			invertOrNegate := w&(1<<30) != 0
			switch {
			case !invertOrNegate && incrementOrNegate:
				value++
			case invertOrNegate && !incrementOrNegate:
				value = ^value
			case invertOrNegate && incrementOrNegate:
				value = -value
			}
		}
		write(rd, value, width)
		return true, nil
	}

	// Loads, stores, and register pairs, including the scalar and vector forms in Android JNI code.
	if w&0x3f000000 == 0x18000000 { // LDR literal, LDRSW literal, and the PRFM hint
		opc := (w >> 30) & 3
		if opc == 3 { // prefetch is only a performance hint in the guest
			return true, nil
		}
		bytes := 4
		if opc == 1 {
			bytes = 8
		}
		address := uint64(int64(pc) + signExtend(uint64((w>>5)&0x7ffff), 19)*4)
		value, err := c.Memory.ReadUint(address, bytes)
		if err != nil {
			return true, err
		}
		if opc == 2 { // LDRSW Xt, label
			write(rd, uint64(signExtend(value, 32)), 64)
		} else {
			write(rd, value, bytes*8)
		}
		return true, nil
	}
	if op == "PRFM" { // prefetch remains a hint for every addressing mode
		return true, nil
	}
	if w&0x3a000000 == 0x28000000 {
		if err := c.execPair(w, readBase, write); err != nil {
			return true, err
		}
		return true, nil
	}
	if w&0x3b000000 == 0x39000000 {
		if err := c.execUnsignedMem(w, readBase, write, writeSP, writeV); err != nil {
			return true, err
		}
		return true, nil
	}
	if w&0x3b200c00 == 0x38200800 { // register-offset integer and SIMD load/store
		if err := c.execRegisterOffsetMem(w, readX, readBase, write, writeSP, writeV); err != nil {
			return true, err
		}
		return true, nil
	}
	if w&0x3b200000 == 0x38000000 {
		if err := c.execUnscaledMem(w, readBase, write, writeSP, writeV); err != nil {
			return true, err
		}
		return true, nil
	}
	if op == "SMAXV" || op == "SMINV" || op == "UMAXV" || op == "UMINV" { // AdvSIMD horizontal integer reduction
		elementBytes := 1 << ((w >> 22) & 3)
		if elementBytes > 4 {
			return true, fmt.Errorf("invalid %s element width %d", op, elementBytes*8)
		}
		vectorBytes := 8
		if w&(1<<30) != 0 {
			vectorBytes = 16
		}
		best := vectorLane(c.V[rn], 0, elementBytes)
		for offset := elementBytes; offset < vectorBytes; offset += elementBytes {
			candidate := vectorLane(c.V[rn], offset, elementBytes)
			chooseCandidate := false
			switch op {
			case "SMAXV":
				chooseCandidate = signExtend(candidate, uint(elementBytes*8)) > signExtend(best, uint(elementBytes*8))
			case "SMINV":
				chooseCandidate = signExtend(candidate, uint(elementBytes*8)) < signExtend(best, uint(elementBytes*8))
			case "UMAXV":
				chooseCandidate = candidate > best
			case "UMINV":
				chooseCandidate = candidate < best
			}
			if chooseCandidate {
				best = candidate
			}
		}
		c.V[rd] = Vector{}
		for i := 0; i < elementBytes; i++ {
			c.V[rd][i] = byte(best >> (8 * i))
		}
		return true, nil
	}
	if op == "ADD" && w&0xbf20fc00 == 0x0e208400 { // AdvSIMD integer add by lane.
		elementBytes := 1 << ((w >> 22) & 3)
		vectorBytes := 8
		if w&(1<<30) != 0 {
			vectorBytes = 16
		}
		mask := uint64(math.MaxUint64)
		if elementBytes < 8 {
			mask = (uint64(1) << (elementBytes * 8)) - 1
		}
		var out Vector
		for offset := 0; offset < vectorBytes; offset += elementBytes {
			value := vectorLane(c.V[rn], offset, elementBytes) + vectorLane(c.V[rm], offset, elementBytes)
			writeVectorLane(&out, offset, elementBytes, value&mask)
		}
		c.V[rd] = out
		return true, nil
	}
	if op == "SMAX" || op == "SMIN" || op == "UMAX" || op == "UMIN" { // AdvSIMD integer min/max by lane
		elementBytes := 1 << ((w >> 22) & 3)
		vectorBytes := 8
		if w&(1<<30) != 0 {
			vectorBytes = 16
		}
		if elementBytes > vectorBytes {
			return true, fmt.Errorf("invalid %s vector element width %d", op, elementBytes*8)
		}
		var result Vector
		for offset := 0; offset < vectorBytes; offset += elementBytes {
			a := vectorLane(c.V[rn], offset, elementBytes)
			b := vectorLane(c.V[rm], offset, elementBytes)
			chooseA := false
			switch op {
			case "SMAX":
				chooseA = signExtend(a, uint(elementBytes*8)) >= signExtend(b, uint(elementBytes*8))
			case "SMIN":
				chooseA = signExtend(a, uint(elementBytes*8)) <= signExtend(b, uint(elementBytes*8))
			case "UMAX":
				chooseA = a >= b
			case "UMIN":
				chooseA = a <= b
			}
			if chooseA {
				b = a
			}
			for i := 0; i < elementBytes; i++ {
				result[offset+i] = byte(b >> (8 * i))
			}
		}
		c.V[rd] = result
		return true, nil
	}

	// Scalar floating point and the small vector subset emitted for this native fixture.
	if handled, err := c.execFP(w, op, rd, rn, rm, width, readX, readV, write, writeV); handled {
		return true, err
	}
	return false, nil
}

func (c *CPU) execSIMDLoadReplicate(w uint32, rn, vectorReg int) (bool, error) {
	elementBytes := 1 << ((w >> 10) & 3)
	vectorBytes := 8
	if w&(1<<30) != 0 {
		vectorBytes = 16
	}
	address := c.X[rn]
	if rn == 31 {
		address = c.SP
	}
	var element [8]byte
	if err := c.Memory.Read(address, element[:elementBytes]); err != nil {
		return true, fmt.Errorf("LD1R read element at %#x: %w", address, err)
	}
	var output Vector
	for offset := 0; offset < vectorBytes; offset += elementBytes {
		copy(output[offset:offset+elementBytes], element[:elementBytes])
	}
	c.V[vectorReg] = output
	return true, nil
}

func (c *CPU) execSIMDShiftByVector(w uint32, op string, rd, rn, rm int) (bool, error) {
	elementBytes := 1 << ((w >> 22) & 3)
	vectorBytes := 8
	if w&(1<<30) != 0 {
		vectorBytes = 16
	}
	elementBits := elementBytes * 8
	mask := bitRangeMask(elementBits)
	var output Vector
	for offset := 0; offset < vectorBytes; offset += elementBytes {
		value := readVectorLane(c.V[rn], offset, elementBytes) & mask
		shift := signExtend(readVectorLane(c.V[rm], offset, elementBytes), uint(elementBits))
		var shifted uint64
		switch {
		case shift >= int64(elementBits) || shift <= -int64(elementBits):
			shifted = 0
		case shift >= 0:
			shifted = (value << uint(shift)) & mask
		case op == "SSHL":
			shifted = uint64(signExtend(value, uint(elementBits))>>uint(-shift)) & mask
		default:
			shifted = value >> uint(-shift)
		}
		writeVectorLane(&output, offset, elementBytes, shifted)
	}
	c.V[rd] = output
	return true, nil
}

func (c *CPU) execVectorPairwiseAdd(w uint32, rn, rm, rd int) (bool, error) {
	// Scalar ADDP Dd, Vn.2D: reduce the two 64-bit lanes modulo 2^64.
	// Scalar SIMD writes clear the upper half, including when Dd aliases Vn.
	if w&0xfffffc00 == 0x5ef1b800 {
		source := c.V[rn]
		var output Vector
		writeVectorLane(&output, 0, 8, readVectorLane(source, 0, 8)+readVectorLane(source, 8, 8))
		c.V[rd] = output
		return true, nil
	}
	if w&0xbf20fc00 != 0x0e20bc00 {
		return false, nil
	}
	vectorBytes := 8
	if w&(1<<30) != 0 {
		vectorBytes = 16
	}
	elementBytes := 1 << ((w >> 22) & 3)
	lanes := vectorBytes / elementBytes
	if lanes < 2 || lanes%2 != 0 {
		return false, nil
	}
	readElement := func(vector Vector, offset int) uint64 {
		value := vector[offset : offset+elementBytes]
		switch elementBytes {
		case 1:
			return uint64(value[0])
		case 2:
			return uint64(binary.LittleEndian.Uint16(value))
		case 4:
			return uint64(binary.LittleEndian.Uint32(value))
		default:
			return binary.LittleEndian.Uint64(value)
		}
	}
	writeElement := func(vector *Vector, offset int, value uint64) {
		switch elementBytes {
		case 1:
			vector[offset] = byte(value)
		case 2:
			binary.LittleEndian.PutUint16(vector[offset:offset+2], uint16(value))
		case 4:
			binary.LittleEndian.PutUint32(vector[offset:offset+4], uint32(value))
		case 8:
			binary.LittleEndian.PutUint64(vector[offset:offset+8], value)
		}
	}
	var output Vector
	for sourceIndex, source := range []Vector{c.V[rn], c.V[rm]} {
		for lane := 0; lane < lanes/2; lane++ {
			left := readElement(source, lane*2*elementBytes)
			right := readElement(source, (lane*2+1)*elementBytes)
			writeElement(&output, (sourceIndex*lanes/2+lane)*elementBytes, left+right)
		}
	}
	c.V[rd] = output
	return true, nil
}

func (c *CPU) execRegisterOffsetMem(w uint32, readX, readBase func(int) uint64, write func(int, uint64, int), writeSP func(int, uint64, int), writeV func(int, int, uint64)) error {
	vector := w&(1<<26) != 0
	size := int((w >> 30) & 3)
	elem := 1 << size
	load := (w>>22)&3 != 0
	if vector {
		load = w&(1<<22) != 0
		elem = vectorElementSize(w)
	}
	option := (w >> 13) & 7
	index := int((w >> 16) & 31)
	offset := extendRegisterOffset(readX(index), option)
	if w&(1<<12) != 0 {
		if vector {
			shift := 0
			for (1 << shift) < elem {
				shift++
			}
			offset <<= shift
		} else {
			offset <<= size
		}
	}
	reg, baseReg := int(w&31), int((w>>5)&31)
	addr := readBase(baseReg) + offset
	if vector {
		if elem != 4 && elem != 8 && elem != 16 {
			return fmt.Errorf("unsupported SIMD register-offset memory width %d", elem)
		}
		if load {
			if err := c.Memory.Read(addr, c.V[reg][:elem]); err != nil {
				return err
			}
			for i := elem; i < len(c.V[reg]); i++ {
				c.V[reg][i] = 0
			}
			return nil
		}
		return c.Memory.Write(addr, c.V[reg][:elem])
	}
	if elem > 8 {
		return fmt.Errorf("unsupported integer register-offset memory width %d", elem)
	}
	if !load {
		var value uint64
		if reg != 31 {
			value = c.X[reg]
		}
		return c.Memory.WriteUint(addr, elem, value)
	}
	value, err := c.Memory.ReadUint(addr, elem)
	if err != nil {
		return err
	}
	value, bits, err := extendIntegerLoad(value, elem, (w>>22)&3)
	if err != nil {
		return err
	}
	if bits == 64 {
		write(reg, value, bits)
	} else {
		write(reg, value, bits)
	}
	return nil
}

func extendRegisterOffset(value uint64, option uint32) uint64 {
	switch option {
	case 0: // UXTB
		return uint64(uint8(value))
	case 1: // UXTH
		return uint64(uint16(value))
	case 2: // UXTW
		return uint64(uint32(value))
	case 3: // UXTX
		return value
	case 4: // SXTB
		return uint64(signExtend(value, 8))
	case 5: // SXTH
		return uint64(signExtend(value, 16))
	case 6: // SXTW
		return uint64(signExtend(value, 32))
	case 7: // SXTX
		return value
	default:
		return 0
	}
}

func (c *CPU) execPair(w uint32, readBase func(int) uint64, write func(int, uint64, int)) error {
	vector := w&(1<<26) != 0
	load := w&(1<<22) != 0
	mode := (w >> 23) & 3
	rt1, rt2 := int(w&31), int((w>>10)&31)
	rn := int((w >> 5) & 31)
	elem := 4
	// LDPSW loads two 32-bit words but writes two sign-extended X registers.
	signedWord := !vector && load && (w>>30)&3 == 1
	if vector {
		switch (w >> 30) & 3 {
		case 0:
			elem = 4
		case 1:
			elem = 8
		case 2:
			elem = 16
		default:
			return fmt.Errorf("invalid SIMD pair width")
		}
	} else if w&(1<<31) != 0 {
		elem = 8
	}
	off := signExtend(uint64((w>>15)&0x7f), 7) * int64(elem)
	base := readBase(rn)
	addr := base
	if mode == 3 || mode == 2 {
		addr = uint64(int64(base) + off)
	} else if mode == 0 {
		return fmt.Errorf("unsupported non-temporal pair operation")
	}
	if err := c.pairOne(addr, rt1, elem, load, vector, signedWord, write); err != nil {
		return err
	}
	if err := c.pairOne(addr+uint64(elem), rt2, elem, load, vector, signedWord, write); err != nil {
		return err
	}
	if mode == 1 || mode == 3 {
		if rn == 31 {
			c.SP = uint64(int64(base) + off)
		} else {
			c.X[rn] = uint64(int64(base) + off)
		}
	}
	return nil
}

func (c *CPU) pairOne(addr uint64, r, elem int, load, vector, signedWord bool, write func(int, uint64, int)) error {
	if vector {
		if load {
			if err := c.Memory.Read(addr, c.V[r][:elem]); err != nil {
				return err
			}
			for i := elem; i < 16; i++ {
				c.V[r][i] = 0
			}
		} else if err := c.Memory.Write(addr, c.V[r][:elem]); err != nil {
			return err
		}
		return nil
	}
	if !load {
		var v uint64
		if r != 31 {
			v = c.X[r]
		}
		return c.Memory.WriteUint(addr, elem, v)
	}
	v, err := c.Memory.ReadUint(addr, elem)
	if err != nil {
		return err
	}
	if signedWord {
		write(r, uint64(signExtend(v, 32)), 64)
	} else {
		write(r, v, elem*8)
	}
	return nil
}

func (c *CPU) execExclusive(w uint32, readBase func(int) uint64, write func(int, uint64, int)) (bool, error) {
	if w&0xfffff0ff == 0xd503305f { // CLREX with any valid immediate
		c.exclusiveValid = false
		return true, nil
	}
	masked := w & 0x3fe0fc00                              // omit size, status/source, base, and target registers
	load := masked == 0x08407c00 || masked == 0x0840fc00  // LDXR/LDAXR, byte/half/word/dword
	store := masked == 0x08007c00 || masked == 0x0800fc00 // STXR/STLXR, byte/half/word/dword
	if !load && !store {
		return false, nil
	}
	size := uint8(1 << ((w >> 30) & 3))
	address := readBase(int((w >> 5) & 31))
	if address%uint64(size) != 0 {
		c.exclusiveValid = false
		return true, fmt.Errorf("misaligned exclusive memory address %#x for %d-byte access", address, size)
	}
	if load {
		c.exclusiveValid = false
		value, err := c.Memory.ReadUint(address, int(size))
		if err != nil {
			return true, err
		}
		target := int(w & 31)
		bits := 32
		if size == 8 {
			bits = 64
		}
		write(target, value, bits)
		c.exclusiveAddr, c.exclusiveSize, c.exclusiveValid = address, size, true
		return true, nil
	}
	statusRegister, sourceRegister := int((w>>16)&31), int(w&31)
	if !c.exclusiveValid || c.exclusiveAddr != address || c.exclusiveSize != size {
		write(statusRegister, 1, 32)
		c.exclusiveValid = false
		return true, nil
	}
	value := uint64(0)
	if sourceRegister != 31 {
		value = c.X[sourceRegister]
	}
	if err := c.Memory.WriteUint(address, int(size), value); err != nil {
		c.exclusiveValid = false
		return true, err
	}
	write(statusRegister, 0, 32)
	c.exclusiveValid = false
	return true, nil
}

func (c *CPU) execAcquireRelease(w uint32, readBase func(int) uint64, write func(int, uint64, int)) (bool, error) {
	masked := w & 0x3ffffc00
	load := masked == 0x08dffc00  // LDAR, byte/half/word/dword
	store := masked == 0x089ffc00 // STLR, byte/half/word/dword
	if !load && !store {
		return false, nil
	}
	size := int(1 << ((w >> 30) & 3))
	address := readBase(int((w >> 5) & 31))
	if address%uint64(size) != 0 {
		return true, fmt.Errorf("misaligned acquire/release memory address %#x for %d-byte access", address, size)
	}
	register := int(w & 31)
	if load {
		value, err := c.Memory.ReadUint(address, size)
		if err != nil {
			return true, err
		}
		bits := 32
		if size == 8 {
			bits = 64
		}
		write(register, value, bits)
		return true, nil
	}
	value := uint64(0)
	if register != 31 {
		value = c.X[register]
	}
	if err := c.Memory.WriteUint(address, size, value); err != nil {
		return true, err
	}
	c.exclusiveValid = false
	return true, nil
}

func (c *CPU) execUnsignedMem(w uint32, readBase func(int) uint64, write func(int, uint64, int), writeSP func(int, uint64, int), writeV func(int, int, uint64)) error {
	vector := w&(1<<26) != 0
	opc := (w >> 22) & 3
	load := opc != 0
	size := int((w >> 30) & 3)
	elem := 1 << size
	if vector {
		load = w&(1<<22) != 0
		elem = vectorElementSize(w)
	}
	rt, rn := int(w&31), int((w>>5)&31)
	addr := readBase(rn) + uint64((w>>10)&0xfff)*uint64(elem)
	if vector {
		if elem != 4 && elem != 8 && elem != 16 {
			return fmt.Errorf("unsupported SIMD scalar memory width %d", elem)
		}
		if load {
			if err := c.Memory.Read(addr, c.V[rt][:elem]); err != nil {
				return err
			}
			for i := elem; i < len(c.V[rt]); i++ {
				c.V[rt][i] = 0
			}
			return nil
		}
		return c.Memory.Write(addr, c.V[rt][:elem])
	}
	if elem > 8 {
		return fmt.Errorf("unsupported integer memory width %d", elem)
	}
	v, e := c.Memory.ReadUint(addr, elem)
	if e != nil {
		return fmt.Errorf("integer memory operation %#x base x%d=%#x offset=%#x address=%#x dst/src x%d: %w",
			w, rn, readBase(rn), uint64((w>>10)&0xfff)*uint64(elem), addr, rt, e)
	}
	if load {
		bits := 0
		if vector {
			bits = elem * 8
			if bits > 64 {
				return fmt.Errorf("unsupported SIMD integer load width %d", bits)
			}
		} else {
			v, bits, e = extendIntegerLoad(v, elem, opc)
			if e != nil {
				return e
			}
		}
		write(rt, v, bits)
		return nil
	}
	var src uint64
	if rt != 31 {
		src = c.X[rt]
	}
	return c.Memory.WriteUint(addr, elem, src)
}

func (c *CPU) execUnscaledMem(w uint32, readBase func(int) uint64, write func(int, uint64, int), writeSP func(int, uint64, int), writeV func(int, int, uint64)) error {
	vector := w&(1<<26) != 0
	opc := (w >> 22) & 3
	load := opc != 0
	size := int((w >> 30) & 3)
	elem := 1 << size
	if vector {
		load = w&(1<<22) != 0
		elem = vectorElementSize(w)
	}
	mode := (w >> 10) & 3
	rt, rn := int(w&31), int((w>>5)&31)
	base := readBase(rn)
	off := signExtend(uint64((w>>12)&0x1ff), 9)
	addr := base
	if mode == 0 || mode == 3 {
		addr = uint64(int64(base) + off)
	} else if mode == 1 { /* post-index */
	} else if mode == 2 {
		return fmt.Errorf("register-offset memory operation not implemented")
	}
	if vector {
		if elem != 4 && elem != 8 && elem != 16 {
			return fmt.Errorf("unsupported SIMD memory width %d", elem)
		}
		if load {
			if err := c.Memory.Read(addr, c.V[rt][:elem]); err != nil {
				return err
			}
			for i := elem; i < 16; i++ {
				c.V[rt][i] = 0
			}
		} else if err := c.Memory.Write(addr, c.V[rt][:elem]); err != nil {
			return err
		}
	} else {
		if elem > 8 {
			return fmt.Errorf("unsupported integer memory width %d", elem)
		}
		v, err := c.Memory.ReadUint(addr, elem)
		if err != nil {
			return err
		}
		if load {
			bits := 0
			if vector {
				bits = elem * 8
				if bits > 64 {
					return fmt.Errorf("unsupported SIMD integer load width %d", bits)
				}
			} else {
				v, bits, err = extendIntegerLoad(v, elem, opc)
				if err != nil {
					return err
				}
			}
			write(rt, v, bits)
		} else {
			var src uint64
			if rt != 31 {
				src = c.X[rt]
			}
			if err := c.Memory.WriteUint(addr, elem, src); err != nil {
				return err
			}
		}
	}
	if mode == 1 || mode == 3 {
		writeSP(rn, uint64(int64(base)+off), 64)
	}
	return nil
}

func extendIntegerLoad(value uint64, elem int, opc uint32) (uint64, int, error) {
	switch opc {
	case 1: // LDRB/H, LDR W/X
		bits := elem * 8
		if bits < 32 {
			bits = 32
		}
		return value, bits, nil
	case 2: // LDRSB/H X, LDRSW X
		if elem != 1 && elem != 2 && elem != 4 {
			return 0, 0, fmt.Errorf("invalid sign-extending load width %d", elem)
		}
		return uint64(signExtend(value, uint(elem*8))), 64, nil
	case 3: // LDRSB/H W
		if elem != 1 && elem != 2 {
			return 0, 0, fmt.Errorf("invalid W sign-extending load width %d", elem)
		}
		return uint64(uint32(signExtend(value, uint(elem*8)))), 32, nil
	default:
		return 0, 0, fmt.Errorf("invalid integer load opcode %d", opc)
	}
}

func (c *CPU) vectorScalar(r, n int) uint64 {
	if n == 4 {
		return uint64(binary.LittleEndian.Uint32(c.V[r][:4]))
	}
	return binary.LittleEndian.Uint64(c.V[r][:8])
}

func vectorLane(v Vector, offset, size int) uint64 {
	var value uint64
	for i := 0; i < size; i++ {
		value |= uint64(v[offset+i]) << (8 * i)
	}
	return value
}

func vectorElementSize(w uint32) int {
	switch (w >> 30) & 3 {
	case 0:
		if (w>>22)&3 >= 2 {
			return 16
		}
		return 4
	case 1:
		return 8
	case 2:
		return 4
	case 3:
		return 8
	default:
		return 0
	}
}
func (c *CPU) execFP(w uint32, op string, rd, rn, rm, width int, readX func(int) uint64, readV func(int, int) uint64, write func(int, uint64, int), writeV func(int, int, uint64)) (bool, error) {
	if op == "FNMUL" {
		if w&0xffa0fc00 != 0x1e208800 {
			return true, fmt.Errorf("unsupported FNMUL scalar encoding %#08x", w)
		}
		n := 4
		if w&(1<<22) != 0 {
			n = 8
		}
		writeV(rd, n, fpNegativeMultiplyBits(readV(rn, n), readV(rm, n), n))
		return true, nil
	}
	if op == "FMIN" || op == "FMAX" || op == "FMINNM" || op == "FMAXNM" {
		if w&0xff200c00 != 0x1e200800 || (w>>22)&3 > 1 {
			return true, fmt.Errorf("unsupported %s scalar encoding %#08x", op, w)
		}
		n := 4
		if w&(1<<22) != 0 {
			n = 8
		}
		writeV(rd, n, fpMinMaxBits(readV(rn, n), readV(rm, n), n, op == "FMIN" || op == "FMINNM", op == "FMINNM" || op == "FMAXNM"))
		return true, nil
	}
	// FCCMP/FCCMPE compare scalar S/D when the incoming condition holds;
	// otherwise they load the instruction's four-bit NZCV immediate.
	// Like existing FCMP/FCMPE, this models NZCV, not FP exception traps.
	if op == "FCCMP" || op == "FCCMPE" {
		if w&0xff200c00 != 0x1e200400 || (w>>22)&3 > 1 {
			return true, fmt.Errorf("unsupported %s scalar encoding %#08x", op, w)
		}
		nzcv := uint8(w & 15)
		if c.condition(uint8((w >> 12) & 15)) {
			var a, b float64
			if w&(1<<22) != 0 {
				a, b = math.Float64frombits(readV(rn, 8)), math.Float64frombits(readV(rm, 8))
			} else {
				a, b = float64(math.Float32frombits(uint32(readV(rn, 4)))), float64(math.Float32frombits(uint32(readV(rm, 4))))
			}
			switch {
			case math.IsNaN(a) || math.IsNaN(b):
				nzcv = 3
			case a < b:
				nzcv = 8
			case a == b:
				nzcv = 6
			default:
				nzcv = 2
			}
		}
		c.N, c.Z, c.C, c.VFlag = nzcv&8 != 0, nzcv&4 != 0, nzcv&2 != 0, nzcv&1 != 0
		return true, nil
	}
	// FCSEL selects the raw scalar bits using NZCV, without FP arithmetic.
	// Preserve NaN payloads and signed zero; scalar writes clear upper lanes.
	if op == "FCSEL" {
		if w&0xff200c00 != 0x1e200c00 || (w>>22)&3 > 1 {
			return true, fmt.Errorf("unsupported FCSEL scalar encoding %#08x", w)
		}
		n := 4
		if w&(1<<22) != 0 {
			n = 8
		}
		src := rm
		if c.condition(uint8((w >> 12) & 15)) {
			src = rn
		}
		writeV(rd, n, readV(src, n))
		return true, nil
	}
	// AArch64 scalar FP -> W/X conversions: round first, then saturate to
	// the destination width. Fixed-point and SIMD encodings are distinct
	// forms and must not accidentally write a general-purpose register.
	if op == "FCVTZU" || op == "FCVTZS" || op == "FCVTPU" || op == "FCVTPS" ||
		op == "FCVTMU" || op == "FCVTMS" || op == "FCVTNU" || op == "FCVTNS" ||
		op == "FCVTAU" || op == "FCVTAS" {
		fixed := w&0x7f200000 == 0x1e000000 && (op == "FCVTZU" || op == "FCVTZS")
		if (!fixed && w&0x7f200000 != 0x1e200000) || (w>>22)&3 > 1 {
			return true, fmt.Errorf("unsupported %s non-GPR scalar encoding %#08x", op, w)
		}
		integerWidth := 4
		if w&(1<<31) != 0 {
			integerWidth = 8
		}
		floatWidth := 4
		if w&(1<<22) != 0 {
			floatWidth = 8
		}
		var value float64
		if floatWidth == 4 {
			value = float64(math.Float32frombits(uint32(readV(rn, 4))))
		} else {
			value = math.Float64frombits(readV(rn, 8))
		}
		if fixed {
			fbits := 64 - int((w>>10)&63)
			if fbits > integerWidth*8 {
				return true, fmt.Errorf("reserved fixed conversion scale")
			}
			value = math.Ldexp(value, fbits)
		}
		result := floatToInteger(value, integerWidth, op)

		write(rd, result, integerWidth*8)
		return true, nil
	}
	if op == "UCVTF" || op == "SCVTF" {
		fixed := w&0x7f200000 == 0x1e000000
		if (!fixed && w&0x7f200000 != 0x1e200000) || (w>>22)&3 > 1 {
			return true, fmt.Errorf("unsupported %s scalar encoding %#08x", op, w)
		}
		integerWidth := 4
		if w&(1<<31) != 0 {
			integerWidth = 8
		}
		floatWidth := 4
		if w&(1<<22) != 0 {
			floatWidth = 8
		}
		fbits := 0
		if fixed {
			fbits = 64 - int((w>>10)&63)
			if fbits > integerWidth*8 {
				return true, fmt.Errorf("reserved fixed conversion scale")
			}
		}
		writeV(rd, floatWidth, integerToFloat(readX(rn), integerWidth, floatWidth, op == "SCVTF", fbits))
		return true, nil
	}

	if op == "FCVT" {
		switch w & 0xfffffc00 {
		case 0x1e22c000: // FCVT Dd, Sn
			value := float64(math.Float32frombits(uint32(readV(rn, 4))))
			writeV(rd, 8, math.Float64bits(value))
		case 0x1e624000: // FCVT Sd, Dn
			value := float32(math.Float64frombits(readV(rn, 8)))
			writeV(rd, 4, uint64(math.Float32bits(value)))
		default:
			return true, fmt.Errorf("unsupported FCVT encoding")
		}
		return true, nil
	}
	fpBytes := 4
	if w&(1<<22) != 0 {
		fpBytes = 8
	}
	// Scalar unary operations. FRINTI/X use the currently modeled default FPCR.
	// FPSR exception flags (including FRINTX inexact) are not modeled.
	// Do not accept SIMD/half-precision encodings through this scalar implementation.
	if w&0xff200000 == 0x1e200000 && (w>>22)&3 < 2 {
		raw := readV(rn, fpBytes)
		switch op {
		case "FABS", "FNEG":
			sign := uint64(1) << uint(fpBytes*8-1)
			if op == "FABS" {
				raw &^= sign
			} else {
				raw ^= sign
			}
			writeV(rd, fpBytes, raw)
			return true, nil
		case "FRINTN", "FRINTP", "FRINTM", "FRINTZ", "FRINTA", "FRINTI", "FRINTX":
			var value float64
			if fpBytes == 4 {
				value = float64(math.Float32frombits(uint32(raw)))
			} else {
				value = math.Float64frombits(raw)
			}
			if math.IsNaN(value) { // Quiet a signaling NaN, preserve payload/sign (default FPCR).
				if fpBytes == 4 {
					raw |= 1 << 22
				} else {
					raw |= 1 << 51
				}
				writeV(rd, fpBytes, raw)
				return true, nil
			}
			switch op {
			case "FRINTN", "FRINTI", "FRINTX":
				value = math.RoundToEven(value)
			case "FRINTP":
				value = math.Ceil(value)
			case "FRINTM":
				value = math.Floor(value)
			case "FRINTZ":
				value = math.Trunc(value)
			case "FRINTA":
				value = math.Round(value)
			}
			if fpBytes == 4 {
				raw = uint64(math.Float32bits(float32(value)))
			} else {
				raw = math.Float64bits(value)
			}
			writeV(rd, fpBytes, raw)
			return true, nil
		}
	}
	if fpBytes == 8 {
		if op == "FADD" || op == "FSUB" || op == "FMUL" || op == "FDIV" {
			a, b := math.Float64frombits(readV(rn, 8)), math.Float64frombits(readV(rm, 8))
			var v float64
			switch op {
			case "FADD":
				v = a + b
			case "FSUB":
				v = a - b
			case "FMUL":
				v = a * b
			case "FDIV":
				v = a / b
			}
			writeV(rd, 8, math.Float64bits(v))
			return true, nil
		}
		if op == "FMADD" || op == "FMSUB" || op == "FNMADD" || op == "FNMSUB" {
			acc := math.Float64frombits(readV(int((w>>10)&31), 8))
			addend := acc
			if op == "FMSUB" || op == "FNMSUB" {
				addend = -addend
			}
			v := math.FMA(math.Float64frombits(readV(rn, 8)), math.Float64frombits(readV(rm, 8)), addend)
			if op == "FNMADD" || op == "FNMSUB" {
				v = -v
			}
			writeV(rd, 8, math.Float64bits(v))
			return true, nil
		}
		if op == "FSQRT" {
			writeV(rd, 8, math.Float64bits(math.Sqrt(math.Float64frombits(readV(rn, 8)))))
			return true, nil
		}
		if op == "FCMP" || op == "FCMPE" {
			a, b := math.Float64frombits(readV(rn, 8)), float64(0)
			if w&(1<<3) == 0 {
				b = math.Float64frombits(readV(rm, 8))
			}
			c.N, c.Z, c.C, c.VFlag = false, false, false, false
			switch {
			case math.IsNaN(a) || math.IsNaN(b):
				c.C = true
				c.VFlag = true
			case a < b:
				c.N = true
			case a == b:
				c.Z = true
				c.C = true
			case a > b:
				c.C = true
			}
			return true, nil
		}
	}
	if op == "FADD" || op == "FSUB" || op == "FMUL" || op == "FDIV" {
		a := math.Float32frombits(uint32(readV(rn, 4)))
		b := math.Float32frombits(uint32(readV(rm, 4)))
		var v float32
		switch op {
		case "FADD":
			v = a + b
		case "FSUB":
			v = a - b
		case "FMUL":
			v = a * b
		case "FDIV":
			v = a / b
		}
		writeV(rd, 4, uint64(math.Float32bits(v)))
		return true, nil
	}
	if op == "FMADD" || op == "FMSUB" || op == "FNMADD" || op == "FNMSUB" {
		ra := int((w >> 10) & 31)
		a := math.Float32frombits(uint32(readV(rn, 4)))
		b := math.Float32frombits(uint32(readV(rm, 4)))
		acc := math.Float32frombits(uint32(readV(ra, 4)))
		addend := float64(acc)
		if op == "FMSUB" || op == "FNMSUB" {
			addend = -addend
		}
		v := float32(math.FMA(float64(a), float64(b), addend))
		if op == "FNMADD" || op == "FNMSUB" {
			v = -v
		}
		writeV(rd, 4, uint64(math.Float32bits(v)))
		return true, nil
	}
	if op == "FSQRT" {
		a := math.Float32frombits(uint32(readV(rn, 4)))
		writeV(rd, 4, uint64(math.Float32bits(float32(math.Sqrt(float64(a))))))
		return true, nil
	}
	if op == "FCMP" || op == "FCMPE" {
		a := math.Float32frombits(uint32(readV(rn, 4)))
		b := float32(0)
		if w&(1<<3) == 0 {
			b = math.Float32frombits(uint32(readV(rm, 4)))
		}
		c.N = false
		c.Z = false
		c.C = false
		c.VFlag = false
		switch {
		case math.IsNaN(float64(a)) || math.IsNaN(float64(b)):
			c.C = true
			c.VFlag = true
		case a < b:
			c.N = true
		case a == b:
			c.Z = true
			c.C = true
		case a > b:
			c.C = true
		}
		return true, nil
	}
	if op == "FMOV" {
		if w&0x9f00fc00 == 0x0f00f400 { // AdvSIMD FMOV immediate, repeated float32 lane.
			imm := (((w >> 16) & 7) << 5) | ((w >> 5) & 31)
			if w&(1<<29) != 0 {
				if w&(1<<30) == 0 {
					return true, fmt.Errorf("reserved vector FMOV double arrangement")
				}
				value := expandFPImmediate64(imm)
				var out Vector
				writeVectorLane(&out, 0, 8, value)
				writeVectorLane(&out, 8, 8, value)
				c.V[rd] = out
				return true, nil
			}
			bits := expandFPImmediate(imm)
			c.V[rd] = Vector{}
			lanes := 2
			if w&(1<<30) != 0 {
				lanes = 4
			}
			for lane := 0; lane < lanes; lane++ {
				binary.LittleEndian.PutUint32(c.V[rd][lane*4:], bits)
			}
			return true, nil
		}
		if w&0xffe01fe0 == 0x1e201000 || w&0xffe01fe0 == 0x1e601000 { // FMOV scalar, immediate
			imm := uint32((w >> 13) & 0xff)
			if fpBytes == 8 {
				writeV(rd, 8, expandFPImmediate64(imm))
			} else {
				writeV(rd, 4, uint64(expandFPImmediate(imm)))
			}
			return true, nil
		}
		// FMOV can transfer scalar bits between FP and integer registers or copy scalar FP values.
		if w&0xfffffc00 == 0x1e204000 || w&0xfffffc00 == 0x1e604000 {
			writeV(rd, fpBytes, readV(rn, fpBytes))
			return true, nil
		}
		if w&0xfffffc00 == 0x1e260000 || w&0xfffffc00 == 0x9e660000 {
			write(rd, readV(rn, fpBytes), fpBytes*8)
			return true, nil
		}
		if w&0xfffffc00 == 0x1e270000 || w&0xfffffc00 == 0x9e670000 {
			writeV(rd, fpBytes, readX(rn))
			return true, nil
		}
		return true, fmt.Errorf("unsupported FMOV encoding")
	}
	if op == "SHL" && w&0x1f800000 == 0x0f000000 { // AdvSIMD SHL by an immediate lane count.
		immh := (w >> 19) & 15
		if immh == 0 {
			return true, fmt.Errorf("invalid AdvSIMD SHL immediate encoding")
		}
		elementShift := uint(bits.Len32(immh) - 1)
		elementBits := uint(8) << elementShift
		encodedShift := uint((immh << 3) | ((w >> 16) & 7))
		if encodedShift < elementBits {
			return true, fmt.Errorf("invalid AdvSIMD SHL shift %d for %d-bit lanes", encodedShift, elementBits)
		}
		shift := encodedShift - elementBits
		if shift >= elementBits {
			return true, fmt.Errorf("invalid AdvSIMD SHL shift %d for %d-bit lanes", shift, elementBits)
		}
		vectorBytes := 8
		if w&(1<<30) != 0 {
			vectorBytes = 16
		}
		elementBytes := int(elementBits / 8)
		laneMask := uint64(math.MaxUint64)
		if elementBits < 64 {
			laneMask = (uint64(1) << elementBits) - 1
		}
		var out Vector
		for offset := 0; offset < vectorBytes; offset += elementBytes {
			value := readVectorLane(c.V[rn], offset, elementBytes)
			writeVectorLane(&out, offset, elementBytes, (value<<shift)&laneMask)
		}
		c.V[rd] = out
		return true, nil
	}
	if op == "MOVI" || op == "MVNI" { // AdvSIMD modified immediates.
		imm8 := uint64((((w >> 16) & 7) << 5) | ((w >> 5) & 31))
		cmode := int((w >> 12) & 15)
		laneBytes := 0
		var laneValue uint64
		switch cmode {
		case 0, 2, 4, 6: // 32-bit lane, LSL #0/#8/#16/#24
			laneBytes = 4
			laneValue = (imm8 << uint((cmode/2)*8)) & math.MaxUint32
		case 8, 10: // 16-bit lane, LSL #0/#8
			laneBytes = 2
			laneValue = (imm8 << uint(((cmode-8)/2)*8)) & math.MaxUint16
		case 12, 13: // 32-bit lane with MSL #8/#16
			laneBytes = 4
			shift := uint((cmode - 11) * 8)
			laneValue = (imm8 << shift) | ((uint64(1) << shift) - 1)
		case 14: // replicated byte or 64-bit byte mask
			if w&(1<<29) != 0 {
				laneBytes = 8
				for i := 0; i < 8; i++ {
					if imm8&(1<<i) != 0 {
						laneValue |= uint64(0xff) << uint(8*i)
					}
				}
			} else {
				laneBytes = 1
				laneValue = imm8
			}
		default:
			return true, fmt.Errorf("unsupported MOVI cmode %d", cmode)
		}
		if op == "MVNI" {
			laneValue = ^laneValue
		}
		vectorBytes := 8
		if w&(1<<30) != 0 {
			vectorBytes = 16
		}
		c.V[rd] = Vector{}
		for offset := 0; offset < vectorBytes; offset += laneBytes {
			for i := 0; i < laneBytes; i++ {
				c.V[rd][offset+i] = byte(laneValue >> (8 * i))
			}
		}
		return true, nil
	}
	if op == "MRS" {
		return false, nil
	}
	return false, nil
}

func expandFPImmediate(imm uint32) uint32 {
	b := (imm >> 6) & 1
	exp := ((^b & 1) << 5) | (b * 0x1f)
	return ((imm >> 7) << 31) | (exp << 25) | ((imm & 0x3f) << 19)
}

func expandFPImmediate64(imm uint32) uint64 {
	b := (imm >> 6) & 1
	exp := ((^b & 1) << 8) | (b * 0xff)
	return (uint64((imm>>7)&1) << 63) | (uint64(exp) << 54) | (uint64(imm&0x3f) << 48)
}

func signExtend(v uint64, bits uint) int64 { shift := 64 - bits; return int64(v<<shift) >> shift }
func bitRangeMask(bits int) uint64 {
	if bits <= 0 {
		return 0
	}
	if bits >= 64 {
		return math.MaxUint64
	}
	return (uint64(1) << bits) - 1
}
func rotateRight(v uint64, amount uint, width int) uint64 {
	if width <= 0 || width > 64 {
		return 0
	}
	mask := bitRangeMask(width)
	v &= mask
	amount %= uint(width)
	if amount == 0 {
		return v
	}
	return ((v >> amount) | (v << (uint(width) - amount))) & mask
}

func decodeBitmask(w uint32, width int) (uint64, bool) {
	n := (w >> 22) & 1
	immr := (w >> 16) & 0x3f
	imms := (w >> 10) & 0x3f
	combined := (n << 6) | (^imms & 0x3f)
	len := 31 - bitsLeadingZeros32(combined)
	if len < 1 {
		return 0, false
	}
	levels := (uint32(1) << len) - 1
	s := imms & levels
	r := immr & levels
	if s == levels {
		return 0, false
	}
	esize := 1 << len
	if esize > width {
		return 0, false
	}
	ones := bitRangeMask(int(s + 1))
	elem := rotateRight(ones, uint(r), esize)
	var out uint64
	for i := 0; i < width; i += esize {
		out |= elem << i
	}
	if width == 32 {
		out = uint64(uint32(out))
	}
	return out, true
}

func bitsLeadingZeros32(v uint32) int {
	if v == 0 {
		return 32
	}
	n := 0
	for v&0x80000000 == 0 {
		n++
		v <<= 1
	}
	return n
}

func reverseBytesInHalfwords(value uint64, width int) uint64 {
	mask := uint64(0x00ff00ff00ff00ff)
	if width == 32 {
		value = uint64(uint32(value))
		mask = 0x00ff00ff
	}
	return ((value & mask) << 8) | ((value >> 8) & mask)
}

func (c *CPU) setLogicalFlags(v uint64, width int) {
	if width == 32 {
		v = uint64(uint32(v))
	}
	c.N = (v >> (width - 1)) != 0
	c.Z = v == 0
	c.C = false
	c.VFlag = false
}
func (c *CPU) setAddSubFlags(a, b, result uint64, sub bool, width int) {
	if width == 32 {
		a, b, result = uint64(uint32(a)), uint64(uint32(b)), uint64(uint32(result))
	}
	c.N = (result >> (width - 1)) != 0
	c.Z = result == 0
	if sub {
		c.C = a >= b
		c.VFlag = ((a ^ b) & (a ^ result) & (uint64(1) << (width - 1))) != 0
	} else {
		c.C = result < a
		c.VFlag = ((^(a ^ b)) & (a ^ result) & (uint64(1) << (width - 1))) != 0
	}
}

func (c *CPU) condition(cond uint8) bool {
	var ok bool
	switch cond >> 1 {
	case 0:
		ok = c.Z
	case 1:
		ok = c.C
	case 2:
		ok = c.N
	case 3:
		ok = c.VFlag
	case 4:
		ok = c.C && !c.Z
	case 5:
		ok = c.N == c.VFlag
	case 6:
		ok = c.N == c.VFlag && !c.Z
	case 7:
		ok = true
	}
	if cond&1 != 0 && cond != 15 {
		ok = !ok
	}
	return ok
}
