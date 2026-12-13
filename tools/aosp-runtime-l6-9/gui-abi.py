#!/usr/bin/env python3
"""Full symbol audit and actual consumers of missing exports; no exemptions."""
import pathlib,sys,re,subprocess,json,collections
sdk,cand,libdir,out=map(pathlib.Path,sys.argv[1:])
def dyn(p):
 d=subprocess.check_output(["readelf","--dyn-syms","--wide",p],text=True,stderr=subprocess.DEVNULL)
 rows={}
 for l in d.splitlines():
  m=re.match(r'\s*\d+:\s+[0-9a-fA-F]+\s+(\d+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(\S+)',l)
  if m:
   size,typ,bind,vis,ndx,name=m.groups()
   if name:rows[name.split('@')[0]]={'size':int(size),'type':typ,'binding':bind,'visibility':vis,'undefined':ndx=='UND'}
 return rows
def exports(p):return {n:x for n,x in dyn(p).items() if not x['undefined'] and x['binding'] in ('GLOBAL','WEAK') and x['visibility'] in ('DEFAULT','PROTECTED') and n not in ('__bss_start','_edata','_end')}
a,b=exports(sdk),exports(cand)
missing={n:a[n] for n in sorted(a.keys()-b.keys())};extra={n:b[n] for n in sorted(b.keys()-a.keys())}
common={}
for n in sorted(a.keys()&b.keys()):
 x,y=a[n],b[n]
 if any(x[k]!=y[k] for k in ('type','binding','visibility')) or (x['type']=='OBJECT' and x['size']!=y['size']):common[n]={'sdk':x,'candidate':y}
consumers={};errors={}
for p in sorted(libdir.rglob('*.so')):
 if not p.is_file() or p.resolve()==sdk.resolve():continue
 try: hits={n:x for n,x in dyn(p).items() if x['undefined'] and n in missing}
 except subprocess.CalledProcessError as ex:errors[str(p.relative_to(libdir))]=ex.returncode;continue
 if hits:consumers[str(p.relative_to(libdir))]=hits
def needed(p):return re.findall(r'\(NEEDED\).*?\[(.*?)\]',subprocess.check_output(['readelf','-dW',p],text=True))
report={'sdk_count':len(a),'candidate_count':len(b),'missing':missing,'extra':extra,'common_abi_mismatches':common,'missing_by_binding':dict(collections.Counter(x['binding'] for x in missing.values())),'extra_by_binding':dict(collections.Counter(x['binding'] for x in extra.values())),'sdk_consumers_importing_missing':consumers,'consumer_scan_errors':errors,'sdk_needed':needed(sdk),'candidate_needed':needed(cand)}
report['strict_abi_pass']=not missing and not extra and not common and report['sdk_needed']==report['candidate_needed']
out.write_text(json.dumps(report,indent=2))
print(json.dumps({k:v for k,v in report.items() if k not in ('missing','extra','sdk_consumers_importing_missing','consumer_scan_errors')},indent=2));print('consumers affected',len(consumers),'scan errors',len(errors))
