# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""This serves as a handler for PubSub push for builds."""

import base64
import json
import logging
import urlparse

from gae_libs import token
from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission
from gae_libs.pipelines import AsynchronousPipeline

from model.isolated_target import IsolatedTarget


class CompletedBuildPubsubIngestor(BaseHandler):
  """Adds isolate targets to the index when pubsub notifies of completed build.

  """

  PERMISSION_LEVEL = Permission.ANYONE  # Protected with login:admin.

  def HandlePost(self):
    logging.debug('Post body: %s', self.request.body)
    try:
      envelope = json.loads(self.request.body)
      message_bytes = base64.b64decode(envelope['message']['data'])
      try:
        message_data = json.loads(message_bytes)
        logging.debug('Message data: %s', message_data)
        build = message_data.get('build')
        return self._IngestJson(build)
      except ValueError:
        build = Build()
        build.ParseFromString(message_bytes)
        return self._IngestProto(build)

    except (ValueError, KeyError) as e:
      # Ignore requests with invalid message.
      logging.warning('Unexpected PubSub message format: %s', e.message)

  def _IngestProto(self, build):
    """Process a build described in a proto, i.e. buildbucket v2 api format."""
    raise NotImplementedError()

  def _IngestJson(self, build):
    """Process a build described in JSON, i.e. buildbucket v1 api format."""
    result_details = json.loads(build.get('result_details_json', '{}'))
    tags = build.get('tags', [])
    properties = result_details.get('properties', {})

    swarm_hashes_properties = {}
    for k, v in properties.iteritems():
      if k.startswith('swarm_hashes_'):
        swarm_hashes_properties[k] = v
    if not swarm_hashes_properties:
      logging.debug('Build does not have swarm_hashes property')
      return

    master_name = properties.get('parent_mastername',
                                 properties.get('mastername', ''))
    builder_name = properties.get('parent_buildername',
                                  properties.get('buildername', ''))
    bucket = build.get('bucket')

    # Legacy defaults. For buildbot builds we want to populate the luci project
    # and bucket with their post-luci-migration values.
    luci_project = 'chromium'
    luci_bucket = 'try' if 'tryserver' in master_name else 'ci'

    # For luci builds, we derive the project and bucket from the "full" bucket
    # name.
    # e.g. for 'luci.chromium.ci' chromium is the project and ci is the bucket
    # proper (as per buildbucket v2).
    if bucket.startswith('luci.'):
      _, luci_project, luci_bucket = bucket.split('.', 2)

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

    # TODO: Non-CI builds need to get this some other way.

    build_url = build.get('url')
    build_id = build.get('id')
    gerrit_patch = _GetGerritPatch(tags)

    result = []
    for prop_name in swarm_hashes_properties:
      ref, commit_position, with_patch = _DecodeSwarmingHashesPropertyName(
          prop_name)
      swarm_hashes = swarm_hashes_properties[prop_name]
      for target_name, isolated_hash in swarm_hashes.iteritems():
        entity = IsolatedTarget.Create(
            luci_project=luci_project,
            bucket=luci_bucket,
            master_name=master_name,
            builder_name=builder_name,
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


def _GetTag(tags, tag_name):
  for tag in tags:
    if tag.startswith(tag_name + ':'):
      return tag[len(tag_name) + 1:]
  return ''


def _GetGerritPatch(tags):
  buildset = _GetTag(tags, 'buildset')
  gerrit_prefix = 'patch/gerrit/'
  if buildset.startswith(gerrit_prefix):
    return buildset[len(gerrit_prefix):]
  return ''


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
