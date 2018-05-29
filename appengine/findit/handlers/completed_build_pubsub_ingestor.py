# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""This serves as a handler for PubSub push for builds."""

import json
import logging
import urlparse

from google.protobuf.field_mask_pb2 import FieldMask

from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission

from common.waterfall.buildbucket_client import GetV2Build
from model.isolated_target import IsolatedTarget


class CompletedBuildPubsubIngestor(BaseHandler):
  """Adds isolate targets to the index when pubsub notifies of completed build.
  """

  PERMISSION_LEVEL = Permission.ANYONE  # Protected with login:admin.

  def HandlePost(self):
    logging.debug('Post body: %s', self.request.body)
    try:
      envelope = json.loads(self.request.body)
      build_id = envelope['message']['attributes']['build_id']
      return _IngestProto(int(build_id))
    except (ValueError, KeyError) as e:
      # Ignore requests with invalid message.
      logging.warning('Unexpected PubSub message format: %s', e.message)


def _DecodeSwarmingHashesPropertyName(prop):
  """Extact ref, commit position and patch status from property name.

  Args:
    prop(str): The property name is expected to be in the following format:
  swarm_hashes_<ref>(at){#<commit_position}<optional suffix>
  """
  prefix = 'swarm_hashes_'
  patch_suffix = '_with_patch'
  no_patch_suffix = '_without_patch'
  with_patch = False
  assert prop.startswith(prefix)
  prop = prop[len(prefix):]

  if prop.endswith(patch_suffix):
    with_patch = True
    prop = prop[:-len(patch_suffix)]
  elif prop.endswith(no_patch_suffix):
    prop = prop[:-len(no_patch_suffix)]

  ref, commit_position = prop.split('(at)', 1)
  # Commit postion expected to be in this format: {#123456} so we strip leading
  # and trailing characters.
  commit_position = int(commit_position[2:-1])

  return ref, commit_position, with_patch


def _IngestProto(build_id):
  """Process a build described in a proto, i.e. buildbucket v2 api format."""
  assert build_id
  build = GetV2Build(
      build_id,
      fields=FieldMask(paths=[
          'id', 'output.properties', 'input.*', 'view_url', 'status', 'tags',
          'builder'
      ]))

  if not build:
    return BaseHandler.CreateError(
        'Could not retrieve build #%d from buildbucket, retry' % build_id, 404)

  # Sanity check.
  assert build_id == build.id

  # In the enum specified in the file below builds that are not complete have
  # the 4 bit off.
  # infra/appengine/cr-buildbucket/proto/common_pb2.py
  mask = 0b100
  if not build.status & mask:
    logging.info('Cannot ingest non-completed builds')
    return

  properties_struct = build.output.properties
  tags = build.tags
  commits = build.input.gitiles_commits
  patches = build.input.gerrit_changes
  build_url = build.view_url

  # Convert the Struct to standard dict, to use .get, .iteritems etc.
  properties = {k: v for k, v in properties_struct.items()}

  swarm_hashes_properties = {}
  for k, v in properties.iteritems():
    if k.startswith('swarm_hashes_'):
      swarm_hashes_properties[k] = v

  if not swarm_hashes_properties:
    logging.debug('Build does not have swarm_hashes property')
    return

  master_name = properties.get('parent_mastername') or properties.get(
      'mastername')
  builder_name = properties.get('parent_buildername') or properties.get(
      'buildername')

  luci_project = build.builder.project
  luci_bucket = build.builder.bucket
  luci_builder = build.builder.builder

  if len(commits) > 0:
    gitiles_host = commits[0].host
    gitiles_project = commits[0].project
    gitiles_ref = commits[0].ref
  else:
    # Non-ci build, use 'repository' property instead to get base revision
    # information.
    repo_url = urlparse.urlparse(properties.get('repository', ''))
    gitiles_host = repo_url.hostname or ''
    gitiles_project = repo_url.path or ''

    # Trim "/" prefix and ".git" suffix so that "/chromium/src.git" becomes
    # "chromium/src"
    if gitiles_project.startswith('/'):
      gitiles_project = gitiles_project[1:]
    if gitiles_project.endswith('.git'):
      gitiles_project = gitiles_project[:-4]
    gitiles_ref = properties.get('gitiles_ref')

  gerrit_patch = None
  if len(patches) > 0:
    gerrit_patch = '/'.join(
        [patches[0].host, patches[0].change, patches[0].patchset])

  result = []
  for prop_name in swarm_hashes_properties:
    ref, commit_position, with_patch = _DecodeSwarmingHashesPropertyName(
        prop_name)
    swarm_hashes = swarm_hashes_properties[prop_name]
    for target_name, isolated_hash in swarm_hashes.items():
      entity = IsolatedTarget.Create(
          luci_project=luci_project,
          bucket=luci_bucket,
          master_name=master_name,
          builder_name=luci_builder or builder_name,
          gitiles_host=gitiles_host,
          gitiles_project=gitiles_project,
          gitiles_ref=gitiles_ref or ref,
          gerrit_patch=gerrit_patch if with_patch else '',
          build_url=build_url,
          target_name=target_name,
          isolated_hash=isolated_hash,
          commit_position=commit_position)
      entity.put()
      result.append(entity.key.pairs())
  return {'data': {'created rows': result}}
