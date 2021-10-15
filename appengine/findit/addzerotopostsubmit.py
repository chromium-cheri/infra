from google.appengine.ext import ndb
from model.code_coverage import PostsubmitReport


def getEntityWithDefaultModifierId(old):
  return PostsubmitReport(
      id='%s$0' % old.key.id(),
      gitiles_commit=old.gitiles_commit,
      commit_position=old.commit_position,
      commit_timestamp=old.commit_timestamp,
      bucket=old.bucket,
      builder=old.builder,
      manifest=old.manifest,
      summary_metrics=old.summary_metrics,
      build_id=old.build_id,
      visible=old.visible,
      modifier_id=0)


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
    ndb.put_multi(new_entities)
    ndb.delete_multi(old_keys)
    total += len(results)
    print "Modified %d entities" % total
