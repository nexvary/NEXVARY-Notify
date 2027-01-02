"""One hot producer vs seventy small ones on an idle, dedicated RC2 lab."""
import os,time,uuid,hashlib,subprocess,psycopg,requests
from urllib.parse import urlparse
db=urlparse(os.environ['DATABASE_URL'])
assert db.hostname=='127.0.0.1' and db.path.startswith('/phase')
run=uuid.uuid4().hex
with psycopg.connect(os.environ['DATABASE_URL'],autocommit=True) as c:
    with c.transaction():
        c.execute("insert into apps(org,product,env,allowed) select %s||i::text,'lab','testing',array['mail.received'] from generate_series(1,71)i",(run,))
        ids=[r[0] for r in c.execute('select id from apps where org like %s order by id',(run+'%',))]
        assert len(ids)==71
        c.execute("insert into members(app,uid) select unnest(%s::int[]),'member'",(ids,))
        c.execute("insert into credentials(app,uid,digest,role,expires) select app,uid,gen_random_uuid()::text,'device',now()+interval '1 hour' from members where app=any(%s)",(ids,))
        keys=[uuid.uuid4().hex for _ in ids]
        c.cursor().executemany("insert into credentials(app,digest,role,expires) values(%s,%s,'sender',now()+interval '1 hour')",[(a,hashlib.sha256(k.encode()).hexdigest()) for a,k in zip(ids,keys)])
    with requests.Session() as client:
        for i,key in enumerate(keys):
            for start in range(0,1000 if not i else 1,100):
                batch=[dict(type='mail.received',event_id=str(n),resource_id='sample',recipient={'user_id':'member'},priority='CRITICAL' if not i else 'LOW') for n in range(start,start+(100 if not i else 1))]
                r=client.post('http://127.0.0.1:8080/api/v1/events/batch',json=batch,headers={'Authorization':'Bearer '+key},timeout=8)
                assert r.status_code==202
    def count():
        return c.execute('select count(accepted) from events where app=any(%s)',(ids,)).fetchone()[0]
    assert count()==0
    with subprocess.Popen([os.environ['CTL'],'worker']) as w:
        try:
            for _ in range(200):
                if count()==1070:break
                time.sleep(.1)
            assert count()==1070
            ranks=[r[0] for r in c.execute('select (select count(*) from events h where h.app=%s and h.accepted<s.accepted) from events s where s.app=any(%s)',(ids[0],[a for a in ids[1:] if a%4==ids[0]%4]))]
            assert ranks and max(ranks)<=16,ranks
            print('PASS 1000 critical vs 70 low-priority singletons, 1070 accepted, same-shard peers',len(ranks),'worst preceding hot jobs',max(ranks))
        finally:w.terminate()
