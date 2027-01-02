"""Pass the separately retained final digest and required duration."""
import hashlib,json,sys,math
def verify(path,expected,duration):
    prior='';last=0;gap=0;done=False
    with open(path,'rb') as log:
        for n,line in enumerate(log):
            row=json.loads(line)
            identity=tuple(row[k] for k in ('run','commit','binary','config','duration'))
            if n==0: first=identity
            t=row['elapsed']
            if (identity!=first or done or row['prior']!=prior or row['seq']!=n or
                row['duration']!=duration or not math.isfinite(t) or t<0 or
                (n and t<=last) or t-last>16):raise ValueError('discontinuity')
            prior=hashlib.sha256(line).hexdigest()
            gap=max(t-last,gap);last=t;done=row['complete']
    if not done or prior!=expected or last<duration:raise ValueError('incomplete or altered')
    print('PASS probe continuity, max gap',gap)
if __name__=='__main__':verify(sys.argv[1],sys.argv[2],int(sys.argv[3]))
