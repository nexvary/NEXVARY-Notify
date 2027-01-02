"""Disposable PostgreSQL lab only, using the earlier RC1 and RC2 executables."""
import os, subprocess as sp, psycopg, concurrent.futures as cf
base='postgres://postgres@127.0.0.1:55432/'
rc1,rc2,rc3=[os.environ[x] for x in ('RC1','RC2','CTL')]
def invoke(exe,*args,ok=True):
    r=sp.run([exe,*args],capture_output=True,text=True,timeout=30)
    assert (r.returncode==0)==ok,(args,r.stderr[:150])
    return r
def init(name):
    assert name.startswith('phase3') and name.isalnum()
    with psycopg.connect(base+'postgres?sslmode=disable',autocommit=True) as admin:
        admin.execute('create database '+name)
    os.environ['DATABASE_URL']=base+name+'?sslmode=disable'
    return psycopg.connect(os.environ['DATABASE_URL'],autocommit=True)
def check(c):
    invoke(rc3,'migration','verify')
    assert c.execute("select count(*) from schema_history").fetchone()==(5,)
    assert c.execute("select tgname from pg_trigger where tgrelid='jobs'::regclass and not tgisinternal order by 1").fetchall()==[('job_insert_trace',),('job_update_trace',)]
with init('phase3301') as c:
    invoke(rc3,'upgrade','--dry-run')
    with cf.ThreadPoolExecutor(2) as pool:list(pool.map(lambda _:invoke(rc3,'migrate'),range(2)))
    check(c)
    invoke(rc3,'rollback','--dry-run','2',ok=False)
    invoke(rc3,'rollback','--dry-run','3')
    c.execute('update schema_registry set min_worker=4')
    invoke(rc3,'worker',ok=False)
    c.execute('update schema_registry set min_worker=3')
    c.execute("update schema_history set checksum='bad' where version=4")
    invoke(rc3,'migrate',ok=False)
    print('PASS clean concurrent install, rollback gate, incompatible worker and checksum failure')
for i in range(2):
    with init('phase330'+str(i+2)) as c:
        if i==0:invoke(rc1,'migrate')
        invoke(rc2,'migrate')
        c.execute("create table broker_devices(blocker int)")
        invoke(rc3,'migrate',ok=False)
        assert c.execute("select to_regclass('schema_history')").fetchone()==(None,)
        c.execute('drop table broker_devices')
        invoke(rc3,'migrate')
        invoke(rc3,'migrate')
        assert 'legacy job_trace' in invoke(rc1,'migrate',ok=False).stderr
        assert 'legacy job_trace' in invoke(rc2,'migrate',ok=False).stderr
        check(c)
        print('PASS prior generation',i+1,'DDL fault rollback, repeated upgrade and both obsolete migrators rejected')
