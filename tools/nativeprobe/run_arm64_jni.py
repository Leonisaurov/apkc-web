#!/usr/bin/env python3
"""Experimental AArch64 ELF/JNI probe. Runs guest code only inside Unicorn."""
from __future__ import annotations
import argparse
import json
import struct
from pathlib import Path
from elftools.elf.elffile import ELFFile
from unicorn import Uc, UC_ARCH_ARM64, UC_MODE_ARM, UC_HOOK_CODE, UC_HOOK_MEM_INVALID, UC_PROT_ALL
from unicorn.arm64_const import UC_ARM64_REG_PC, UC_ARM64_REG_SP, UC_ARM64_REG_LR, UC_ARM64_REG_TPIDR_EL0
from unicorn.arm64_const import UC_ARM64_REG_X0, UC_ARM64_REG_X1, UC_ARM64_REG_X2, UC_ARM64_REG_X3
from unicorn.arm64_const import UC_ARM64_REG_X4, UC_ARM64_REG_X5, UC_ARM64_REG_X6, UC_ARM64_REG_X7
from unicorn.arm64_const import UC_ARM64_REG_S0, UC_ARM64_REG_S1

PAGE = 0x1000
BIAS = 0x10000000
STUB_BASE = 0x20000000
STOP = 0x21000000
VM = 0x22000000
JNI_ENV = 0x22001000
JNI_VM_TABLE = 0x22002000
JNI_ENV_TABLE = 0x22003000
STACK = 0x23000000
HEAP = 0x24000000
TLS = 0x25000000
RET = struct.pack('<I', 0xD65F03C0)
REGS = [UC_ARM64_REG_X0, UC_ARM64_REG_X1, UC_ARM64_REG_X2, UC_ARM64_REG_X3,
        UC_ARM64_REG_X4, UC_ARM64_REG_X5, UC_ARM64_REG_X6, UC_ARM64_REG_X7]


def page_down(v): return v & ~(PAGE - 1)
def page_up(v): return (v + PAGE - 1) & ~(PAGE - 1)


def read_cstr(mu, ptr, limit=4096):
    if not ptr: return ''
    out = bytearray()
    for i in range(limit):
        b = mu.mem_read(ptr + i, 1)[0]
        if not b: break
        out.append(b)
    return out.decode('utf-8', errors='replace')


class Probe:
    def __init__(self, path: Path, api: int):
        self.path = path
        self.api = api
        self.mu = Uc(UC_ARCH_ARM64, UC_MODE_ARM)
        self.elf = ELFFile(open(path, 'rb'))
        if self.elf.elfclass != 64 or self.elf['e_machine'] != 'EM_AARCH64':
            raise RuntimeError('fixture must be ELF64 AArch64')
        self.bias = BIAS
        self.stub_names = {}
        self.stub_by_name = {}
        self.registered = []
        self.trace = []
        self.call_records = []
        self.float_arrays = {}
        self.array_buffers = {}
        self.class_refs = {}
        self.next_ref = 0x22010000
        self.heap_next = HEAP
        self.last_exception = None
        self._map_image()
        self._map_host()
        self._relocate()
        self._install_jni_tables()
        self.mu.hook_add(UC_HOOK_CODE, self._on_code)
        self.mu.hook_add(UC_HOOK_MEM_INVALID, self._on_invalid)

    def _map_image(self):
        loads = [p for p in self.elf.iter_segments() if p['p_type'] == 'PT_LOAD']
        lo = min(page_down(int(p['p_vaddr'])) for p in loads)
        hi = max(page_up(int(p['p_vaddr']) + int(p['p_memsz'])) for p in loads)
        self.image_lo, self.image_hi = lo, hi
        self.mu.mem_map(self.bias + lo, hi - lo, UC_PROT_ALL)
        for p in loads:
            addr = self.bias + int(p['p_vaddr'])
            data = p.data()
            if data:
                self.mu.mem_write(addr, data)
            if p['p_memsz'] > p['p_filesz']:
                self.mu.mem_write(addr + int(p['p_filesz']), b'\0' * (int(p['p_memsz']) - int(p['p_filesz'])))
        self.mu.mem_map(STUB_BASE, 0x100000, UC_PROT_ALL)
        self.mu.mem_map(STOP, PAGE, UC_PROT_ALL)
        self.mu.mem_write(STOP, struct.pack('<I', 0xD4200000))
        self.mu.mem_map(VM, 0x40000, UC_PROT_ALL)
        self.mu.mem_map(STACK, 0x100000, UC_PROT_ALL)
        self.mu.mem_map(HEAP, 0x100000, UC_PROT_ALL)
        self.mu.mem_map(TLS, PAGE, UC_PROT_ALL)
        self.mu.mem_write(TLS + 0x28, struct.pack('<Q', 0x7a11c0ffee55aa33))
        self.stack_top = STACK + 0x100000 - 0x100

    def _stub(self, name):
        if name in self.stub_by_name:
            return self.stub_by_name[name]
        addr = STUB_BASE + len(self.stub_names) * 4
        self.stub_names[addr] = name
        self.stub_by_name[name] = addr
        self.mu.mem_write(addr, RET)
        return addr

    def _map_host(self):
        for name in ['__cxa_finalize', '__cxa_atexit', '__stack_chk_fail',
                     '__system_property_get', 'atoi', 'malloc', 'free']:
            self._stub(name)

    def _symbol_addr(self, sym):
        name = sym.name
        if sym['st_shndx'] == 'SHN_UNDEF':
            return self._stub(name)
        return self.bias + int(sym['st_value'])

    def _relocate(self):
        supported = {257: 'ABS64', 1025: 'GLOB_DAT', 1026: 'JUMP_SLOT', 1027: 'RELATIVE'}
        for sec in self.elf.iter_sections():
            if sec['sh_type'] not in ('SHT_RELA', 'SHT_REL'):
                continue
            symtab = self.elf.get_section(sec['sh_link']) if sec['sh_link'] else None
            for rel in sec.iter_relocations():
                typ = int(rel['r_info_type'])
                if typ not in supported:
                    raise RuntimeError(f'unsupported relocation type {typ} in {sec.name}')
                target = self.bias + int(rel['r_offset'])
                addend = int(rel['r_addend']) if rel.is_RELA() else 0
                symidx = int(rel['r_info_sym'])
                if typ == 1027:
                    value = self.bias + addend
                else:
                    if symtab is None or symidx == 0:
                        raise RuntimeError(f'{supported[typ]} missing symbol')
                    value = self._symbol_addr(symtab.get_symbol(symidx)) + addend
                self.mu.mem_write(target, struct.pack('<Q', value & 0xffffffffffffffff))

    def _install_jni_tables(self):
        # JNI Invocation: reserved[0..2], Destroy, Attach, Detach, GetEnv, AttachDaemon.
        vm_getenv = self._stub('JavaVM.GetEnv')
        self.mu.mem_write(JNI_VM_TABLE + 6 * 8, struct.pack('<Q', vm_getenv))
        self.mu.mem_write(VM, struct.pack('<Q', JNI_VM_TABLE))
        # JNIEnv function table indices are fixed by JNI 1.6 ABI.
        known = {4: 'JNIEnv.GetVersion', 6: 'JNIEnv.FindClass', 23: 'JNIEnv.DeleteLocalRef',
                 94: 'JNIEnv.GetFieldID', 171: 'JNIEnv.GetArrayLength',
                 189: 'JNIEnv.GetFloatArrayElements', 197: 'JNIEnv.ReleaseFloatArrayElements',
                 205: 'JNIEnv.GetFloatArrayRegion', 213: 'JNIEnv.SetFloatArrayRegion',
                 215: 'JNIEnv.RegisterNatives', 222: 'JNIEnv.GetPrimitiveArrayCritical',
                 223: 'JNIEnv.ReleasePrimitiveArrayCritical'}
        for idx in range(233):
            name = known.get(idx, f'JNIEnv.slot{idx}')
            addr = self._stub(name)
            self.mu.mem_write(JNI_ENV_TABLE + idx * 8, struct.pack('<Q', addr))
        self.mu.mem_write(JNI_ENV, struct.pack('<Q', JNI_ENV_TABLE))

    def _on_invalid(self, mu, access, addr, size, value, _):
        print(f'INVALID access={access} addr=0x{addr:x} size={size} pc=0x{mu.reg_read(UC_ARM64_REG_PC):x}')
        return False

    def _on_code(self, mu, addr, size, _):
        if self.bias + self.image_lo <= addr < self.bias + self.image_hi:
            word = struct.unpack('<I', mu.mem_read(addr, 4))[0]
            self.trace.append([addr, word])
        if addr == STOP:
            mu.emu_stop()
            return
        name = self.stub_names.get(addr)
        if name is None:
            return
        x0 = mu.reg_read(UC_ARM64_REG_X0)
        x1 = mu.reg_read(UC_ARM64_REG_X1)
        x2 = mu.reg_read(UC_ARM64_REG_X2)
        if name not in ('JNIEnv.FindClass', 'JNIEnv.RegisterNatives'):
            print(f'CALL {name} x0=0x{x0:x} x1=0x{x1:x} x2=0x{x2:x} lr=0x{mu.reg_read(UC_ARM64_REG_LR):x}')
        if name == 'JavaVM.GetEnv':
            mu.mem_write(x1, struct.pack('<Q', JNI_ENV))
            mu.reg_write(UC_ARM64_REG_X0, 0)
        elif name == 'JNIEnv.GetVersion':
            mu.reg_write(UC_ARM64_REG_X0, 0x00010006)
        elif name == 'JNIEnv.FindClass':
            cls = read_cstr(mu, x1)
            ref = self.class_refs.setdefault(cls, self.next_ref)
            if ref == self.next_ref:
                self.next_ref += 8
            mu.reg_write(UC_ARM64_REG_X0, ref)
            print(f'FindClass {cls}')
        elif name == 'JNIEnv.DeleteLocalRef':
            pass
        elif name == 'JNIEnv.GetArrayLength':
            mu.reg_write(UC_ARM64_REG_X0, len(self.float_arrays.get(x1, [])))
        elif name in ('JNIEnv.GetFloatArrayElements', 'JNIEnv.GetPrimitiveArrayCritical'):
            values = self.float_arrays.get(x1)
            if values is None:
                mu.reg_write(UC_ARM64_REG_X0, 0)
            else:
                buf = self.array_buffers.get(x1)
                if buf is None:
                    buf = (self.heap_next + 15) & ~15
                    self.heap_next = buf + max(16, len(values) * 4 + 16)
                    self.array_buffers[x1] = buf
                    if self.heap_next >= HEAP + 0x100000: raise RuntimeError('guest array arena exhausted')
                mu.mem_write(buf, b''.join(struct.pack('<f', v) for v in values))
                mu.reg_write(UC_ARM64_REG_X0, buf)
                if x2: mu.mem_write(x2, b'\x01')
        elif name in ('JNIEnv.GetFloatArrayRegion', 'JNIEnv.SetFloatArrayRegion'):
            array = self.float_arrays.get(x1)
            start = int(x2 & 0xffffffff)
            length = int(mu.reg_read(UC_ARM64_REG_X3) & 0xffffffff)
            buf = int(mu.reg_read(UC_ARM64_REG_X4))
            if array is None or start + length > len(array):
                self.last_exception = f'{name} bounds: start={start} length={length}'
                mu.emu_stop()
            elif name == 'JNIEnv.GetFloatArrayRegion':
                data = b''.join(struct.pack('<f', v) for v in array[start:start+length])
                mu.mem_write(buf, data)
            else:
                data = mu.mem_read(buf, length * 4)
                for i in range(length): array[start+i] = struct.unpack_from('<f', data, i*4)[0]
        elif name in ('JNIEnv.ReleaseFloatArrayElements', 'JNIEnv.ReleasePrimitiveArrayCritical'):
            array = self.float_arrays.get(x1)
            buf = self.array_buffers.get(x1)
            mode = int(mu.reg_read(UC_ARM64_REG_X3) & 0xffffffff)
            if array is not None and buf is not None and mode != 2:
                data = mu.mem_read(buf, len(array) * 4)
                for i in range(len(array)): array[i] = struct.unpack_from('<f', data, i*4)[0]
        elif name.startswith('JNIEnv.slot'):
            self.last_exception = f'unsupported JNIEnv function {name} at guest pc 0x{mu.reg_read(UC_ARM64_REG_LR):x}'
            mu.emu_stop()
        elif name == 'JNIEnv.GetFieldID':
            cls = next((k for k, v in self.class_refs.items() if v == x1), '<unknown>')
            print(f'GetFieldID {cls}.{read_cstr(mu, x2)} {read_cstr(mu, mu.reg_read(UC_ARM64_REG_X3))}')
            mu.reg_write(UC_ARM64_REG_X0, 0x22020000)
        elif name == 'JNIEnv.RegisterNatives':
            count = int(mu.reg_read(UC_ARM64_REG_X3))
            cls = next((k for k, v in self.class_refs.items() if v == x1), '<unknown>')
            for i in range(count):
                row = mu.mem_read(x2 + i * 24, 24)
                n, sig, fn = struct.unpack('<QQQ', row)
                record = (cls, read_cstr(mu, n), read_cstr(mu, sig), fn)
                self.registered.append(record)
                print(f'RegisterNatives {record[0]} {record[1]} {record[2]} @0x{record[3]:x}')
            mu.reg_write(UC_ARM64_REG_X0, 0)
        elif name == '__system_property_get':
            prop = read_cstr(mu, x0)
            if 'sdk' in prop.lower():
                value = str(self.api).encode() + b'\0'
                mu.mem_write(x1, value)
                mu.reg_write(UC_ARM64_REG_X0, len(value) - 1)
            else:
                mu.mem_write(x1, b'\0')
                mu.reg_write(UC_ARM64_REG_X0, 0)
        elif name == 'atoi':
            try: result = int(read_cstr(mu, x0).strip() or '0')
            except ValueError: result = 0
            mu.reg_write(UC_ARM64_REG_X0, result & 0xffffffff)
        elif name == 'malloc':
            n = max(16, int(x0))
            self.heap_next = (self.heap_next + 15) & ~15
            ptr = self.heap_next
            self.heap_next += n
            if self.heap_next >= HEAP + 0x100000:
                raise RuntimeError('guest malloc arena exhausted')
            mu.mem_write(ptr, b'\0' * min(n, 4096))
            mu.reg_write(UC_ARM64_REG_X0, ptr)
        elif name in ('free', '__cxa_finalize'):
            pass
        elif name == '__cxa_atexit':
            mu.reg_write(UC_ARM64_REG_X0, 0)
        elif name == '__stack_chk_fail':
            self.last_exception = 'guest __stack_chk_fail'
            mu.emu_stop()
        else:
            raise RuntimeError(f'unhandled guest import {name}')

    def new_float_array(self, values):
        ref = self.next_ref
        self.next_ref += 0x100
        self.float_arrays[ref] = list(values)
        return ref

    def call(self, addr, *args, fp_args=None):
        trace_start = len(self.trace)
        for reg, value in zip(REGS, args):
            self.mu.reg_write(reg, value)
        for reg, value in zip([UC_ARM64_REG_S0, UC_ARM64_REG_S1], fp_args or []):
            bits = struct.unpack('<I', struct.pack('<f', value))[0]
            self.mu.reg_write(reg, bits)
        self.mu.reg_write(UC_ARM64_REG_SP, self.stack_top)
        self.mu.reg_write(UC_ARM64_REG_TPIDR_EL0, TLS)
        self.mu.reg_write(UC_ARM64_REG_LR, STOP)
        self.mu.reg_write(UC_ARM64_REG_PC, addr)
        self.mu.emu_start(addr, STOP, timeout=3_000_000, count=2_000_000)
        if self.last_exception:
            raise RuntimeError(self.last_exception)
        pc = self.mu.reg_read(UC_ARM64_REG_PC)
        if pc != STOP:
            raise RuntimeError(f'guest returned without reaching stop address: pc=0x{pc:x}')
        result = self.mu.reg_read(UC_ARM64_REG_X0)
        self.call_records.append({'entry': addr, 'args': list(args), 'result': result,
                                 'trace_start': trace_start, 'trace_end': len(self.trace)})
        return result

    def run(self):
        # Run ELF constructors as dlopen does before JNI_OnLoad.
        for secname in ('.init_array',):
            sec = self.elf.get_section_by_name(secname)
            if sec is not None:
                start = self.bias + int(sec['sh_addr'])
                size = int(sec['sh_size'])
                for off in range(0, size, 8):
                    fn = struct.unpack('<Q', self.mu.mem_read(start + off, 8))[0]
                    if fn:
                        print(f'init_array @0x{fn:x}')
                        self.call(fn)
        dynsym = self.elf.get_section_by_name('.dynsym')
        sym = next((s for s in dynsym.iter_symbols() if s.name == 'JNI_OnLoad'), None)
        if sym is None:
            raise RuntimeError('JNI_OnLoad export missing')
        result = self.call(self.bias + int(sym['st_value']), VM, 0)
        print(f'JNI_OnLoad returned 0x{result:x}')
        print(f'captured {len(self.registered)} native registrations')
        return result


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('so', type=Path)
    ap.add_argument('--api', type=int, default=34)
    ap.add_argument('--call-conic', action='store_true')
    ap.add_argument('--dump-trace', type=Path)
    ns = ap.parse_args()
    probe = Probe(ns.so, ns.api)
    result = probe.run()
    if result != 0x00010006:
        raise SystemExit(f'JNI_OnLoad failed: 0x{result:x}')
    expected = {
        'createInternalPathIterator', 'destroyInternalPathIterator',
        'internalPathIteratorHasNext', 'internalPathIteratorRawSize',
        'internalPathIteratorNext', 'internalPathIteratorPeek',
        'internalPathIteratorSize', 'internalConicToQuadratics',
    }
    actual = {name for _, name, _, _ in probe.registered}
    if actual != expected:
        raise SystemExit(f'native registrations differ: missing={sorted(expected-actual)} extra={sorted(actual-expected)}')
    print('OK: Android ARM64 ELF loaded; JNI_OnLoad registered all 8 expected methods')
    if ns.call_conic:
        method = next(row for row in probe.registered if row[1] == 'internalConicToQuadratics')
        cls = probe.class_refs['androidx/graphics/path/ConicConverter']
        source = probe.new_float_array([0.0, 0.0, 1.0, 2.0, 3.0, 0.0])
        output = probe.new_float_array([0.0] * 64)
        result = probe.call(method[3], JNI_ENV, cls, source, 3, output, fp_args=[0.25, 0.5])
        expected_output = [2.0, 3.0, 1.6, 2.4, 0.8, 1.2]
        actual_output = probe.float_arrays[output][:len(expected_output)]
        if result != 2 or any(abs(a-b) > 1e-5 for a, b in zip(actual_output, expected_output)):
            raise SystemExit(f'native method result mismatch: result={result} output={actual_output}')
        print(f'OK: internalConicToQuadratics returned {result}; output={actual_output}')
    if ns.dump_trace:
        ns.dump_trace.write_text(json.dumps({'calls': probe.call_records, 'instructions': probe.trace}, indent=2) + '\n')

if __name__ == '__main__':
    main()
