# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import datetime
import json
import re

# During importing, sys.path will be setup appropriately.
import remote_api # pylint: disable=W

from google.appengine.ext import ndb

from common.waterfall import failure_type
from model.wf_analysis import WfAnalysis
from model.wf_step import WfStep
from waterfall import buildbot


# Set up the Remote API to use services on the live App Engine.
remote_api.EnableRemoteApi(app_id='findit-for-me')

START = datetime.datetime(2016, 05, 15)
END = datetime.datetime(2017, 01, 15)
TEMPLATE = 'https://findit-for-me.appspot.com/waterfall/failure?url=%s'

query = WfAnalysis.query().filter(
    WfAnalysis.build_start_time >= START).filter(
        WfAnalysis.build_start_time < END)


data = collections.defaultdict(lambda: collections.defaultdict(list))

PAGE_SIZE = 100
cursor = None
more = True

while more:
  entries, cursor, more = query.fetch_page(PAGE_SIZE, start_cursor=cursor)
  for entry in entries:
    if entry.failure_type != failure_type.COMPILE:
      continue
    data[entry.master_name][entry.builder_name].append(entry.build_number)


sanitized_data = collections.defaultdict(dict)
for m, builders in data.iteritems():
  for bd, builds in builders.iteritems():
    builds.sort()
    bs = [builds[0]]
    #print TEMPLATE % buildbot.CreateBuildUrl(m, bd, builds[0])
    for i in xrange(1, len(builds)):
      if builds[i - 1] + 1 < builds[i]:
        bs.append(builds[i])
        #print TEMPLATE % buildbot.CreateBuildUrl(m, bd, builds[i])
    sanitized_data[m][bd] = bs


with open('util_scripts/compile_failures.metadata', 'w') as f:
  f.write(json.dumps(sanitized_data, indent=2))


RULE_REGEX = re.compile('^.*\[\d+(?:/\d+)\] (\S+) .*$')
FAILURE_PREFIX = 'FAILED:'


no_log = 0
unknown_failed_edges = 0
non_ninja_failrues = 0
total = 0
rule_types = collections.defaultdict(int)
for m, builders in sanitized_data.iteritems():
  for bd, builds in builders.iteritems():
    total += len(builds)
    for bn in builds:
      step = WfStep.Get(m, bd, bn, 'compile')
      if not step:
        no_log += 1
        continue
      ninja_failure = False
      log_lines = step.log_data.split('\n')
      last_i = 0
      for i in xrange(1, len(log_lines)):
        line = log_lines[i].strip()
        if not line:
          continue
        if line.startswith(FAILURE_PREFIX):
          ninja_failure = True
          match = RULE_REGEX.match(log_lines[last_i])
          if match:
            rule = match.groups()[0]
            rule_types[rule.upper()] += 1
          else:
            unknown_failed_edges += 1
            print TEMPLATE % buildbot.CreateBuildUrl(m, bd, bn)
            print '\n'.join(log_lines[last_i : i + 1])
            print '*' * 80
        last_i = i
      if not ninja_failure:
        non_ninja_failrues += 1


print '%s to %s' % (START, END)
print '# of total failed compile step: %d' % total
print '# of no log: %d' % no_log
print '# of non-ninja failures: %d' % non_ninja_failrues
print '# of unknown failed edges: %d' % unknown_failed_edges
for rule, n in rule_types.iteritems():
  print 'RULE %s: %d' % (rule, n)
