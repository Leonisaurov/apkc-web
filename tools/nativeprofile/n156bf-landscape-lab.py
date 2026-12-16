#!/usr/bin/env python3
"""Select a fixed 640x360 mdpi *laboratory* display for the landscape APK.

The D20 companion source is a disposable CI copy. This does not implement
Android's orientation lifecycle, nor does it change the default profile or
any external repository. The original APK's GodotApp requests landscape (0).
"""
from pathlib import Path
import sys


def replace_exact(text, old, new):
    if text.count(old) != 1:
        raise SystemExit(f'unexpected D20 source anchor: {old!r}')
    return text.replace(old, new)


def landscape(root):
    view, interpreter = root/'preview.go', root/'previewinterprete.go'
    a, b = view.read_text(), interpreter.read_text()
    a = replace_exact(a, 'dpPantallaAncho   = 360', 'dpPantallaAncho   = 640')
    a = replace_exact(a, 'dpPantallaAlto    = 640', 'dpPantallaAlto    = 360')
    a = replace_exact(a, '"base-mdpi-360x640"', '"diagnostic-mdpi-landscape-640x360"')
    b = replace_exact(b, '"Landroid/util/DisplayMetrics;.widthPixels": int32(360)',
                      '"Landroid/util/DisplayMetrics;.widthPixels": int32(640)')
    b = replace_exact(b, '"Landroid/util/DisplayMetrics;.heightPixels": int32(640)',
                      '"Landroid/util/DisplayMetrics;.heightPixels": int32(360)')
    # Validate all anchors before writing either file.
    view.write_text(a)
    interpreter.write_text(b)


if __name__ == '__main__':
    landscape(Path(sys.argv[1]))
