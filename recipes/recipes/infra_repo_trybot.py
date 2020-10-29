# -*- coding: utf8 -*-
# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

DEPS = [
    'recipe_engine/python',
    'recipe_engine/properties',
    'recipe_engine/step',
    'recipe_engine/time',
]


def RunSteps(api):
  api.step(name='hi', cmd=None)
  mib = int(api.properties['mib'])
  start = api.time.ms_since_epoch()
  ret = api.python.inline('gen %d MiB stdout' % mib, '''
#!/usr/bin/python2
# -*- coding: utf8 -*-
import sys, datetime, os

MiB = 1024*1024
TARGET_BYTES = ######## * MiB

STATS_EVERY_X_LINES = 1024

b64 = 'This not particulary long line of text is exactly 64 bytes long' + os.linesep
assert len(b64) == 64

D = '\\xce\\x94'
U = '\\xce\\xbcs'
next_stat = STATS_EVERY_X_LINES - 1
t_start = t_last = datetime.datetime.now()
for i in xrange(TARGET_BYTES / len(b64)):
  if i == next_stat:
    next_stat += STATS_EVERY_X_LINES
    now = datetime.datetime.now()
    us_since_last = (now - t_last).total_seconds()*1e6
    s_since_start = (now - t_start).total_seconds()
    us_per_line = s_since_start * 1e6 / i
    line = '%8d: %9.0f%s %slast %9.4fs %sstart %6.2f%s/line%s' % (
            i+1, us_since_last, U, D, s_since_start, D, us_per_line, U, os.linesep)
    assert len(line) == 64, len(line)  # bytes.
    t_last = now
  else:
    line = b64
  sys.stdout.write(line)
  '''.replace('########', str(mib)), add_python_log=True)
  end = api.time.ms_since_epoch()
  ret.presentation.logs['time_taken'] = str(end-start)

def GenTests(api):
  raise StopIteration
