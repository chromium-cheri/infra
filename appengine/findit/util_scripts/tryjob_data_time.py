import collections                                                                  
from datetime import datetime                                                       
from datetime import timedelta                                                      
import json                                                                         
import re                                                                           
import sys                                                                          
                                                                                    
numpy_path = '/b/chromium/infra/ENV/local/lib/python2.7/site-packages/'
if numpy_path not in sys.path:                                                      
  sys.path.append(numpy_path)                                                       
                                                                                    
import numpy                                                                        
                                                                                    
# During importing, sys.path will be setup appropriately.                           
import remote_api # pylint: disable=W                                               
                                                                                    
from gae_libs.http.http_client_appengine import HttpClientAppengine                 
from model import analysis_status                                                   
from model.wf_analysis import WfAnalysis                                            
from model.wf_try_job import WfTryJob                                               
from model.wf_try_job_data import WfTryJobData                                      
from waterfall import buildbot                                                      
from waterfall import build_util                                                    
                                                                                    
# Set up the Remote API to use services on the live App Engine.                     
remote_api.EnableRemoteApi(app_id='findit-for-me')                                  

AFTER = datetime(2016, 10, 01)
BEFORE = datetime(2017, 03, 01)

query = WfTryJobData.query(
    WfTryJobData.request_time >= AFTER,
    WfTryJobData.request_time < BEFORE
)
cursor = None
more = True
PAGE_SIZE = 1000

try_jobs = collections.defaultdict(lambda: collections.defaultdict(list))
debug = False
count = 0

failed_tryjobs = 0

while more:
  results, cursor, more = query.fetch_page(PAGE_SIZE, start_cursor=cursor)
  for tjd in results:
    master = tjd.master_name
    builder = tjd.builder_name
    build_num = tjd.build_number

    if not tjd.try_job_url:
      print 'Skipped %s/, no try job url.' % buildbot.CreateBuildUrl(
          master, builder, build_num)
      continue

    tj = WfTryJob.Get(master, builder, build_num)
    if not tj or not tj.try_job_ids or tj.try_job_ids[0] != tjd.key.pairs()[0][1]:
      print 'Skipped %s, not first analysis' % buildbot.CreateBuildUrl(
          master, builder, build_num)
      continue

    try_job_type = tjd.try_job_type

    build_end_time = build_util.GetBuildEndTime(master, builder, build_num)
    tryjob_request_time = tjd.request_time

    if (tryjob_request_time - build_end_time).total_seconds() > 2 * 60 * 60:
      print 'Skipped %s, too late in report: %r' % (buildbot.CreateBuildUrl(
          master, builder, build_num), tryjob_request_time - build_end_time)
      continue

    tji = build_util.GetBuildInfo(*buildbot.ParseBuildUrl(tjd.try_job_url))
    if not tji:
      print 'Skipped %s/, no try job info for %s' % (
          buildbot.CreateBuildUrl(master, builder, build_num),
          tjd.try_job_url)
      continue

    if tji.result not in (buildbot.SUCCESS, buildbot.WARNINGS):
      print 'Skipped %s, try job failed %s' % (
          buildbot.CreateBuildUrl(master, builder, build_num),
          tjd.try_job_url)
      failed_tryjobs += 1
      continue

    tryjob_start_time = tji.build_start_time
    tryjob_end_time = tji.build_end_time

    tryjob_bd = build_util.DownloadBuildData(
        *buildbot.ParseBuildUrl(tjd.try_job_url))
    steps = json.loads(tryjob_bd.data)['steps']

    def GetStep(name):
      data = [
          {
            'index': step['step_number'],
            'time': step['times'][1] - step['times'][0],
          }
          for step in steps if step['name'].endswith(name)
      ]
      data.sort(key=lambda x: x['index'])
      return [d['time'] for d in data]
    bot_updates = GetStep('bot_update')
    runhooks = GetStep('gclient runhooks')
    code_syncs = map(sum, zip(bot_updates, runhooks))
    compiles = GetStep('compile')

    if code_syncs:
      try_jobs[try_job_type]['first_sync'].append(int(code_syncs[0]))
    if compiles:
      try_jobs[try_job_type]['first_compile'].append(int(compiles[0]))

    try_jobs[try_job_type]['followup_sync'].extend(
        [int(cs) for cs in code_syncs[1:]])
    try_jobs[try_job_type]['followup_compile'].extend(
        [int(c) for c in compiles[1:]])
    try_jobs[try_job_type]['Failure->Tryjob'].append(
      int((tryjob_request_time - build_end_time).total_seconds()))
    try_jobs[try_job_type]['Tryjob Queue'].append(
      int((tryjob_start_time - tryjob_request_time).total_seconds()))
    try_jobs[try_job_type]['Tryjob Run'].append(
      int((tryjob_end_time - tryjob_start_time).total_seconds()))
    if tjd.regression_range_size:
      try_jobs[try_job_type]['regression_size'].append(tjd.regression_range_size)
    if tjd.number_of_commits_analyzed:
      try_jobs[try_job_type]['number_of_commits_analyzed'].append(tjd.number_of_commits_analyzed)

    print '\n\n'
    print buildbot.CreateBuildUrl(master, builder, build_num)
    print tjd.try_job_url
    count += 1

    if debug and count > 10:
      break

  if debug and count > 10:
    break


print '\n\n****************************'
print 'Failed tryjob=%s' % failed_tryjobs
for t, data in try_jobs.iteritems():
  print '------------------- %s -----------------' % t
  for k, v in data.iteritems():
    v.sort()
    print '%s: #=%s, 50p=%s, 70p=%s, 90p=%s, min=%s, mean=%s, max=%s' % (
        k, len(v), numpy.percentile(v, 50), numpy.percentile(v, 70),
        numpy.percentile(v, 90), min(v), sum(v)/len(v), max(v))

with open('metrics.data', 'w') as f:
  f.write(json.dumps(try_jobs))
