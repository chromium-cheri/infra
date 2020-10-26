#!/usr/bin/python3


#MIBS = map(int, "1 2 4 8 16 32 64 128".split())
# MIBS =[1, 2, 4, 8, 16, 32, 64, 96, 128]
MIBS =range(4, 128+1, 4)


import subprocess, sys, os, time, tempfile
from multiprocessing import pool

import requests


print('isolating recipe...')
st, _ = subprocess.getstatusoutput("cat in.json | led edit-cr-recipe-bundle > out.json")
assert(st == 0)


def led_launch(mib):
  st, out = subprocess.getstatusoutput(
      "cat out.json | led edit -p mib=%d | led launch -modernize" % mib)
  assert(st == 0)
  sw, luci = None, None
  for l in out.splitlines():
    if 'LUCI UI:' in l:
      luci = l.split('LUCI UI:')[-1].strip()
    elif 'Launched swarming task:' in l:
      sw = l.split('Launched swarming task:')[-1].strip()
  return mib, (out, sw, luci)

pool = pool.ThreadPool(16)
print('launching swarming tasks...')
res = {}
for mib, (out, sw, luci) in pool.map(led_launch, MIBS):
  res[mib] = sw
for mib, sw in sorted(res.items()):
  print("%4d MiB: %20s" % (mib, sw))


def get_token():
  return subprocess.getoutput('luci-auth token').strip()

def get_sw_task_info(sw):
  host, task= sw.split('/task?id=')
  resp = requests.get(
      '%s/_ah/api/swarming/v1/task/%s/result?include_performance_stats=true' % (
        host, task),
      headers={'Authorization': 'Bearer %s' % get_token()})
  assert(resp.status_code == 200)
  return resp.json()

sw_res = {}
# res = {
#     1: 'https://chromium-swarm.appspot.com/task?id=4f7dc15185d4eb10',
#     4: 'https://chromium-swarm.appspot.com/task?id=4f7dc150b5827310',
#     8: 'https://chromium-swarm.appspot.com/task?id=4f7dc150d2210710',
# }
left = set(res)
print('waiting for tasks to finish..', end='')
while left:
  print('.', end='', flush=True)
  time.sleep(1)
  for mib, task in pool.map(lambda mib: (mib, get_sw_task_info(res[mib])), left):
    if task['state'] in ('PENDING', 'RUNNING'):
      continue
    sw_res[mib] = task
    left.remove(mib)
print()
print('all swarming tasks finished')

for mib, task in sorted(sw_res.items()):
  print('%4d MiB: %10s %5.1fseconds' % (mib, task['state'], task['duration']))


def save_interesting(mib, outfile):
  task = sw_res[mib]
  for t in task['tags']:
    if t.startswith('log_location:logdog://'):
      location = t[len('log_location:logdog://'):]
      break
  else:
    raise Exception("log_location not found in %s" % task['tags'])
  # location is like
  # logs.chromium.org/infra/led/tandrii_google.com/deadbeef/+/build.proto"
  prefix = location.split('/+/')[0]
  host, prefix = prefix.split('/', 1)
  url = 'https://' + host + '/logs/' + prefix + '/+/u/gen_%d_MiB_stdout/stdout?format=raw' % mib
  resp = requests.get(url)
  assert resp.status_code == 200, (url, resp)
  last_line = ''
  bytes_read = 0
  for i, l in enumerate(resp.iter_lines()):
    if i & (2**16-1) == 0: # show progress.
      print('.', end='')
    bytes_read += len(l)
    last_line = l.decode('utf8')
    if last_line.startswith('This'):
      continue
    outfile.write(last_line)
    outfile.write(os.linesep)
  return last_line, bytes_read


tmp_path = tempfile.mkdtemp(prefix='luci-perf-')
print('Downloading results into %s' % tmp_path)
time.sleep(5)
def download_interesting(mib):
  rpath = os.path.join(tmp_path, '%04d.mb.log' % mib)
  with open(rpath, 'w') as f:
    last_line, bytes_read = save_interesting(mib, f)
  return mib, rpath, last_line, bytes_read

log_res = {}
for mib, rpath, last_line, bytes_read in pool.map(download_interesting, res):
  log_res[mib] = (rpath, last_line, bytes_read)
print()
for mib, (rpath, last_line, bytes_read) in sorted(log_res.items()):
  # print('%6.1fMiB read' % (bytes_read/1024.0/1024.0))
  print('%4d MiB: %s %s' % (mib, rpath, last_line))
