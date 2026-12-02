import struct, sys
d=open(sys.argv[1],'rb').read(); i=0; gcs=0; ext=[0]; extp=[0]; kept_used=[]
prev_free=None
while i<len(d):
    tag,a,b,c=struct.unpack_from('<4q',d,i); i+=32
    if tag==3:
        ext[-1]+=1; extp[-1]+=a; continue
    high=a; pt=struct.unpack_from(f'<{high}q',d,i); i+=8*high; vec=d[i:i+2*high]; i+=2*high
    free=sum(1 for p in pt if p==0)
    resfree=sum((vec[2*p]&1)+(vec[2*p+1]&1) for p in range(high) if pt[p]==0)*4
    if tag==1:
        gcs+=1
        if prev_free is not None: kept_used.append(prev_free)
        ext.append(0); extp.append(0)
    else: prev_free=resfree
tot=sum(extp)
steady=sum(extp[len(extp)//2:])
print(f"{sys.argv[2]:24} gcs {gcs:5d} extensions {sum(ext):6d} pages extended {tot:7d}, in the second half of the cycles {steady:6d}")
