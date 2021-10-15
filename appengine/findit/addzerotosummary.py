from google.appengine.ext import ndb
from model.code_coverage import SummaryCoverageData


def getEntityWithDefaultModifierId(old):
  return SummaryCoverageData(
      id='%s$0' % old.key.id(),
      gitiles_commit=old.gitiles_commit,
      data_type=old.data_type,
      path=old.path,
      bucket=old.bucket,
      builder=old.builder,
      data=old.data,
      modifier_id=0)


def main():
  query = SummaryCoverageData.query()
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
      if len(x.key.id().split('$')) == 8:
        new_entity = getEntityWithDefaultModifierId(x)
        new_entities.append(new_entity)
        old_keys.append(x.key)
    ndb.put_multi(new_entities)
    ndb.delete_multi(old_keys)
    total += len(results)
    print "Modified %d entities" % total
