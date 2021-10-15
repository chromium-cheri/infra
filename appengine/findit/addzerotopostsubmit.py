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


def getEntityWithDefaultModifierId(old_entity):
  new_entity = old_entity
  new_entity.id = '%s$0' % old_entity.key.id()
  new_entity.modifier_id = 0
  return new_entity


def main():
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
      if len(x.key.id().split('$')) == 6:
        new_entity = getEntityWithDefaultModifierId(x)
        new_entities.append(new_entity)
        old_keys.append(x.key)
        new_entities.append(new_entity)
    ndb.put_multi(new_entities)
    ndb.delete_multi(old_keys)
    total += len(results)
    print "Modified %d entities" % total


if __name__ == '__main__':
  sys.exit(main())
