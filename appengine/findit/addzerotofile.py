from google.appengine.ext import ndb
from model.code_coverage import FileCoverageData


def getEntityWithDefaultModifierId(old):
  return FileCoverageData(
      id='%s$0' % old.key.id(),
      gitiles_commit=old.gitiles_commit,
      path=old.path,
      bucket=old.bucket,
      builder=old.builder,
      data=old.data,
      modifier_id=0)


def main():
  query = FileCoverageData.query()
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
      if len(x.key.id().split('$')) == 7:
        new_entity = getEntityWithDefaultModifierId(x)
        new_entities.append(new_entity)
        old_keys.append(x.key)
    ndb.put_multi(new_entities)
    ndb.delete_multi(old_keys)
    total += len(results)
    print "Modified %d entities" % total


if __name__ == '__main__':
  sys.exit(main())
