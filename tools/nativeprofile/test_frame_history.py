"""Pure capture retention tests: synthetic PNGs are fixtures, never game evidence."""
import base64
import hashlib
import json
import pathlib
import struct
import tempfile
import unittest
import zlib
from frame_history import FrameHistory


def frame(seq):
    rgba = struct.pack('>I', seq)
    def chunk(kind, data):
        return struct.pack('>I', len(data)) + kind + data + struct.pack('>I', zlib.crc32(kind+data))
    png = (b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', struct.pack('>IIBBBBB', 1, 1, 8, 6, 0, 0, 0))
           + chunk(b'IDAT', zlib.compress(b'\0'+rgba)) + chunk(b'IEND', b''))
    return {'width': 1, 'height': 1, 'sequence': seq, 'sha256': hashlib.sha256(rgba).hexdigest(),
            'png': 'data:image/png;base64,'+base64.b64encode(png).decode()}


class FrameHistoryTest(unittest.TestCase):
    def test_prefix_and_latest(self):
        with tempfile.TemporaryDirectory() as d:
            p = pathlib.Path(d)
            history = FrameHistory(p)
            for i in range(1, 101):
                self.assertTrue(history.save(frame(i)))
            expected = list(range(1, 9)) + list(range(77, 101))
            self.assertEqual([f['sequence'] for f in history.frames], expected)
            self.assertEqual(len(list(p.glob('*.png'))), 32)
            self.assertEqual(json.loads((p/'frames.json').read_text()), history.frames)
            self.assertFalse(history.save(frame(2)))
            self.assertFalse(history.save(frame(40)))
            self.assertEqual([f['sequence'] for f in history.frames], expected)
            self.assertTrue(history.save(frame(101)))
            self.assertEqual(history.frames[-1]['sequence'], 101)
            self.assertEqual(len(list(p.glob('*.png'))), 32)

    def test_invalid_inputs_and_repeated_hash(self):
        with tempfile.TemporaryDirectory() as d:
            history = FrameHistory(d)
            self.assertTrue(history.save(frame(1)))
            self.assertFalse(history.save(frame(1) | {'sequence': 2}))
            for bad in ({'width': 2}, {'sha256': 'bad'}, {'sequence': 0}, {'png': 'not-png'}):
                with self.assertRaises(ValueError):
                    history.save(frame(3) | bad)
            self.assertEqual(len(history.frames), 1)


if __name__ == '__main__':
    unittest.main()
