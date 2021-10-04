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
  raise

from model.wf_config import FinditConfig
from google.appengine.ext.remote_api import remote_api_stub

remote_api_stub.ConfigureRemoteApiForOAuth('findit-for-me.appspot.com',
                                           '/_ah/remote_api')

from google.appengine.ext import ndb
from model.code_coverage import CoverageReportModifier

query = CoverageReportModifier.query(
    CoverageReportModifier.server_host == 'chromium.googlesource.com',
    CoverageReportModifier.project == 'chromium/src',
    CoverageReportModifier.is_active == True)
more = True
cursor = None
page_size = 50
allowed = [
    'paint-preview', 'segmentation-platform', 'csn',
    'consent_logic_improvements'
]
while more:
  results, cursor, more = query.fetch_page(
      page_size,
      start_cursor=cursor,
      config=ndb.ContextOptions(use_cache=False))
  for x in results:
    if x.gerrit_hashtag and x.gerrit_hashtag not in allowed:
      print x.gerrit_hashtag
      x.is_active = False
      x.put()
  break
