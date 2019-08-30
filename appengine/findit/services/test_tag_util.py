# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import ast
import json
import logging
import re

from common.findit_http_client import FinditHttpClient
from gae_libs.caches import CompressedMemCache
from gae_libs.gitiles.cached_gitiles_repository import CachedGitilesRepository
from libs import test_name_util
from libs.cache_decorator import Cached
from model.flake.flake import DEFAULT_COMPONENT
from model.flake.flake import Flake
from model.flake.flake import TestLocation
from services import step_util
from services import swarmed_test_util

# Url to the file with the mapping from the directories to crbug components.
_COMPONENT_MAPPING_URL = ('https://storage.googleapis.com/chromium-owners/'
                          'component_map_subdirs.json')

# Special mapping between steps and components.
# So that Findit can still auto assign the component to some flakes' bugs even
# if cannot get their components based on test location.
_MAP_STEP_NAME_TO_COMPONENTS = {
    'context_lost_tests': ['Internals>GPU>Testing'],
    'depth_capture_tests': ['Internals>GPU>Testing'],
    'gpu_process_launch_tests': ['Internals>GPU>Testing'],
    'hardware_accelerated_feature_tests': ['Internals>GPU>Testing'],
    'info_collection_tests': ['Internals>GPU>Testing'],
    'maps_pixel_test': ['Internals>GPU>Testing'],
    'pixel_skia_gold_test': ['Internals>GPU>Testing'],
    'pixel_test': ['Internals>GPU>Testing'],
    'screenshot_sync': ['Internals>GPU>Testing'],
    'webgl_conformance_vulkan_passthrough_tests': [
        'Internals>GPU>Testing', 'Blink>WebGL'
    ],
    'webgl2_conformance_d3d11_validating_tests': ['Blink>WebGL'],
    'webgl2_conformance_gl_passthrough_tests': ['Blink>WebGL'],
    'webgl2_conformance_tests': ['Blink>WebGL'],
    'webgl_conformance_d3d11_validating_tests': ['Blink>WebGL'],
    'webgl_conformance_d3d9_passthrough_tests': ['Blink>WebGL'],
    'webgl_conformance_d3d9_validating_tests': ['Blink>WebGL'],
    'webgl_conformance_gl_passthrough_tests': ['Blink>WebGL'],
    'webgl_conformance_gles_passthrough': ['Blink>WebGL'],
    'webgl_conformance_tests': ['Blink>WebGL'],
}


@Cached(CompressedMemCache(), expire_time=3600)
def _GetChromiumDirectoryToComponentMapping():
  """Returns a dict mapping from directories to components."""
  status, content, _ = FinditHttpClient().Get(_COMPONENT_MAPPING_URL)
  if status != 200:
    # None result won't be cached.
    return None
  mapping = json.loads(content).get('dir-to-component')
  if not mapping:
    return None
  result = {}
  for path, component in mapping.iteritems():
    path = path + '/' if path[-1] != '/' else path
    result[path] = component
  return result


@Cached(CompressedMemCache(), expire_time=3600)
def _GetChromiumWATCHLISTS():
  repo_url = 'https://chromium.googlesource.com/chromium/src'
  source = CachedGitilesRepository(FinditHttpClient(), repo_url).GetSource(
      'WATCHLISTS', 'master')
  if not source:
    return None

  # https://cs.chromium.org/chromium/src/WATCHLISTS is in python.
  definitions = ast.literal_eval(source).get('WATCHLIST_DEFINITIONS')
  return dict((k, v['filepath']) for k, v in definitions.iteritems())


def _NormalizePath(path):
  """Returns the normalized path of the given one.

     Normalization include:
     * Convert '\\' to '/'
     * Convert '\\\\' to '/'
     * Resolve '../' and './'

     Example:
     '..\\a/../b/./c/test.cc' --> 'b/c/test.cc'
  """
  path = path.replace('\\', '/')
  path = path.replace('//', '/')

  filtered_parts = []
  for part in path.split('/'):
    if part == '..':
      if filtered_parts:
        filtered_parts.pop()
    elif part == '.':
      continue
    else:
      filtered_parts.append(part)

  return '/'.join(filtered_parts)


def _GetTestLocation(build_id, step_name, test_name, normalized_test_name):
  """Returns a TestLocation for the given test.

  Currently only supports webkit_layout_tests and Gtests.

  Args:
    step_name (str): The name of the step.
    test_name (str): The name of the test.
    normalized_step_name (str): The normalized version of the step name.
    normalized_test_name (str): The normalized version of the test name.
    build_id (int): Build id of the build.
  """
  if 'webkit_layout_tests' in step_name:
    # For Webkit layout tests, assume that the normalized test name is
    # the directory name.
    return TestLocation(
        file_path=_NormalizePath('third_party/blink/web_tests/%s' %
                                 normalized_test_name))
  elif test_name_util.GTEST_REGEX.match(normalized_test_name):
    # For Gtest, we read the test location from the output.json
    step_metadata = step_util.GetStepMetadata(
        build_id, step_name, partial_match=True)
    task_ids = step_metadata.get('swarm_task_ids')
    for task_id in task_ids:
      test_path = swarmed_test_util.GetTestLocation(task_id, test_name)
      if test_path:
        return TestLocation(
            file_path=_NormalizePath(test_path.file),
            line_number=test_path.line)
  return None


def _GetTestComponentFromLocation(test_location):
  """Use test file path to find the best matched component in the mapping.

  Args:
    test_location (TestLocation): The location of a test in the source tree.
  Returns:
    component (str): Test component or 'Unknown' if it could not be found.
  """
  component_mapping = _GetChromiumDirectoryToComponentMapping() or {}
  file_path = test_location.file_path
  index = len(file_path)
  while index > 0:
    index = file_path.rfind('/', 0, index)
    logging.info(file_path[0:index + 1])
    if index > 0 and file_path[0:index + 1] in component_mapping:
      return component_mapping[file_path[0:index + 1]]
  return DEFAULT_COMPONENT


def _GetTagsFromLocation(tags, test_location, component):
  """Returns alphabetically-sorted location-based tags for a test.

  Args:
    test_location (TestLocation): The location of a test in the source tree.
    component (str): The component of the test.
  """
  new_tags = set([
      t for t in (tags or [])
      if not t.startswith(('watchlist::', 'directory::', 'source::',
                           'parent_component::', 'component::'))
  ])

  file_path = test_location.file_path
  index = len(file_path)
  while index > 0:
    index = file_path.rfind('/', 0, index)
    if index > 0:
      new_tags.add('directory::%s' % file_path[0:index + 1])
  new_tags.add('source::%s' % file_path)

  watchlists = _GetChromiumWATCHLISTS() or {}
  for watchlist, pattern in watchlists.iteritems():
    if re.search(pattern, file_path):
      new_tags.add('watchlist::%s' % watchlist)

  new_tags.add('component::%s' % component)
  new_tags.add('parent_component::%s' % component)
  index = len(component)
  while index > 0:
    index = component.rfind('>', 0, index)
    if index > 0:
      new_tags.add('parent_component::%s' % component[0:index])
  return sorted(new_tags)


def _GetTestComponentsForGPUTest(build_id, step_name):
  """Use canonical step name to find the best matched components in the mapping.

  Args:
    step_name (str): The name of the step.
    build_id (int): Build id of the build.
  Returns:
    components ([str]): sorted list of components mapped to canonical step name.
  """
  canonical_step_name = step_util.GetCanonicalStepName(
      build_id, step_name) or step_name.split()[0]
  return sorted(_MAP_STEP_NAME_TO_COMPONENTS.get(canonical_step_name, []))


def _GetTagsForGPUTest(tags, components):
  """Returns alphabetically-sorted component-based tags for a GPU test.

  Args:
    components (set(str)): The components of a test.
  """
  new_tags = set([
      t for t in (tags or [])
      if not t.startswith(('watchlist::', 'directory::', 'source::',
                           'parent_component::', 'component::'))
  ])
  new_tags = new_tags.union(
      set(['component::%s' % component for component in components]))
  return sorted(new_tags)
