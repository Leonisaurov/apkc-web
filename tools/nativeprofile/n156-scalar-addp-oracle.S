.text
.global _start
_start:
 adr x19, inputs
 adr x20, outputs
 ldr q0, [x19], #16
 addp d0, v0.2d
 str q0, [x20], #16
 ldr q0, [x19], #16
 movi v1.16b, #255
 addp d1, v0.2d
 str q1, [x20], #16
 ldr q31, [x19], #16
 addp d31, v31.2d
 str q31, [x20], #16
 ldr q31, [x19], #16
 movi v0.16b, #255
 addp d0, v31.2d
 str q0, [x20], #16
 ldr q9, [x19], #16
 movi v17.16b, #255
 addp d17, v9.2d
 str q17, [x20], #16
 ldr q17, [x19], #16
 movi v9.16b, #255
 addp d9, v17.2d
 str q9, [x20], #16
 mov x0, #1
 adr x1, outputs
 mov x2, #96
 mov x8, #64
 svc #0
 mov x0, #0
 mov x8, #93
 svc #0
.section .rodata
.balign 16
inputs:
 .quad 3, 7
 .quad 0xffffffffffffffff, 1
 .quad 0x8000000000000000, 0x8000000000000000
 .quad 0x7fffffffffffffff, 1
 .quad 0xfedcba9876543210, 0x0123456789abcdef
 .quad 0, 0
.bss
.balign 16
outputs: .skip 96
