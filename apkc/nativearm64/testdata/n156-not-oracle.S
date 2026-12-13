.text
.global _start
_start:
 adr x20,src
 adr x21,output
 ldr q1,[x20]
 not v0.8b,v1.8b
 str q0,[x21],#16
 not v0.16b,v1.16b
 str q0,[x21],#16
 ldr q4,[x20]
 not v4.8b,v4.8b
 str q4,[x21],#16
 ldr q4,[x20]
 .inst 0x6e205884
 str q4,[x21],#16
 mov x0,#1
 adr x1,output
 mov x2,#64
 mov x8,#64
 svc #0
 mov x0,#0
 mov x8,#93
 svc #0
.data
.balign 16
src: .byte 0,255,1,128,127,85,170,16,240,3,12,15,51,204,254,129
output: .space 64
