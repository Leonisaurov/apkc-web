package nativearm64

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestCPUExecutesGuestCodeAgainstBoundedMemory(t *testing.T) {
	memory := NewMemory()
	code := make([]byte, 12)
	words := []uint32{0xd2800540, 0xf9000020, 0xd65f03c0} // movz x0,#42; str x0,[x1]; ret
	for i, word := range words {
		binary.LittleEndian.PutUint32(code[i*4:], word)
	}
	if err := memory.Map(0x1000, code); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(0x3000, make([]byte, 8)); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	result, err := cpu.Call(0x1000, 0x2000, 0x4000, []uint64{0, 0x3000}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != 42 {
		t.Fatalf("x0=%d, want 42", result)
	}
	if got, err := memory.ReadUint(0x3000, 8); err != nil || got != 42 {
		t.Fatalf("guest store=%d, err=%v; want 42", got, err)
	}
}

func TestCPUAddRegisterArithmeticShiftUsesFull64BitOperand(t *testing.T) {
	cpu := NewCPU(NewMemory())
	const stackArgv = uint64(0x700ffda8)
	cpu.X[20] = stackArgv
	cpu.X[8] = uint64(4) << 32

	// This is Bionic's `add x8, x20, x8, asr #29` while calculating envp from argc.
	// The high 32 bits carry argc; truncating before ASR incorrectly returns stackArgv.
	handled, err := cpu.exec(0x8b887688, "ADD", 0x1000)
	if err != nil || !handled {
		t.Fatalf("execute 64-bit add with ASR: handled=%t err=%v", handled, err)
	}
	if want := stackArgv + 32; cpu.X[8] != want {
		t.Fatalf("x8=%#x, want argv + argc*8 = %#x", cpu.X[8], want)
	}
}

func TestGuestMemoryIgnoresTaggedTopByteOnAArch64Pointers(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x1000, []byte{1, 2, 3, 4}); err != nil {
		t.Fatal(err)
	}
	tagged := uint64(0xab00000000001001)
	var read [2]byte
	if err := memory.Read(tagged, read[:]); err != nil || read != [2]byte{2, 3} {
		t.Fatalf("tagged guest read=%v, err=%v; want [2 3]", read, err)
	}
	if err := memory.Write(tagged, []byte{8, 9}); err != nil {
		t.Fatal(err)
	}
	var untagged [4]byte
	if err := memory.Read(0x1000, untagged[:]); err != nil || untagged != [4]byte{1, 8, 9, 4} {
		t.Fatalf("untagged memory after tagged write=%v, err=%v", untagged, err)
	}
}

func TestGuestMemoryResolvesBionicHeapLookupAliasOnlyForMappedMemory(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x74401000, make([]byte, 0x1000)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(0x74401958, []byte("bionic!\x00")); err != nil {
		t.Fatal(err)
	}
	var read [8]byte
	if err := memory.Read(0x0080000074401958, read[:]); err != nil || string(read[:]) != "bionic!\x00" {
		t.Fatalf("tagged Bionic heap lookup=%q err=%v", read[:], err)
	}
	if err := memory.Read(0x0080000075500000, read[:]); err == nil {
		t.Fatal("unmapped bit-55 lookup resolved outside guest mappings")
	}
	if err := memory.Read(0x0040000074401958, read[:]); err != nil || string(read[:]) != "bionic!\x00" {
		t.Fatalf("tagged bit-54 Bionic heap lookup=%q err=%v", read[:], err)
	}
	if err := memory.Read(0x0040000075500000, read[:]); err == nil {
		t.Fatal("unmapped bit-54 lookup resolved outside guest mappings")
	}
}

func TestGuestMemoryReservesLargeRangesWithResidentPagesOnDemand(t *testing.T) {
	const base = uint64(0x74000000)
	const size = uint64(4 << 30)
	memory := NewMemory()
	if err := memory.Reserve(base, size); err != nil {
		t.Fatalf("reserve 4 GiB guest range: %v", err)
	}
	if !memory.Covers(base, size) {
		t.Fatal("large sparse guest range is not fully mapped")
	}
	if memory.sparseBytes != 0 {
		t.Fatalf("reservation committed %d resident bytes before guest writes", memory.sparseBytes)
	}
	if value, err := memory.ReadUint(base+size-8, 8); err != nil || value != 0 {
		t.Fatalf("uncommitted guest memory read=%#x err=%v, want zero-filled", value, err)
	}
	if err := memory.WriteUint(base+size-8, 8, 0xfeedbeef); err != nil {
		t.Fatalf("write at end of sparse guest range: %v", err)
	}
	if value, err := memory.ReadUint(base+size-8, 8); err != nil || value != 0xfeedbeef {
		t.Fatalf("sparse guest memory readback=%#x err=%v", value, err)
	}
	if memory.sparseBytes != pageSize {
		t.Fatalf("sparse guest write committed %d bytes, want one page (%d)", memory.sparseBytes, pageSize)
	}
	if err := memory.Unmap(base+size-pageSize, pageSize); err != nil {
		t.Fatalf("unmap resident sparse page: %v", err)
	}
	if memory.sparseBytes != 0 || memory.Covers(base+size-pageSize, pageSize) {
		t.Fatalf("sparse unmap retained %d resident bytes or mapped tail", memory.sparseBytes)
	}
	if !memory.Covers(base, size-pageSize) {
		t.Fatal("partial sparse unmap damaged the preceding reservation")
	}
}

func TestGuestMemoryEnforcesSparseResidentPageLimit(t *testing.T) {
	const base = uint64(0x75000000)
	memory := NewMemory()
	memory.sparseLimit = pageSize
	if err := memory.Reserve(base, 2*pageSize); err != nil {
		t.Fatal(err)
	}
	if err := memory.Write(base, make([]byte, 2*pageSize)); err == nil {
		t.Fatal("sparse write committed more pages than the resident limit")
	}
	if memory.sparseBytes != 0 {
		t.Fatalf("rejected sparse write partially committed %d resident bytes", memory.sparseBytes)
	}
}

func TestGuestMemoryCloneUsesCopyOnWriteForDenseMappings(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x1000, []byte{1, 2, 3, 4}); err != nil {
		t.Fatal(err)
	}
	child, err := memory.Clone()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Write(0x1001, []byte{9}); err != nil {
		t.Fatal(err)
	}
	parentValue, err := memory.ReadUint(0x1001, 1)
	if err != nil || parentValue != 2 {
		t.Fatalf("child write changed parent memory: value=%d error=%v", parentValue, err)
	}
	childValue, err := child.ReadUint(0x1001, 1)
	if err != nil || childValue != 9 {
		t.Fatalf("child memory=%d error=%v; want 9", childValue, err)
	}
	if err := memory.Write(0x1002, []byte{8}); err != nil {
		t.Fatal(err)
	}
	childValue, err = child.ReadUint(0x1002, 1)
	if err != nil || childValue != 3 {
		t.Fatalf("parent write changed child memory: value=%d error=%v", childValue, err)
	}
}

func TestCPUConditionalCompareSupportsRegisterAndImmediateForms(t *testing.T) {
	tests := []struct {
		name        string
		instruction uint32
		left        uint64
		right       uint64
		carry       bool
		zero        bool
		wantNZCV    [4]bool
	}{
		{name: "ccmp w register", instruction: 0x7a432040, left: 0x100000005, right: 5, carry: true, wantNZCV: [4]bool{false, true, true, false}},
		{name: "ccmp x register", instruction: 0xfa432040, left: 5, right: 5, carry: true, wantNZCV: [4]bool{false, true, true, false}},
		{name: "ccmp w immediate", instruction: 0x7a43284a, left: 3, carry: true, wantNZCV: [4]bool{false, true, true, false}},
		{name: "ccmp x immediate", instruction: 0xfa43284a, left: 3, carry: true, wantNZCV: [4]bool{false, true, true, false}},
		{name: "ccmp failed condition uses fallback flags", instruction: 0x7a43204a, left: 5, right: 5, wantNZCV: [4]bool{true, false, true, false}},
		{name: "ccmn x immediate", instruction: 0xba410844, left: 0, zero: true, wantNZCV: [4]bool{false, false, false, false}},
		{name: "ccmn failed condition uses fallback flags", instruction: 0xba410844, left: 0, wantNZCV: [4]bool{false, true, false, false}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			memory := NewMemory()
			var code [4]byte
			binary.LittleEndian.PutUint32(code[:], test.instruction)
			if err := memory.Map(0x1000, code[:]); err != nil {
				t.Fatal(err)
			}
			cpu := NewCPU(memory)
			cpu.PC = 0x1000
			cpu.X[2], cpu.X[3] = test.left, test.right
			cpu.C, cpu.Z = test.carry, test.zero
			if err := cpu.step(); err != nil {
				t.Fatal(err)
			}
			got := [4]bool{cpu.N, cpu.Z, cpu.C, cpu.VFlag}
			if got != test.wantNZCV {
				t.Fatalf("NZCV=%v; want %v", got, test.wantNZCV)
			}
		})
	}
}

func TestCPULogicalShiftRightImmediateUsesEncodedShift(t *testing.T) {
	memory := NewMemory()
	var code [4]byte
	binary.LittleEndian.PutUint32(code[:], 0xd377fd29) // lsr x9, x9, #55
	if err := memory.Map(0x1000, code[:]); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.PC = 0x1000
	cpu.X[9] = 0x03fffffffffffB4b
	if err := cpu.step(); err != nil {
		t.Fatal(err)
	}
	if cpu.X[9] != 7 {
		t.Fatalf("lsr x9, x9, #55 = %#x; want 7", cpu.X[9])
	}
}

func TestCPULD1LoadsTwoVectorsAndPostIncrementsBase(t *testing.T) {
	memory := NewMemory()
	var code [4]byte
	binary.LittleEndian.PutUint32(code[:], 0x4cdfa041) // ld1 {v1.16b, v2.16b}, [x2], #32
	if err := memory.Map(0x1000, code[:]); err != nil {
		t.Fatal(err)
	}
	data := make([]byte, 32)
	for index := range data {
		data[index] = byte(index + 1)
	}
	if err := memory.Map(0x3000, data); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.PC, cpu.X[2] = 0x1000, 0x3000
	if err := cpu.step(); err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 16; index++ {
		if cpu.V[1][index] != data[index] || cpu.V[2][index] != data[index+16] {
			t.Fatalf("LD1 vectors differ at byte %d: v1=%#x v2=%#x", index, cpu.V[1][index], cpu.V[2][index])
		}
	}
	if cpu.X[2] != 0x3020 {
		t.Fatalf("LD1 post-indexed base=%#x; want %#x", cpu.X[2], uint64(0x3020))
	}
}

func TestCPULD1RReplicatesLoadedElementAcrossVector(t *testing.T) {
	memory := NewMemory()
	var code [4]byte
	binary.LittleEndian.PutUint32(code[:], 0x4d40c900) // ld1r {v0.4s}, [x8]
	if err := memory.Map(0x1000, code[:]); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(0x3000, []byte{0x78, 0x56, 0x34, 0x12}); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.PC, cpu.X[8] = 0x1000, 0x3000
	cpu.V[0] = Vector{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
		0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	if err := cpu.step(); err != nil {
		t.Fatal(err)
	}
	want := Vector{0x78, 0x56, 0x34, 0x12, 0x78, 0x56, 0x34, 0x12,
		0x78, 0x56, 0x34, 0x12, 0x78, 0x56, 0x34, 0x12}
	if cpu.V[0] != want {
		t.Fatalf("LD1R vector=%x; want %x", cpu.V[0], want)
	}
}

func TestCPUCMEQProducesElementMasks(t *testing.T) {
	for _, instruction := range []uint32{0x4e209823, 0x6e228c23} {
		memory := NewMemory()
		var code [4]byte
		binary.LittleEndian.PutUint32(code[:], instruction)
		if err := memory.Map(0x1000, code[:]); err != nil {
			t.Fatal(err)
		}
		cpu := NewCPU(memory)
		cpu.PC = 0x1000
		cpu.V[1][3] = 1
		cpu.V[2] = cpu.V[1]
		cpu.V[2][3] = 2
		if err := cpu.step(); err != nil {
			t.Fatalf("CMEQ %#x: %v", instruction, err)
		}
		for index := 0; index < 16; index++ {
			want := byte(0xff)
			if index == 3 {
				want = 0
			}
			if cpu.V[3][index] != want {
				t.Fatalf("CMEQ %#x byte %d=%#x; want %#x", instruction, index, cpu.V[3][index], want)
			}
		}
	}
}

func TestCPUADDPAddsAdjacentVectorElementsInBothInputs(t *testing.T) {
	memory := NewMemory()
	var code [4]byte
	binary.LittleEndian.PutUint32(code[:], 0x4e32be31) // addp v17.16b, v17.16b, v18.16b
	if err := memory.Map(0x1000, code[:]); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.PC = 0x1000
	for index := 0; index < 16; index++ {
		cpu.V[17][index] = byte(index + 1)
		cpu.V[18][index] = byte(index + 101)
	}
	if err := cpu.step(); err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 8; index++ {
		wantLeft := byte((index*2 + 1) + (index*2 + 2))
		wantRight := byte((index*2 + 101) + (index*2 + 102))
		if cpu.V[17][index] != wantLeft || cpu.V[17][index+8] != wantRight {
			t.Fatalf("ADDP output lane %d=%#x/%#x; want %#x/%#x", index,
				cpu.V[17][index], cpu.V[17][index+8], wantLeft, wantRight)
		}
	}
}

func TestAArch64ByteReverseOperations(t *testing.T) {
	for _, test := range []struct {
		name string
		word uint32
		arg  uint64
		want uint64
	}{
		{name: "rev_x", word: 0xdac00c00, arg: 0x0102030405060708, want: 0x0807060504030201},
		{name: "rev32_x", word: 0xdac00800, arg: 0x0102030405060708, want: 0x0403020108070605},
		{name: "rev_w", word: 0x5ac00800, arg: 0x0102030405060708, want: 0x0000000008070605},
		{name: "rev16_x", word: 0xdac00400, arg: 0x0102030405060708, want: 0x0201040306050807},
		{name: "rev16_w", word: 0x5ac00400, arg: 0x0102030405060708, want: 0x0000000006050807},
		{name: "clz_x", word: 0xdac01000, arg: 0x0102030405060708, want: 7},
		{name: "clz_x_zero", word: 0xdac01000, arg: 0, want: 64},
		{name: "clz_w", word: 0x5ac01000, arg: 0x0102030405060708, want: 5},
		{name: "clz_w_zero", word: 0x5ac01000, arg: 0, want: 32},
	} {
		t.Run(test.name, func(t *testing.T) {
			memory := NewMemory()
			code := make([]byte, 8)
			binary.LittleEndian.PutUint32(code, test.word)      // data-processing one-source instruction on register 0.
			binary.LittleEndian.PutUint32(code[4:], 0xd65f03c0) // ret
			if err := memory.Map(0x1000, code); err != nil {
				t.Fatal(err)
			}
			cpu := NewCPU(memory)
			got, err := cpu.Call(0x1000, 0x2000, 0x4000, []uint64{test.arg}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("byte reverse=%#016x, want %#016x", got, test.want)
			}
		})
	}
}

func TestAArch64ANDSTestsOperandAndBICSInvertsSecondOperand(t *testing.T) {
	for _, test := range []struct {
		name string
		word uint32
		want uint64
	}{
		{name: "ands", word: 0xea020020, want: 0b1010},
		{name: "bics", word: 0xea220020, want: 0b0101},
	} {
		t.Run(test.name, func(t *testing.T) {
			memory := NewMemory()
			code := make([]byte, 8)
			binary.LittleEndian.PutUint32(code, test.word)      // ANDS/BICS X0, X1, X2.
			binary.LittleEndian.PutUint32(code[4:], 0xd65f03c0) // ret
			if err := memory.Map(0x1000, code); err != nil {
				t.Fatal(err)
			}
			cpu := NewCPU(memory)
			got, err := cpu.Call(0x1000, 0x2000, 0x4000, []uint64{0, 0b1111, 0b1010}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("logical result=%#x, want %#x", got, test.want)
			}
		})
	}
}

func TestAArch64PCRelativeLiteralLoads(t *testing.T) {
	for _, test := range []struct {
		name string
		opc  uint32
		data uint64
		want uint64
	}{
		{name: "ldr_w", opc: 0, data: 0x80000001, want: 0x80000001},
		{name: "ldr_x", opc: 1, data: 0x1234567887654321, want: 0x1234567887654321},
		{name: "ldrsw_x", opc: 2, data: 0x80000001, want: 0xffffffff80000001},
	} {
		t.Run(test.name, func(t *testing.T) {
			memory := NewMemory()
			code := make([]byte, 0x18)
			literal := uint32(0x18000000) | test.opc<<30 | 4<<5 // PC 0x1000 -> literal 0x1010
			binary.LittleEndian.PutUint32(code, literal)
			binary.LittleEndian.PutUint32(code[4:], 0xd65f03c0) // ret
			binary.LittleEndian.PutUint64(code[0x10:], test.data)
			if err := memory.Map(0x1000, code); err != nil {
				t.Fatal(err)
			}
			cpu := NewCPU(memory)
			got, err := cpu.Call(0x1000, 0x2000, 0x4000, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("literal load=%#x, want %#x", got, test.want)
			}
		})
	}
}

func TestAArch64TestBitBranches(t *testing.T) {
	for _, test := range []struct {
		name string
		word uint32
		arg  uint64
		want uint64
	}{
		{name: "tbz branches on zero", word: 0x36100040, arg: 0, want: 0},
		{name: "tbz falls through on one", word: 0x36100040, arg: 4, want: 1},
		{name: "tbnz branches on one", word: 0x37100040, arg: 4, want: 4},
		{name: "tbnz falls through on zero", word: 0x37100040, arg: 0, want: 1},
		{name: "tbnz tests bit 40", word: 0xb7400040, arg: 1 << 40, want: 1 << 40},
	} {
		t.Run(test.name, func(t *testing.T) {
			memory := NewMemory()
			code := make([]byte, 12)
			binary.LittleEndian.PutUint32(code, test.word)      // branch to ret at PC+8
			binary.LittleEndian.PutUint32(code[4:], 0xd2800020) // movz x0,#1
			binary.LittleEndian.PutUint32(code[8:], 0xd65f03c0) // ret
			if err := memory.Map(0x1000, code); err != nil {
				t.Fatal(err)
			}
			cpu := NewCPU(memory)
			got, err := cpu.Call(0x1000, 0x2000, 0x4000, []uint64{test.arg}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("branch result=%#x, want %#x", got, test.want)
			}
		})
	}
}

func TestAArch64RegisterOffsetByteLoads(t *testing.T) {
	for _, test := range []struct {
		name string
		word uint32
		base uint64
		idx  uint64
		want uint64
	}{
		{name: "ldrb uxtx", word: 0x38616800, base: 0x3000, idx: 2, want: 0xa5},
		{name: "ldrb uxtw", word: 0x38614800, base: 0x3000, idx: 2, want: 0xa5},
		{name: "ldrsb x", word: 0x38a16800, base: 0x3000, idx: 2, want: 0xffffffffffffffa5},
	} {
		t.Run(test.name, func(t *testing.T) {
			memory := NewMemory()
			code := make([]byte, 8)
			binary.LittleEndian.PutUint32(code, test.word)
			binary.LittleEndian.PutUint32(code[4:], 0xd65f03c0)
			if err := memory.Map(0x1000, code); err != nil {
				t.Fatal(err)
			}
			if err := memory.Map(test.base, []byte{0x11, 0x22, 0xa5}); err != nil {
				t.Fatal(err)
			}
			cpu := NewCPU(memory)
			got, err := cpu.Call(0x1000, 0x2000, 0x4000, []uint64{test.base, test.idx}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("load result=%#x, want %#x", got, test.want)
			}
		})
	}
}

func TestCPULogicalImmediateRotatesWithinEightBitElement(t *testing.T) {
	memory := NewMemory()
	code := make([]byte, 8)
	words := []uint32{
		0x7201c0a5, // ands w5, w5, #0x80808080
		0xd65f03c0, // ret
	}
	for index, word := range words {
		binary.LittleEndian.PutUint32(code[index*4:], word)
	}
	if err := memory.Map(0x1000, code); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	if _, err := cpu.Call(0x1000, 0x2000, 0x4000,
		[]uint64{0, 0, 0, 0, 0, 0xff010100}, nil); err != nil {
		t.Fatal(err)
	}
	if cpu.X[5] != 0x80000000 || cpu.Z {
		t.Fatalf("ANDS result=%#x Z=%v; want 0x80000000 with Z clear", cpu.X[5], cpu.Z)
	}
}

func TestAArch64ExtractAliasRotateRight(t *testing.T) {
	for _, test := range []struct {
		name string
		word uint32
		arg  uint64
		want uint64
	}{
		{name: "x", word: 0x93c12020, arg: 0x0123456789abcdef, want: 0xef0123456789abcd},
		{name: "w", word: 0x13812020, arg: 0x89abcdef, want: 0xef89abcd},
	} {
		t.Run(test.name, func(t *testing.T) {
			memory := NewMemory()
			code := make([]byte, 8)
			binary.LittleEndian.PutUint32(code, test.word) // extr x0,x1,x1,#8 / extr w0,w1,w1,#8
			binary.LittleEndian.PutUint32(code[4:], 0xd65f03c0)
			if err := memory.Map(0x1000, code); err != nil {
				t.Fatal(err)
			}
			cpu := NewCPU(memory)
			cpu.X[1] = test.arg
			cpu.PC = 0x1000
			if err := cpu.step(); err != nil {
				t.Fatalf("EXTR step error=%v", err)
			}
			if cpu.X[0] != test.want {
				t.Fatalf("EXTR result=%#x, want %#x", cpu.X[0], test.want)
			}
		})
	}
}

func TestAArch64ScalarFloatWidthConversions(t *testing.T) {
	t.Run("single to double", func(t *testing.T) {
		cpu := NewCPU(NewMemory())
		binary.LittleEndian.PutUint32(cpu.V[1][:4], math.Float32bits(1.5))
		handled, err := cpu.exec(0x1e22c020, "FCVT", 0x1000) // fcvt d0,s1
		if err != nil || !handled {
			t.Fatalf("FCVT handled=%v error=%v", handled, err)
		}
		if got := math.Float64frombits(binary.LittleEndian.Uint64(cpu.V[0][:8])); got != 1.5 {
			t.Fatalf("FCVT D0,S1=%v, want 1.5", got)
		}
	})
	t.Run("double to single", func(t *testing.T) {
		cpu := NewCPU(NewMemory())
		binary.LittleEndian.PutUint64(cpu.V[1][:8], math.Float64bits(1.5))
		handled, err := cpu.exec(0x1e624020, "FCVT", 0x1000) // fcvt s0,d1
		if err != nil || !handled {
			t.Fatalf("FCVT handled=%v error=%v", handled, err)
		}
		if got := math.Float32frombits(binary.LittleEndian.Uint32(cpu.V[0][:4])); got != 1.5 {
			t.Fatalf("FCVT S0,D1=%v, want 1.5", got)
		}
	})
}

func TestAArch64UnsignedAndSignedIntegerToFloatConversions(t *testing.T) {
	t.Run("unsigned X to single", func(t *testing.T) {
		cpu := NewCPU(NewMemory())
		cpu.X[0] = 1<<32 + 3
		handled, err := cpu.exec(0x9e230000, "UCVTF", 0x1000) // ucvtf s0, x0
		if err != nil || !handled {
			t.Fatalf("UCVTF handled=%v error=%v", handled, err)
		}
		if got := math.Float32frombits(binary.LittleEndian.Uint32(cpu.V[0][:4])); got != float32(1<<32+3) {
			t.Fatalf("UCVTF S0,X0=%v; want float32 conversion of 2^32+3", got)
		}
	})
	t.Run("unsigned X to double", func(t *testing.T) {
		cpu := NewCPU(NewMemory())
		cpu.X[1] = ^uint64(0)
		handled, err := cpu.exec(0x9e630020, "UCVTF", 0x1000) // ucvtf d0, x1
		if err != nil || !handled {
			t.Fatalf("UCVTF handled=%v error=%v", handled, err)
		}
		if got, want := math.Float64frombits(binary.LittleEndian.Uint64(cpu.V[0][:8])), float64(^uint64(0)); got != want {
			t.Fatalf("UCVTF D0,X1=%v; want %v", got, want)
		}
	})
	t.Run("signed W to double", func(t *testing.T) {
		cpu := NewCPU(NewMemory())
		cpu.X[1] = uint64(uint32(0xfffffffd))
		handled, err := cpu.exec(0x1e620020, "SCVTF", 0x1000) // scvtf d0, w1
		if err != nil || !handled {
			t.Fatalf("SCVTF handled=%v error=%v", handled, err)
		}
		if got := math.Float64frombits(binary.LittleEndian.Uint64(cpu.V[0][:8])); got != -3 {
			t.Fatalf("SCVTF D0,W1=%v; want -3", got)
		}
	})
}

func TestAArch64FloatToIntegerConversionsRoundTowardZero(t *testing.T) {
	t.Run("single to unsigned X", func(t *testing.T) {
		cpu := NewCPU(NewMemory())
		binary.LittleEndian.PutUint32(cpu.V[0][:4], math.Float32bits(123.75))
		handled, err := cpu.exec(0x9e390000, "FCVTZU", 0x1000) // fcvtzu x0, s0
		if err != nil || !handled {
			t.Fatalf("FCVTZU handled=%v error=%v", handled, err)
		}
		if cpu.X[0] != 123 {
			t.Fatalf("FCVTZU X0,S0=%d; want 123", cpu.X[0])
		}
	})
	t.Run("double to signed W", func(t *testing.T) {
		cpu := NewCPU(NewMemory())
		binary.LittleEndian.PutUint64(cpu.V[1][:8], math.Float64bits(-123.75))
		handled, err := cpu.exec(0x1e780020, "FCVTZS", 0x1000) // fcvtzs w0, d1
		if err != nil || !handled {
			t.Fatalf("FCVTZS handled=%v error=%v", handled, err)
		}
		if int32(cpu.X[0]) != -123 {
			t.Fatalf("FCVTZS W0,D1=%d; want -123", int32(cpu.X[0]))
		}
	})
}

func TestAArch64CallWithMixedFloatAndDoubleArgumentsReturnsDouble(t *testing.T) {
	memory := NewMemory()
	words := []uint32{
		0x1e22c002, // fcvt d2, s0
		0x1e612840, // fadd d0, d2, d1
		0xd2800540, // movz x0, #42
		0xd65f03c0, // ret
	}
	code := make([]byte, len(words)*4)
	for i, word := range words {
		binary.LittleEndian.PutUint32(code[i*4:], word)
	}
	if err := memory.Map(0x1000, code); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	integer, result, err := cpu.CallWithFP(0x1000, 0x2000, 0x4000, nil,
		[]ScalarFloatArgument{Float32Argument(1.5), Float64Argument(2.5)})
	if err != nil {
		t.Fatal(err)
	}
	if integer != 42 {
		t.Fatalf("integer return=%d, want 42", integer)
	}
	if got := math.Float64frombits(result); got != 4.0 {
		t.Fatalf("double return=%v, want 4.0", got)
	}
}

func TestAArch64MultiplyAccumulateAndMulAlias(t *testing.T) {
	for _, test := range []struct {
		name string
		word uint32
		op   string
		want uint64
	}{
		{name: "mul w", word: 0x1b0a7d68, want: 42},
		{name: "madd x", word: 0x9b0a3168, want: 47},                      // x8 = x11*x10 + x12
		{name: "msub x", word: 0x9b0ab168, want: 37},                      // x8 = x11*x10 - x12
		{name: "mneg x", word: 0x9b0afd68, op: "MNEG", want: ^uint64(41)}, // x8 = -(x11*x10)
		{name: "mneg w", word: 0x1b0afd68, op: "MNEG", want: 0xffffffd6},
	} {
		t.Run(test.name, func(t *testing.T) {
			cpu := NewCPU(NewMemory())
			cpu.X[11], cpu.X[10], cpu.X[12] = 6, 7, 5
			op := test.op
			if op == "" {
				op = "MUL"
			}
			handled, err := cpu.exec(test.word, op, 0x1000)
			if err != nil || !handled {
				t.Fatalf("multiply handled=%v error=%v", handled, err)
			}
			if cpu.X[8] != test.want {
				t.Fatalf("x8=%d, want %d", cpu.X[8], test.want)
			}
		})
	}
}

func TestAArch64IntegerDivision(t *testing.T) {
	for _, test := range []struct {
		name string
		word uint32
		op   string
		a, b uint64
		want uint64
	}{
		{name: "udiv x", word: 0x9ac20820, op: "UDIV", a: 100, b: 7, want: 14},
		{name: "sdiv w truncates toward zero", word: 0x1ac20c20, op: "SDIV", a: 0xffffffeb, b: 4, want: 0xfffffffb},
		{name: "udiv by zero", word: 0x9ac20820, op: "UDIV", a: 100, b: 0, want: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			cpu := NewCPU(NewMemory())
			cpu.X[1], cpu.X[2] = test.a, test.b
			handled, err := cpu.exec(test.word, test.op, 0x1000)
			if err != nil || !handled {
				t.Fatalf("division handled=%v error=%v", handled, err)
			}
			if cpu.X[0] != test.want {
				t.Fatalf("division result=%#x, want %#x", cpu.X[0], test.want)
			}
		})
	}
}

func TestAArch64ConditionalSelectAndCSet(t *testing.T) {
	for _, test := range []struct {
		name     string
		compare  uint32
		selectOp uint32
		args     []uint64
		want     uint64
	}{
		{name: "csel_true", compare: 0xeb00001f, selectOp: 0x1a830040, args: []uint64{7, 7, 40, 99}, want: 40},
		{name: "csel_false", compare: 0xeb01001f, selectOp: 0x1a830040, args: []uint64{7, 8, 40, 99}, want: 99},
		{name: "cset_eq", compare: 0xeb00001f, selectOp: 0x1a9f17e0, args: []uint64{7}, want: 1},
		{name: "cset_eq_false", compare: 0xeb01001f, selectOp: 0x1a9f17e0, args: []uint64{7, 8}, want: 0},
		{name: "cset_ne", compare: 0xeb01001f, selectOp: 0x1a9f07e0, args: []uint64{7, 8}, want: 1},
		{name: "cset_ne_false", compare: 0xeb00001f, selectOp: 0x1a9f07e0, args: []uint64{7}, want: 0},
		{name: "csinc", compare: 0xeb01001f, selectOp: 0x1a820420, args: []uint64{7, 8, 40}, want: 41},
		{name: "csinv", compare: 0xeb01001f, selectOp: 0x5a830040, args: []uint64{7, 8, 40, 99}, want: 0xffffff9c},
		{name: "csneg", compare: 0xeb01001f, selectOp: 0x5a830440, args: []uint64{7, 8, 40, 99}, want: 0xffffff9d},
	} {
		t.Run(test.name, func(t *testing.T) {
			memory := NewMemory()
			code := make([]byte, 12)
			binary.LittleEndian.PutUint32(code, test.compare)
			binary.LittleEndian.PutUint32(code[4:], test.selectOp)
			binary.LittleEndian.PutUint32(code[8:], 0xd65f03c0)
			if err := memory.Map(0x1000, code); err != nil {
				t.Fatal(err)
			}
			cpu := NewCPU(memory)
			got, err := cpu.Call(0x1000, 0x2000, 0x4000, test.args, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("conditional select=%d, want %d", got, test.want)
			}
		})
	}
}

func TestAArch64ScalarFloatImmediateExpansion(t *testing.T) {
	for _, tc := range []struct {
		imm  uint32
		want float32
	}{{0x70, 1}, {0xf0, -1}, {0x00, 2}} {
		if got := expandFPImmediate(tc.imm); got != math.Float32bits(tc.want) {
			t.Errorf("S imm %#x -> %#08x, want %#08x", tc.imm, got, math.Float32bits(tc.want))
		}
	}
	for _, tc := range []struct {
		imm  uint32
		want float64
	}{{0x70, 1}, {0xf0, -1}, {0x00, 2}} {
		if got := expandFPImmediate64(tc.imm); got != math.Float64bits(tc.want) {
			t.Errorf("D imm %#x -> %#016x, want %#016x", tc.imm, got, math.Float64bits(tc.want))
		}
	}
}

func TestAArch64AdvSIMDMoveVectorAlias(t *testing.T) {
	cpu := NewCPU(NewMemory())
	cpu.V[0] = Vector{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	for _, test := range []struct {
		name string
		word uint32
		want Vector
	}{
		{name: "16b", word: 0x4ea01c08, want: Vector{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}},
		{name: "8b zeroes upper half", word: 0x0ea01c08, want: Vector{0, 1, 2, 3, 4, 5, 6, 7}},
	} {
		t.Run(test.name, func(t *testing.T) {
			handled, err := cpu.exec(test.word, "MOV", 0x1000)
			if err != nil || !handled {
				t.Fatalf("AdvSIMD MOV handled=%v error=%v", handled, err)
			}
			if cpu.V[8] != test.want {
				t.Fatalf("V8=%v, want %v", cpu.V[8], test.want)
			}
		})
	}
	t.Run("insert x register into upper d lane", func(t *testing.T) {
		cpu.V[0] = Vector{1, 2, 3, 4, 5, 6, 7, 8}
		cpu.X[9] = 0x1122334455667788
		handled, err := cpu.exec(0x4e181d20, "MOV", 0x1000) // mov v0.d[1],x9
		if err != nil || !handled {
			t.Fatalf("vector lane MOV handled=%v error=%v", handled, err)
		}
		if got := binary.LittleEndian.Uint64(cpu.V[0][8:]); got != cpu.X[9] {
			t.Fatalf("V0.D[1]=%#x, want %#x", got, cpu.X[9])
		}
		if cpu.V[0][0] != 1 || cpu.V[0][7] != 8 {
			t.Fatalf("MOV into D[1] changed the lower lane: %v", cpu.V[0])
		}
	})
}

func TestAArch64AdvSIMDDupFromGeneralRegister(t *testing.T) {
	tests := []struct {
		name         string
		word         uint32
		reg          int
		value        uint64
		elementBytes int
		vectorBytes  int
	}{
		{name: "byte lanes", word: 0x4e010c20, reg: 1, value: 0x1122334455667788, elementBytes: 1, vectorBytes: 16},
		{name: "halfword lanes", word: 0x4e020c20, reg: 1, value: 0x1122334455667788, elementBytes: 2, vectorBytes: 16},
		{name: "word lanes", word: 0x4e040c20, reg: 1, value: 0x1122334455667788, elementBytes: 4, vectorBytes: 16},
		{name: "doubleword lanes used by Glide", word: 0x4e080d00, reg: 8, value: 0x1122334455667788, elementBytes: 8, vectorBytes: 16},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cpu := NewCPU(NewMemory())
			cpu.V[0] = Vector{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
			cpu.X[test.reg] = test.value
			handled, err := cpu.exec(test.word, "DUP", 0x1000)
			if err != nil || !handled {
				t.Fatalf("DUP handled=%v error=%v", handled, err)
			}
			wantElement := make([]byte, test.elementBytes)
			for i := range wantElement {
				wantElement[i] = byte(test.value >> (8 * i))
			}
			var want Vector
			for offset := 0; offset < test.vectorBytes; offset += test.elementBytes {
				copy(want[offset:offset+test.elementBytes], wantElement)
			}
			if cpu.V[0] != want {
				t.Fatalf("DUP result=%x, want %x", cpu.V[0], want)
			}
		})
	}
}

func TestAArch64AdvSIMDIntegerMinMax(t *testing.T) {
	tests := []struct {
		name string
		op   string
		word uint32
		want [4]int32
	}{
		{name: "signed max", op: "SMAX", word: 0x4ea06440, want: [4]int32{4, 7, 8, -9}},
		{name: "signed min", op: "SMIN", word: 0x4ea06c40, want: [4]int32{-3, -2, 5, -10}},
		{name: "unsigned max", op: "UMAX", word: 0x6ea06440, want: [4]int32{-3, -2, 8, -9}},
		{name: "unsigned min", op: "UMIN", word: 0x6ea06c40, want: [4]int32{4, 7, 5, -10}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cpu := NewCPU(NewMemory())
			for i, value := range [4]int32{-3, 7, 5, -9} {
				binary.LittleEndian.PutUint32(cpu.V[2][i*4:], uint32(value))
			}
			for i, value := range [4]int32{4, -2, 8, -10} {
				binary.LittleEndian.PutUint32(cpu.V[0][i*4:], uint32(value))
			}
			handled, err := cpu.exec(test.word, test.op, 0x1000)
			if err != nil || !handled {
				t.Fatalf("%s handled=%v error=%v", test.op, handled, err)
			}
			for i, want := range test.want {
				if got := int32(binary.LittleEndian.Uint32(cpu.V[0][i*4:])); got != want {
					t.Errorf("lane %d=%d, want %d", i, got, want)
				}
			}
		})
	}
}

func TestAArch64AdvSIMDIntegerMinMaxReduction(t *testing.T) {
	tests := []struct {
		name string
		op   string
		word uint32
		want int32
	}{
		{name: "signed max", op: "SMAXV", word: 0x4eb0a800, want: 7},
		{name: "signed min", op: "SMINV", word: 0x4eb1a800, want: -9},
		{name: "unsigned max", op: "UMAXV", word: 0x6eb0a800, want: -3},
		{name: "unsigned min", op: "UMINV", word: 0x6eb1a800, want: 5},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cpu := NewCPU(NewMemory())
			for i, value := range [4]int32{-3, 7, 5, -9} {
				binary.LittleEndian.PutUint32(cpu.V[0][i*4:], uint32(value))
			}
			handled, err := cpu.exec(test.word, test.op, 0x1000)
			if err != nil || !handled {
				t.Fatalf("%s handled=%v error=%v", test.op, handled, err)
			}
			if got := int32(binary.LittleEndian.Uint32(cpu.V[0][:4])); got != test.want {
				t.Fatalf("%s result=%d, want %d", test.op, got, test.want)
			}
			for _, b := range cpu.V[0][4:] {
				if b != 0 {
					t.Fatalf("%s did not clear upper scalar lanes: %x", test.op, cpu.V[0])
				}
			}
		})
	}
}

func TestAArch64AdvSIMDMoveImmediate(t *testing.T) {
	tests := []struct {
		name      string
		word      uint32
		laneBytes int
		laneValue uint64
	}{
		{name: "8 halfwords", word: 0x4f008420, laneBytes: 2, laneValue: 1}, // MOVI V0.8H, #1
		{name: "4 words shifted by 16", word: 0x4f004420, laneBytes: 4, laneValue: 0x00010000},
		{name: "16 bytes", word: 0x4f00e420, laneBytes: 1, laneValue: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cpu := NewCPU(NewMemory())
			for i := range cpu.V[0] {
				cpu.V[0][i] = 0xff
			}
			handled, err := cpu.exec(test.word, "MOVI", 0x1000)
			if err != nil || !handled {
				t.Fatalf("MOVI handled=%v error=%v", handled, err)
			}
			var want Vector
			for offset := 0; offset < len(want); offset += test.laneBytes {
				for i := 0; i < test.laneBytes; i++ {
					want[offset+i] = byte(test.laneValue >> (8 * i))
				}
			}
			if cpu.V[0] != want {
				t.Fatalf("MOVI result=%x, want %x", cpu.V[0], want)
			}
		})
	}
}

func TestAArch64NopHint(t *testing.T) {
	cpu := NewCPU(NewMemory())
	handled, err := cpu.exec(0xd503201f, "NOP", 0x1000)
	if err != nil || !handled {
		t.Fatalf("NOP handled=%v error=%v", handled, err)
	}
}

func TestAArch64SignedByteHalfAndWordLoadsExtendCorrectly(t *testing.T) {
	tests := []struct {
		name string
		size uint32
		opc  uint32
		data []byte
		want uint64
	}{
		{"ldrsb_x", 0, 2, []byte{0x80}, 0xffffffffffffff80},
		{"ldrsb_w", 0, 3, []byte{0x80}, 0x00000000ffffff80},
		{"ldrsh_x", 1, 2, []byte{0x01, 0x80}, 0xffffffffffff8001},
		{"ldrsh_w", 1, 3, []byte{0x01, 0x80}, 0x00000000ffff8001},
		{"ldrsw_x", 2, 2, []byte{0x01, 0x00, 0x00, 0x80}, 0xffffffff80000001},
		{"ldrb_w_zero_extend", 0, 1, []byte{0x80}, 0x80},
	}
	for _, tc := range tests {
		for _, mode := range []struct {
			name string
			base uint32
			run  func(*CPU, uint32, func(int) uint64, func(int, uint64, int), func(int, uint64, int), func(int, int, uint64)) error
		}{
			{"unsigned_offset", 0x39000000, (*CPU).execUnsignedMem},
			{"unscaled_offset", 0x38000000, (*CPU).execUnscaledMem},
		} {
			t.Run(tc.name+"/"+mode.name, func(t *testing.T) {
				memory := NewMemory()
				backing := make([]byte, 8)
				copy(backing, tc.data)
				if err := memory.Map(0x3000, backing); err != nil {
					t.Fatal(err)
				}
				cpu := NewCPU(memory)
				cpu.X[1] = 0x3000
				readBase := func(r int) uint64 {
					if r == 31 {
						return cpu.SP
					}
					return cpu.X[r]
				}
				write := func(r int, value uint64, bits int) {
					if r == 31 {
						return
					}
					if bits == 32 {
						value = uint64(uint32(value))
					}
					cpu.X[r] = value
				}
				writeSP := func(r int, value uint64, bits int) {
					if r == 31 {
						cpu.SP = value
					} else {
						write(r, value, bits)
					}
				}
				writeV := func(int, int, uint64) {}
				word := mode.base | tc.size<<30 | tc.opc<<22 | 1<<5
				if err := mode.run(cpu, word, readBase, write, writeSP, writeV); err != nil {
					t.Fatal(err)
				}
				if cpu.X[0] != tc.want {
					t.Fatalf("X0=%#016x, want %#016x", cpu.X[0], tc.want)
				}
			})
		}
	}
}
