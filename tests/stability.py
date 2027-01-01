"""Local synthetic probe. Log counts only and exit after the requested duration."""
import json,os,sys,requests,time,uuid
url=os.environ['NEXVARY_NOTIFY_URL']+'/api/v1/'
assert url.startswith('http://127.0.0.1:')
start=time.monotonic()
duration=int(sys.argv[1])
assert 0<duration<=86400
count=errors=0
with requests.Session() as client:
 client.headers.update(Authorization='Bearer '+os.environ['NEXVARY_NOTIFY_TOKEN'])
 while time.monotonic()-start<duration:
  t=time.monotonic()
  try:
   assert client.get(url+'ready',timeout=3).ok
   result=client.post(url+'events',json=dict(event_id=uuid.uuid4().hex,recipient=dict(user_id='alice'),type='mail.received',resource_id='stability'),timeout=3)
   eid=result.json()['ids'][0]
   time.sleep(1)
   assert client.get(url+'events/'+eid,timeout=3).json()[0]['state']=='PROVIDER_ACCEPTED'
   count+=1
  except Exception:
   errors+=1
  print(json.dumps(dict(elapsed=round(time.monotonic()-start),accepted=count,errors=errors)),flush=True)
  time.sleep(max(0,10-(time.monotonic()-t)))
print('COMPLETE',count,errors,flush=True)
sys.exit(int(errors>0))
