"""Local dual-API quota test. Dedicated synthetic scope on a disposable database."""
import os,subprocess,time,uuid,requests,psycopg,collections
from urllib.parse import urlparse

db=urlparse(os.environ['DATABASE_URL'])
assert db.hostname=='127.0.0.1' and db.path.startswith('/phase')
def cli(*args):
    return subprocess.check_output([os.environ['CTL'],*args],text=True).split()
org=uuid.uuid4().hex
app,_,sender=cli('app','create',org,'limits','testing','mail.received')
_,device,key=cli('device',app,'alice')
other,_,_=cli('app','create',uuid.uuid4().hex,'control','testing','mail.received')
control=cli('device',other,'alice')[-1]
sessions=[requests.Session(),requests.Session()]
def get(i,token):
    return sessions[i].get(f'http://127.0.0.1:{8080+2*i}/api/v1/devices',
      headers={'Authorization':'Bearer '+token},timeout=5)
with psycopg.connect(os.environ['DATABASE_URL'],autocommit=True) as c:
    # Hit each limit independently without saturating unrelated lab apps.
    for scope,limit in [('org:'+org,30000),('app:'+app,6000),('endpoint:'+app+':GET devices',4000),
                        ('member:'+app+':device:alice',1800)]:
        c.execute("insert into api_usage values(date_trunc('minute',now()),%s,%s) on conflict(bucket,scope) do update set hits=excluded.hits",(scope,limit-1))
        assert get(0,key).status_code==200
        assert get(1,key).status_code==429
        assert get(1,control).status_code==200
        c.execute('delete from api_usage where scope=%s',(scope,))
    print('PASS organization, app, endpoint and member counters shared, independent control admitted',flush=True)
    c.execute('delete from api_usage where scope=%s',('credential:'+device,))
    start=time.monotonic()
    counts=collections.Counter()
    for i in range(2400):
        r=get(i%2,key)
        assert r.status_code in (200,429)
        if r.status_code==429:assert 1<=int(r.headers['Retry-After'])<=60
        counts[r.status_code]+=1
        if i%100==0:assert get(1-i%2,control).status_code==200
        time.sleep(max(0,start+i*.032-time.monotonic()))
    buckets=c.execute("select hits from api_usage where scope=%s",('credential:'+device,)).fetchall()
    assert sum(r[0] for r in buckets)==2400
    assert counts[200]==sum(min(r[0],600) for r in buckets) and counts[429]>0
    print('PASS dual API sustained seconds',round(time.monotonic()-start,2),'accepted',counts[200],'limited',counts[429],'minute buckets',buckets)
