#!/usr/bin/env python3
"""Build an isolated QEMU oracle from the pinned original APK, never a patched APK."""
import hashlib
import pathlib
import struct
import subprocess
import sys
import zipfile

apk, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2]).resolve()
out.mkdir(parents=True, exist_ok=True)
with apk.open('rb') as f:
    digest = hashlib.file_digest(f, 'sha256').hexdigest()
if digest != '74220e46faec9517e49d4472720577904ed80152d6d757d83bfd66a8ed4801b9':
    raise SystemExit('unexpected original APK identity')
with zipfile.ZipFile(apk) as z:
    b = z.read('lib/arm64-v8a/libgodot_android.so')
# The exact original PT_LOAD ranges: rodata at VAddr==offset, text VAddr=offset+0x4000.
assert len(b) == 69040816 and b[:4] == b'\x7fELF'
assert struct.unpack_from('<H', b, 18)[0] == 183
assert b[0x60093c:0x60093f] == bytes([1, 0, 0])
(out/'quant-ro.bin').write_bytes(b[0x600000:0x602000])
(out/'quant-text.bin').write_bytes(b[0x141e000:0x141f000])
(out/'quant.S').write_text(r'''.section .quant_ro,"a"
.incbin "quant-ro.bin"
.section .quant_text,"ax"
.incbin "quant-text.bin"
.section .text,"ax"
.global _start
_start:
    adr x0, tls
    msr tpidr_el0, x0
    mov x19, #4
1:
    adr x20, output
    mov x8, x20
    mov x9, #64
2:
    stp xzr,xzr,[x8],#16
    subs x9,x9,#1
    b.ne 2b
    mov x0,x20
    add x1,x20,#512
    mov x2,xzr
    mov x3,xzr
    mov x4,x19
    mov x5,xzr
    ldr x16,=0x14226c8
    blr x16
    mov x0,#1
    mov x1,x20
    mov x2,#1024
    mov x8,#64
    svc #0
    cmp x0,#1024
    b.ne 3f
    add x19,x19,#1
    cmp x19,#21
    b.ne 1b
    mov x0,#0
    b 4f
3:  mov x0,#1
4:  mov x8,#93
    svc #0
.ltorg
.section .bss,"aw",@nobits
.balign 16
tls: .skip 4096
output: .skip 1024
''')
(out/'quant.ld').write_text('''ENTRY(_start)
PHDRS { ro PT_LOAD FLAGS(4); code PT_LOAD FLAGS(5); start PT_LOAD FLAGS(5); data PT_LOAD FLAGS(6); }
SECTIONS {
  . = 0x600000; .quant_ro : { *(.quant_ro) } :ro
  . = 0x1422000; .quant_text : { *(.quant_text) } :code
  . = 0x1500000; .text : { *(.text) } :start
  . = 0x1501000; .bss : { *(.bss) } :data
}
''')
subprocess.run(['clang','--target=aarch64-linux-gnu','-fuse-ld=lld','-nostdlib','-static','-Wl,-T,quant.ld','-Wl,-z,max-page-size=4096','-o','quant-oracle','quant.S'], cwd=out, check=True)
if '--build-only' not in sys.argv:
    p = subprocess.run(['qemu-aarch64',str(out/'quant-oracle')],check=True,capture_output=True,timeout=60)
    if len(p.stdout) != 17*1024:
        raise SystemExit(f'QEMU output length mismatch: {len(p.stdout)}')
    (out/'quant-oracle.bin').write_bytes(p.stdout)
    print('QEMU output SHA256',hashlib.sha256(p.stdout).hexdigest())
