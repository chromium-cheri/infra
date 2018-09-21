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

from infra_api_clients.swarming import swarming_util
from model.test_location import TestLocation
from services import step_util
from services import swarmed_test_util
from services import swarming

_COMPONENT_MAPPING_LOCATION = '/chromium-owners/component_map_subdirs.json'


def GetComponentForFlakeOccurrence(flake_occurrence):
  """Determines monorail component for the test affected by flake."""
  normalized_test_name = flake_occurrence.parent.normalized_test_name
  locations = TestLocation.Get(normalized_test_name)
  if not locations:
    location = None
    step_metadata = step_util.GetStepMetadata(
        flake_occurrence.build_configuration.legacy_master_name,
        flake_occurrence.build_configuration.luci_builder,
        flake_occurrence.build_configuration.legacy_build_number,
        flake_occurrence.step_name)
    task_ids = step_metadata.get('swarm_task_ids')
    for task_id in task_ids:
      test_path = swarmed_test_util.GetTestLocation(task_id,
                                                    flake_occurrence.test_name)
      if test_path:
        location = TestLocation.Create(normalized_test_name,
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
      return 'Unknown'
  else:
    # TestLocation.Get returns a list of length 1 if the entity exists.
    location = locations[0]
  return _GetComponentForPath(location.test_path)


@Cached(CompressedMemCache(), expire_time=3600)
def _GetComponentAndTeamMapping():
  try:
    return json.load(gcs.open(_COMPONENT_MAPPING_LOCATION))
  except (ValueError, gcs.Error) as e:
    raise Exception(
        'ComponentAndTeam mapping at %s is unavailable or invalid: %s' %
        (_COMPONENT_MAPPING_LOCATION, e.message))


def _GetComponentForPath(path):
  component_map = _GetComponentAndTeamMapping()
  component = component_map['dir-to-component'].get(
      _NormalizePath(path), 'Unknown')
  return component


def _NormalizePath(path):
  # Remove file, keep directory.
  path = os.path.dirname(path)
  while path.startswith(os.pardir):
    # Remove leading '../'
    path = os.path.relpath(path, os.pardir)
  return path
