"""Disposable DB, no concurrent workers. Requires ntfy v2.14 on PATH."""
import bcrypt, hashlib, os, requests, secrets, subprocess as sp, tempfile, time, uuid
from pathlib import Path

root = 'http://127.0.0.1:8091/'
api = 'http://127.0.0.1:8082/api/v1/'
def cli(*args):
    return sp.check_output(['notifyctl', *args], text=True).split()
def request(token, method, path, code=200, **kwargs):
    r=requests.request(method,api+path,headers={'Authorization':'Bearer '+token},timeout=5,**kwargs)
    assert r.status_code==code,(path,r.status_code)
    return r.json()
def topic(device):
    return 'nx-'+hashlib.sha256(f'{app}:{device}'.encode()).hexdigest()[:40]
def send(name,delay=0):
    event=dict(type='mail.received',recipient=dict(user_id='alice'),resource_id='item',event_id=name,delay_seconds=delay)
    return request(key,'POST','events',202,json=event)['ids'][0]
def check(event,expected):
    for _ in range(60):
        rows=request(key,'GET','events/'+event)
        if {j['channel']:j['state'] for j in rows}==expected:return
        time.sleep(.15)
    raise AssertionError([(j['channel'],j['state']) for j in rows])

app,_,key=cli('app','create',uuid.uuid4().hex,'acl','testing','mail.received')
_,a,ta=cli('device',app,'alice')
_,b,tb=cli('device',app,'alice')
passwords={u:secrets.token_hex(18) for u in ('notify','alicea','aliceb')}
users=''.join(f' - "{u}:{bcrypt.hashpw(p.encode(),bcrypt.gensalt(10)).decode()}:user"\n' for u,p in passwords.items())
with tempfile.TemporaryDirectory() as tmp:
    config=Path(tmp)/'server.yml'
    config.write_text(f"""listen-http: "127.0.0.1:8091"
base-url: "http://127.0.0.1:8091"
auth-file: "{tmp}/auth.db"
auth-default-access: deny-all
auth-users:
{users}auth-access:
 - "notify:nx-*:wo"
 - "alicea:{topic(a)}:ro"
 - "aliceb:{topic(b)}:ro"
web-root: disable
""")
    env=dict(os.environ,LAB_PORT='8082',NTFY_PASSWORD=passwords['notify'])
    procs=[]
    try:
        for cmd in [['ntfy','serve','--config',str(config)],['notifyctl','server'],['notifyctl','worker']]:
            procs.append(sp.Popen(cmd,env=env,stdout=sp.DEVNULL))
        time.sleep(2)
        assert all(p.poll() is None for p in procs)
        def poll(user,d):
            return requests.get(root+topic(d)+'/json?poll=1',auth=(user,passwords[user]),timeout=3).status_code
        assert poll('alicea',a)==poll('aliceb',b)==200
        assert poll('alicea',b)==poll('aliceb',a)==403
        ok='PROVIDER_ACCEPTED'
        both={'inapp':ok,'ntfy:'+a:ok,'ntfy:'+b:ok}
        check(send('both'),both)
        pending=send('pending',2)
        request(ta,'DELETE','devices/'+a)
        request(ta,'GET','devices',401)
        check(pending,{**both,'ntfy:'+a:'CANCELLED'})
        check(send('after'),{'inapp':ok,'ntfy:'+b:ok})
        request(tb,'DELETE','devices/all')
        request(tb,'GET','devices',401)
        print('PASS ntfy cross-topic ACL, A+B acceptance, pending A cancelled, B only, logout all')
    finally:
        for p in procs:p.terminate()
        for p in procs:p.wait()
