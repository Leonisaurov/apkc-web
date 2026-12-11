.text
.p2align 2
.global n7_vectors
.type n7_vectors,%function
// x0: output buffer 18*16, x1/x2: two input vectors.
n7_vectors:
 ldr q1,[x1]
 ldr q3,[x2]
 dup v2.2d,v1.d[1]
 str q2,[x0,#0]
 dup v2.8b,v1.b[15]
 str q2,[x0,#16]
 dup v2.4h,v1.h[7]
 str q2,[x0,#32]
 ext v2.8b,v1.8b,v3.8b,#7
 str q2,[x0,#48]
 zip1 v2.16b,v1.16b,v3.16b
 str q2,[x0,#64]
 zip2 v2.8h,v1.8h,v3.8h
 str q2,[x0,#80]
 uzp1 v2.4s,v1.4s,v3.4s
 str q2,[x0,#96]
 trn2 v2.4h,v1.4h,v3.4h
 str q2,[x0,#112]
 rev64 v2.16b,v1.16b
 str q2,[x0,#128]
 rev32 v2.8h,v1.8h
 str q2,[x0,#144]
 rev16 v2.8b,v1.8b
 str q2,[x0,#160]
 mov v2.16b,v1.16b
 ins v2.h[7],v3.h[3]
 str q2,[x0,#176]
 mov v2.16b,v2.16b
 str q2,[x0,#192]
 movi v2.16b,#0x0f
 bsl v2.16b,v1.16b,v3.16b
 str q2,[x0,#208]
 movi v2.2d,#0xff00ff00ff00ff00
 str q2,[x0,#224]
 movi v2.8h,#0x44,lsl #8
 str q2,[x0,#240]
 mvni v2.4s,#0x55,lsl #24
 str q2,[x0,#256]
 fmov v2.2d,#2.0
 str q2,[x0,#272]
 ret
.size n7_vectors,.-n7_vectors
.section .note.GNU-stack,"",@progbits
