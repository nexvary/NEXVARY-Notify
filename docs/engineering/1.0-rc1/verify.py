from pathlib import Path
import csv,collections
def read(name):
    with open(name+'.csv') as f:rows=list(csv.DictReader(f))
    result={r['ID']:r for r in rows}
    assert len(result)==len(rows)
    return result
before=read('../1.0/ACCEPTANCE')
after=read('ACCEPTANCE')
assert before.keys()==after.keys() and len(after)==118
assert read('REMAINING')=={k:r for k,r in after.items() if r['Status']!='VERIFIED'}
assert len(read('../1.0/REMAINING'))==34
for k,r in after.items():
    assert r['Previous Status']==before[k]['Status']
    for col in ['Requirement','Acceptance Criterion']:assert r[col]==before[k][col]
    if r['Status']=='VERIFIED' and r['Previous Status']!='VERIFIED':
        assert k=='PERF-004'
        for path in r['Evidence'].split():assert Path(path).stat().st_size
        apps=list(csv.DictReader(open('fairness.csv')))
        assert len(apps)==71 and len({a['org'] for a in apps})==10
        assert sum(int(a['events']) for a in apps)==100000 and all(a['accepted']==a['events'] for a in apps)
        samples=list(csv.DictReader(open('host.csv')))
        assert len(samples)>2 and all(float(r['postgres_rss_kib'])>0 for r in samples)
        assert '1000|1000|1000|' in Path('profile-run.txt').read_text()
print(collections.Counter(r['Status'] for r in after.values()))
