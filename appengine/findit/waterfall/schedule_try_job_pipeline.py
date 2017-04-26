# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import hashlib

from common.waterfall import buildbucket_client
from common.waterfall import failure_type
from gae_libs.http.http_client_appengine import HttpClientAppengine
from gae_libs.pipeline_wrapper import BasePipeline
from gae_libs.pipeline_wrapper import pipeline
from model.wf_build import WfBuild
from waterfall import buildbot
from waterfall import monitoring
from waterfall import swarming_util
from waterfall import waterfall_config


class ScheduleTryJobPipeline(BasePipeline):
  """A base pipeline for scheduling a new try job for current build."""

  def _GetBuildProperties(
      self, master_name, builder_name, build_number, good_revision,
      bad_revision, try_job_type, suspected_revisions):
    properties = {
        'recipe': 'findit/chromium/%s' % (
            failure_type.GetDescriptionForFailureType(try_job_type)),
        'good_revision': good_revision,
        'bad_revision': bad_revision,
        'target_mastername': master_name,
        'referenced_build_url': buildbot.CreateBuildUrl(
            master_name, builder_name, build_number)
    }

    if suspected_revisions:
      properties['suspected_revisions'] = suspected_revisions

    return properties

  def _OnTryJobTriggered(
      self, try_job_type, master_name, builder_name):  # pragma: no cover.
    monitoring.try_jobs.increment(
        {
            'operation': 'trigger',
            'type': try_job_type,
            'master_name': master_name,
            'builder_name': builder_name
        })

  def _GetTrybot(self, master_name, builder_name,
                force_swarmbucket=False):  # pragma: no cover.
    """Returns the master and builder on the tryserver to run the try job. """
    try_master, try_builder = waterfall_config.GetWaterfallTrybot(
        master_name, builder_name)
    if force_swarmbucket:
      if try_master == 'tryserver.chromium.linux' and (
          try_builder == 'linux_chromium_variable'):
        try_master = 'luci.chromium.try'
        try_builder = 'LUCI linux_chromium_variable'
      else:
        raise pipeline.Abort('%s, %s is not supported on swarmbucket yet.',
                             master_name, builder_name)
    return try_master, try_builder

  def _GetCacheName(self, master, builder, build_number, try_job_type):
    def GetHashPortion(master, builder):
      return hashlib.sha256('%s:%s' % (master, builder)).hexdigest()

    cache_master = master
    cache_builder = builder
    original_build = WfBuild.Get(master, builder, build_number)
    print try_job_type
    if try_job_type != failure_type.GetDescriptionForFailureType(
        failure_type.COMPILE):
      cache_master = original_build.data['properties'].get(
          'parent_mastername', cache_master)
      cache_builder = original_build.data['properties'].get(
          'parent_buildername', cache_builder)
    return 'builder_' + GetHashPortion(cache_master, cache_builder)

  def _TriggerTryJob(
      self, master_name, builder_name, build_number, properties,
      additional_parameters, try_job_type, force_swarmbucket=False):

    tryserver_mastername, tryserver_buildername = self._GetTrybot(
        master_name, builder_name, force_swarmbucket)

    dimensions = swarming_util.GetDimensionsForTryjob(
        master_name, builder_name, build_number, HttpClientAppengine())

    cache_name = self._GetCacheName(
        master_name, builder_name, build_number, try_job_type)

    try_job = buildbucket_client.TryJob(
        tryserver_mastername, tryserver_buildername, None, properties, [],
        additional_parameters, cache_name, dimensions)
    error, build = buildbucket_client.TriggerTryJobs([try_job])[0]

    self._OnTryJobTriggered(try_job_type, master_name, builder_name)

    if error:  # pragma: no cover
      raise pipeline.Retry(
          'Error "%s" occurred. Reason: "%s"' % (error.message, error.reason))

    return build.id

  # Arguments number differs from overridden method - pylint: disable=W0221
  def run(
      self, master_name, builder_name, build_number, good_revision,
      bad_revision, try_job_type, suspected_revisions):
    raise NotImplementedError()
