"""Bounded, provenance-preserving capture retention for the original APK lab."""
import base64
import json
import pathlib
import re
import struct


class FrameHistory:
    """Preserve the first eight distinct images and the latest 24 distinct images.

    Input is emitted synchronously by the actual guest presentation observer.
    Sequence numbers and raw RGBA hashes come from that observer, never from a
    synthetic screenshot. The PNG is the Canvas encoding of those same pixels.
    """
    FIRST = 8
    TAIL = 24

    def __init__(self, out):
        self.out = pathlib.Path(out)
        self.frames = []

    def save(self, frame):
        png = frame['png']
        if not png.startswith('data:image/png;base64,'):
            raise ValueError('invalid frame data URL')
        raw = base64.b64decode(png.split(',', 1)[1], validate=True)
        if raw[:8] != b'\x89PNG\r\n\x1a\n' or raw[12:16] != b'IHDR':
            raise ValueError('invalid frame PNG')
        w, h = frame['width'], frame['height']
        if (not isinstance(w, int) or not isinstance(h, int) or not 0 < w <= 4096
                or not 0 < h <= 4096 or struct.unpack('>II', raw[16:24]) != (w, h)):
            raise ValueError('frame dimensions differ from observer')
        if not re.fullmatch(r'[0-9a-f]{64}', frame['sha256']):
            raise ValueError('invalid framebuffer hash')
        sequence = frame['sequence']
        if not isinstance(sequence, int) or sequence <= 0:
            raise ValueError('invalid presentation sequence')
        # The completed JS report may replay retained frames after the console
        # has already persisted them. Do not replace newer evidence with replay.
        if any(f['sha256'] == frame['sha256'] or f['sequence'] == sequence for f in self.frames):
            return False
        if self.frames and sequence <= self.frames[-1]['sequence']:
            return False
        name = f'guest-frame-{sequence:06d}.png'
        (self.out / name).write_bytes(raw)
        self.frames.append({k: frame[k] for k in ('width', 'height', 'sequence', 'sha256')} | {'path': name})
        old = None
        if len(self.frames) > self.FIRST + self.TAIL:
            old = self.frames.pop(self.FIRST)
        # Atomic metadata replacement: a partially written JSON should not
        # invalidate the previous captured evidence on interruption.
        tmp = self.out / 'frames.json.tmp'
        tmp.write_text(json.dumps(self.frames, indent=2) + '\n')
        tmp.replace(self.out / 'frames.json')
        if old is not None:
            (self.out / old['path']).unlink()
        return True
