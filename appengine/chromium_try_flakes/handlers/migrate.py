# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import logging
import webapp2

from model.flake import Flake, FlakeType, Issue

from google.appengine.ext import ndb


def _get_flake_types_from_flake(flake):
  if flake.is_step:
    return {
        (flake.name, None): FlakeType(project='chromium', step_name=flake.name,
                                      test_name=None, config=None,
                                      last_updated=flake.issue_last_updated)
        }

  flake_types = {}

  flaky_run_futures = ndb.get_multi_async(flake.occurrences)
  for flaky_run_future in flaky_run_futures:
    flaky_run = flaky_run_future.get_result()
    if flaky_run is not None:
      flake_types.update({
          (flake_occurrence.name, flake.name): FlakeType(
              project='chromium', step_name=flake_occurrence.name,
              test_name=flake.name, config=None,
              last_updated=flake.issue_last_updated)
          for flake_occurrence in flaky_run.flakes
          if flake_occurrence.failure == flake.name
      })

  return flake_types


def _put_flake_types(flake_types_db):
  if not flake_types_db:
    return

  db_keys, flake_types = zip(*(flake_types_db.items()))
  flake_type_keys = ndb.put_multi_async(flake_types)

  flake_types_db.update({
      db_key: flake_type_key.get_result()
      for db_key, flake_type_key in zip(db_keys, flake_type_keys)
  })


class Migrate(webapp2.RequestHandler):
  def get(self):
    if Issue.query().count(1) > 0 or FlakeType.query().count(1) > 0:
      self.response.out.write('Found Issue or FlakeType entities in datastore. '
                              'Please remove them before trying to migrate '
                              'data again.')
      self.response.set_status(400)
      return

    flake_types_db = {}
    flake_types_by_issue = collections.defaultdict(set)

    flakes = Flake.query(Flake.issue_id > 0).fetch()
    for flake_number, flake in enumerate(flakes, 1):
      flake_types = _get_flake_types_from_flake(flake)
      flake_types_by_issue[flake.issue_id].update(flake_types.keys())
      flake_types_db.update(flake_types)
      if flake_number % 500 == 0:  # pragma: no cover
        logging.info('Processed %d flakes so far.' % flake_number)

    _put_flake_types(flake_types_db)
    logging.info('Done processing FlakeTypes. Starting to process Issues')

    for issue_id, flake_types in flake_types_by_issue.iteritems():
      # We might have found the same flake_type more than once.
      flake_type_keys = [
          flake_types_db[flake_type]
          for flake_type in flake_types
      ]
      Issue(project='chromium', issue_id=issue_id,
            flake_type_keys=flake_type_keys).put()

    logging.info('Done processing Issues. Migration completed.')
