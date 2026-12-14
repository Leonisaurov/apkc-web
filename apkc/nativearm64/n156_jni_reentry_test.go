package nativearm64

import (
	"encoding/binary"
	"strings"
	"testing"
)

// Real AArch64 caller with a saved LR, callee-saved x19 and stack local.
// It invokes a Java callback through the JNI import; Java reenters native code
// with ten arguments (two on the stack). Both execute on the same guest CPU.
func TestN156JNIReentry(t *testing.T) {
	for _, mode := range []string{"public", "private", "double"} {
		t.Run(mode, func(t *testing.T) {
			g, err := NewGuest(26)
			if err != nil {
				t.Fatal(err)
			}
			const outer = uint64(0x4000000)
			const inner = outer + 0x100
			const middle = outer + 0x200
			mapWords := func(addr uint64, words ...uint32) {
				t.Helper()
				code := make([]byte, len(words)*4)
				for i, w := range words {
					binary.LittleEndian.PutUint32(code[i*4:], w)
				}
				if e := g.memory.Map(addr, code); e != nil {
					t.Fatal(e)
				}
			}
			// stp x19,x30,[sp,#-16]!; mov x19,#42; str x19,[sp,#-16]!;
			// blr x4; ldr x1,[sp],#16; add x0,x0,x1; add x0,x0,x19;
			// ldp x19,x30,[sp],#16; ret
			words := []uint32{0xa9bf7bf3, 0xd2800553, 0xf81f0ff3, 0xd63f0080, 0xf84107e1, 0x8b010000, 0x8b130000, 0xa8c17bf3, 0xd65f03c0}
			mapWords(outer, words...)
			mapWords(middle, words...)
			// ldr x0,[sp]; ldr x1,[sp,#8]; add x0,x0,x1; ret
			mapWords(inner, 0xf94003e0, 0xf94007e1, 0x8b010000, 0xd65f03c0)
			class := g.EnsureClassRef("fixture/Reentry")
			method, err := g.methodID("fixture/Reentry", "callback", "()I", true)
			if err != nil {
				t.Fatal(err)
			}
			args := []uint64{g.JNIEnvHandle(), class, method, 0, g.stub("JNIEnv.CallStaticIntMethodA")}
			innerArgs := []uint64{1, 2, 3, 4, 5, 6, 7, 8, 100, 23}
			calls := 0
			g.SetStaticMethodInvoker(func(owner, name, sig string, values []any) (any, error) {
				if owner != "fixture/Reentry" || name != "callback" || sig != "()I" || len(values) != 0 {
					t.Fatalf("callback %q %q %q %v", owner, name, sig, values)
				}
				calls++
				c := g.cpu
				before := cpuSnapshot(c)
				var v uint64
				var e error
				var childSteps uint64 = 4
				if mode == "double" && calls == 1 {
					v, _, e = g.CallWithFP(middle, args, nil)
					childSteps = 13
				} else if mode == "private" {
					v, e = g.Call(inner, innerArgs, nil)
				} else {
					v, _, e = g.CallWithFP(inner, innerArgs, nil)
				}
				if e != nil {
					return nil, e
				}
				if c.X != before.x || c.V != before.v || c.PC != before.pc || c.SP != before.sp || c.MaxSteps != before.maxSteps || c.N != before.n || c.Z != before.z || c.C != before.c || c.VFlag != before.vFlag || c.Steps != before.steps+childSteps {
					t.Fatalf("caller frame corrupted: pc=%#x/%#x sp=%#x/%#x steps=%d/%d", c.PC, before.pc, c.SP, before.sp, c.Steps, before.steps+childSteps)
				}
				return int32(v), nil
			})
			v, _, e := g.CallWithFP(outer, args, nil)
			want, steps := uint64(207), uint64(13)
			if mode == "double" {
				want, steps = 291, 22
			}
			if e != nil || v != want || g.cpu.Steps != steps || g.callDepth != 0 {
				t.Fatalf("v=%d want=%d steps=%d want=%d depth=%d err=%v", v, want, g.cpu.Steps, steps, g.callDepth, e)
			}
		})
	}
}

func TestN156JNIReentryBudgetAndFailure(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	const outer = uint64(0x4000000)
	const inner = outer + 0x100
	const callback = outer + 0x200
	// save LR; blr x0; restore LR; ret. Inner spins on itself.
	code := make([]byte, 16)
	for i, w := range []uint32{0xa9bf7bfd, 0xd63f0000, 0xa8c17bfd, 0xd65f03c0} {
		binary.LittleEndian.PutUint32(code[i*4:], w)
	}
	if e = g.memory.Map(outer, code); e != nil {
		t.Fatal(e)
	}
	if e = g.memory.Map(inner, []byte{0, 0, 0, 0x14}); e != nil {
		t.Fatal(e)
	}
	g.cpu.MaxSteps = 12
	g.cpu.Imports[callback] = func(c *CPU) error {
		before := cpuSnapshot(c)
		_, _, e := g.CallWithFP(inner, nil, nil)
		if e == nil || !strings.Contains(e.Error(), "instruction limit 10") {
			t.Fatalf("nested budget %v", e)
		}
		if c.PC != before.pc || c.SP != before.sp || c.X != before.x || c.Steps != 12 || c.MaxSteps != 12 {
			t.Fatalf("failure frame not restored, steps=%d", c.Steps)
		}
		return e
	}
	_, _, e = g.CallWithFP(outer, []uint64{callback}, nil)
	if e == nil || !strings.Contains(e.Error(), "instruction limit 10") || g.callDepth != 0 || g.cpu.MaxSteps != 12 {
		t.Fatalf("outer failure %v depth=%d limit=%d", e, g.callDepth, g.cpu.MaxSteps)
	}
}

func TestN156JNIReentryPreflight(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	const outer = uint64(0x4000000)
	const callback = outer + 0x100
	code := make([]byte, 16)
	for i, w := range []uint32{0xa9bf7bfd, 0xd63f0000, 0xa8c17bfd, 0xd65f03c0} {
		binary.LittleEndian.PutUint32(code[i*4:], w)
	}
	if e = g.memory.Map(outer, code); e != nil {
		t.Fatal(e)
	}
	g.cpu.Imports[callback] = func(c *CPU) error {
		before := cpuSnapshot(c)
		_, _, e := g.CallWithFP(outer, nil, []ScalarFloatArgument{{width: 3}})
		if e == nil || !strings.Contains(e.Error(), "invalid scalar FP argument width") || cpuSnapshot(c) != before {
			t.Fatalf("invalid child changed caller: %v", e)
		}
		c.X[0] = 42
		return nil
	}
	v, _, e := g.CallWithFP(outer, []uint64{callback}, nil)
	if e != nil || v != 42 || g.cpu.Steps != 4 || g.callDepth != 0 {
		t.Fatalf("preflight result %d steps=%d depth=%d: %v", v, g.cpu.Steps, g.callDepth, e)
	}
	g.cpu.Imports[callback] = func(c *CPU) error {
		_, _, e := g.CallWithFP(outer, []uint64{callback}, nil)
		return e
	}
	_, _, e = g.CallWithFP(outer, []uint64{callback}, nil)
	if e == nil || !strings.Contains(e.Error(), "guest native call depth limit 32") || g.callDepth != 0 || g.cpu.Steps != 64 {
		t.Fatalf("depth result steps=%d depth=%d: %v", g.cpu.Steps, g.callDepth, e)
	}
}
