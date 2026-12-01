import csv, random, statistics as st, sys
from collections import defaultdict
B=sys.argv[1]; step=sys.argv[2]
def load(path):
    f=open(path); f.readline()
    d=defaultdict(lambda: defaultdict(list))
    for r in csv.DictReader(f, delimiter='\t'):
        k=(r['workload'], int(r['size']))
        d[(k, r['variant'])]['wall'].append(float(r['wall ns'])/1e6)
        d[(k, r['variant'])]['user'].append(float(r['user ns'])/1e6)
        d[(k, r['variant'])]['sys'].append(float(r['sys ns'])/1e6)
    return d
T={t: load(f"{B}/out/{t}-{step}/{step}/runtime_raw.tsv") for t in ('t0','t1','ta')}
rng=random.Random(1)
def ci(a,b):
    rs=[]
    for _ in range(2000):
        x=[rng.choice(a) for _ in a]; y=[rng.choice(b) for _ in b]
        rs.append(st.median(x)/st.median(y))
    rs.sort(); return rs[50], rs[1949]
def verdict(lo,hi): return "faster" if hi<0.98 else "slower" if lo>1.02 else "inconcl."
keys=sorted({k for (k,v) in T['ta'] if v=='aether'})
print(f"{'workload/size':24} {'t0 ms':>8} {'t1 ms':>8} {'A1 ms':>8} | {'A1/t1':>6} {'95% CI':>13} {'verdict':>8} | {'A1/t0':>6} {'95% CI':>13} {'verdict':>8} | {'t1/t0':>5} | sys t0/t1/A1 ms | gc ms t0/t1/A1 | A1/gc")
for k in keys:
    a={t: T[t][(k,'aether')]['wall'] for t in T}
    m={t: st.median(a[t]) for t in a}
    l1,h1=ci(a['ta'],a['t1']); l0,h0=ci(a['ta'],a['t0'])
    sysm={t: st.median(T[t][(k,'aether')]['sys']) for t in T}
    g={t: st.median(T[t][(k,'gc')]['wall']) for t in T}
    print(f"{k[0]+'/'+str(k[1]):24} {m['t0']:8.1f} {m['t1']:8.1f} {m['ta']:8.1f} | {m['ta']/m['t1']:6.3f} {l1:6.3f}-{h1:6.3f} {verdict(l1,h1):>8} | {m['ta']/m['t0']:6.3f} {l0:6.3f}-{h0:6.3f} {verdict(l0,h0):>8} | {m['t1']/m['t0']:5.3f} | {sysm['t0']:5.0f}/{sysm['t1']:5.0f}/{sysm['ta']:5.0f} | {g['t0']:6.1f}/{g['t1']:6.1f}/{g['ta']:6.1f} | {m['ta']/g['ta']:5.2f}")
