#!/usr/bin/env python3
"""Readelf evidence comparator: retain raw symbols, separate version metadata, classify real ABI differences. Diagnostic only."""
import argparse, collections, csv, json, pathlib, re, subprocess
MARKERS={'__bss_start','_edata','_end'}
ROW=re.compile(r'^\s*\d+:\s+[0-9a-fA-F]+\s+(\d+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(\S+)')

def parse(text):
    versions=set(re.findall(r'\bRev:\s*\d+.*?\bName:\s*(\S+)',text))
    ex,im,meta={},{},{}
    active=False
    for line in text.splitlines():
        if line.startswith('Symbol table '):
            active="'.dynsym'" in line
            continue
        if not active: continue
        m=ROW.match(line)
        if not m:continue
        size,typ,bind,vis,ndx,name=m.groups()
        if bind not in {'GLOBAL','WEAK','UNIQUE'}:continue
        rec={'type':typ,'bind':bind,'visibility':vis,'size':int(size),'index':ndx}
        if ndx=='UND': im[name]=rec
        elif vis in {'DEFAULT','PROTECTED'}:
            if name in MARKERS and typ=='NOTYPE' or ndx=='ABS' and name in versions and typ=='OBJECT' and int(size)==0:meta[name]=rec
            else:ex[name]=rec
    return ex,im,meta,versions

def diff(old,new):
    a,ai,am,av=parse(old); b,bi,bm,bv=parse(new)
    missing=sorted(a.keys()-b.keys()); added=sorted(b.keys()-a.keys()); common=a.keys()&b.keys()
    def signature(x):return (x['type'],x['bind'],x['visibility'],x['size'] if x['type'] in {'OBJECT','TLS'} else None)
    changed={n:{'old':a[n],'new':b[n]} for n in sorted(common) if signature(a[n])!=signature(b[n])}
    demangled=subprocess.run(['c++filt'],input='\n'.join(missing)+'\n',text=True,capture_output=True,check=True).stdout.splitlines() if missing else []
    categories=collections.Counter('cxx_std' if 'std::__1' in v else 'unwind' if n.startswith(('_Unwind_','__register_frame','__deregister_frame','__frame_state')) else 'other' for n,v in zip(missing,demangled))
    return {'original_exports':len(a),'candidate_exports':len(b),'missing_exports':missing,'additional_exports':added,'changed_exports':changed,'missing_metadata':sorted(am.keys()-bm.keys()),'additional_metadata':sorted(bm.keys()-am.keys()),'missing_version_definitions':sorted(av-bv),'additional_version_definitions':sorted(bv-av),'missing_imports':sorted(ai.keys()-bi.keys()),'additional_imports':sorted(bi.keys()-ai.keys()),'changed_import_binding':sorted(n for n in ai.keys()&bi.keys() if ai[n]['bind']!=bi[n]['bind']),'missing_categories':dict(categories),'missing_demangled':dict(zip(missing,demangled))}

def main():
    p=argparse.ArgumentParser();p.add_argument('pairs',type=pathlib.Path,help='JSON object library -> [original readelf log,candidate readelf log]');p.add_argument('output',type=pathlib.Path); args=p.parse_args();out={}
    for n,(a,b) in json.loads(args.pairs.read_text()).items():out[n]=diff(pathlib.Path(a).read_text(),pathlib.Path(b).read_text())
    args.output.mkdir(parents=True,exist_ok=True);(args.output/'abi-details.json').write_text(json.dumps(out,indent=2)+'\n')
    fields=['library','original_exports','candidate_exports','missing_exports','additional_exports','changed_exports','missing_metadata','missing_version_definitions','missing_imports','additional_imports']
    with (args.output/'abi-summary.csv').open('w',newline='') as f:
        w=csv.DictWriter(f,fieldnames=fields);w.writeheader()
        for name,r in out.items():w.writerow({'library':name,**{k:len(r[k]) if isinstance(r[k],(list,dict)) else r[k] for k in fields[1:]}})
if __name__=='__main__':main()
