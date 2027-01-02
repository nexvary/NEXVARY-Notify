"""Isolated copy of a populated RC1 benchmark database. No production connections."""
import time,os,subprocess as sp,psycopg
from urllib.parse import urlparse
url=os.environ['DATABASE_URL']
u=urlparse(url)
assert u.hostname=='127.0.0.1' and u.path.startswith('/phase')
old,new=os.environ['PRIOR_CTL'],os.environ['CTL']
def run(exe,*args):
    return sp.run([exe,*args],capture_output=True,text=True,timeout=45)
with psycopg.connect(url,autocommit=True) as db:
    def query(sql):return db.execute(sql).fetchall()
    def snapshot():
        return query('select count(*),count(accepted),count(distinct external_id),(select count(*) from history),(select count(*) from jobs) from events')
    before=snapshot()
    assert before==[(10000,10000,10000,50000,10000)],before
    assert query("select count(*) from pg_trigger where tgname='job_trace'")==[(1,)]
    # A conflicting return type makes CREATE OR REPLACE fail after DROP TRIGGER.
    db.execute("create function job_insert_history() returns int language sql as 'select 1'")
    result=run(new,'migrate')
    assert result.returncode and 'return type' in result.stderr
    assert query("select count(*) from pg_trigger where tgname='job_trace'")==[(1,)]
    assert snapshot()==before
    db.execute('drop function job_insert_history()')
    print('PASS injected DDL failure rolled back trigger drop and retained all history')
    for _ in range(2):
        assert run(new,'migrate').returncode==0 and snapshot()==before
    # Roll back the executable alone. Reapplying old DDL would add the old trigger.
    for index,exe in enumerate([new,old,new]):
        key='compat'+str(index)
        event=query(f"""insert into events(app,uid,external_id,kind,resource,priority,expires)
        select app,uid,'{key}',kind,resource,priority,now()+interval '1 hour' from events limit 1 returning id""")[0][0]
        db.execute("insert into jobs(event,channel,due,partition_id,urgency) select id,'inapp',now(),app,priority from events where id=%s",(event,))
        worker=sp.Popen([exe,'worker'])
        try:
            for _ in range(100):
                if db.execute("select accepted is not null from events where id=%s",(event,)).fetchone()[0]:break
                time.sleep(.1)
            states=[r[0] for r in db.execute("select state from history where event=%s order by seq",(event,))]
            assert states==['RECEIVED','VALIDATED','QUEUED','PROCESSING','PROVIDER_ACCEPTED'],states
        finally:
            worker.terminate()
            worker.wait()
    assert snapshot()==[(10003,10003,10003,50015,10003)]
    print('PASS repeated upgrade, RC2/previous/RC2 worker round trip and one ordered history per job',snapshot())
