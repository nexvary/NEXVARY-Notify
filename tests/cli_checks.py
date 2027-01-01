import os,tempfile,subprocess,json,pathlib
ctl=os.getenv('CTL','notifyctl')
with tempfile.TemporaryDirectory() as root:
 os.chdir(root)
 def check(*args,ok=True):
  p=subprocess.run([ctl,*args],capture_output=True,text=True)
  assert (p.returncode==0)==ok,(args,p.stderr)
  return p.stdout
 for marker,sdk in [('artisan','php'),('settings.gradle.kts','kotlin'),('package.json','typescript')]:
  f=pathlib.Path(marker);f.touch()
  opt=pathlib.Path('notify.env.example')
  assert 'sdk/'+sdk in check('integrate','--dry-run') and not opt.exists()
  check('integrate','--apply')
  check('integrate','--apply',ok=False)
  check('integrate','--apply','--undo')
  assert not opt.exists()
  opt.write_text('custom')
  check('integrate','--undo','--apply',ok=False)
  assert opt.read_text()=='custom'
  opt.unlink();f.unlink()
 file=pathlib.Path('template.json')
 sample=dict(version=1,template='balance_low',locale='ar')
 file.write_text(json.dumps(sample))
 assert 'الرصيد' in check('template','validate',str(file))
 for bad in [dict(sample,version=2),dict(sample,customer='abc'),dict(sample,template='none')]:
  file.write_text(json.dumps(bad))
  check('template','validate',str(file),ok=False)
 print('PASS template controls and three project configuration lifecycles')
