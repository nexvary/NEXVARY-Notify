import hashlib,json,tempfile,unittest
from pathlib import Path
from verify_soak import verify

class Continuity(unittest.TestCase):
    def test_evidence(self):
        with tempfile.TemporaryDirectory() as tmp:
            p=Path(tmp)/'simulated'
            rows=[]
            prev=''
            for n in range(31):
                line=json.dumps(dict(seq=n,elapsed=n*10,run='simulation',commit='a',binary='b',config='c',duration=300,prior=prev,complete=n==30))+'\n'
                prev=hashlib.sha256(line.encode()).hexdigest()
                rows.append(line)
            p.write_text(''.join(rows))
            verify(p,prev,300)
            for bad in (rows[:-1],rows[:3]+rows[2:],rows[:4]+rows[5:],[rows[0].replace('simulation','edited')]+rows[1:]):
                p.write_text(''.join(bad))
                with self.assertRaises(ValueError):verify(p,prev,300)
if __name__=='__main__':unittest.main()
