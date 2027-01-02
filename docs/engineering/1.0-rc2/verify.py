import csv
from pathlib import Path
from collections import Counter

def read(file):
    with open(file+'.csv') as f: rows=list(csv.DictReader(f))
    result={r['ID']:r for r in rows}
    assert len(rows)==len(result)
    return result

old=read('../1.0/ACCEPTANCE')
prev=read('../1.0-rc1/ACCEPTANCE')
now=read('ACCEPTANCE')
assert len(now)==118 and now.keys()==old.keys()==prev.keys()
assert read('REMAINING')=={k:r for k,r in now.items() if r['Status']!='VERIFIED'}
proof={'CX-003':'remote idempotency','MAIL-003':'45 assertions','SEC-004':'dual API sustained','INSTALL-003':'worker round trip'}
closed=set()
for k,r in now.items():
    for col in ('Requirement','Acceptance Criterion'):assert r[col]==old[k][col]
    assert r['Previous Status']==prev[k]['Status']
    if r['Status']=='VERIFIED' and r['Previous Status']!='VERIFIED':
        closed.add(k)
        log=Path(r['Evidence'].split()[0]).read_text()
        assert proof[k] in log and ('PASS' in log or 'OK (' in log)
assert closed==proof.keys()
for file,n in [('before.txt',10000),('after.txt',10000),('stress.txt',100000)]:
    text=Path(file).read_text()
    apps=[line.split('|') for line in text.splitlines() if line.startswith('app') and '|' in line]
    assert len(apps)==len({a[0] for a in apps})==71
    assert sum(int(a[1]) for a in apps)==n and all(r[1]==r[2] for r in apps)
    assert f'{n}|{n}|{n}|' in text and f'PROVIDER_ACCEPTED|{n}|0' in text
print(Counter(r['Status'] for r in now.values()))
