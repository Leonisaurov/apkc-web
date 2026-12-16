.text
.global _start
_start:
 adr x0,out
 adr x1,a
 adr x2,b
 bl n8_vectors
 mov x0,#1
 adr x1,out
 mov x2,#512
 mov x8,#64
 svc #0
 mov x0,#0
 mov x8,#93
 svc #0
.section .rodata
.p2align 4
a: .byte 128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143
b: .byte 16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31
.bss
.p2align 4
out: .skip 512
