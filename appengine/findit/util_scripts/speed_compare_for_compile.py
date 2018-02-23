import collections
from datetime import datetime
from datetime import timedelta
import json
import os
import re
import sys

numpy_path = '/b/chromium/infra/ENV/local/lib/python2.7/site-packages/'
if numpy_path not in sys.path:
  sys.path.append(numpy_path)

_REMOTE_API_DIR = os.path.join(os.path.dirname(__file__), os.path.pardir)
sys.path.insert(1, _REMOTE_API_DIR)

# During importing, sys.path will be setup appropriately.
from local_libs import remote_api  # pylint: disable=W

# Set up the Remote API to use services on the live App Engine.
remote_api.EnableFinditRemoteApi()  #app_id='findit-for-me')

import numpy

from gae_libs.http.http_client_appengine import HttpClientAppengine
from model.wf_analysis import WfAnalysis
from model.wf_suspected_cl import WfSuspectedCL
from model.wf_try_job import WfTryJob
from model.wf_try_job_data import WfTryJobData
from waterfall import buildbot
from waterfall import build_util
from waterfall import suspected_cl_util
from infra_api_clients.codereview import codereview_util

#import pdb; pdb.set_trace()

AFTER = datetime(2017, 10, 01)
#AFTER = datetime(2017, 05, 11)
BEFORE = datetime(2018, 01, 01)

culprits = collections.defaultdict(list)
"""
{
  'culprit': [
    {
      'failure_time': datetime,
      'tryjob_endtime': datetime,
      'url': 'buildbot url',
    },
  ]
}
"""

query = WfTryJobData.query().filter(WfTryJobData.request_time >= AFTER).filter(
    WfTryJobData.request_time < BEFORE)
cursor = None
more = True
PAGE_SIZE = 100

while more:
  results, cursor, more = query.fetch_page(PAGE_SIZE, start_cursor=cursor)
  for tjd in results:
    if tjd.try_job_type != 'compile':
      continue

    master = tjd.master_name
    builder = tjd.builder_name
    build_num = tjd.build_number

    build_url = buildbot.CreateBuildUrl(master, builder, build_num)

    culprit = (tjd.culprits or {}).get('compile')
    if not culprit:
      print 'Skipped no culprit found: %s' % build_url
      continue

    if culprit in ['aec033c55fbc09dade60bc543373deb86c517b1b']:
      print '!!!!!!!!!!!!Skipped bug in retrieving tryjob result: %s' % build_url
      continue

    if not tjd.try_job_url:
      print 'Skipped no try job url: %s' % build_url
      continue

    try_job = WfTryJob.Get(master, builder, build_num)
    if not try_job or not try_job.try_job_ids or try_job.try_job_ids[0] != tjd.build_id:
      print 'Skipped no WfTryJob or not first-time analysis: %s' % build_url
      continue

    build_end_time = build_util.GetBuildEndTime(master, builder, build_num)
    if build_end_time < AFTER or build_end_time > BEFORE:
      print 'Skipped maybe a re-analysis: %s' % build_url
      continue

    build_info = buildbot.ParseBuildUrl(tjd.try_job_url)
    if not build_info:
      print '!!!!!!!!!!!!Skipped can not parse try-job url: %s' % build_url
      #import pdb; pdb.set_trace()
      continue

    tji = build_util.GetBuildInfo(*build_info)
    if not tji:
      print 'Skipped no try job info: %s, %s' % (build_url, tjd.try_job_url)
      continue

    if tji.result not in (buildbot.SUCCESS, buildbot.WARNINGS):
      print 'Skipped try job failed: %s, %s' % (build_url, tjd.try_job_url)
      continue

    tryjob_end_time = tji.build_end_time

    culprit_info = WfSuspectedCL.Get('chromium', culprit)
    if (culprit_info.identified_time -
        tryjob_end_time).total_seconds() > 60 * 10:
      print '!!!!!!!!!!!!Skipped bug in retrieving tryjob result: %s' % build_url
      continue

    culprits[culprit].append({
        'failure_time': build_end_time,
        'tryjob_endtime': tryjob_end_time,
        'build_url': build_url,
        'tryjob_url': tjd.try_job_url,
    })

min_times = []
all_times = []
for culprit, failures in culprits.iteritems():
  failures.sort(key=lambda x: x['failure_time'])
  earliest_failure = failures[0]
  failures.sort(key=lambda x: x['tryjob_endtime'])
  fastest_job = failures[0]
  min_times.append((fastest_job['tryjob_endtime'] -
                    earliest_failure['failure_time']).total_seconds())
  for f in failures:
    all_times.append((f['tryjob_endtime'] - f['failure_time']).total_seconds())

min_times.sort()
all_times.sort()


def Format(s):
  h = s / 3600
  s = s % 3600
  m = s / 60
  s = s % 60
  return '%02d:%02d:%02d' % (h, m, s)


def Percentile(values, p):
  s = numpy.percentile(values, p)
  return Format(s)


print '---------------- per-culprit time --------------------'
values = min_times
print values
print len(values)
print Percentile(values, 50), Percentile(
    values, 70), Percentile(values, 90), Format(min(values)), Format(
        sum(values) * 1.0 / len(values)), Format(max(values))

print '---------------- per-failure time --------------------'
values = all_times
print values
print len(values)
print Percentile(values, 50), Percentile(
    values, 70), Percentile(values, 90), Format(min(values)), Format(
        sum(values) * 1.0 / len(values)), Format(max(values))

sys.exit(0)

data = collections.defaultdict(list)
for culprit, failures in culprits.iteritems():
  sys.stdout.flush()

  failures.sort(key=lambda x: x['failure_time'])
  earliest_failure = failures[0]
  failures.sort(key=lambda x: x['tryjob_endtime'])
  fastest_job = failures[0]

  culprit_info = {
      'tryjob_time': fastest_job['tryjob_endtime'],
      'build_url': earliest_failure['build_url'],
      'tryjob_url': fastest_job['tryjob_url'],
  }

  print '\n\n'
  print 'https://crrev.com/%s' % culprit

  cl_info = suspected_cl_util.GetCulpritInfo('chromium', culprit)
  review_server_host = cl_info.get('review_server_host')
  review_change_id = cl_info.get('review_change_id')
  if not review_server_host or not review_change_id:
    print '!!!!!!Skipped, can not get code-review info'
    continue

  codereview = codereview_util.GetCodeReviewForReview(review_server_host)
  review_url = codereview.GetCodeReviewUrl(review_change_id)

  cl_details = codereview.GetClDetails(review_change_id)
  if not cl_details:
    print '!!!!!!Failed to get CL details: %s' % review_url
    continue

  reverts = cl_details.GetRevertCLsByRevision(culprit)
  sheriff_time = None
  for revert in reverts or []:
    if revert.reverting_cl:
      if 'findit-for-me@' not in revert.reverting_user_email:
        sheriff_time = revert.timestamp
        break
      elif revert.reverting_cl.commit_attempts:
        cq = revert.reverting_cl.commit_attempts.values()[0]
        sheriff_time = cq.last_cq_timestamp
        break
      else:
        print '!!!!!!Skipped, no commit attempt: %s' % review_url

  special_cases = {
      # Fixing CL: https://codereview.chromium.org/2782483002
      'b9f7581b93ae8096afed29d415791803caf2e2e3':
          datetime(2017, 03, 27, 20, 22, 40),
      # Comment time in reverting CL:
      # https://codereview.chromium.org/2769823003/#msg6
      '76890ec11e7402591d1c9add533d4e61c30f8e08':
          datetime(2017, 03, 23, 17, 44, 55),
      # Fixing CL: https://codereview.chromium.org/2803003003
      'd9f2dc22030cf8d465a6c6e31d94b53b581463c1':
          datetime(2017, 04, 06, 18, 03, 07),
      # Fixing CL: https://chromium-review.googlesource.com/c/472532/
      '1c4d759e44259650dfb2c426a7f997d2d0bc73dc':
          datetime(2017, 04, 9, 16, 51, 00),
      # Fixing CL: https://codereview.chromium.org/2857723002
      '6b5b7de103764340711bc970879caf4afeab23b0':
          datetime(2017, 05, 02, 19, 16, 32),
      # Fixed before failure: https://codereview.chromium.org/2861003002,
      # compile failed at 17:48:00, fixing CL landed at 17:40:35
      'cbb2753cfb8b54c01b163ef7e443b95a5f570c75':
          datetime(2017, 05, 04, 17, 40, 35),
      # Sheriff created the revert.
      '322a025409d5e5897720f0a818426a3e37cc4a96':
          datetime(2017, 04, 13, 11, 40, 47),
      # Fixing CL: https://codereview.chromium.org/2900473002
      'https://codereview.chromium.org/2900473002':
          datetime(2017, 05, 19, 23, 35, 40),
      # Fixing CL: https://codereview.chromium.org/2913433002/
      '341337af9e7325e850cedacec0e9da958765dd83':
          datetime(2017, 05, 27, 00, 26, 50),
  }
  if culprit in special_cases:
    sheriff_time = special_cases[culprit]
  if not sheriff_time:
    print '!!!!!!!Not reverted: %s' % review_url
    print 'Please check if there is a fixing CL and update the special_cases mapping in the code above.'
    import pdb
    pdb.set_trace()
    continue

  culprit_info['sheriff_time'] = sheriff_time
  culprit_info['latency'] = (culprit_info['tryjob_time'] -
                             culprit_info['sheriff_time']).total_seconds()
  data[culprit] = culprit_info

  print culprit_info

findit_faster = []
findit_slower = []
for r, info in data.iteritems():
  latency = info['latency'] + 10
  if latency < 0:
    findit_faster.append(-latency)
  else:
    findit_slower.append(latency)

findit_faster.sort()
findit_slower.sort()

print 'Findit faster: %s' % len(findit_faster)
print ', '.join(map(Format, findit_faster))
print 'Findit slower: %s' % len(findit_slower)
print ', '.join(map(Format, findit_slower))

#import pdb; pdb.set_trace()
for name, values in {
    'faster': findit_faster,
    'slower': findit_slower
}.iteritems():
  print name, ':', Percentile(values, 50), Percentile(values, 70), Percentile(
      values, 90), Format(min(values)), Format(
          sum(values) * 1.0 / len(values)), Format(max(values))
#import pdb; pdb.set_trace()
