import csv
from pathlib import Path
from collections import Counter

def read(name):
    rows=list(csv.DictReader(open(name+'.csv')))
    data={r['ID']:r for r in rows}
    assert len(data)==len(rows)
    return data

old=read('../1.0/ACCEPTANCE')
prior=read('../1.0-rc2/ACCEPTANCE')
now=read('ACCEPTANCE')
todo=read('REMAINING')
assert old.keys()==prior.keys()==now.keys() and len(now)==118
assert read('../1.0-rc2/REMAINING').keys()=={k for k,r in prior.items() if r['Status']!='VERIFIED'}
assert len(read('../1.0-rc2/REMAINING'))==29
proof={'DEVICE-003':['PASS concurrent intake at logout','PASS ACL isolation','actual broker denial'],'SDK-005':['PASS Android API 35 TLS subscription']}
closed=set()
for k,r in now.items():
    assert r['Original Requirement']==old[k]['Requirement'] and r['Original Acceptance Criterion']==old[k]['Acceptance Criterion']
    assert r['Previous Status']==prior[k]['Status']
    if r['Current Status']=='VERIFIED' and r['Previous Status']!='VERIFIED':
        assert k in proof and r['Evidence']=='checks.txt' and r['Previous Status']=='PARTIAL'
        assert all(x in Path(r['Evidence']).read_text() for x in proof[k])
        assert r['Commit SHA']=='538ab4a1fbb3d0810618827e2d267a980f247470'
        closed.add(k)
    if k in todo:assert r['Remaining Work'] and r['Blocking Reason']
assert closed==proof.keys()
assert todo=={k:r for k,r in now.items() if r['Current Status']!='VERIFIED'}
assert not any(r['Previous Status']=='VERIFIED' for r in todo.values())
assert len(todo)==27 and round((118-len(todo))*100/118,2)==77.12
fair=list(csv.DictReader(open('FAIRNESS.csv')))
assert Counter(r['case'] for r in fair)=={k:71 for k in 'ABCDEFGH'}
assert all(r['accepted']==r['events'] and r['pending']=='0' for r in fair)
print('PASS 118 original rows, 29 reviewed, 89 inherited, 2 new, 0 reopened, 27 remaining, 91/118 = 77.12%, 568 app measurements')
