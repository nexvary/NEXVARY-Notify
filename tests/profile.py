"""Linux native server and worker sampler. No payloads or secrets recorded."""
import time,os,sys
hz=os.sysconf('SC_CLK_TCK')
prev={}
print('monotonic_s,pid,cpu_percent,rss_kib',flush=True)
while True:
 for pid in sys.argv[1:]:
  with open('/proc/'+pid+'/stat') as f:s=f.read().split()
  ticks=int(s[13])+int(s[14]);now=time.monotonic()
  if pid in prev:
   t,v=prev[pid]
   print('%.3f,%s,%.1f,%d'%(now,pid,100*(ticks-v)/hz/(now-t),int(s[23])*os.sysconf('SC_PAGE_SIZE')//1024),flush=True)
  prev[pid]=now,ticks
 time.sleep(.5)
