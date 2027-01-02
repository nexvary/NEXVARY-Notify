"""Fresh phase database only. Start API on 8082 without worker. Emit per-app measurements."""
import csv,sys,threading,concurrent.futures as cf
import os,time,uuid,hashlib,subprocess,psycopg,requests
from urllib.parse import urlparse
db=urlparse(os.environ['DATABASE_URL'])
assert db.hostname=='127.0.0.1' and db.path.startswith('/phase') and os.environ['LAB_PORT']=='8082'
out=csv.writer(sys.stdout,lineterminator='\n')
out.writerow('case app shard events accepted eps p50_ms p95_ms p99_ms max_ms pending retries failures expired start_ms max_api_ms'.split())
def report(tag,apps,stats):
    rows=c.execute("""select product,e.app%%4,count(*),count(e.accepted),
    count(e.accepted)/nullif(extract(epoch from max(e.accepted)-min(e.created)),0),
    percentile_cont(array[.5,.95,.99,1]) within group(order by extract(epoch from e.accepted-e.created)*1000),
    count(*) filter(where j.state='QUEUED'),sum(greatest(j.attempt-1,0)),count(*) filter(where j.state like 'FAILED%%'),count(*) filter(where j.state='EXPIRED')
    from events e join jobs j on j.event=e.id join apps a on a.id=e.app
    where e.app=any(%s) group by product,e.app order by e.app""",(apps,)).fetchall()
    assert len(rows)==len(apps)
    for row,t in zip(rows,stats):
        assert row[2]==row[3]
        out.writerow([tag,*row[:4],round(row[4],2),*[round(v,3) for v in row[5]],*row[6:],*t])
with psycopg.connect(os.environ['DATABASE_URL'],autocommit=True) as c:
    if len(sys.argv)>1:
        ids=[r[0] for r in c.execute('select id from apps order by id')]
        assert len(ids)==71
        report('A',ids,[('','')]*71)
        sys.exit()
    for tag in 'BCDEFGH':
        run=uuid.uuid4().hex
        with c.transaction():
            n=284 if tag=='H' else 71
            c.execute("insert into apps(org,product,env,allowed) select %s,'app'||i::text,'testing',array['mail.received'] from generate_series(1,%s)i",(run,n))
            ids=[r[0] for r in c.execute('select id from apps where org=%s order by id',(run,))][::4 if tag=='H' else 1]
            assert len(ids)==71
            c.execute("insert into members(app,uid) select unnest(%s::int[]),'member'",(ids,))
            c.execute("insert into credentials(app,uid,digest,role,expires) select app,uid,gen_random_uuid()::text,'device',now()+interval '1 hour' from members where app=any(%s)",(ids,))
            keys=[uuid.uuid4().hex for _ in ids]
            c.cursor().executemany("insert into credentials(app,digest,role,expires) values(%s,%s,'sender',now()+interval '1 hour')",[(a,hashlib.sha256(k.encode()).hexdigest()) for a,k in zip(ids,keys)])
        gate=threading.Barrier(71)
        def send(i):
            size=(1000 if i==0 else 20) if tag=='D' else 100
            samples=[]
            with requests.Session() as client:
                gate.wait(timeout=10)
                start=time.monotonic()
                for j in range(0,size,20):
                    if tag=='F' and i%2:time.sleep(.15)
                    batch=[dict(type='mail.received',event_id=str(k),resource_id='sample',recipient={'user_id':'member'},priority='CRITICAL' if (tag=='E' and j==60 or tag=='B' and i%2) else 'NORMAL') for k in range(j,j+20)]
                    begin=time.monotonic()
                    r=client.post('http://127.0.0.1:8082/api/v1/events/batch',json=batch,headers={'Authorization':'Bearer '+keys[i]},timeout=20)
                    assert r.status_code==202,r.status_code
                    samples.append(time.monotonic()-begin)
            return start,max(samples)
        def worker():return subprocess.Popen([os.environ['CTL'],'worker'])
        w=worker()
        try:
            with cf.ThreadPoolExecutor(71) as pool:
                futures=[pool.submit(send,i) for i in range(71)]
                if tag=='G':
                    time.sleep(.25);w.terminate();w.wait();time.sleep(.4);w=worker()
                times=[f.result() for f in futures]
            for _ in range(150):
                if not c.execute('select count(*) from events where app=any(%s) and accepted is null',(ids,)).fetchone()[0]:break
                time.sleep(.1)
            assert w.poll() is None
            report(tag,ids,[(round(1000*(a-min(times)[0]),2),round(1000*b,2)) for a,b in times])
            sys.stdout.flush()
        finally:
            w.terminate();w.wait()
