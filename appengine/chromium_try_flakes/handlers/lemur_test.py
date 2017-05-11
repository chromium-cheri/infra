import datetime
import logging
import urllib2
import webapp2

from model.flake import FlakeType, FlakeInfo, Issue
from common import data_interface, monorail_interface

from collections import defaultdict


def _get_or_create_flake_type(flake_type_tuple):
  """Get or create a FlakeType on datastore from the given tuple.

  Get or create a flake type on datastore from the given tuple. If the
  FlakeType is not found, a new one is created with last_updated set to
  datetime.datetime.min."""
  flake_types = FlakeType.query(FlakeType.project == flake_type_tuple[0],
                                FlakeType.step_name == flake_type_tuple[1],
                                FlakeType.test_name == flake_type_tuple[2],
                                FlakeType.config == flake_type_tuple[3])
  flake_types = flake_types.fetch(1)

  if flake_types:
    print "Existing"
    return flake_types[0]

  print "Created"
  flake_type = FlakeType(project=flake_type_tuple[0],
                         step_name=flake_type_tuple[1],
                         test_name=flake_type_tuple[2],
                         config=flake_type_tuple[3],
                         last_updated=datetime.datetime.min)
  flake_type.put()

  return flake_type


def _count_flakes_since_last_update(flakes_list, last_update):
  flakes_count = 0
  for flake in flakes_list:
    failure_time = datetime.datetime.utcfromtimestamp(float(flake[5]) / 1000)
    if failure_time > last_update:
      flakes_count += 1

  return flakes_count


def _get_updates_and_new_flakes(flakes_data):
  query_futures = []
  new_flakes_by_project = defaultdict(list)
  for flake_type_tuple, flakes_list in flakes_data.items():
    flake_type = _get_or_create_flake_type(flake_type_tuple)
    flakes_count = _count_flakes_since_last_update(flakes_list,
                                                   flake_type.last_updated)

    if not flakes_count:
      continue

    flake_info = FlakeInfo(flake_type=flake_type, flakes_count=flakes_count)

    if flake_type.last_updated == datetime.datetime.min:
      new_flakes_by_project[flake_type.project].append(flake_info)
    else:
      query_future = Issue.query(
          Issue.flake_types == flake_type.key).fetch_async()
      query_futures.append((query_future, flake_info))

    flake_type.last_updated = datetime.datetime.utcfromtimestamp(
        float(flakes_list[0][5]) / 1000)
    flake_type.put()

  new_flakes_by_issue = defaultdict(list)
  for query_future, flake_info in query_futures:
    for issue in query_future.get_result():
      new_flakes_by_issue[issue.key].append(flake_info)

  return new_flakes_by_project, new_flakes_by_issue


def create_issue(project, new_flakes):
  issue_id = monorail_interface.create_issue(project, new_flakes)
  flake_types = [flake_info.flake_type.key for flake_info in new_flakes]
  issue = Issue(project=project, issue_id=issue_id, flake_types=flake_types)
  issue.put()


def process_new_flakes():
  flakes_data = data_interface.get_flakes_data()
  new_flakes_by_project, new_flakes_by_issue = (
      _get_updates_and_new_flakes(flakes_data))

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
