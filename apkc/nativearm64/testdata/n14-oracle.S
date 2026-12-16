.text
.global _start
_start:
    adr x20, source
    adr x21, dest
    adr x22, output
    ldr q6, [x21]
    ldr q24, [x20]
    neg v6.4s,v24.4s
    str q6, [x22], #16
    ldr q0, [x21]
    ldr q1, [x20]
    neg v0.8b,v1.8b
    str q0, [x22], #16
    ldr q0, [x21]
    ldr q1, [x20]
    abs v0.8b,v1.8b
    str q0, [x22], #16
    ldr q12, [x21]
    ldr q13, [x20]
    neg d12,d13
    str q12, [x22], #16
    ldr q5, [x21]
    ldr q4, [x20]
    sli v5.4s,v4.4s,#1
    str q5, [x22], #16
    ldr q0, [x21]
    ldr q1, [x20]
    sli v0.8b,v1.8b,#0
    str q0, [x22], #16
    ldr q10, [x21]
    ldr q11, [x20]
    sli v10.2d,v11.2d,#63
    str q10, [x22], #16
    ldr q0, [x21]
    ldr q1, [x20]
    sri v0.8b,v1.8b,#8
    str q0, [x22], #16
    ldr q10, [x21]
    ldr q11, [x20]
    sri v10.2d,v11.2d,#64
    str q10, [x22], #16
    ldr q12, [x21]
    ldr q13, [x20]
    sri d12,d13,#1
    str q12, [x22], #16
    ldr q5, [x21]
    ldr q5, [x20]
    sli v5.4s,v5.4s,#1
    str q5, [x22], #16
    mov x0,#1
    adr x1,output
    mov x2,#176
    mov x8,#64
    svc #0
    mov x0,#0
    mov x8,#93
    svc #0
.data
.balign 16
source: .byte 1,128,129,255,0,0,0,128,255,127,128,1,35,69,103,137
dest: .byte 170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185
output: .space 176
