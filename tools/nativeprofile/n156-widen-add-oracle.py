#!/usr/bin/env python3
"""Emit independent AArch64 assembly mnemonics for the widening add/sub corpus."""
import itertools
patterns = (
    (255,255,255,255,255,255,255,127,0,0,0,128,255,255,255,255),
    (128,127,255,0,1,128,0,128,127,128,0,255,0,0,0,128),
    (1,255,128,127,255,255,255,255,255,0,128,1,255,255,255,127),
)
regs = ((0,1,2),(0,0,1),(0,1,0),(0,0,0),(2,1,1))
print('.text\n.global _start\n_start:\n adr x19, inputs\n adr x20, outputs')
for form,u,q,size,(rd,rn,rm) in itertools.product(range(4),range(2),range(2),range(3),regs):
    width = 1 << size
    narrow = f'{(16 if q else 8)//width}{"bhs"[size]}'
    wide = f'{8//width}{"hsd"[size]}'
    name = ('u' if u else 's') + ('sub' if form&2 else 'add') + ('w' if form&1 else 'l') + ('2' if q else '')
    print(' ldp q0,q1,[x19]\n ldr q2,[x19,#32]')
    print(f' {name} v{rd}.{wide},v{rn}.{wide if form&1 else narrow},v{rm}.{narrow}')
    print(f' str q{rd},[x20],#16')
print(' mov x0,#1\n adr x1,outputs\n mov x2,#3840\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.section .rodata\n.balign 16\ninputs:')
for p in patterns:
    print(' .byte '+','.join(map(str,p)))
print('.bss\n.balign 16\noutputs: .skip 3840')
