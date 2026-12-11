#!/usr/bin/env python3
"""Repack ONLY the synthetic N5 fixture; reproduce old APS2 grouped addends."""
import struct, sys, pathlib
src=pathlib.Path(sys.argv[1]); dst=pathlib.Path(sys.argv[2]); elf=bytearray(src.read_bytes())
assert elf[:6]==b'\x7fELF\x02\x01'
phoff=struct.unpack_from('<Q',elf,32)[0]; es,num=struct.unpack_from('<HH',elf,54)
ph=[struct.unpack_from('<IIQQQQQQ',elf,phoff+i*es) for i in range(num)]
dyn=next(p for p in ph if p[0]==2); tags=dict(struct.iter_unpack('<qQ',elf[dyn[2]:dyn[2]+dyn[5]]))
va,n=tags[0x60000011],tags[0x60000012]; seg=next(p for p in ph if p[0]==1 and p[3]<=va and va+n<=p[3]+p[5]); off=seg[2]+va-seg[3]
old=bytes(elf[off:off+n]); assert old[:4]==b'APS2'; pos=4
def read():
 global pos
 v=0; shift=0
 while True:
  b=old[pos];pos+=1;v|=(b&127)<<shift;shift+=7
  if not b&128:return v-(1<<shift) if b&64 else v
count=read(); start=read(); address=start; addend=0; rows=[]
while len(rows)<count:
 size,flags=read(),read(); delta=read() if flags&2 else None; info=read() if flags&1 else None
 if flags&8 and flags&4:addend+=read()
 elif not flags&8:addend=0
 for _ in range(size):
  address+=delta if delta is not None else read(); rinfo=info if info is not None else read()
  if flags&8 and not flags&4:addend+=read()
  rows.append((address,rinfo,addend))
assert len(rows)==count and not any(old[pos:]); assert all(x[1]==1027 for x in rows)
def emit(v):
 b=bytearray()
 while True:
  c=v&127;v>>=7;done=(v==0 and not c&64) or (v==-1 and c&64);b.append(c if done else c|128)
  if done:return b
out=bytearray(b'APS2');out+=emit(count)+emit(start);last=start;prev=0;i=0;grouped=0
# Old packer combines equal addends and shares one delta for the whole group.
while i<count:
 address,info,addend=rows[i];delta=address-last;j=i+1
 while j<count and rows[j][1:]==(info,addend) and rows[j][0]-rows[j-1][0]==delta:j+=1
 size=j-i;out+=emit(size)+emit(15)+emit(delta)+emit(info)+emit(addend-prev)
 if size>1:grouped+=size
 prev=addend;last=rows[j-1][0];i=j
assert grouped>=2 and len(out)<=len(old),(grouped,len(out),len(old))
elf[off:off+n]=out+bytes(n-len(out));dst.write_bytes(elf)
print(f'legacy APS2 fixture: {count} RELATIVE entries, {grouped} grouped entries, stream {len(out)} of {n} bytes, padded with zeros')
