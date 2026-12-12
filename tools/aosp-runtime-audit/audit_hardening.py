#!/usr/bin/env python3
"""Diagnostic, not a release approval: validate candidate ELF metadata."""
import argparse,csv,re,subprocess,hashlib
from pathlib import Path

def examine(path):
    def readelf(*flags):return subprocess.check_output(['readelf',*flags,str(path)],text=True)
    h=readelf('-hW');d=readelf('-dW');ph=readelf('-lW')
    soname=re.findall(r'\(SONAME\).*?\[(.*?)\]',d)
    segments=[]
    for line in ph.splitlines():
        f=line.split()
        if f and f[0] in ('LOAD','GNU_STACK'):segments.append((f[0],''.join(f[6:-1])))
    loads=[v for k,v in segments if k=='LOAD'];stack=[v for k,v in segments if k=='GNU_STACK']
    return {'soname':path.name,'sha256':hashlib.sha256(path.read_bytes()).hexdigest(),'bytes':path.stat().st_size,
            'arm64_dso':bool('ELF64' in h and 'AArch64' in h and 'DYN (Shared object file)' in h),
            'soname_matches':soname==[path.name],'relro':'GNU_RELRO' in ph,
            'bind_now':bool(re.search(r'\(BIND_NOW\)|\(FLAGS\).*BIND_NOW|\(FLAGS_1\).*\bNOW\b',d)),
            'nonexec_stack':len(stack)==1 and 'E' not in stack[0],'no_wx_load':bool(loads) and not any('W' in v and 'E' in v for v in loads),
            'no_textrel':not bool(re.search(r'\(TEXTREL\)|\(FLAGS\).*TEXTREL',d)),'no_rpath':not bool(re.search(r'\((RPATH|RUNPATH)\)',d)),
            'fini_array':'(FINI_ARRAY)' in d,'release_approved':False}

def audit(root,out):
    rows=[examine(p) for p in sorted(root.glob('*.so'))];assert rows
    keys=['arm64_dso','soname_matches','relro','bind_now','nonexec_stack','no_wx_load','no_textrel','no_rpath']
    for r in rows:r['basic_elf_pass']=all(r[k] for k in keys)
    with out.open('w',newline='') as f:
        w=csv.DictWriter(f,fieldnames=list(rows[0]));w.writeheader();w.writerows(rows)
    print(f'{sum(r["basic_elf_pass"] for r in rows)}/{len(rows)} basic ELF checks pass; no approval')
    for r in rows:
        if not r['basic_elf_pass']:print(r['soname'],[k for k in keys if not r[k]])
    return all(r['basic_elf_pass'] for r in rows)
if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('root',type=Path);p.add_argument('out',type=Path);a=p.parse_args();raise SystemExit(0 if audit(a.root,a.out) else 1)
