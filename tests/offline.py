import tempfile,os
from outbox import Outbox
with tempfile.TemporaryDirectory() as d:
 path=d+'/events'
 q=Outbox(path,'sandbox/testing')
 for i in range(2):
  q.enqueue('retry-local','mail.received','alice','sample')
 base=os.environ['NEXVARY_NOTIFY_URL']
 os.environ['NEXVARY_NOTIFY_URL']='http://127.0.0.1:1'
 assert q.flush()==0
 os.environ['NEXVARY_NOTIFY_URL']=base
 assert Outbox(path,'sandbox/other').flush()==0
 assert Outbox(path,'sandbox/testing').flush()==1
 assert q.flush()==0
print('PASS offline restart, environment separation and retry')
