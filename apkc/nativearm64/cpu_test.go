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
