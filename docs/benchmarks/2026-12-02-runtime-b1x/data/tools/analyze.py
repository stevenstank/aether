# Ratios of medians with 95% bootstrap intervals (2,000 resamples, seed 1)
# for five trees: t0 (4ef67d0), t1 (2a79c9e), ta (A1), tb (B1), tx (B1+X).
import csv, random, statistics as st, sys
from collections import defaultdict
B=sys.argv[1]; step=sys.argv[2]
TREES=('t0','t1','ta','tb','tx')
def rows(path):
    f=open(path); first=f.readline()
    if not first.startswith('#'): f.seek(0)
    return csv.DictReader(f, delimiter='\t')
def verdict(lo,hi): return "faster" if hi<0.98 else "slower" if lo>1.02 else "inconcl."
rng=random.Random(1)
def ci(a,b):
    rs=sorted(st.median([rng.choice(a) for _ in a])/st.median([rng.choice(b) for _ in b]) for _ in range(2000))
    return rs[50], rs[1949]
def r(a,b):
    lo,hi=ci(a,b); return f"{st.median(a)/st.median(b):6.3f} {lo:5.3f}-{hi:5.3f} {verdict(lo,hi):8}"
if step in ('pinned','unpinned'):
    T={}
    for t in TREES:
        d=defaultdict(lambda: defaultdict(list))
        for x in rows(f"{B}/out/{t}-{step}/{step}/runtime_raw.tsv"):
            k=(x['workload'], int(x['size']), x['variant'])
            for c in ('wall','sys'): d[k][c].append(float(x[c+' ns'])/1e6)
        T[t]=d
    keys=sorted({(w,s) for (w,s,v) in T['tx'] if v=='aether'})
    print(f"{'workload/size':22} {'t0':>7} {'t1':>7} {'A1':>7} {'B1':>7} {'X':>7} | {'X/B1':>6} {'95% CI':>11} {'verdict':8} | {'X/A1':>6} {'95% CI':>11} {'verdict':8} | {'X/t0':>6} {'95% CI':>11} {'verdict':8} | t1/t0 | sys ms t0/t1/A1/B1/X | X/gc {'95% CI':>11} {'verdict':8} (A1/gc B1/gc)")
    for (w,s) in keys:
        a={t: T[t][(w,s,'aether')]['wall'] for t in TREES}; m={t: st.median(a[t]) for t in TREES}
        sy='/'.join(f"{st.median(T[t][(w,s,'aether')]['sys']):.0f}" for t in TREES)
        g={t: T[t][(w,s,'gc')]['wall'] for t in TREES}
        print(f"{w+'/'+str(s):22} {m['t0']:7.1f} {m['t1']:7.1f} {m['ta']:7.1f} {m['tb']:7.1f} {m['tx']:7.1f} | {r(a['tx'],a['tb'])} | {r(a['tx'],a['ta'])} | {r(a['tx'],a['t0'])} | {m['t1']/m['t0']:5.3f} | {sy:18} | {r(a['tx'],g['tx'])} ({m['ta']/st.median(g['ta']):.2f} {m['tb']/st.median(g['tb']):.2f})")
else:
    T={}
    for t in TREES:
        d=defaultdict(lambda: defaultdict(list))
        for x in rows(f"{B}/out/{t}-memory/memory/memory_raw.tsv"):
            k=(x['workload'], int(x['size']), x['variant'])
            d[k]['rss'].append(int(x['peak RSS KiB'])); d[k]['flt'].append(int(x['minor faults']))
        T[t]=d
    keys=sorted({(w,s) for (w,s,v) in T['tx'] if v=='aether'})
    print(f"{'workload/size':22} | peak RSS KiB t0/t1/A1/B1/X (gc) | X/A1 X/B1 | minor faults t0/t1/A1/B1/X (gc) | X/A1 X/B1")
    for (w,s) in keys:
        R={t: st.median(T[t][(w,s,'aether')]['rss']) for t in TREES}; F={t: st.median(T[t][(w,s,'aether')]['flt']) for t in TREES}
        gr=st.median(T['tx'][(w,s,'gc')]['rss']); gf=st.median(T['tx'][(w,s,'gc')]['flt'])
        print(f"{w+'/'+str(s):22} | {' '.join(f'{R[t]:7.0f}' for t in TREES)} ({gr:6.0f}) | {R['tx']/R['ta']:4.2f} {R['tx']/R['tb']:4.2f} | {' '.join(f'{F[t]:6.0f}' for t in TREES)} ({gf:6.0f}) | {F['tx']/F['ta']:4.2f} {F['tx']/F['tb']:4.2f}")
