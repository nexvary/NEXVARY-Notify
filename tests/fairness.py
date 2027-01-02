"""Disposable database only. Stop own worker before seeding two backlogs."""
import os,requests,time,uuid,subprocess as sp,concurrent.futures as cf
base=os.getenv('NEXVARY_NOTIFY_URL','http://127.0.0.1:8080')+'/api/v1/'
assert base.startswith('http://127.0.0.1:')
def cli(*args):
 return sp.check_output([os.getenv('CTL','notifyctl'),*args],text=True).split()
def call(k,path,data=None,status=200,method=None):
 r=requests.request(method or ('POST' if data is not None else 'GET'),base+path,json=data,headers={'Authorization':'Bearer '+k},timeout=5)
 assert r.status_code==status,(path,r.status_code,r.text)
 assert 'Request-ID' in r.headers
 return r.json()
org=uuid.uuid4().hex
def sql(q):
 db=os.environ['LAB_DB']
 assert db.startswith('phase') and db.isalnum()
 return sp.check_output(['docker','exec','-i','pg','psql','-XAtq','-v','ON_ERROR_STOP=1','-U','postgres','-d',db],input=q,text=True).strip()
import collections
pair=[]
for i in range(5):
 a,_,s=cli('app','create',org,'load'+str(i),'testing','mail.received')
 cli('device',a,'alice')
 pair.append((a,s))
a,b=pair[0],pair[4]
assert int(a[0])%4==int(b[0])%4
def item(i):
 return dict(event_id='k'+str(i),type='mail.received',recipient={'user_id':'alice'},resource_id='sample',priority=['LOW','NORMAL','HIGH','URGENT','CRITICAL'][i%5])
for i in range(0,1000,100):call(a[1],'events/batch',[item(j) for j in range(i,i+100)],202)
small=call(b[1],'events',item(1),202)['ids'][0]
assert sql('select count(accepted) from events where app='+a[0])=='0'
worker=sp.Popen([os.environ['CTL'],'worker'])
try:
 for _ in range(50):
  if sql('select count(accepted) from events where app='+a[0])=='1000':break
  time.sleep(.2)
 n=int(sql(f"select count(*) from events where app={a[0]} and accepted<(select accepted from events where id='{small}')"))
 assert n<=16,n
 assert sql(f"select count(accepted) from events where app in ({a[0]},{b[0]})")=='1001'
 print('PASS same shard small app serviced with',n,'large-app rows accepted before it')
finally:
 worker.terminate();worker.wait()
