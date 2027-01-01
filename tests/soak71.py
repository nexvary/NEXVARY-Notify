"""Synthetic tenant workload for a dedicated loopback database only."""
import hashlib, os, secrets, requests, psycopg
from urllib.parse import urlparse

class Workload:
    def __init__(self,run):
        url=urlparse(os.environ['DATABASE_URL'])
        if url.hostname!='127.0.0.1' or not url.path.startswith('/phase'):
            raise ValueError('dedicated loopback phase database required')
        self.db=psycopg.connect(os.environ['DATABASE_URL'],autocommit=True)
        self.session=requests.Session()
        self.run=run
        self.sent=0
        self.tokens=[secrets.token_hex(32) for _ in range(71)]
        with self.db.transaction():
            if self.db.execute('select exists(select from apps)').fetchone()[0]:
                raise RuntimeError('use a new empty migrated database')
            self.db.execute("""insert into apps(org,product,env,allowed) select 'org'||i%10,'app'||i,'testing',
                array['mail.received'] from generate_series(0,70)i""")
            self.ids=[r[0] for r in self.db.execute('select id from apps order by substr(product,4)::int')]
            self.db.execute("""insert into members(app,uid) select id,'u'||i from generate_series(0,999)i join apps on product='app'||i%71""")
            self.db.execute("""insert into credentials(digest,app,uid,role,expires)
                select encode(sha256(gen_random_uuid()::text::bytea),'hex'),app,uid,'device',now()+interval '26 hours'
                from members cross join generate_series(1,2)""")
            self.db.cursor().executemany("""insert into credentials(digest,app,role,expires)
                values(%s,%s,'sender',now()+interval '26 hours')""",[(hashlib.sha256(k.encode()).hexdigest(),a) for k,a in zip(self.tokens,self.ids)])
    def tick(self,seq,done):
        if not done:
            # Ten-second pulses cycle all 71 applications, including quiet tenants.
            for j in range(8):
                i=(seq*8+j)%71
                count=1 if j else [2,8,32,50][seq%4]
                events=[dict(event_id=f'{self.run}-{seq}-{j}-{k}',type='mail.received',resource_id='probe',
                             recipient={'user_id':'u'+str(i+71*((seq+k)%((999-i)//71+1)))},
                             priority=['LOW','CRITICAL'][k%2]) for k in range(count)]
                r=self.session.post('http://127.0.0.1:8080/api/v1/events/batch',json=events,
                    headers={'Authorization':'Bearer '+self.tokens[i]},timeout=4,allow_redirects=False)
                if r.status_code!=202 or len(set(r.json()['ids']))!=count:raise RuntimeError('admission')
                self.sent+=count
        total,accepted,ack=self.db.execute('select count(*),count(accepted),count(ack) from events').fetchone()
        pending,expired,cancelled,stale=self.db.execute("""select count(*) filter(where state in ('QUEUED','RETRYING','PROCESSING')),
            count(*) filter(where state='EXPIRED'),count(*) filter(where state='CANCELLED'),
            count(*) filter(where state='PROCESSING' and due<now()) from jobs""").fetchone()
        if total!=self.sent or (done and (pending or total!=accepted or stale)):raise RuntimeError('reconciliation')
        return dict(admitted=total,inbox=accepted,ack=ack,pending=pending,expired=expired,cancelled=cancelled,stale=stale)
