import sys
sys.path.insert(
    0, "/usr/local/google/home/pasthana/google-cloud-sdk/lib/googlecloudsdk")
sys.path.insert(
    0,
    "/usr/local/google/home/pasthana/google-cloud-sdk/platform/google_appengine"
)

#remove stray google module from sys path
if 'google' in sys.modules:
  del sys.modules['google']

#confirm that local sdk is imported properly
try:
  import dev_appserver
  dev_appserver.fix_sys_path()
except ImportError:
  print('Please make sure the App Engine SDK is in your PYTHONPATH.')
  # If the import fails run following commands
  # gcloud components install app-engine-python
  # gcloud components install app-engine-python-extras
  raise

import argparse
import datetime

from google.appengine.ext import ndb
from model.wf_config import FinditConfig
from model.code_coverage import PresubmitCoverageData
from google.appengine.ext.remote_api import remote_api_stub

# if auth fails, run command: gcloud auth application-default login
remote_api_stub.ConfigureRemoteApiForOAuth('findit-for-me.appspot.com',
                                           '/_ah/remote_api')

query = PresubmitCoverageData.query(
    PresubmitCoverageData.cl_patchset.server_host ==
    'chromium-review.googlesource.com',
    PresubmitCoverageData.cl_patchset.project == None,
    PresubmitCoverageData.cl_patchset.change >= 2941222,
    PresubmitCoverageData.cl_patchset.change < 3397891,
    # 3386391
).order(-PresubmitCoverageData.cl_patchset.change).order(
    -PresubmitCoverageData.cl_patchset.patchset)

more = True
cursor = None
page_size = 500
count_cls = 0
cls_less_75_inc_overall = 0
cls_less_80_inc_overall = 0
cls_less_70_inc_unit = 0
cls_less_75_inc_unit = 0

last_change = 0

parser = argparse.ArgumentParser()
parser.add_argument(
    '--threshold', required=True, type=int, help='threshold for lines changed')

args = parser.parse_args()

file_name = 'android_cl_log_%d' % (args.threshold)
with open(file_name, 'w', buffering=0) as f:
  while more:
    debug_string = '%d_%d_%d_%d_%d_%d' % (
        count_cls, cls_less_75_inc_overall, cls_less_80_inc_overall,
        cls_less_70_inc_unit, cls_less_75_inc_unit, last_change)
    f.write(debug_string)
    f.write('\n')
    results, cursor, more = query.fetch_page(
        page_size,
        start_cursor=cursor,
        config=ndb.ContextOptions(use_cache=False))
    for patchset_result in results:
      if patchset_result.cl_patchset.change != last_change:
        # Since we are processing patchsets for a change in decreasing order
        # of patchset number, only the latest patchset is processed
        last_change = patchset_result.cl_patchset.change

        cl_contains_java = False
        for file_result in patchset_result.incremental_percentages:
          if file_result.path.endswith("java"):
            cl_contains_java = True
            break
        if cl_contains_java:
          count_cls += 1
          for file_result in patchset_result.incremental_percentages:
            cov = None
            if file_result.total_lines > args.threshold:
              if file_result.total_lines > 0:
                cov = file_result.covered_lines * 100 / file_result.total_lines
                if cov is not None and cov < 75:
                  cls_less_75_inc_overall += 1
                  cls_less_80_inc_overall += 1
                  break
                if cov is not None and cov < 80:
                  cls_less_80_inc_overall += 1
                  break
          for file_result in patchset_result.incremental_percentages_unit:
            cov = None
            if file_result.total_lines > args.threshold:
              if file_result.total_lines > 0:
                cov = file_result.covered_lines * 100 / file_result.total_lines
                if cov is not None and cov < 70:
                  cls_less_70_inc_unit += 1
                  cls_less_75_inc_unit += 1
                  break
                if cov is not None and cov < 75:
                  cls_less_75_inc_unit += 1
                  break
print args.threshold, count_cls
print cls_less_75_inc_overall, cls_less_80_inc_overall
print cls_less_70_inc_unit, cls_less_75_inc_unit
