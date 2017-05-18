from collections import defaultdict, namedtuple
import datetime
import logging
import urllib2
import webapp2

from common import data_interface, monorail_interface
from model.flake import FlakeType, Issue
from handlers.update_issues import update_issue_ids


FlakeInfo = namedtuple('FlakeInfo', 'flake_type flakes_count')


def _get_flake_timestamp(flake):
  return datetime.datetime.utcfromtimestamp(float(flake[0]) / 1000)


def _count_flakes_since_last_update(flakes_list, last_update):
  flakes_count = 0
  for flake in flakes_list:
    failure_time = _get_flake_timestamp(flake)
    if failure_time > last_update:
      flakes_count += 1

  return flakes_count


def _get_updates_and_new_flakes(flakes_data):
  query_futures = []
  new_flakes_by_project = defaultdict(list)
  for flake_type_tuple, flakes in flakes_data.items():
    flake_types = FlakeType.query(FlakeType.project == flake_type_tuple[0],
                                  FlakeType.step_name == flake_type_tuple[1],
                                  FlakeType.test_name == flake_type_tuple[2],
                                  FlakeType.config == flake_type_tuple[3])
    flake_types = flake_types.fetch(1)

    if flake_types:
      flake_type = flake_types[0]
      flakes_count = _count_flakes_since_last_update(
          flakes, flake_type.last_updated)
      if not flakes_count:
        continue
      flake_info = FlakeInfo(flake_type=flake_type, flakes_count=flakes_count)
      query_future = Issue.query(
          Issue.flake_type_keys == flake_type.key).fetch_async()
      query_futures.append((query_future, flake_info))
    else:
      flakes_count = len(flakes)
      flake_type = FlakeType(project=flake_type_tuple[0],
                             step_name=flake_type_tuple[1],
                             test_name=flake_type_tuple[2],
                             config=flake_type_tuple[3],
                             last_updated=datetime.datetime.min)
      flake_info = FlakeInfo(flake_type=flake_type, flakes_count=flakes_count)
      new_flakes_by_project[flake_type.project].append(flake_info)

    # The first flake in the list will always have the latest timestamp,
    # since we odery by timestamp desc. See line 44 in common/data_interface.py
    flake_type.last_updated = _get_flake_timestamp(flakes[0])
    flake_type.put()

  new_flakes_by_issue = defaultdict(list)
  for query_future, flake_info in query_futures:
    for issue in query_future.get_result():
      new_flakes_by_issue[issue.key].append(flake_info)

  return new_flakes_by_project, new_flakes_by_issue


def create_issue(project, new_flakes):
  issue_id = monorail_interface.create_issue(project, new_flakes)
  flake_type_keys = [flake_info.flake_type.key for flake_info in new_flakes]
  issue = Issue(project=project, issue_id=issue_id,
                flake_type_keys=flake_type_keys)
  issue.put()


def process_new_flakes(fake_flakes_data=None):
  flakes_data = fake_flakes_data or data_interface.get_flakes_data()
  new_flakes_by_project, new_flakes_by_issue = (
      _get_updates_and_new_flakes(flakes_data))

  new_flakes_by_issue = update_issue_ids(new_flakes_by_issue)

  for issue_key, new_flakes in new_flakes_by_issue.items():
    issue = issue_key.get()
    monorail_interface.update_issue(issue.project, issue.issue_id, new_flakes)

  for project, new_flakes in new_flakes_by_project.items():
    create_issue(project, new_flakes)


class UpdateCache(webapp2.RequestHandler):
  def get(self):
    data_interface.update_cache()


# For testing.
class ProcessNewFlakes(webapp2.RequestHandler):
  def get(self):
    process_new_flakes()
    self.response.write("SUCESS!")
