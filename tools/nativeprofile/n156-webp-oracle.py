#!/usr/bin/env python3
"""Independent libwebp/Pillow oracle for every direct texture of MainMenu.scn.
Only metadata/hashes are written; original image bytes are not redistributed.
"""
import hashlib
import io
import json
import pathlib
import re
import struct
import sys
import zipfile
from PIL import Image, __version__ as pillow_version

apk, target = map(pathlib.Path, sys.argv[1:])
assert hashlib.sha256(apk.read_bytes()).hexdigest() == '74220e46faec9517e49d4472720577904ed80152d6d757d83bfd66a8ed4801b9'
with zipfile.ZipFile(apk) as z:
    scene = 'assets/.godot/exported/133200997/export-5d46f2c25b5b7595677274e5845c73b8-MainMenu.scn'
    paths = sorted(set(re.findall(rb'res://[^\x00\r\n]+?\.(?:png|jpg)', z.read(scene))))
    assert len(paths) == 16, 'unexpected direct texture inventory'
    assets = []
    for path in paths:
        source = path.decode('utf-8')
        remap = z.read('assets/' + source[6:] + '.import').decode('utf-8')
        name = 'assets/' + re.search(r'^path="res://([^"]+)"$', remap, re.M)[1]
        assert name.startswith('assets/.godot/imported/') and name.endswith('.ctex')
        data = z.read(name)
        assert data[:4] == b'GST2' and data[56:60] == b'RIFF' and data[64:72] == b'WEBPVP8L'
        riff = data[56:56 + struct.unpack_from('<I', data, 60)[0] + 8]
        assert len(riff) == len(data)-56
        image = Image.open(io.BytesIO(riff)).convert('RGBA')
        assert 0 < image.width*image.height <= 2_000_000
        assets.append(dict(source=source, name=name, width=image.width, height=image.height,
                           encoded_sha256=hashlib.sha256(riff).hexdigest(), rgba_sha256=hashlib.sha256(image.tobytes()).hexdigest()))
        print(source, image.size, assets[-1]['rgba_sha256'])
    assert len({x['name'] for x in assets}) == len(assets)
    target.write_text(json.dumps(dict(apk_sha256=hashlib.sha256(apk.read_bytes()).hexdigest(), scene=scene, pillow_version=pillow_version, assets=assets), indent=2)+'\n')
    print(len(assets), 'textures;', sum(x['width']*x['height']*4 for x in assets), 'RGBA bytes')
