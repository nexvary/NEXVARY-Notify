"""Linux single-cluster lab. Record aggregate process RSS including shared pages."""
import csv, os, subprocess, sys, time
from pathlib import Path

api,worker=map(int,sys.argv[1:3])
hz=os.sysconf('SC_CLK_TCK')
page=os.sysconf('SC_PAGE_SIZE')//1024
def snapshot():
    ticks=list(map(int,Path('/proc/stat').read_text().splitlines()[0].split()[1:9]))
    mem={r.split(':')[0]:int(r.split()[1]) for r in Path('/proc/meminfo').read_text().splitlines()}
    data={k:[0,0] for k in ('api','worker','postgres')}
    for path in Path('/proc').glob('[0-9]*/stat'):
        try: s=path.read_text().split()
        except (FileNotFoundError,PermissionError,ProcessLookupError): continue
        key={api:'api',worker:'worker'}.get(int(s[0]))
        if s[1]=='(postgres)':key='postgres'
        if key:
            data[key][0]+=sum(map(int,s[13:17]))
            data[key][1]+=int(s[23])*page
    if any(rss<=0 for _,rss in data.values()):raise RuntimeError('missing process')
    return time.monotonic(),sum(ticks),sum(ticks[3:5]),mem['MemTotal']-mem['MemAvailable'],data

t,total,idle,_,prev=snapshot()
out=csv.writer(sys.stdout,lineterminator='\n')
out.writerow(['monotonic','host_busy_pct','host_used_kib']+[k+'_'+suffix for k in prev for suffix in ('core_pct','rss_kib')])
with subprocess.Popen([sys.executable,'tests/load.py',sys.argv[3]],stdout=sys.stderr) as load:
    while True:
        time.sleep(.5)
        now,new,busy,used,data=snapshot()
        row=[now,100*(1-(busy-idle)/(new-total)),used]
        for k,(ticks,rss) in data.items():
            row.extend([100*(ticks-prev[k][0])/hz/(now-t),rss])
        out.writerow(row)
        sys.stdout.flush()
        t,total,idle,prev=now,new,busy,data
        if load.poll() is not None:sys.exit(load.returncode)
