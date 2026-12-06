# SPDX-License-Identifier: AGPL-3.0-only
import tempfile,shutil,sqlite3
import os,pty,fcntl,termios,struct,subprocess,time,select,re,json,statistics,platform,signal
from pathlib import Path
repo=Path(__file__).resolve().parent.parent
(repo/'.tools').mkdir(exist_ok=True)
root=Path(tempfile.mkdtemp(prefix='wa-benchmark-',dir=repo/'.tools'))
env=dict(os.environ,XDG_CONFIG_HOME=str(root/'config'),XDG_DATA_HOME=str(root/'data'),XDG_CACHE_HOME=str(root/'cache'),TERM='xterm-256color')
ansi=re.compile(rb'\x1b(?:\[[0-?]*[ -/]*[@-~]|\][^\x07]*(?:\x07|\x1b\\)|[ -/]*[@-~])')
def spawn():
 master,slave=pty.openpty();fcntl.ioctl(slave,termios.TIOCSWINSZ,struct.pack('HHHH',32,120,0,0))
 def terminal():
  os.setsid();fcntl.ioctl(0,termios.TIOCSCTTY,0)
 start=time.perf_counter()
 process=subprocess.Popen([str(repo/'dist/wa'),'--offline','--no-intro'],stdin=slave,stdout=slave,stderr=slave,env=env,preexec_fn=terminal,close_fds=True)
 os.close(slave)
 return process,master,start

def until(process,master,needle,timeout=5):
 output=b'';end=time.perf_counter()+timeout
 while time.perf_counter()<end:
  if select.select([master],[],[],.05)[0]:
   try:chunk=os.read(master,262144)
   except OSError:break
   if not chunk:break
   output+=chunk
   if needle in ansi.sub(b'',output):return time.perf_counter(),output
  if process.poll() is not None:break
 raise RuntimeError(f'No marker {needle!r}; process={process.poll()}; tail={ansi.sub(b"",output)[-400:]!r}')

def drain(master):
 end=time.perf_counter()+.03
 while time.perf_counter()<end:
  if select.select([master],[],[],.005)[0]:
   try:os.read(master,262144)
   except OSError:return

def stop(process,master,via_signal=False):
 if process.poll() is None:
  if via_signal:process.send_signal(signal.SIGTERM)
  else:os.write(master,b'\x11')
 end=time.perf_counter()+5
 while process.poll() is None and time.perf_counter()<end:
  if select.select([master],[],[],.05)[0]:
   try:os.read(master,262144)
   except OSError:pass
 if process.poll() is None:process.kill();raise RuntimeError('Ctrl+Q did not stop the synthetic TUI')
 os.close(master)
 if process.returncode!=0:raise RuntimeError(f'TUI exit {process.returncode}')

# The first run creates isolated config and SQLite schema; do not count it as warm.
process,master,start=spawn()
try:until(process,master,b'offline')
finally:stop(process,master)
# Use a realistic local history for measured runs, still without account keys.
database=sqlite3.connect(root/'data/whatscli/session_meta.db')
database.executemany('INSERT INTO conversations(jid,name,last_msg_time,preview,unread,is_pinned,is_archived) VALUES(?,?,?,?,?,?,?)',
 [(f'synthetic-{i}@s.whatsapp.net',f'Sentetik sohbet {i}',20000+i,'Sentetik Türkçe mesaj',0,0,0) for i in range(500)])
database.executemany('INSERT INTO messages(id,chat_id,contact_id,contact_name,contact_short,timestamp,from_me,forwarded,text) VALUES(?,?,?,?,?,?,?,?,?)',
 [(f'S{i:06d}',f'synthetic-{i%500}@s.whatsapp.net','synthetic','Kişi','Kişi',i+1,0,0,'Sentetik mesaj: İstanbul, iyi günler 👋') for i in range(20000)])
database.commit();database.close()
startup=[]
for _ in range(12):
 process,master,start=spawn()
 try:
  ready,_=until(process,master,b'offline');startup.append((ready-start)*1000)
 finally:stop(process,master)
process,master,start=spawn()
try:
 until(process,master,b'offline');time.sleep(.2);drain(master)
 def usage():
  fields=Path(f'/proc/{process.pid}/stat').read_text().rsplit(')',1)[1].split()
  ticks=int(fields[11])+int(fields[12])
  rss=int(Path(f'/proc/{process.pid}/statm').read_text().split()[1])*os.sysconf('SC_PAGE_SIZE')
  return ticks,rss
 before,_=usage();idle_start=time.perf_counter();time.sleep(5);after,rss=usage();wall=time.perf_counter()-idle_start
 cpu=(after-before)/os.sysconf('SC_CLK_TCK')/wall*100
 latency=[]
 for _ in range(10):
  drain(master);begin=time.perf_counter();os.write(master,b'\x07')
  ready,_=until(process,master,b'Getting around');latency.append((ready-begin)*1000)
  os.write(master,b'\x07');until(process,master,b'Messages')
finally:stop(process,master,via_signal=True)
report={'host':platform.platform(),'mode':'production --offline --no-intro; isolated unpaired synthetic XDG; 120x32 PTY; 500 chats and 20000 stored messages','warm_start_ms':{'n':len(startup),'median':statistics.median(startup),'p95':sorted(startup)[-1],'min':min(startup),'max':max(startup)},'idle':{'seconds':wall,'cpu_percent_one_core':cpu,'rss_bytes':rss},'keyboard_help_open_ms':{'n':len(latency),'median':statistics.median(latency),'p95':sorted(latency)[-1],'max':max(latency)},'shutdown':{'ctrl_q_runs':13,'sigterm_runs':1,'exit_code':0},'raw_startup_ms':startup,'raw_key_ms':latency}
(repo/'.tools/performance-pty.json').write_text(json.dumps(report,indent=2)+'\n')
print(json.dumps(report,indent=2),flush=True)

shutil.rmtree(root)
