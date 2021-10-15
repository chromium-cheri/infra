from google.appengine.ext import ndb
from model.code_coverage import SummaryCoverageData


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
    updated = []
    for x in results:
      if x.modifier_id is None:
        x.modifier_id = 0
        updated.append(x)
    ndb.put_multi(updated)
    total += len(results)
    print "Modified %d entities" % total