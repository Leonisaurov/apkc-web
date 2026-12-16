#!/usr/bin/env python3
"""Independent host zstd reference for all RSCC resources in the pinned original APK."""
import hashlib
import pathlib
import struct
import subprocess
import sys
import zipfile
apk, target = map(pathlib.Path, sys.argv[1:])
assert hashlib.sha256(apk.read_bytes()).hexdigest() == '74220e46faec9517e49d4472720577904ed80152d6d757d83bfd66a8ed4801b9'
result = bytearray()
with zipfile.ZipFile(apk) as z:
    names = []
    for info in z.infolist():
        if info.filename.startswith('assets/') and info.file_size >= 16:
            with z.open(info) as f:
                if f.read(4) == b'RSCC':
                    names.append(info.filename)
    assert len(names) == 18
    blocks = 0
    for name in sorted(names):
        data = z.read(name)
        assert data[:4] == data[-4:] == b'RSCC'
        mode, bs, total = struct.unpack_from('<III', data, 4)
        assert (mode, bs) == (2, 4096)
        n = total // bs + 1
        off = 16 + 4*n
        buf = bytearray()
        for i in range(n):
            size, = struct.unpack_from('<I', data, 16+4*i)
            assert 0 < size <= len(data)-4-off
            raw = subprocess.check_output(['zstd', '-d', '-q', '-c'], input=data[off:off+size])
            assert len(raw) == min(bs, total-i*bs)
            buf.extend(raw)
            off += size
        assert off == len(data)-4 and len(buf) == total
        print(name, n, total, hashlib.sha256(buf).hexdigest())
        result.extend(buf)
        blocks += n
assert len(result) == 2950529 and blocks == 730
print(blocks, 'blocks', len(result), hashlib.sha256(result).hexdigest())
target.write_bytes(result)
