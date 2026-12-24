.text
.global _start
_start:
 adr x0,out
 adr x1,a
 adr x2,b
 bl n7_vectors
 mov x0,#1
 adr x1,out
 mov x2,#432
 mov x8,#64
 svc #0
 mov x0,#0
 mov x8,#93
 svc #0
.section .rodata
.p2align 4
a: .byte 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15
b: .byte 16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31
.bss
.p2align 4
out: .skip 432
