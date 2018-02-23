import collections
from datetime import datetime
from datetime import timedelta
import json
import re
import sys

numpy_path = '/b/cr2/infra/ENV/local/lib/python2.7/site-packages/'
if numpy_path not in sys.path:
  sys.path.append(numpy_path)

import numpy

# During importing, sys.path will be setup appropriately.
import remote_api  # pylint: disable=W

from gae_libs.http.http_client_appengine import HttpClientAppengine
from model import analysis_status
from model.wf_analysis import WfAnalysis
from model.wf_try_job import WfTryJob
from model.wf_try_job_data import WfTryJobData
from waterfall import buildbot
from waterfall import build_util

# Set up the Remote API to use services on the live App Engine.
remote_api.EnableRemoteApi(app_id='findit-for-me')

# Downloads data from chromium status.
url = 'http://chromium-status.appspot.com/allstatus'
start_time = '2017-03-01'
end_time = '2017-01-01'
params = {
    'limit': 4000,
    'format': 'json',
    'endTime': end_time,
    'startTime': start_time,
}

http_client = HttpClientAppengine()

status_code, data = http_client.Get(url, params, timeout_seconds=60)
if status_code != 200:
  sys.exit(1)

all_statuses = json.loads(data)

_DATETIME_FORMAT = '%Y-%m-%d %H:%M:%S.%f'


class TreeStatus(object):

  def __init__(self, json_origin_data):
    # Convert date from str to datetime object.
    self.date = datetime.strptime(json_origin_data['date'], _DATETIME_FORMAT)
    self.message = json_origin_data['message']
    self.general_state = json_origin_data['general_state']
    self.can_commit_freely = json_origin_data['can_commit_freely']
    self.username = json_origin_data['username']
    self.ndb_key = json_origin_data['key']

  @property
  def by_buildbot(self):
    return self.username == 'buildbot@chromium.org'

  @property
  def open(self):
    return self.general_state == 'open'

  @property
  def throttled(self):
    return self.general_state == 'throttle'

  def __repr__(self):
    return '%s: %r' % (str(self.date), self.message)

  def __str__(self):
    return repr(self)


all_statuses = map(TreeStatus, all_statuses)
all_statuses.sort(key=lambda status: status.date)

# chromium-status may includes a duplicate entry for the latest status.
# Thus remove it.
statuses = all_statuses[:-1]

_AUTO_CLOSE_MESSAGE_PATTERN = re.compile(
    r'^Tree is closed \(Automatic: "([^"]+)" on (https?\S+) .*$')


class TreeClosure(object):

  def __init__(self, statuses):
    self.statuses = statuses

    self.auto_close = False
    self.auto_open = False

    self.unknown_close = False
    self.build_url = None
    self.step_name = None

    self.close_time = None
    self.open_time = None

    self.possible_flake = False
    self.reverts = []

    self._ExtractInfo()

  def _GetFirstOpenStatus(self):
    for s in self.statuses:
      if s.open:
        return s
    return None

  def _ExtractInfo(self):
    first_open_status = self._GetFirstOpenStatus()

    self.auto_close = self.statuses[0].by_buildbot
    self.auto_open = first_open_status.by_buildbot

    match = _AUTO_CLOSE_MESSAGE_PATTERN.match(self.statuses[0].message)
    if match:
      self.step_name, self.build_url = match.groups()
    else:
      self.unknown_close = True

    self.close_time = self.statuses[0].date
    self.open_time = first_open_status.date

    self.possible_flake = False
    for s in self.statuses[1:]:
      if 'flake' in s.message or 'flaky' in s.message or 'bot failure' in s.message:
        self.possible_flake = True
      if 'revert' in s.message:
        self.reverts.append(s.message)

  def __repr__(self):
    return repr(self.statuses[0])


# Find tree closures.
tree_closures = []
index = 0
while index < len(statuses):
  current_status = statuses[index]

  close_index = index
  index += 1
  open_index = None

  # Skip open status in the head of the sery.
  if current_status.open:
    continue

  # Skip over all non-open status: close, throttle.
  while index < len(statuses):
    if statuses[index].open:
      break
    index += 1

  # Skip to the most recent open status for this tree closure.
  while index < len(statuses):
    if not statuses[index].open:
      break
    open_index = index
    index += 1

  # Skip if no matching open status is found.
  if open_index is not None:
    tree_closures.append(TreeClosure(statuses[close_index:open_index + 1]))

# Process tree closures.
manual_closures = []
auto_closure_by_step = collections.defaultdict(list)
for tc in tree_closures:
  if not tc.auto_close:
    manual_closures.append(tc)
  else:
    auto_closure_by_step[tc.step_name].append(tc)

print '%d total tree closures' % len(tree_closures)
print '%d manual closures' % len(manual_closures)
for step_name in auto_closure_by_step.keys():
  auto_opens = filter(lambda x: x.auto_open, auto_closure_by_step[step_name])
  print '%d auto closures for "%s", %d auto-open, %d manual-open' % (
      len(auto_closure_by_step[step_name]), step_name, len(auto_opens),
      len(auto_closure_by_step[step_name]) - len(auto_opens))

compile_closures = auto_closure_by_step['compile']
flake_compile_closures = filter(lambda tc: tc.possible_flake, compile_closures)
print '%d possible flake compile' % len(flake_compile_closures)

impacted_closures = filter(lambda tc: not tc.auto_open, compile_closures)


# Check Findit for analsysis.
class AnalysisTime(object):

  def __init__(self):
    self.build_end_time = None
    self.analysis_request_time = None

    self.hueristic_analysis_status = None
    self.hueristic_start_time = None
    self.hueristic_end_time = None
    self.hueristic_has_finding = False

    self.tryjob_analysis_status = None
    self.tryjob_url = None
    self.tryjob_request_time = None
    self.tryjob_start_time = None
    self.tryjob_end_time = None
    self.tryjob_success = False
    self.tryjob_has_finding = False

  def gaps(self):
    time_diff = {
        'Failure->Request':
            self.analysis_request_time - self.build_end_time,
        'Request->Heuristic':
            self.hueristic_start_time - self.analysis_request_time,
        'Heuristic Run':
            self.hueristic_end_time - self.hueristic_start_time,
        'Heuristic->TryJob':
            self.tryjob_request_time - self.hueristic_end_time,
        'Tryjob Queued':
            self.tryjob_start_time - self.tryjob_request_time,
        'tryjob Run':
            self.tryjob_end_time - self.tryjob_start_time,
    }
    for k, v in time_diff.iteritems():
      time_diff[k] = int(v.total_seconds())
    return time_diff


pairs = []
for tc in impacted_closures:
  print '\n\nProcessing %s' % tc.build_url
  master, builder, build_num = buildbot.ParseBuildUrl(tc.build_url)
  wa = WfAnalysis.Get(master, builder, build_num)
  if not wa:  # Analysis was not triggered at all.
    print 'Skip %s, no analysis was found' % tc.build_url
    continue

  #print wa.culprit_cls
  #print wa.suspected_cls
  #print wa.result_status
  #print wa.triage_history

  at = AnalysisTime()

  at.build_end_time = build_util.GetBuildEndTime(master, builder, build_num)
  at.analysis_request_time = wa.request_time

  if (at.analysis_request_time -
      at.build_end_time).total_seconds() > 2 * 60 * 60:
    print 'Skip %s, request too late' % tc.build_url
    continue

  at.hueristic_start_time = wa.start_time
  at.hueristic_end_time = wa.end_time
  at.hueristic_analysis_status = wa.status

  tj = WfTryJob.Get(master, builder, build_num)
  if not tj:
    print 'Skip %s, no try-job was triggered.' % tc.build_url
    continue
  at.tryjob_analysis_status = tj.status

  if len(tj.try_job_ids) > 1:
    print 'Skip %s, there was a rerun.' % tc.build_url
    continue

  assert len(tj.try_job_ids) == 1
  bb_id = tj.try_job_ids[0]

  tjd = WfTryJobData.Get(bb_id)
  assert tjd is not None
  at.tryjob_request_time = tjd.request_time

  if tjd.try_job_url is None:
    print 'Skip %s, try-job was not run at all.' % tc._build_url
    continue

  at.tryjob_url = tjd.try_job_url
  t_master, t_builder, t_build_num = buildbot.ParseBuildUrl(tjd.try_job_url)
  tji = build_util.GetBuildInfo(t_master, t_builder, t_build_num)
  at.tryjob_start_time = tji.build_start_time
  at.tryjob_end_time = tji.build_end_time
  at.tryjob_success = tji.result in (buildbot.SUCCESS, buildbot.WARNINGS)
  if not at.tryjob_success:
    print '****Skip, tryjob failed: %s' % tjd.try_job_url
    continue
  pairs.append((tc, at))

gaps = collections.defaultdict(list)
for tc, at in pairs:
  gaps['Findit'].append(
      int((at.tryjob_end_time - tc.close_time).total_seconds()))
  for k, v in at.gaps().iteritems():
    gaps[k].append(v)
for v in gaps.values():
  v.sort()

sheriff_latency = []
for tc in impacted_closures:
  sheriff_latency.append(int((tc.open_time - tc.close_time).total_seconds()))
sheriff_latency.sort()
v = sheriff_latency


def Format(s):
  h = s / 3600
  s = s % 3600
  m = s / 60
  s = s % 60
  return '%02d:%02d:%02d' % (h, m, s)


print 'Sheriff, %s, %s, %s, %s, %s, %s, %s' % (len(v),
                                               Format(numpy.percentile(v, 50)),
                                               Format(numpy.percentile(v, 70)),
                                               Format(numpy.percentile(v, 90)),
                                               Format(min(v)),
                                               Format(int(sum(v) / len(v))),
                                               Format(max(v)))

for k, v in gaps.iteritems():
  print '%s, %s, %s, %s, %s, %s, %s, %s' % (k, len(v),
                                            Format(numpy.percentile(v, 50)),
                                            Format(numpy.percentile(v, 70)),
                                            Format(numpy.percentile(v, 90)),
                                            Format(min(v)),
                                            Format(int(sum(v) / len(v))),
                                            Format(max(v)))

import pdb
pdb.set_trace()
