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
from model.code_coverage import PostsubmitReport

query = PostsubmitReport.query()
more = True
cursor = None
page_size = 50
total = 0
while more:
  results, cursor, more = query.fetch_page(
      page_size,
      start_cursor=cursor,
      config=ndb.ContextOptions(use_cache=False))
  new_entities = []
  old_keys = []
  for x in results:
    key = str(x.key.id())
    key_parts = key.split('$')
    if len(key_parts) == 6:
      old_keys.append(x.key)
      new_key = '%s$0' % key
      report = PostsubmitReport(
          id=new_key,
          gitiles_commit=x.gitiles_commit,
          bucket=x.bucket,
          builder=x.builder,
          commit_position=x.commit_position,
          commit_timestamp=x.commit_timestamp,
          manifest=x.manifest,
          summary_metrics=x.summary_metrics,
          build_id=x.build_id,
          visible=x.visible,
          modifier_id=0)
      new_entities.append(report)
  ndb.put_multi(new_entities)
  ndb.delete_multi(old_keys)
  total += len(results)
  print "Modified %d entities" % total