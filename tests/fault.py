"""Use only on a disposable native lab DB. Inject SQLSTATE 53100 for one test application."""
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
app,_,k=cli('app','create',org,'fault','testing','mail.received')
_,_,u=cli('device',app,'alice')
event=dict(event_id='capacity',recipient=dict(user_id='alice'),resource_id='x',type='mail.received')
sql(f"""create function simulate_full_{app}() returns trigger language plpgsql as $$
begin raise exception 'synthetic capacity' using errcode='53100';end $$;
create trigger simulate_full_{app} before insert on jobs for each row when(new.partition_id={int(app)}) execute function simulate_full_{app}();""")
try:
 call(k,'events',event,503)
 assert sql('select count(*) from events where app='+app)=='0'
finally:
 sql(f'drop trigger simulate_full_{app} on jobs; drop function simulate_full_{app}()')
call(k,'events',event,202)
time.sleep(.5)
assert len(call(u,'notifications'))==1
print('PASS injected storage-full SQL error rolls back admission and retry succeeds once')
sql(f"""create function simulate_commit_{app}() returns trigger language plpgsql as $$
begin raise exception 'synthetic deferred failure' using errcode='40001';end $$;
create constraint trigger simulate_commit_{app} after insert on jobs deferrable initially deferred for each row when(new.partition_id={int(app)}) execute function simulate_commit_{app}();""")
event['event_id']='commit'
try:
 call(k,'events',event,503)
 assert sql("select count(*) from events where external_id='commit' and app="+app)=='0'
finally:
 sql(f'drop trigger simulate_commit_{app} on jobs; drop function simulate_commit_{app}()')
one=call(k,'events',event,202)
assert call(k,'events',event,202)['ids']==one['ids']
print('PASS deferred commit failure rolls back outbox and client retry is idempotent')
