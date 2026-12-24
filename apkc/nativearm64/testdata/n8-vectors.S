.text
.p2align 2
.global n8_vectors
.type n8_vectors,%function
n8_vectors:
 ldr q1,[x1]
 ldr q3,[x2]
 mov v25.16b,v1.16b
 bic v25.4s,#0x80,lsl #24
 str q25,[x0,#0]
 mov v2.16b,v1.16b
 orr v2.2s,#0x12,lsl #8
 str q2,[x0,#16]
 mov v2.16b,v1.16b
 bic v2.8h,#0xf0,lsl #8
 str q2,[x0,#32]
 mov v2.16b,v3.16b
 orr v2.4h,#0x55
 str q2,[x0,#48]
 sub v2.4s,v1.4s,v3.4s
 str q2,[x0,#64]
 mul v2.8h,v1.8h,v3.8h
 str q2,[x0,#80]
 mov v2.16b,v1.16b
 mla v2.4s,v1.4s,v3.4s
 str q2,[x0,#96]
 mov v2.16b,v1.16b
 mls v2.4s,v1.4s,v3.4s
 str q2,[x0,#112]
 cmgt v2.4s,v1.4s,v3.4s
 str q2,[x0,#128]
 cmhi v2.4s,v3.4s,v1.4s
 str q2,[x0,#144]
 cmge v2.4s,v1.4s,v1.4s
 str q2,[x0,#160]
 cmhs v2.4s,v1.4s,v3.4s
 str q2,[x0,#176]
 adr x9,.Lfp32a
 ldr q1,[x9]
 adr x9,.Lfp32b
 ldr q3,[x9]
 fmul v2.4s,v1.4s,v3.s[3]
 str q2,[x0,#192]
 fmul v2.2s,v1.2s,v3.s[2]
 str q2,[x0,#208]
 fcvtzu v2.4s,v1.4s
 str q2,[x0,#224]
 fcvtzs v2.4s,v1.4s
 str q2,[x0,#240]
 fcvtpu v2.4s,v1.4s
 str q2,[x0,#256]
 fcvtms v2.4s,v1.4s
 str q2,[x0,#272]
 fcvtnu v2.4s,v1.4s
 str q2,[x0,#288]
 fcvtas v2.4s,v1.4s
 str q2,[x0,#304]
 fcvtzs v2.4s,v1.4s
 scvtf v2.4s,v2.4s
 str q2,[x0,#320]
 fcvtzu v2.4s,v1.4s
 ucvtf v2.4s,v2.4s
 str q2,[x0,#336]
 cmlt v2.4s,v1.4s,#0
 str q2,[x0,#352]
 cmle v2.4s,v1.4s,#0
 str q2,[x0,#368]
 cmge v2.4s,v1.4s,#0
 str q2,[x0,#384]
 cmgt v2.4s,v1.4s,#0
 str q2,[x0,#400]
 mov w8,#24
 scvtf s2,w8,#4
 str q2,[x0,#416]
 fcvtzs w8,s2,#4
 movi v2.16b,#0
 ins v2.s[0],w8
 str q2,[x0,#432]
 adr x9,.Lfp64a
 ldr q1,[x9]
 adr x9,.Lfp64b
 ldr q3,[x9]
 fmul v2.2d,v1.2d,v3.d[1]
 str q2,[x0,#448]
 fcvtzu v2.2d,v1.2d
 str q2,[x0,#464]
 fcvtzs v2.2d,v1.2d
 str q2,[x0,#480]
 ucvtf v2.2d,v2.2d
 str q2,[x0,#496]
 ret
.size n8_vectors,.-n8_vectors
.section .rodata
.p2align 4
.Lfp32a: .float -2.5,0.0,1.5,3.75
.Lfp32b: .float 2.0,4.0,-1.0,-2.0
.Lfp64a: .double 4.5,9.75
.Lfp64b: .double 0.5,2.0
.section .note.GNU-stack,"",@progbits
