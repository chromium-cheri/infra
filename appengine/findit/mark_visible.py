from itertools import count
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
from model.code_coverage import PostsubmitReport
from google.appengine.ext.remote_api import remote_api_stub

_CHROMIUM_SERVER_HOST = 'chromium.googlesource.com'
_CHROMIUM_GERRIT_HOST = 'chromium-review.googlesource.com'
_CHROMIUM_PROJECT = 'chromium/src'

# if auth fails, run command: gcloud auth application-default login
remote_api_stub.ConfigureRemoteApiForOAuth('findit-for-me.appspot.com',
                                           '/_ah/remote_api')

query = PostsubmitReport.query(
    PostsubmitReport.gitiles_commit.server_host == _CHROMIUM_SERVER_HOST,
    PostsubmitReport.gitiles_commit.project == _CHROMIUM_PROJECT,
    PostsubmitReport.bucket == 'ci',
    PostsubmitReport.builder == 'linux-lacros-code-coverage_unit',
    PostsubmitReport.visible == False,
    PostsubmitReport.modifier_id == 0).order(-PostsubmitReport.commit_timestamp)

more = True
cursor = None
page_size = 400
count = 1
while count < 820:
  results, cursor, more = query.fetch_page(
      page_size,
      start_cursor=cursor,
      config=ndb.ContextOptions(use_cache=False))

  for result in results:
    result.visible = True
    result.put()
    count += 1
