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
    PresubmitCoverageData.cl_patchset.project == 'chromium/src',
    PresubmitCoverageData.update_timestamp >= datetime.datetime(2022, 2, 18),
).order(-PresubmitCoverageData.update_timestamp).order(
    -PresubmitCoverageData.cl_patchset.change).order(
        -PresubmitCoverageData.cl_patchset.patchset)

more = True
cursor = None
page_size = 500

while more:
  results, cursor, more = query.fetch_page(
      page_size,
      start_cursor=cursor,
      config=ndb.ContextOptions(use_cache=False))
  for result in results:
    print result.cl_patchset.change + " " + result.cl_patchset.patchset
