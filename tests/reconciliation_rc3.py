import os,uuid,requests,subprocess as sp,psycopg,time
from urllib.parse import urlparse
url=os.environ['DATABASE_URL']
assert urlparse(url).hostname=='127.0.0.1' and urlparse(url).path.startswith('/phase')
ctl=os.environ['CTL']
def cli(*a):return sp.check_output([ctl,*a],text=True).split()
def call(k,path,data=None,status=200):
    r=requests.request('POST' if data else 'GET','http://127.0.0.1:8082/api/v1/'+path,headers={'Authorization':'Bearer '+k},json=data,timeout=8)
    assert r.status_code==status,(r.status_code,path)
    return r.json()
app,_,sender=cli('app','create',uuid.uuid4().hex,'review','testing','mail.received')
admin=cli('admin',app)[-1]
_,device,token=cli('device',app,'alice')
cli('device',app,'alice')
event=call(sender,'events',dict(event_id='stable',type='mail.received',recipient=dict(user_id='alice'),resource_id='test'),202)['ids'][0]
with psycopg.connect(url,autocommit=True) as db:
    def dispatch(ch,receipt=None):
        lease=uuid.uuid4()
        with db.transaction():
            db.execute("insert into jobs(event,channel,due,partition_id,urgency,state,lease,dispatching) values(%s,%s,now()-interval '1 second',%s,3,'PROCESSING',%s,true)",(event,ch,app,lease))
            db.execute("insert into delivery_attempts(attempt_id,event,channel,app,receipt) values(%s,%s,%s,%s,%s)",(lease,event,ch,app,receipt))
        return str(lease)
    good=dispatch('smtp','positive_response')
    missing=dispatch('webhook')
    gone=dispatch('ntfy:'+device)
    cli('device','revoke',device)
    for _ in range(80):
        jobs={r['channel']:r['state'] for r in call(sender,'events/'+event)}
        if 'PROCESSING' not in jobs.values():break
        time.sleep(.1)
    assert jobs['smtp']=='PROVIDER_ACCEPTED' and jobs['webhook']=='UNKNOWN_RESULT'
    assert len(call(admin,'inventory')['uncertain'])==2
    def review(k,a,d,status):call(k,'reconciliation',dict(attempt_id=a,decision=d),status)
    review(sender,missing,'CONFIRM_ACCEPTED',403)
    review(admin,gone,'CONFIRM_NOT_SENT',409)
    review(admin,gone,'CANCEL',200)
    review(admin,missing,'CONFIRM_ACCEPTED',200)
    review(admin,missing,'CONFIRM_ACCEPTED',409)
    assert db.execute("select count(*) from audit where entity=any(%s::uuid[]) and action like 'review_%%'",([gone,missing],)).fetchone()[0]==2
    print('PASS positive evidence recovery, absent evidence held, revoked retry denied, admin-only cancellation/confirmation, duplicate decision rejected, audit count 2')
