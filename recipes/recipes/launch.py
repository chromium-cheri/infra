#!/usr/bin/python3


#MIBS = map(int, "1 2 4 8 16 32 64 128".split())
MIBS =[2, 4, 8, 16, 32, 64, 128]
# MIBS =range(4, 128+1, 4)

import collections
import subprocess, sys, os, time, tempfile
from multiprocessing import pool

import requests


print('isolating recipe...')
st, _ = subprocess.getstatusoutput("cat in.json | led edit-recipe-bundle > out.json")
assert(st == 0)


def led_launch(mib_and_mode):
  mib, mode = mib_and_mode
  led_cmd = "cat out.json | led edit -p mib=%d | led launch" % mib
  if mode == 'BBAgent':
    led_cmd += ' -modernize'
  st, out = subprocess.getstatusoutput(led_cmd)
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
res={}
for mode in sorted(['Kitchen', 'BBAgent']):
  print('%s:' % mode)
  res[mode] = {}
  for mib, (out, sw, luci) in pool.map(led_launch, ((mib, mode) for mib in MIBS)):
    res[mode][mib] = sw
  for mib, sw in sorted(res[mode].items()):
    print("  %4d MiB: %20s" % (mib, sw))


def get_token():
  return subprocess.getoutput('luci-auth token').strip()

def get_sw_task_info(mode_and_mib):
  mode, mib = mode_and_mib
  host, task= res[mode][mib].split('/task?id=')
  resp = requests.get(
      '%s/_ah/api/swarming/v1/task/%s/result?include_performance_stats=true' % (
        host, task),
      headers={'Authorization': 'Bearer %s' % get_token()})
  assert(resp.status_code == 200)
  return resp.json()

sw_res = collections.defaultdict(list)
# res = {
#     'Kitchen': {
#         1: 'https://chromium-swarm.appspot.com/task?id=a',
#         4: 'https://chromium-swarm.appspot.com/task?id=b',
#         8: 'https://chromium-swarm.appspot.com/task?id=c',
#     },
#     'BBAgent': {
#         1: 'https://chromium-swarm.appspot.com/task?id=d',
#         4: 'https://chromium-swarm.appspot.com/task?id=e',
#         8: 'https://chromium-swarm.appspot.com/task?id=f',
#     },
# }
left = set(
  (mode, mib)
  for mode, mode_res in res.items()
  for mib in mode_res
)
print('waiting for tasks to finish..', end='')
while left:
  print('.', end='', flush=True)
  time.sleep(1)
  for (mode, mib), task in pool.map(
      lambda mode_and_mib: (mode_and_mib, get_sw_task_info(mode_and_mib)), left):
    if task['state'] in ('PENDING', 'RUNNING'):
      continue
    sw_res[mode].append((mib, task))
    left.remove((mode, mib))
print()
print('all swarming tasks finished')


def read_time_taken(mode, mib, task):
  for t in task['tags']:
    if t.startswith('log_location:logdog://'):
      location = t[len('log_location:logdog://'):]
      break
  else:
    raise Exception("log_location not found in %s" % task['tags'])
  # location is like
  # BBAgent: logs.chromium.org/infra/led/tandrii_google.com/deadbeef/+/build.proto
  # Kitchen: logs.chromium.org/infra/led/tandrii_google.com/deadbeef/+/annotations
  prefix = location.split('/+/')[0]
  host, prefix = prefix.split('/', 1)

  url = 'https://' + host + '/logs/' + prefix + '/+/'
  if mode == 'BBAgent':
    url += 'u/gen_%d_MiB_stdout/time_taken?format=raw' % mib
  elif mode == 'Kitchen':
    url += 'steps/gen_%d_MiB_stdout/0/logs/time_taken/0?format=raw' % mib
  else:
    raise ValueError('Unknown mode')
  resp = requests.get(url)
  assert resp.status_code == 200, (url, resp)
  return int(resp.text.strip())

time.sleep(5)
for mode, mode_res in sorted(sw_res.items()):
  print('%s:' % mode)
  for (mib, task) in sorted(mode_res):
    print('  %4d MiB: %dms' % (mib,read_time_taken(mode, mib, task)))