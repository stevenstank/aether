import struct, sys
def parse(path):
    d=open(path,'rb').read(); i=0; out=[]
    while i<len(d):
        tag,a,b,c=struct.unpack_from('<4q',d,i); i+=32
        if tag==3: out.append(('ext',a,b,c)); continue
        high=a; pt=struct.unpack_from(f'<{high}q',d,i); i+=8*high
        vec=d[i:i+2*high]; i+=2*high
        out.append(('snap',tag,high,b,c,pt,vec))
    return out
def res(vec,p): return (vec[2*p]&1)+(vec[2*p+1]&1)  # resident 4K halves
def summarize(ev):
    for e in ev:
        if e[0]=='ext':
            print(f"  ext {e[1]:6d} pages at {e[2]:6d} (high was {e[3]})") if e[1]>=8 else None; continue
        _,tag,high,nextgc,alloc,pt,vec=e
        free=[p for p in range(high) if pt[p]==0]
        small=[p for p in range(high) if 0<pt[p]<8192]
        large=[p for p in range(high) if pt[p]>=8192 or pt[p]<0]
        r=lambda ps: sum(res(vec,p) for p in ps)*4
        # free runs
        runs=[];st=None
        for p in range(high+1):
            f=p<high and pt[p]==0
            if f and st is None: st=p
            if not f and st is not None: runs.append((st,p-st)); st=None
        big=sorted(runs,key=lambda x:-x[1])[:3]
        print(f"{'pre ' if tag==1 else 'post'} high {high*8:7d}K nextgc {nextgc>>10:7d}K alloc {alloc>>10:7d}K | free {len(free)*8:7d}K resident {r(free):7d}K | small {len(small)*8:6d}K res {r(small):6d}K | large {len(large)*8:7d}K res {r(large):7d}K | total res {r(range(high)):7d}K | largest free runs (page,len) {big}")
for t in sys.argv[1:]:
    print('=====',t); summarize(parse(t))
