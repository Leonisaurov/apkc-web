.text
mov w8,#7
mov w15,wzr
mov w17,wzr
mov w13,#65535
1:
lsr w0,w17,#6
add w17,w17,#42
sub w0,w0,w8
mul w0,w0,w0
cmp w0,w13,uxth
csel w13,w0,w13,lo
add w15,w15,#1
cmp w15,#128
b.ne 1b
mov w0,w13
ret
