#!/usr/bin/env python3
"""Per-app opt-in presentation observation for the browser diagnostic only."""
from pathlib import Path
import sys
root = Path(sys.argv[1])
def insert(path, anchor, extra):
    p = root / path
    s = p.read_text()
    if s.count(anchor) != 1:
        raise SystemExit(f"unexpected {path} anchor: {anchor!r}")
    p.write_text(s.replace(anchor, anchor+extra))
insert('preview.go', 'type opcionesPreview struct {', '\nframeObserverN156 func(nativearm64.SurfaceState, []byte)')
insert('preview.go', 'prog.androidSystemProfile = perfilSistema', '\nprog.frameObserverN156 = o.frameObserverN156')
insert('previewinterprete.go', 'type programaDalvik struct {', '\nframeObserverN156 func(nativearm64.SurfaceState, []byte)')
insert('previewinterprete.go', 'surface := new(nativearm64.RenderSurface)', '\nif m.prog != nil && m.prog.frameObserverN156 != nil { surface.SetPresentationObserver(m.prog.frameObserverN156) }')
