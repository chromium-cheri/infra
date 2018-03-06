# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import deferred
from google.appengine.ext import ndb

from libs import time_util
from model.flake.detection.flake import Flake
from model.flake.detection.flake_occurrence import FlakeOccurrence
from model.flake.detection.flake_occurrence import FlakeType
from services import bigquery_helper
from services.flake_detection import detection_filing_util

_PROJECT_ID = 'findit-for-me'
# TODO: Insert query.
_QUERY = ''

def CheckForIssueFilingForFlake(flake_urlsafe_key):
  flake = ndb.Key(urlsafe=flake_urlsafe_key).get()
  assert flake

  detection_filing_util.CheckAndFileBugForDetectedFlake(flake)

def CommitQueueToProjectId(cq_name):
  """Translates between commit queue name and project id."""
  if 'webrtc' in cq_name:
    return 'webrtc'
  elif 'v8' in cq_name:
    return 'v8'
  else:
    return 'chromium'

def QueryAndStoreFlakes():
  rows = bigquery_helper.RunQueryAndReturnResults(_PROJECT_ID, _QUERY)
  changed_flakes = []

  for row in rows:
    step_name = row['step_name']
    test_name = row['test_name']
    master_name = row['master_name']
    builder_name = row['builder_name']
    build_number = row['build_number']
    build_id = row['build_id']
    time_reported = time_util.GetUTCNow()
    flake_type = FlakeType.CQ_FALSE_REJECTION

    flake_key = '{}/{}'.format(step_name, test_name)
    print 'looking for key: ', flake_key
    flake = ndb.Key('FlakeOccurrence', flake_key).get()
    if not flake:
      print 'did not find it'
      project_id = CommitQueueToProjectId(row['cq_name'])
      flake = Flake(step_name=step_name, test_name=test_name,
                    project_id=project_id)

    occurrence = FlakeOccurrence(master_name=master_name,
                                 builder_name=builder_name,
                                 build_number=build_number,
                                 build_id=build_id,
                                 time_reported=time_reported,
                                 flake_type=flake_type)
    flake.flake_occurrences.append(occurrence)
    flake.put()

    changed_flakes.append(flake.key.urlsafe())

  # For each flake that was changed, check for potential issue filings.
  for changed_flake in changed_flakes:
    deferred.defer(CheckForIssueFilingForFlake, changed_flake)