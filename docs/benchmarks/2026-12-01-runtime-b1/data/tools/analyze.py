# Ratios of medians with 95% bootstrap intervals (2,000 resamples, seed 1)
# for the four trees: t0 (4ef67d0), t1 (2a79c9e), ta (A1), tb (B1).
import csv, random, statistics as st, sys
from collections import defaultdict
B=sys.argv[1]; step=sys.argv[2]
TREES=('t0','t1','ta','tb')
def rows(path):
    f=open(path)
    first=f.readline()
    if not first.startswith('#'): f.seek(0)
    return csv.DictReader(f, delimiter='\t')
def verdict(lo,hi): return "faster" if hi<0.98 else "slower" if lo>1.02 else "inconcl."
rng=random.Random(1)
def ci(a,b):
    rs=[]
    for _ in range(2000):
        x=[rng.choice(a) for _ in a]; y=[rng.choice(b) for _ in b]
        rs.append(st.median(x)/st.median(y))
    rs.sort(); return rs[50], rs[1949]
if step in ('pinned','unpinned'):
    T={}
    for t in TREES:
        d=defaultdict(lambda: defaultdict(list))
        for r in rows(f"{B}/out/{t}-{step}/{step}/runtime_raw.tsv"):
            k=(r['workload'], int(r['size']), r['variant'])
            for c in ('wall','user','sys'): d[k][c].append(float(r[c+' ns'])/1e6)
        T[t]=d
    keys=sorted({(w,s) for (w,s,v) in T['tb'] if v=='aether'})
    print(f"{'workload/size':22} {'t0':>8} {'t1':>8} {'A1':>8} {'B1':>8} | {'B1/A1':>6} {'95% CI':>13} {'verdict':>8} | {'B1/t1':>6} {'95% CI':>13} {'verdict':>8} | {'B1/t0':>6} {'verdict':>8} | {'t1/t0':>5} | sys ms t0/t1/A1/B1 | gc ms t0/t1/A1/B1 | A1/gc B1/gc {'95% CI':>13} {'verdict':>8}")
    for (w,s) in keys:
        a={t: T[t][(w,s,'aether')]['wall'] for t in TREES}
        m={t: st.median(a[t]) for t in TREES}
        la,ha=ci(a['tb'],a['ta']); l1,h1=ci(a['tb'],a['t1']); l0,h0=ci(a['tb'],a['t0'])
        sy={t: st.median(T[t][(w,s,'aether')]['sys']) for t in TREES}
        g={t: st.median(T[t][(w,s,'gc')]['wall']) for t in TREES}
        lg,hg=ci(a['tb'],T['tb'][(w,s,'gc')]['wall'])
        print(f"{w+'/'+str(s):22} {m['t0']:8.1f} {m['t1']:8.1f} {m['ta']:8.1f} {m['tb']:8.1f} | {m['tb']/m['ta']:6.3f} {la:6.3f}-{ha:6.3f} {verdict(la,ha):>8} | {m['tb']/m['t1']:6.3f} {l1:6.3f}-{h1:6.3f} {verdict(l1,h1):>8} | {m['tb']/m['t0']:6.3f} {verdict(l0,h0):>8} | {m['t1']/m['t0']:5.3f} | {sy['t0']:4.0f}/{sy['t1']:4.0f}/{sy['ta']:4.0f}/{sy['tb']:4.0f} | {g['t0']:6.1f}/{g['t1']:6.1f}/{g['ta']:6.1f}/{g['tb']:6.1f} | {m['ta']/g['ta']:5.2f} {m['tb']/g['tb']:5.2f} {lg:6.3f}-{hg:6.3f} {verdict(lg,hg):>8}")
else:
    T={}
    for t in TREES:
        d=defaultdict(lambda: defaultdict(list))
        for r in rows(f"{B}/out/{t}-memory/memory/memory_raw.tsv"):
            k=(r['workload'], int(r['size']), r['variant'])
            d[k]['rss'].append(int(r['peak RSS KiB'])); d[k]['flt'].append(int(r['minor faults']))
        T[t]=d
    keys=sorted({(w,s) for (w,s,v) in T['tb'] if v=='aether'})
    print(f"{'workload/size':22} | peak RSS KiB t0/t1/A1/B1 (gc) | B1/A1 RSS | minor faults t0/t1/A1/B1 (gc) | B1/A1 faults")
    for (w,s) in keys:
        r={t: st.median(T[t][(w,s,'aether')]['rss']) for t in TREES}
        f={t: st.median(T[t][(w,s,'aether')]['flt']) for t in TREES}
        gr=st.median(T['tb'][(w,s,'gc')]['rss']); gf=st.median(T['tb'][(w,s,'gc')]['flt'])
        print(f"{w+'/'+str(s):22} | {r['t0']:8.0f} {r['t1']:8.0f} {r['ta']:8.0f} {r['tb']:8.0f} ({gr:7.0f}) | {r['tb']/r['ta']:5.2f} | {f['t0']:7.0f} {f['t1']:7.0f} {f['ta']:7.0f} {f['tb']:7.0f} ({gf:7.0f}) | {f['tb']/f['ta']:5.2f}")
