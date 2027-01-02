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
import yaml,jsonschema
spec=yaml.safe_load(open("openapi.yaml"))
app,_,k=cli('app','create',org,'boundaries','testing','mail.received')
_,dev,u=cli('device',app,'alice')
items=[dict(event_id=str(i),recipient=dict(user_id='alice'),type='mail.received',resource_id='item',priority=['LOW','NORMAL','HIGH','URGENT','CRITICAL'][i%5],category='communication') for i in range(55)]
for v in items:jsonschema.validate(v,spec['components']['schemas']['Event'])
result=call(k,'events/batch',items,202)
jsonschema.validate(result,spec['paths']['/events/batch']['post']['responses']['202']['content']['application/json']['schema'])
assert len(result['ids'])==55
for _ in range(60):
 if call(u,"notifications/unread-count")["count"]==55: break
 time.sleep(.2)
a=call(u,'notifications');b=call(u,'notifications?offset=50')
assert len(a)==50 and len(b)==5 and len({i['id'] for i in a+b})==55
assert sorted({i['priority'] for i in a+b})==[1,2,3,4,5]
for bad in [dict(items[0],priority='UNDEFINED'),dict(items[0],ttl_seconds=-5),dict(items[0],type='bad type'),dict(items[0],token='x')]:
 assert not jsonschema.Draft7Validator(spec['components']['schemas']['Event']).is_valid(bad)
 r=call(k,'events',bad,400)
 jsonschema.validate(r,spec['paths']['/events']['post']['responses']['default']['content']['application/json']['schema'])
call(k,'events/batch',items*2,400)
assert len(call(u,'notifications?offset=100'))==0
_,_,probe=cli('device',app,'probe')
if time.time()%60>30:time.sleep(61-time.time()%60)
with requests.Session() as s:
 for i in range(601):
  r=s.get(base.replace(':8080',':8082')+'devices' if i%2 else base+'devices',headers={'Authorization':'Bearer '+probe},timeout=3)
  assert r.status_code==(429 if i==600 else 200),(i,r.status_code)
print('PASS schema samples, five priorities, 55 unique paged entries and request 601 rejected')
