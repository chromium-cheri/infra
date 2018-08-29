# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import json
import logging
import os

import cloudstorage as gcs

from gae_libs.caches import PickledMemCache
from gae_libs.caches import CompressedMemCache
from libs.cache_decorator import Cached

from common.findit_http_client import FinditHttpClient
from infra_api_clients.swarming import swarming_util
from model.test_location import TestLocation
from services import ci_failure
from services import swarmed_test_util
from services import swarming

_COMPONENT_CACHE_NAMESPACE = 'flake-occurrence-component'
_COMPONENT_MAPPING_LOCATION = '/chromium-owners/component_map_subdirs.json'
_HTTP_CLIENT = FinditHttpClient()


def GetComponentAndTeamForFlakeOccurrence(flake_occurrence):
  """Determines monorail component and team for the test affected by flake."""
  locations = TestLocation.Get(flake_occurrence.test_name)
  if not locations:
    location = None
    step_metadata = ci_failure.GetStepMetadata(
        flake_occurrence.build_configuration.legacy_master_name,
        flake_occurrence.build_configuration.luci_builder,
        flake_occurrence.build_configuration.legacy_build_number,
        flake_occurrence.step_name)
    task_ids = step_metadata.get('swarm_task_ids')
    for task_id in task_ids:
      test_path = swarmed_test_util.GetTestLocation(task_id,
                                                    flake_occurrence.test_name)
      if test_path:
        location = TestLocation.Create(flake_occurrence.test_name,
                                       _NormalizePath(test_path.file))
        location.put()
        break
    if not location:
      logging.error(
          'Unable to find test location for %s in %s',
          flake_occurrence.test_name, '/'.join([
              flake_occurrence.build_configuration.legacy_master_name,
              flake_occurrence.build_configuration.luci_builder,
              str(flake_occurrence.build_configuration.legacy_build_number),
              flake_occurrence.step_name
          ]))
      return 'Unknown', 'Unknown'
  else:
    # TestLocation.Get returns a list of length 1 if the entity exists.
    location = locations[0]
  return _GetComponentAndTeamForPath(location.test_path)


@Cached(CompressedMemCache(), expire_time=3600)
def _GetComponentAndTeamMapping():
  try:
    return json.load(gcs.open(_COMPONENT_MAPPING_LOCATION))
  except (ValueError, gcs.Error) as e:
    raise Exception(
        'ComponentAndTeam mapping at %s is unavailable or invalid: %s' %
        (_COMPONENT_MAPPING_LOCATION, e.message))


def _GetComponentAndTeamForPath(path):
  component_map = _GetComponentAndTeamMapping()
  component = component_map['dir-to-component'].get(
      _NormalizePath(path), 'Unknown')
  team = component_map['component-to-team'].get(component, 'Unknown')
  return component, team


def _NormalizePath(path):
  # Remove file, keep directory.
  path = os.path.dirname(path)
  while path.startswith(os.pardir):
    # Remove leading '../'
    path = os.path.relpath(path, os.pardir)
  return path
