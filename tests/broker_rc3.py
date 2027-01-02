"""Dedicated loopback lab. Requires ntfy 2.14 and an empty migrated phase database."""
import os, subprocess as sp, requests, time, tempfile, uuid, psycopg, secrets
from pathlib import Path
from urllib.parse import urlparse
db=urlparse(os.environ['DATABASE_URL'])
assert db.hostname=='127.0.0.1' and db.path.startswith('/phase')
ctl=os.environ['CTL']
os.environ['LAB_PORT']='8082'
os.environ['NTFY_PASSWORD']=secrets.token_hex(24)
def cli(*args):return sp.check_output([ctl,*args],text=True).split()
def wait(fn):
    for _ in range(120):
        if fn():return
        time.sleep(.1)
    raise RuntimeError('timeout')
def call(token,path,method='GET',data=None,status=200):
    r=requests.request(method,'http://127.0.0.1:8082/api/v1/'+path,headers={'Authorization':'Bearer '+token},json=data,timeout=6)
    assert r.status_code==status,(path,r.status_code)
    return r.json()
def send(delay):
    return call(key,'events','POST',dict(type='mail.received',event_id=uuid.uuid4().hex,resource_id='demo',recipient={'user_id':'alice'},delay_seconds=delay),202)['ids'][0]
def states(event):
    return {r['channel']:r['state'] for r in call(key,'events/'+event)}
def stop(p):
    p.terminate();p.wait(timeout=8)
def start(*args):
    proc=sp.Popen(args,stdout=sp.DEVNULL,stderr=sp.DEVNULL)
    procs.append(proc)
    return proc
def poll(auth,topic=None):
    name,t,password=auth
    return requests.get('http://127.0.0.1:8091/'+(topic or t)+'/json?poll=1',auth=(name,password),timeout=4).status_code
def broker():
    p=start('ntfy','serve','--config',str(conf))
    time.sleep(1);assert p.poll() is None
    return p
def device():
    _,d,t=cli('device',app,'alice')
    return d,t,cli('broker','enroll',d)
procs=[]
with tempfile.TemporaryDirectory() as tmp,psycopg.connect(os.environ['DATABASE_URL'],autocommit=True) as c:
    conf=Path(tmp)/'server.yml'
    conf.write_text(f'''listen-http: "127.0.0.1:8091"
base-url: "http://127.0.0.1:8091"
auth-file: "{tmp}/auth.db"
auth-default-access: deny-all
web-root: disable
''')
    os.environ['NTFY_CONFIG_FILE']=str(conf)
    try:
        p=broker()
        sp.run(['ntfy','user','add','notify'],check=True)
        sp.run(['ntfy','access','notify','nx-*','wo'],check=True)
        app,_,key=cli('app','create',uuid.uuid4().hex,'lab','testing','mail.received')
        a,ta,aa=device();b,tb,bb=device()
        assert poll(aa)==poll(bb)==200 and poll(aa,bb[1])==403
        api=start(ctl,'server');worker=start(ctl,'worker');watch=start(ctl,'broker','watch')
        time.sleep(1);assert all(i.poll() is None for i in procs)
        first=send(0)
        wait(lambda:list(states(first).values()).count('PROVIDER_ACCEPTED')==3)
        pending=send(4)
        stop(p)
        call(ta,'devices/'+a,'DELETE')
        call(ta,'devices',status=401)
        def state(d):return c.execute('select state from broker_devices where device=%s',(d,)).fetchone()[0]
        wait(lambda:state(a)=='REVOCATION_FAILED')
        assert states(pending)['ntfy:'+a]=='CANCELLED'
        stop(watch);stop(api);stop(worker)
        p=broker()
        for task in [('server',),('worker',),('broker','watch')]:start(ctl,*task)
        wait(lambda:state(a)=='BROKER_REVOKED')
        assert poll(aa) in (401,403) and poll(bb)==200
        e=send(0)
        wait(lambda:states(e)=={'inapp':'PROVIDER_ACCEPTED','ntfy:'+b:'PROVIDER_ACCEPTED'})
        print('PASS ACL isolation, dual acceptance, offline revoke, pending cancellation, restart, broker denial, B only',flush=True)
        d,td,dd=device()
        assert poll(dd)==200
        c.execute('update credentials set expires=now() where device=%s',(d,))
        wait(lambda:state(d)=='BROKER_REVOKED')
        assert poll(dd) in (401,403)
        from concurrent.futures import ThreadPoolExecutor
        with ThreadPoolExecutor(4) as pool:
            pending_calls=[pool.submit(send,0) for _ in range(12)]
            call(tb,'devices/all','DELETE')
            for future in pending_calls:future.result()
            print("PASS concurrent intake at logout")
        wait(lambda:state(b)=='BROKER_REVOKED')
        assert poll(bb) in (401,403)
        print('PASS re-enrollment, expiry, logout all and actual broker denial')
    finally:
        for p in procs:
            if p.poll() is None:stop(p)
