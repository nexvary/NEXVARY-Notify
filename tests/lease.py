"""Kill a disposable worker while its own synthetic webhook is being processed.
Requires a dedicated lab with no other workers and LAB_HOOK_TOKEN on API and worker.
"""
import os,time,threading,subprocess as sp,http.server,requests,uuid
ctl=os.environ['CTL']
url=os.environ['NEXVARY_NOTIFY_URL']+'/api/v1/'
assert url.startswith('http://127.0.0.1:') and os.environ['LAB_HOOK_TOKEN']
def cli(*args):return sp.check_output([ctl,*args],text=True).split()
app,_,token=cli('app','create',uuid.uuid4().hex,'lease','testing','mail.received')
cli('device',app,'alice')
headers={'Authorization':'Bearer '+token}
started=threading.Event()
visits=[]
class Handler(http.server.BaseHTTPRequestHandler):
 def log_message(self,*args):pass
 def do_POST(self):
  assert self.headers['Authorization']=='Bearer '+os.environ['LAB_HOOK_TOKEN']
  visits.append(time.monotonic())
  if len(visits)==1:
   started.set()
   time.sleep(4)
   return
  self.send_response(204)
  self.end_headers()
srv=http.server.ThreadingHTTPServer(('127.0.0.1',8093),Handler)
threading.Thread(target=srv.serve_forever,daemon=True).start()
data=dict(type='mail.received',event_id='lease',recipient=dict(user_id='alice'),resource_id='r')
i=requests.post(url+'events',headers=headers,json=data,timeout=5).json()['ids'][0]
w=sp.Popen([ctl,'worker'])
try:
 assert started.wait(6)
 w.kill();w.wait()
 w=sp.Popen([ctl,'worker'])
 time.sleep(22)
 rows=requests.get(url+'events/'+i,headers=headers,timeout=5).json()
 assert len(visits)==2 and visits[1]-visits[0]>18
 assert all(j['state']=='PROVIDER_ACCEPTED' for j in rows)
 assert {j['channel']:j['attempt'] for j in rows}=={'inapp':1,'webhook':2}
 print("PASS interrupted lease, external redelivery after %.2fs, single inbox acceptance"%(visits[1]-visits[0]))
finally:
 w.terminate();w.wait();srv.shutdown()
