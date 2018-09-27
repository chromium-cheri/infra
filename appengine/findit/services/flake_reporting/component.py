import datetime

from google.appengine.ext import ndb

from libs import time_util
from model.flake.detection.flake_occurrence import \
    CQFalseRejectionFlakeOccurrence as Occurrence
from model.flake.reporting.report import ComponentFlakinessReport
from model.flake.reporting.report import TestFlakinessReport
from model.flake.reporting.report import TotalFlakinessReport


class ReportExistsException(Exception):
  pass


def Report(year, week_number):
  """Creates report data for a given week.

  Iterates over flake occurrences detected in the given week, accumulates counts
  of occurrences, distinct tests and distinct cls for a given component; and
  occurrences and distinct cls for a given component/test combination.

  After the totals are accummulated, persists the entities to datastore.

  Args:
    year, week_number (int): Date in ISO week format
        https://en.wikipedia.org/wiki/ISO_week_date
        Note that the report includes occurrences detected from Monday 00:00
        PST of the given week.
  """
  if TotalFlakinessReport.Get(year, week_number):
    raise ReportExistsException(
        'Report already exist for %d-W%02d' % (year, week_number))

  report = TotalFlakinessReport.Create(year, week_number)
  # Data structure to accumulate the counts in.
  counters = {
      '_occurrences': 0,
      '_tests': set(),
      '_cls': set(),
  }
  # After tallying, should look something like this:
  # {
  #   # Totals
  #   '_occurrences': 100,
  #   '_tests': set(['test1', ...]),
  #   '_cls': set([12345, 12346, 12348, ...]),
  #   'component1': {
  #     # Per-component Totals
  #     '_occurrences': 10,
  #     '_tests': set(['test1', ...]),
  #     '_cls': set([12345, 12348, ...),
  #     'test1': {
  #       # Per-(component/test) Totals
  #       '_occurrences': 2,
  #       '_cls': set([12345]),
  #     }, ...<more tests>
  #   }, ...<more components>
  # }

  start = time_util.ConvertISOWeekToUTCDatetime(year, week_number)
  end = start + datetime.timedelta(days=7)
  query = Occurrence.query(
      ndb.AND(Occurrence.time_happened >= start,
              Occurrence.time_happened < end))

  cursor = None
  more = True
  while more:
    occurrences, cursor, more = query.fetch_page(500, start_cursor=cursor)
    for occurrence in occurrences:
      _CountOccurrence(occurrence, counters)
  _SaveReportToDatastore(report, counters)


def _CountOccurrence(occurrence, counters):
  flake = occurrence.key.parent().get()
  component = flake.component or 'Unknown'
  test = flake.normalized_test_name
  cl = occurrence.gerrit_cl_id

  counters['_occurrences'] += 1
  counters['_tests'].add(test)
  counters['_cls'].add(cl)

  if component not in counters:
    counters[component] = {'_occurrences': 0, '_tests': set(), '_cls': set()}
  counters[component]['_occurrences'] += 1
  counters[component]['_tests'].add(test)
  counters[component]['_cls'].add(cl)

  if test not in counters[component]:
    counters[component][test] = {'_occurrences': 0, '_cls': set()}
  counters[component][test]['_occurrences'] += 1
  counters[component][test]['_cls'].add(cl)


def _SaveReportToDatastore(report, counters):
  report.occurrence_count = counters['_occurrences']
  report.test_count = len(counters['_tests'])
  report.cl_count = len(counters['_cls'])

  # The entities to persist.
  entities = [report]
  for component, c_counters in counters.iteritems():
    if component in ['_occurrences', '_tests', '_cls']:
      continue
    component_row = ComponentFlakinessReport.Create(report.key, component)
    component_row.occurrence_count = c_counters['_occurrences']
    component_row.test_count = len(c_counters['_tests'])
    component_row.cl_count = len(c_counters['_cls'])
    entities.append(component_row)
    for test, t_counters in c_counters.iteritems():
      if test in ['_occurrences', '_tests', '_cls']:
        continue
      test_row = TestFlakinessReport.Create(component_row.key, test)
      test_row.occurrence_count = t_counters['_occurrences']
      test_row.cl_count = len(t_counters['_cls'])
      entities.append(test_row)
  ndb.transaction(lambda: ndb.put_multi(entities))
