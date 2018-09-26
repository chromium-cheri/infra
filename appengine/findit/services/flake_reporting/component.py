import datetime
import logging

from google.appengine.ext import ndb

from libs import time_util
from model.flake.detection.flake_occurrence import \
    CQFalseRejectionFlakeOccurrence as Occurrence
from model.flake.reporting.report import ComponentFlakinessReport
from model.flake.reporting.report import ComponentTestFlakinessReport
from model.flake.reporting.report import FlakinessReport


class ReportExistsException(Exception):
  pass


def WeeklyReport(week_number, year):
  """Creates report data for a given week.

  Iterates over flake occurrences detected in the given week, accumulates counts
  of occurrences, distinct tests and distinct cls for a given component; and
  occurrences and distinct cls for a given component/test combination.

  After the totals are accummulated, persists the entities to datastore.

  Args:
    week_number, year (int): Date in ISO week format
        https://en.wikipedia.org/wiki/ISO_week_date
        Note that the report includes occurrences detected from Monday 00:00
        PST of the given week.
  """
  if FlakinessReport.Get(week_number, year):
    raise ReportExistsException(
        'Report already exist for %d-W%02d' % (year, week_number))

  report = FlakinessReport.Create(week_number, year)
  # Data structures to accumulate the counts in.
  counters = {'occurrences': 0, 'tests': set(), 'cls': set()}
  component_counters = {}
  component_test_counters = {}

  start = time_util.ConvertPSTWeekToUTCDatetime(week_number, year)
  end = start + datetime.timedelta(days=7)
  query = Occurrence.query(
      ndb.AND(Occurrence.time_happened >= start,
              Occurrence.time_happened < end))

  cursor = None
  more = True
  while more:
    occurrences, cursor, more = query.fetch_page(500, start_cursor=cursor)
    for occurrence in occurrences:
      _CountOccurrence(occurrence, counters, component_counters,
                       component_test_counters)
  _SaveReportToDatastore(report, counters, component_counters,
                         component_test_counters)


def _CountOccurrence(occurrence, counters, component_counters,
                     component_test_counters):
  flake = occurrence.key.parent().get()
  component = flake.component or 'Unknown'
  test = flake.normalized_test_name
  cl = occurrence.gerrit_cl_id

  counters['occurrences'] += 1
  counters['tests'].add(test)
  counters['cls'].add(cl)

  if component not in component_counters:
    component_counters[component] = {
        'occurrences': 0,
        'tests': set(),
        'cls': set()
    }
  component_counters[component]['occurrences'] += 1
  component_counters[component]['tests'].add(test)
  component_counters[component]['cls'].add(cl)

  component_test = (component, test)
  if component_test not in component_test_counters:
    component_test_counters[component_test] = {'occurrences': 0, 'cls': set()}
  component_test_counters[component_test]['occurrences'] += 1
  component_test_counters[component_test]['cls'].add(cl)


def _SaveReportToDatastore(report, counters, component_counters,
                           component_test_counters):
  report.occurrence_count = counters['occurrences']
  report.test_count = len(counters['tests'])
  report.cl_count = len(counters['cls'])

  # The entities to persist.
  entities = [report]
  for component, c_counters in component_counters.iteritems():
    new_row = ComponentFlakinessReport.Create(report.key, component)
    new_row.occurrence_count = c_counters['occurrences']
    new_row.test_count = len(c_counters['tests'])
    new_row.cl_count = len(c_counters['cls'])
    entities.append(new_row)
  for component_test, ct_counters in component_test_counters.iteritems():
    component, test = component_test
    new_row = ComponentTestFlakinessReport.Create(report.key, component, test)
    new_row.occurrence_count = ct_counters['occurrences']
    new_row.cl_count = len(ct_counters['cls'])
    entities.append(new_row)
  ndb.transaction(lambda: ndb.put_multi(entities))
