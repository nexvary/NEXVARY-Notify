"""Offline PostgreSQL round-trip of a quiescent disposable lab, never starts workers."""
import subprocess as sp,sys,time,uuid,tempfile,re
src=sys.argv[1]
assert re.fullmatch('phase3[0-9]+',src)
dst='restore_rc3_'+uuid.uuid4().hex[:10]
def pg(*args,**kw):return sp.run(['docker','exec','-i','pg',args[0],'-U','postgres',*args[1:]],check=True,**kw)
def inventory(db):
    return pg('psql','-XAtq',db,'-c',"""select count(*),count(accepted),md5(string_agg(id::text||coalesce(accepted::text,''),',' order by id)) from events;
    select state,count(*) from jobs group by state order by state;
    select count(*) from credentials where revoked;
    select version from schema_registry;""",stdout=sp.PIPE).stdout
before=inventory(src)
with tempfile.TemporaryFile() as f:
    t=time.monotonic()
    pg('pg_dump','-Fc',src,stdout=f)
    print('dump_seconds',round(time.monotonic()-t,3),'bytes',f.tell())
    f.seek(0)
    t=time.monotonic()
    pg('createdb',dst)
    pg('pg_restore','--exit-on-error','-d',dst,stdin=f)
    assert inventory(dst)==before
    print('restore_and_check_seconds',round(time.monotonic()-t,3))
    print(before.decode(),'PASS event digest, acceptance, queue counts, revoked count and registry')
