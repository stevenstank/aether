import subprocess, time, resource, statistics as st, random, sys, glob, os
os.chdir(sys.argv[1]); N=21; rng=random.Random(1)
progs=sorted({f.rsplit('.',1)[0] for f in glob.glob('*.tB')})
def run(exe):
    r0=resource.getrusage(resource.RUSAGE_CHILDREN); t=time.perf_counter()
    subprocess.run(['taskset','-c','6','./'+exe],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,check=True)
    w=time.perf_counter()-t; r1=resource.getrusage(resource.RUSAGE_CHILDREN)
    return w*1e3,(r1.ru_stime-r0.ru_stime)*1e3
def ci(a,b):
    rs=sorted(st.median([rng.choice(a) for _ in a])/st.median([rng.choice(b) for _ in b]) for _ in range(2000)); return rs[50],rs[1949]
print("alternating B1/X, 21 pairs each, CPU 6; wall ms medians, X/B1 with 95% bootstrap interval, sys ms medians")
for p in progs:
    res={'tB':[],'tX':[]}; sy={'tB':[],'tX':[]}
    for i in range(N):
        order=['tB','tX'] if i%2==0 else ['tX','tB']
        for v in order:
            w,s=run(f"{p}.{v}"); res[v].append(w); sy[v].append(s)
    lo,hi=ci(res['tX'],res['tB']); mb,mx=st.median(res['tB']),st.median(res['tX'])
    vd="faster" if hi<0.98 else "slower" if lo>1.02 else "inconcl."
    print(f"{p:24} B1 {mb:8.1f} X {mx:8.1f}  X/B1 {mx/mb:.3f} ({lo:.3f}-{hi:.3f}) {vd:8}  sys {st.median(sy['tB']):5.0f} {st.median(sy['tX']):5.0f}",flush=True)
