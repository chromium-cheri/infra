# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import base64
import json
import logging

from google.protobuf.field_mask_pb2 import FieldMask

from gae_libs.handlers.base_handler import BaseHandler, Permission

from common.waterfall import buildbucket_client
from v2 import projects
from v2.services.detection import failure_entrypoint


class BuildCompletionProcessor(BaseHandler):
  """Detects failed builds for the failure entry point to do further processing."""
  PERMISSION_LEVEL = Permission.APP_SELF

  def HandlePost(self):
    build = json.loads(self.request.body)
    project = build['project']
    bucket = build['bucket'].split('.')[-1]  # "luci.chromium.ci" => "ci"
    builder_name = build['builder_name']

    # Skip builders that are in the whitelist of a given project/bucket.
    supported_builders = projects.LUCI_PROJECTS.get(project, {}).get(bucket)
    if not supported_builders or builder_name not in supported_builders:
      return

    assert bucket == 'ci', 'Only support ci bucket for now, but got %r' % bucket

    build_id = build['build_id']
    build = buildbucket_client.GetV2Build(
        build_id,
        fields=FieldMask(paths=[
            'id', 'output.properties', 'input', 'builder', 'steps']))

    # Skip builds that didn't fail.
    if build.status != 'FAILURE':
      logging.debug('Build %s/%s/%s/%s is not a failure',
                    project, bucket, builder_name, build_id)
      return

    context = {
        'gitiles-host': projects.GERRIT_PROJECTS[project]['gitiles'],
        'gitiles-project': projects.GERRIT_PROJECTS[project]['name'],
        'gitiles-ref': build.input.gitiles_commit.ref,
        'gitiles-id': build.input.gitiles_commit.id,
    }

    failure_entrypoint.ClassifyPostsubmitFailures(context, build)
