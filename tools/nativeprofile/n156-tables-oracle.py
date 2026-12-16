#!/usr/bin/env python3
"""Independent QEMU execution of pinned original Godot table routines and weight block.
The weight excerpt ends at an explicit harness branch, outside the tested bytes.
This is not a modified APK and is not used for guest execution in APKC.
"""
import hashlib,pathlib,subprocess,sys,zipfile
apk,out=pathlib.Path(sys.argv[1]),pathlib.Path(sys.argv[2]).resolve()
out.mkdir(parents=True,exist_ok=True)
with apk.open('rb') as f:
    assert hashlib.file_digest(f,'sha256').hexdigest()=='74220e46faec9517e49d4472720577904ed80152d6d757d83bfd66a8ed4801b9'
with zipfile.ZipFile(apk) as z:b=z.read('lib/arm64-v8a/libgodot_android.so')
assert len(b)==69040816 and b[:4]==b'\x7fELF' and b[18:20]==b'\xb7\x00'
(out/'ro.bin').write_bytes(b[0x3cc000:0x3d4000])
(out/'partition.bin').write_bytes(b[0x141f000:0x1420000])
(out/'weight.bin').write_bytes(b[0x1424de4:0x1424ea4])
(out/'tables.S').write_text(r'''.section .table_ro,"a"
.incbin "ro.bin"
.section .table_text,"ax"
.incbin "partition.bin"
.section .weight_text,"ax"
.incbin "weight.bin"
b weight_done
.section .text,"ax"
.global _start
_start:
 ldr x16,=0x14233a8
 blr x16
 ldr x16,=0x14237ac
 blr x16
 mov x0,#1
 ldr x1,=0x41e50b0
 ldr x2,=45056
 mov x8,#64
 svc #0
 ldr x9,=45056
 cmp x0,x9
 b.ne failed
 ldr x8,=0x2200000
 ldr x16,=0x1428de4
 br x16
weight_done:
 ldr x9,=0x2200000
 ldrb w10,[x9]
 cmp w10,#1
 b.ne failed
 mov x0,#1
 add x1,x9,#0xcd0
 mov x2,#512
 mov x8,#64
 svc #0
 cmp x0,#512
 b.ne failed
 mov x0,#0
 b exit
failed: mov x0,#1
exit: mov x8,#93
 svc #0
.ltorg
.section .weight_data,"aw",@nobits
.skip 4096
.section .table_data,"aw",@nobits
.skip 0xc000
''')
(out/'tables.ld').write_text('''ENTRY(_start)
PHDRS { ro PT_LOAD FLAGS(4); code PT_LOAD FLAGS(5); weight PT_LOAD FLAGS(5); start PT_LOAD FLAGS(5); wd PT_LOAD FLAGS(6); td PT_LOAD FLAGS(6); }
SECTIONS {
 . = 0x3cc000; .table_ro : { *(.table_ro) } :ro
 . = 0x1423000; .table_text : { *(.table_text) } :code
 . = 0x1428de4; .weight_text : { *(.weight_text) } :weight
 . = 0x1500000; .text : { *(.text) } :start
 . = 0x2200000; .weight_data : { *(.weight_data) } :wd
 . = 0x41e5000; .table_data : { *(.table_data) } :td
}
''')
subprocess.run(['clang','--target=aarch64-linux-gnu','-fuse-ld=lld','-nostdlib','-static','-Wl,-T,tables.ld','-Wl,-z,max-page-size=4096','-o','tables-oracle','tables.S'],cwd=out,check=True)
if '--build-only' not in sys.argv:
    p=subprocess.run(['qemu-aarch64',str(out/'tables-oracle')],check=True,capture_output=True,timeout=60)
    assert len(p.stdout)==45568, len(p.stdout)
    for name,data in [('partition-oracle.bin',p.stdout[:45056]),('weight-oracle.bin',p.stdout[45056:])]:
        (out/name).write_bytes(data)
        print(name,len(data),hashlib.sha256(data).hexdigest())
