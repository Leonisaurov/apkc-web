#!/usr/bin/env python3
"""Check rebuilt historical APKC SDKs without modifying Studio's catalogue."""
import argparse
import hashlib
from pathlib import Path
from zipfile import ZipFile

EXPECTED = {
  27: (2539054, "1e35fd411b9c4fee48e1da540b15e778ae496353988e1ad9d9f38b3f9145c01d"),
  28: (2628617, "27fdb37bd664ed49be8227fb532045f1f3465fd97649eb703a6bae4eb9d41c31"),
  29: (2751414, "c8eb5aec0269fb0d7becf6afc8c3c41c40ce6b250275857ed3beea2c8624c943"),
  30: (2901002, "c8c2ffe34b199956ebc0b3503ad881e11f3c9f4719bf7b5f4d4bccbe8e8dcbf4"),
  31: (3192793, "7c920716e6e1531e4eba88d84d0fe7abf94e471662117c2e8387e9d9ed6c2722"),
  32: (3196852, "1a9c2ab598b88ae168dd453a55d34ca4db026c5bdba032cd5b78ee0d253d5934"),
  33: (3338420, "4ec4068e5018acc9dd56530c34054422f2da68f70bdd9f594028f0946a83c5f0"),
}
p = argparse.ArgumentParser(description=__doc__)
p.add_argument("jar", nargs="+", help="API=/ruta/android-stub-API.jar")
a = p.parse_args()
seen = set()
for entry in a.jar:
    api, file = entry.split("=", 1)
    api = int(api)
    assert api in EXPECTED and api not in seen, api
    seen.add(api)
    data = Path(file).read_bytes()
    expected = EXPECTED[api]
    assert (len(data), hashlib.sha256(data).hexdigest()) == expected, (api, file)
    with ZipFile(file) as jar:
        assert len(jar.namelist()) == len(set(jar.namelist()))
    print(f"API {api}: huella histórica idéntica, {expected[0]} bytes")
