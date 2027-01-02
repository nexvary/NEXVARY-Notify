import os,sys,time,subprocess as sp,requests,concurrent.futures as cf,statistics,uuid,json
run=uuid.uuid4().hex[:10]
def sql(q):
 if os.getenv("LAB_DIRECT")=="1":
  import psycopg
  from urllib.parse import urlparse
  u=urlparse(os.environ["DATABASE_URL"])
  assert u.hostname=="127.0.0.1" and u.path=="/"+os.environ["LAB_DB"] and u.path.startswith("/phase")
  with psycopg.connect(os.environ["DATABASE_URL"]) as conn:
   c=conn.execute(q)
   while c.nextset():pass
   return "\n".join("|".join(map(str,r)) for r in c)

 return sp.check_output(['docker','exec','-i','pg','psql','-XAtq','-v','ON_ERROR_STOP=1','-U','postgres','-d',os.getenv('LAB_DB','postgres')],input=q.encode()).decode().strip()
N=int(sys.argv[1]);start=time.monotonic()
keys=sql(f"""
insert into apps(org,product,env,allowed) select '{run}-'||i%10,'app'||i,'testing',array['mail.received'] from generate_series(0,70)i;
insert into members(app,uid) select id,'u'||i from generate_series(0,999)i join apps on product='app'||i%71 and org like '{run}-%';
insert into credentials(digest,app,uid,role,expires) select encode(sha256(gen_random_uuid()::text::bytea),'hex'),app,uid,'device',now()+interval '1 day' from members join apps on id=app cross join generate_series(1,2) where org like '{run}-%';
with keys as materialized(select id,substr(product,4)::int n,gen_random_uuid()::text k from apps where org like '{run}-%'),ins as(insert into credentials(digest,app,role,expires) select encode(sha256(k::bytea),'hex'),id,'sender',now()+interval '1 day' from keys) select k from keys order by n;
""").splitlines()
assert len(keys)==71
def send(i):
 events=[dict(event_id=run+str(n),type='mail.received',recipient={'user_id':'u'+str(i+71*((n//71)%((999-i)//71+1)))},resource_id='r'+str(n),priority=['LOW','CRITICAL'][n%2]) for n in range(i,N,71)]
 samples=[]
 with requests.Session() as s:
  for j in range(0,len(events),50):
   t=time.monotonic()
   r=s.post(('http://127.0.0.1:8082' if os.getenv('LAB_PORT')=='8082' else 'http://127.0.0.1:8080')+'/api/v1/events/batch',headers={'Authorization':'Bearer '+keys[i]},json=events[j:j+50],timeout=15)
   assert r.status_code==202,r.text
   samples.append((time.monotonic()-t)*1000)
 return samples
t=time.monotonic()
with cf.ThreadPoolExecutor(10) as pool: samples=sum(pool.map(send,range(71)),[])
elapsed=time.monotonic()-t
where=f" from events e join apps a on e.app=a.id where a.org like '{run}-%'"
print('run',run,'setup_s',t-start,'ingress_eps',N/elapsed,'batch_ms_p50_95_99',[sorted(samples)[int(len(samples)*p)] for p in [.5,.95,.99]],'pending',sql('select count(*)'+where+' and accepted is null'),flush=True)
for _ in range(1200):
 if int(sql('select count(accepted)'+where))==N:break
 time.sleep(.05)
print('end_to_end_eps',N/(time.monotonic()-t),'total,unique,accepted,delivery_ms_p50_95_99,db_bytes',sql("select count(*),count(distinct external_id),count(accepted),percentile_cont(array[.5,.95,.99]) within group(order by extract(epoch from accepted-created)*1000),pg_database_size(current_database())"+where))
print(sql("select state,count(*),sum(attempt-1) from jobs join events e on event=e.id join apps a on a.id=e.app where org like '"+run+"-%' group by state"))

dist=sql("select product,count(*),count(accepted),round(percentile_cont(.95) within group(order by extract(epoch from accepted-created)*1000)::numeric,2)"+where+" group by product order by product")
rows=[r.split('|') for r in dist.splitlines()]
assert len(rows)==71 and sum(int(r[1]) for r in rows)==N and all(r[1]==r[2] for r in rows)
p95=sorted(float(r[3]) for r in rows)
print('app_p95_min_median_max_ms',p95[0],p95[35],p95[-1])
print(dist)
