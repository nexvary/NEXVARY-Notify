"""Linux lab only. Start with nohup, save the final digest separately."""
import datetime, hashlib, json, os, pathlib, subprocess, sys, time, uuid
import requests

duration=int(sys.argv[1])
if duration not in (300,1800,7200,86400): raise ValueError("unsupported duration")
url=os.environ['NEXVARY_NOTIFY_URL']
if url!='http://127.0.0.1:8080': raise ValueError("local only")
multi=os.getenv('LAB_71')=='1'
if not multi:headers={'Authorization':'Bearer '+os.environ['NEXVARY_NOTIFY_TOKEN']}
run=uuid.uuid4().hex
commit=subprocess.check_output(['git','rev-parse','HEAD'],text=True).strip()
digest=lambda data:hashlib.sha256(data).hexdigest()
binary=lambda:digest(pathlib.Path(os.environ['CTL']).read_bytes())
candidate=binary()
config=digest(json.dumps([url,duration,'mail.received',multi]).encode())
if multi:
    from soak71 import Workload
    workload=Workload(run)
pids=[int(os.environ[k]) for k in ('API_PID','WORKER_PID')]
hz=os.sysconf('SC_CLK_TCK')
previous={}
def sample(pid):
    path=pathlib.Path('/proc')/str(pid)
    if not (path/'exe').samefile(os.environ['CTL']): raise RuntimeError("candidate changed")
    fields=(path/'stat').read_text().split()
    ticks=int(fields[13])+int(fields[14])
    now=time.monotonic()
    old,t=previous.get(pid,(ticks,now-1))
    previous[pid]=ticks,now
    core=100*(ticks-old)/hz/(now-t)
    return dict(pid=pid,core=core,machine=core/os.cpu_count(),rss=int(fields[23])*os.sysconf('SC_PAGE_SIZE'),fds=len(list((path/'fd').iterdir())))
start=time.monotonic()
prior=''; seq=0
with open(sys.argv[2],'x') as log:
    while True:
        elapsed=time.monotonic()-start
        done=elapsed>=duration
        if binary()!=candidate: raise RuntimeError('binary changed')
        metrics={}
        if multi:metrics=workload.tick(seq,done)
        elif not done:
            event=dict(event_id=f'{run}-{seq}',recipient=dict(user_id='alice'),type='mail.received',resource_id='probe',priority=['LOW','CRITICAL'][seq%2])
            r=requests.post(url+'/api/v1/events',headers=headers,json=event,timeout=4)
            if r.status_code!=202: raise RuntimeError('admission')
            eid=r.json()['ids'][0]
            time.sleep(1)
            jobs=requests.get(url+'/api/v1/events/'+eid,headers=headers,timeout=4).json()
            if [j['state'] for j in jobs if j['channel']=='inapp']!=['PROVIDER_ACCEPTED']: raise RuntimeError('inbox')
        row=dict(metrics=metrics,run=run,commit=commit,binary=candidate,config=config,seq=seq,prior=prior,
                 utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),elapsed=elapsed,
                 duration=duration,processes=list(map(sample,pids)),complete=done)
        line=json.dumps(row,sort_keys=True)+'\n'
        log.write(line);log.flush();os.fsync(log.fileno())
        prior=digest(line.encode())
        if done:break
        seq+=1
        time.sleep(max(0,min(seq*10,duration)+start-time.monotonic()))
print(prior)
