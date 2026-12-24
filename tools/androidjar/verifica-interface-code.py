#!/usr/bin/env python3
"""Check that interface stubs only correct abstract flags and add inert Code."""
import argparse
import io
import struct
from zipfile import ZipFile


def parse_class(data):
    f = io.BytesIO(data)

    def read(n):
        b = f.read(n)
        assert len(b) == n
        return b

    def u1(): return read(1)[0]
    def u2(): return struct.unpack(">H", read(2))[0]
    def u4(): return struct.unpack(">I", read(4))[0]
    assert u4() == 0xCAFEBABE
    version = (u2(), u2())
    cp = [None] * u2()
    i = 1
    while i < len(cp):
        tag = u1()
        if tag == 1:
            cp[i] = (tag, read(u2()))
        elif tag in (3, 4, 5, 6):
            cp[i] = (tag, read(8 if tag in (5, 6) else 4))
        elif tag in (7, 8, 16, 19, 20):
            cp[i] = (tag, u2())
        elif tag in (9, 10, 11, 12, 17, 18):
            cp[i] = (tag, u2(), u2())
        elif tag == 15:
            cp[i] = (tag, u1(), u2())
        else:
            raise AssertionError(f"unexpected constant tag {tag}")
        i += 2 if tag in (5, 6) else 1

    def constant(index):
        if index == 0: return None
        value = cp[index]
        if value[0] in (7, 8, 16, 19, 20):
            return (value[0], constant(value[1]))
        return value

    def attrs():
        result = {}
        for _ in range(u2()):
            name = cp[u2()][1].decode()
            body = read(u4())
            assert name not in result
            if name in ("ConstantValue", "Signature"):
                body = constant(struct.unpack(">H", body)[0])
            elif name == "Exceptions":
                numbers = struct.unpack(">" + "H" * (len(body) // 2), body)
                assert len(numbers) == numbers[0] + 1
                body = tuple(constant(n) for n in numbers[1:])
            elif name == "InnerClasses":
                numbers = struct.unpack(">" + "H" * (len(body) // 2), body)
                assert len(numbers) == numbers[0] * 4 + 1
                body = tuple(tuple(constant(n) for n in numbers[i:i+3]) + (numbers[i+3],)
                             for i in range(1, len(numbers), 4))
            result[name] = body
        return result

    def members():
        result = {}
        for _ in range(u2()):
            flags = u2()
            name, desc = (cp[u2()][1] for _ in range(2))
            key = (name, desc)
            assert key not in result
            result[key] = (flags, attrs())
        return result
    flags = u2()
    header = (version, flags, constant(u2()), constant(u2()),
              tuple(constant(u2()) for _ in range(u2())))
    fields, methods, attributes = members(), members(), attrs()
    assert not f.read(1)
    return header, fields, methods, attributes


def locals_count(desc, static):
    s = desc.split(b")", 1)[0][1:]
    n = 0 if static else 1
    while s:
        if s[0] == ord("L"):
            s = s.split(b";", 1)[1]
            n += 1
        elif s[0] == ord("["):
            s = s.lstrip(b"[")
            s = s.split(b";", 1)[1] if s[0] == ord("L") else s[1:]
            n += 1
        else:
            n += 2 if s[0] in b"JD" else 1
            s = s[1:]
    return n


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("baseline")
    cli.add_argument("candidate")
    a = cli.parse_args()
    count = 0
    classes = 0
    with ZipFile(a.baseline) as x, ZipFile(a.candidate) as y:
        assert set(x.namelist()) == set(y.namelist())
        for name in x.namelist():
            b, c = x.read(name), y.read(name)
            if b == c:
                continue
            assert name.endswith(".class"), name
            h1, f1, m1, a1 = parse_class(b)
            h2, f2, m2, a2 = parse_class(c)
            assert h1 == h2 and h1[1] & 0x0200 and not h1[1] & 0x2000, name
            assert f1 == f2 and a1 == a2 and m1.keys() == m2.keys(), name
            classes += 1
            changed = 0
            for k, (flags, old_attrs) in m1.items():
                new_flags, new_attrs = m2[k]
                if (flags, old_attrs) == (new_flags, new_attrs):
                    continue
                assert flags & 0x0400 and new_flags == flags & ~0x0400, (name, k)
                code = new_attrs.pop("Code")
                assert new_attrs == old_attrs, (name, k)
                assert code == struct.pack(">HHI", 1, locals_count(k[1], bool(flags & 8)), 2) + b"\x01\xbf\x00\x00\x00\x00", (name, k)
                count += 1
                changed += 1
            assert changed
    print(f"{classes} interfaces, {count} métodos default/static corregidos; otros miembros y entradas intactos")


if __name__ == "__main__":
    main()
