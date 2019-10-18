# coding=utf8
# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utility functions to communicate with buildbucket."""

import collections
import contextlib
import datetime
import json
import logging
import re
import threading
import uuid

from google.protobuf import json_format

import googleapiclient.errors

from infra_libs import ts_mon
from infra_libs.ts_mon.common import helpers

from infra_internal.services.cq import alerts
from infra_internal.services.cq import tryjob_cancelator
from infra_internal.services.cq import errors
from infra_internal.services.cq import service_util
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import bb_common_pb2
from infra_internal.services.cq.pb import cq_recipe_pb2
from infra_internal.services.cq.utils import decorators
from infra_internal.services.cq.verification import base
from infra_internal.services.cq.verification import tryjob_utils


def _set_job_result(job_result, bucket_result, result_details=None):
  # Status enum:
  # https://chromium.googlesource.com/infra/infra/+/master/appengine/cr-buildbucket/model.py
  if bucket_result['status'] == 'SCHEDULED':
    job_result['state'] = tryjob_utils.Job.PENDING
  elif bucket_result['status'] == 'STARTED':
    job_result['state'] = tryjob_utils.Job.RUNNING
  elif bucket_result['status'] == 'COMPLETED':
    if bucket_result['result'] == 'SUCCESS':
      job_result['state'] = tryjob_utils.Job.SUCCEEDED
    elif bucket_result['result'] == 'CANCELED':
      if bucket_result['cancelation_reason'] == 'TIMEOUT':
         job_result['state'] = tryjob_utils.Job.TIMED_OUT
      elif bucket_result['cancelation_reason'] == 'CANCELED_EXPLICITLY':
        job_result['state'] = tryjob_utils.Job.FAILED
      else:
        raise ValueError(
          'Unexpected bucket cancel reason: %s' %
          bucket_result['cancelation_reason'])
    elif bucket_result['result'] == 'FAILURE':
      job_result['state'] = tryjob_utils.Job.FAILED
      if (bucket_result['failure_reason'] == 'BUILDBUCKET_FAILURE' or
          bucket_result['failure_reason'] == 'INFRA_FAILURE'):
          job_result.setdefault('build_properties', {})['failure_type'] = (
              tryjob_utils.TRANSIENT_FAILURE)

      if bucket_result.get('result_details_json'):
        if result_details is None:
          result_details = json.loads(bucket_result['result_details_json'])
        # BB v2's summary_markdown is build.error.message in BB v1.
        summary_markdown = result_details.get('error', {}).get('message')
        if summary_markdown:
          job_result['summary_markdown'] = summary_markdown

    else:
      raise ValueError(
          'Unexpected bucket result: %s' % bucket_result['result'])
  else:
    raise ValueError('Unexpected bucket status: %s' % bucket_result['status'])
  assert job_result['state'] in tryjob_utils.Job.States


class BuildSummary(dict):
  """A summary of buildbucket output for a single build.

  This class is just a named wrapper around a dict. In the future, it would be
  nice to create a proper class with well defined properties. For now, see
  _make_build_summary() for the list of keys.
  """
  def __init__(self, *arg, **kw):
    super(BuildSummary, self).__init__(*arg, **kw)


def _make_build_summary(bucket_result, parameters=None):
  """Converts buildbucket bucket result to a BuildSummary"""
  build_summary = BuildSummary()
  result_details = {}
  # build_id is integer, but because it can be a large int64, it's encoded as
  # string in JSON. So, convert it back to integer.
  build_summary['build_id'] = int(bucket_result['id'])
  build_summary['do_not_retry'] = False
  if bucket_result.get('result_details_json'):
    result_details = json.loads(bucket_result['result_details_json'])
  if result_details:
    build_summary['build_properties'] = result_details.get('properties', {})
    build_summary['buildnumber'] = (
        build_summary['build_properties'].get('buildnumber'))
    # By default, the cq should retry failing builds.
    build_summary['do_not_retry'] = (
        build_summary['build_properties'].get('do_not_retry', False))
  else:
    build_summary['build_properties'] = {}
  build_summary['status_changed_ts'] = _timestamp_to_datetime(
      bucket_result['status_changed_ts'])
  build_summary['created_ts'] = _timestamp_to_datetime(
      bucket_result['created_ts'])
  if parameters is None:
    # For ease of testing.
    parameters = json.loads(bucket_result['parameters_json'])
  build_summary['builder'] = parameters['builder_name']
  build_summary['bucket'] = bucket_result['bucket']
  build_summary['category'] = parameters.get('category', '')
  if bucket_result.get('url'):
    build_summary['url'] = bucket_result['url']
  _set_job_result(build_summary, bucket_result, result_details)
  return build_summary


def _timestamp_to_datetime(timestamp):
  return zulu.EPOCH + datetime.timedelta(microseconds=int(timestamp))


def _raise_if_response_error_json(response_json, api_action, context):
  """Same as _raise_if_response_error but decodes response from json.

  If decoding fails, does nothing.
  """
  try:
    response = json.loads(response_json)
  except ValueError:
    return
  return _raise_if_response_error(response, api_action, context)


def _raise_if_response_error(response, api_action, context):
  """Raises BuildbucketError if response indicates error.

  The response will have an 'error' key if anything goes wrong,
  and may also contain message or reason.
  """
  if not response.get('error'):
    return
  if (api_action == 'cancel_batch' and
      response['error'].get('reason') == 'BUILD_IS_COMPLETED'):
    # CQ tries to cancel to save resources, so if build's already finished,
    # it doesn't matter.
    return
  msg = ('%s encountered error when executing %s. Reason: %s. Message: %s.' % (
      context, api_action,
      response['error'].get('reason', ''),
      response['error'].get('message', '')))

  if api_action == 'put':
    # Check if CQ has no SCHEDULE permission for a bucket,
    # or bucket or builder don't exist.
    # Buildbucket produces different messages in such cases:
    #   user x@y.z cannot add builds to bucket v8
    #   auth error while calling swarming on behalf of ...
    #   user x@y.z cannot access bucket u'v8'
    #   Builder u'<BUILDER>' is not found in bucket u'<project>/<bucket>'
    #     (NOTE: this error only happens if CQ has READER access to this bucket)
    # From CQ PoV they are the same and should result in BuildbucketConfigError.
    # See also http://crbug.com/512986 and https://crbug.com/819286.
    match = re.match(
        "^user .* cannot (add builds to|access) bucket u?'?([^']+)'?$",
        response['error'].get('message', ''),
        re.IGNORECASE)
    if match:
      bucket = match.group(2).strip()
      raise BuildbucketConfigError(msg, bucket, api_action)
    if re.match('auth error while calling swarming on behalf of',
                response['error'].get('message', ''),
                re.IGNORECASE):
      raise BuildbucketConfigError(msg, None, api_action)
    match = re.match(
        "^builder u?'?(.+)'? is not found in bucket u?'?([^']+)'?$",
        response['error'].get('message', ''),
        re.IGNORECASE)
    if match:
      builder = match.group(1)
      bucket = match.group(2)
      raise BuildbucketConfigError(msg, bucket, api_action, builder)

  raise BuildbucketError(msg)


def _get_result_parameters(bucket_result):
  if not bucket_result.get('parameters_json'):
    return None, 'missing parameters_json'
  try:
    parameters = json.loads(bucket_result['parameters_json'])
  except ValueError as e:
    return None, 'bad parameters_json: %s' % e
  if not parameters.get('builder_name'):
    return None, 'missing builder_name'
  if not parameters.get('properties'):
    return None, 'missing properties'
  if not isinstance(parameters['properties'], dict):
    return None, 'bad properties type: %s' % type(parameters['properties'])
  return parameters, None


class BuildbucketError(Exception):
  pass


class BuildbucketConfigError(BuildbucketError):
  """Indicates unrecoverable from CQ PoV error.

  Either builder doesn't exist or CQ has no access to trigger it.
  """
  def __init__(self, msg, bucket_name, api_action, builder_name=None):
    super(BuildbucketConfigError, self).__init__(msg)
    self.bucket_name = bucket_name
    self.api_action = api_action
    self.builder_name = builder_name


class Buildbucket(object):
  """Buildbucket as used by try job verifiers."""

  fetch_durations_metric = ts_mon.CumulativeDistributionMetric(
      'commit_queue/buildbucket_fetch_all/durations',
      'Amount of time taken to fetch builds across all patchsets.',
      [ts_mon.StringField('status'),
       ts_mon.IntegerField('patchsets')],
      bucketer=ts_mon.GeometricBucketer(10**0.04),
      units=ts_mon.MetricsDataUnits.SECONDS)

  def __init__(self, host, creds_file, cancelator):
    self._host = host
    self._creds_file = creds_file
    self._cancelator = cancelator
    self._error_manager = errors.ErrorManager('buildbucket')

  @contextlib.contextmanager
  def _lease_service(self, operation):
    """Leases a buildbucket object to communicate with cr-buildbucket AE."""
    with self._error_manager.track_exceptions():
      with service_util.lease(self._host, 'buildbucket', 'v1', self._creds_file,
                              metric_name='buildbucket-%s' % operation) as obj:
        yield obj

  @decorators.cached_property
  def _self_as_bb_idenity(self):
    """Email of the service account CQ is using as seen by Buildbucket."""
    with open(self._creds_file, 'rb') as f:
      key = json.load(f)
    return 'user:%s' % key['client_email']

  def _is_created_by_cq(self, build):
    """Returns True if a given build was created by CQ itself."""
    return self._self_as_bb_idenity == build['created_by']

  def _suitability_check(
      self, actual_properties, attempt, first_cl_patchset, builder):
    """Checks that a tryjob from buildbucket is actually suitable for CQ.

    This is necessary because not only CQ can schedule on buildbucket,
    and some of those builds are actually identical to what a CQ would schedule.

    In fact, a developer manually triggering tryjobs from Gerrit UI or command
    line *without extra parameters* should be recognized by CQ as suitable.

    But, one can also use `git cl try` with custom properties, potentially
    running just 1 test. These builds shouldn't be suitable for CQ.

    Returns either None if suitable, or a reason why not as a string.
    """
    IGNORED = set([
      # These CQ doesn't really care.
      'attempt_start_ts',
      'category',
      'master',
      'reason',
      # These two are automatically set by buildbucket.
      'blamelist',
      'recipe',
      'repository',

      # Requester might change when builds are triggered by other builders.
      # E.g. a service account will be used.
      'requester',

      '$recipe_engine/cq',
    ])

    expected = self._get_job_parameters(
        attempt, first_cl_patchset,
        experimental=False, builder=builder)['properties']

    # Special case for revision, because git cl try doesn't specify revision by
    # default, but it gets set by buildbot somehow (http://crbug.com/561046).
    # TODO(tandrii): delete legacy in https://crbug.com/925954.
    if (len(attempt.cls) == 1
        and ('revision' not in actual_properties or
             actual_properties['revision'] is None or
             actual_properties['revision'] == '')):
      # No 'revision' or None (null in json) or empty string is supposedely
      # equivalent to HEAD, which CQ sets :( .
      assert expected['revision'] == 'HEAD', 'please do not make it worse'
      expected.pop('revision')
      actual_properties.pop('revision', None)

    # Filter all parent_* properties. CQ does not care about them. They're
    # set only on triggered builders and never by CQ.
    for k in list(actual_properties):
      if k.startswith('parent_'):
        del actual_properties[k]

    # Special case for testfilter because empty list is equivalent to absence.
    assert 'testfilter' not in expected
    if 'testfilter' in actual_properties:
      if actual_properties['testfilter'] == []:
        actual_properties.pop('testfilter')
      else:
        return 'testfilter is specified: %s' % actual_properties['testfilter']

    missing = set(expected).difference(actual_properties).difference(IGNORED)
    if missing:
      return 'missing properties: %s' % sorted(missing)
    extra = set(actual_properties).difference(expected).difference(IGNORED)
    if extra:
      return 'extra properties: %s' % sorted(extra)

    diff = []
    for prop in set(expected).difference(IGNORED):
      e, a = expected[prop], actual_properties[prop]
      if prop == 'testfilter':
        # Special case because it's a list.
        a = map(unicode, a)
        e = map(unicode, e)
      else:
        # Convert to unicode strings. This helps in case custom properties have
        # non-unicode chars, and, notably, this also helps in case of issue and
        # patchset being integers.
        e, a = map(unicode, [e, a])
      if e != a:
        diff.append('%s: %s!=%s' % (prop, e, a))

    if diff:
      return 'unmatched properties: %s' % ', '.join(sorted(diff))
    return None

  def _convert_bucket_result(
      self, bucket_result, attempt, first_cl_patchset, required_build_set):
    parameters, error = _get_result_parameters(bucket_result)
    if error:
      return None, error
    rb = required_build_set.search(
        bucket_result['bucket'], parameters['builder_name'])
    if rb is None:
      if bucket_result['bucket'].startswith('skia.'):
        # HACK for Skia, see https://crbug.com/skia/9147#c10.
        # TODO(tandrii): remove this after  bb v2 switch.
        if bucket_result['bucket'].startswith('skia.internal'):
          maybe_bucket = 'luci.skia-internal.' + bucket_result['bucket']
        else:
          maybe_bucket = 'luci.skia.' + bucket_result['bucket']
      elif bucket_result['bucket'].startswith('g3.webrtc-internal'):
        # HACK for webrtc, see https://crbug.com/974194#c9
        # TODO(tandrii): remove this after bb v2 switch.
        maybe_bucket = 'luci.webrtc-internal.' + bucket_result['bucket']
      else:
        maybe_bucket = ''  # won't be found in required_build_set.
      rb = required_build_set.search(maybe_bucket, parameters['builder_name'])
      if rb is None:
        return None, 'not required builder'
      bucket_result['bucket'] = maybe_bucket

    if rb.triggered_by is None and not self._is_created_by_cq(bucket_result):
      # CQ should re-use equivalent builds triggered via Gerrit UI, `git cl try`
      # and other tooling.
      # However, `git cl try` and other tooling may specify additional
      # properties, affecting say which tests are being run. CQ shouldn't re-use
      # these builds.
      # So, CQ must verify that such builds don't have any unexpected
      # properties.
      error = self._suitability_check(
          parameters['properties'], attempt, first_cl_patchset,
          parameters['builder_name'])
      if error:
        return None, error

    return _make_build_summary(bucket_result, parameters), None

  def _get_job_parameters(
      self, attempt, first_cl_patchset, experimental, builder):
    # TODO(tandrii): delete first_cl_patchset after https://crbug.com/925954.
    # All Attempt implementations must provide this.
    assert attempt.mode != attempt.Mode.DISAGREEMENT
    cq_recipe_input = cq_recipe_pb2.Input(
        active=True,
        dry_run=(attempt.mode == attempt.Mode.DRY_RUN),
        experimental=experimental,
        top_level=True)
    parameters = {
      'builder_name': builder,
      'changes': attempt.get_try_job_changes(),
      # Hack to specify Gerrit CL's projects in bb v1.
      'gerrit_changes': [
        json_format.MessageToDict(bb_common_pb2.GerritChange(
          host=cl.hostname,
          change=cl.number,
          patchset=cl.patchset,
          project=cl.project,
        ))
        for cl in attempt.cls_ordered_for_commit
      ],
      'properties': {
        # This attribute is used (as of Oct 2016) in buildbot to avoid sending
        # emails to blamelist on tryjob end (success or failure).
        # TODO(tandrii): delete on March 1st, 2019, as buildbot is no longer
        # supported.
        'reason': 'CQ',
        '$recipe_engine/cq': json_format.MessageToDict(
            cq_recipe_input, preserving_proto_field_name=True)
      }
    }
    if len(attempt.cls) == 1:
      # Using >1 CL requires using new properties.
      # TODO(tandrii): delete legacy in https://crbug.com/925954.
      parameters['properties'].update(
          attempt.cls[0].get_try_job_properties(first_cl_patchset))
    return parameters

  def trigger_try_jobs(self, attempt, required_build_set, experimental):
    """Triggers specified tryjobs from Buildbucket.

    Args:
      attempt (Attempt): collection of CLs on which to trigger tryjobs.
      required_build_set (RequiredBuildSet): specifies which builders should be
        triggered.
      experimental: True if the decision to land CL does not depend on this
        tryjob result.

    Returns:
      None or Exception object.
    """
    # It'd be Pythonic to raise instead of returning an exception, but sadly the
    # rest of the code stubbornly prefers to not catch exceptions.
    tags = [
     'user_agent:cq',
     'cq_experimental:%s' % ('true' if experimental else 'false'),
     'cq_attempt_key:%s' % (attempt.monitoring_attempt_key,)
    ]
    tags.extend('user:%s' % u for u in sorted(
        set(cl.owner for cl in attempt.cls)))
    for cl in attempt.cls_ordered_for_commit:
      tags.append('buildset:' + cl.get_try_job_buildset(cl.patchset))

    # TODO(tandrii): delete first_cl_patchset after https://crbug.com/925954.
    first_cl_patchset = attempt.cls[0].patchset
    batch_body = []
    for b in required_build_set.get_directly_triggerable():
      batch_body.append({
          'bucket': b.bucket_name,
          'parameters_json': json.dumps(self._get_job_parameters(
              attempt, first_cl_patchset, experimental, b.builder_name)),
          'client_operation_id': str(uuid.uuid4()),
          'tags': tags,
      })
    logging.debug('triggering %d builds for %s', len(batch_body), attempt)
    try:
      try:
        with self._lease_service('schedule') as service:
          req = service.put_batch(body={
              'builds': batch_body
          })
          # Retrying blocks other tryjobs, increasing CQ response time.
          # CQ will retry during next loop anyway.
          response = req.execute(num_retries=0)

          # Register all successfully triggered build_id first.
          for result in response.get('results', []):
            build = result.get('build', {})
            if build.get('status') not in ('SCHEDULED', 'STARTED'):
              # Log only unexpected results.
              logging.debug('put_batch RPC one result: %s', result)
            if build.get('id') and build.get('created_ts'):
              self._cancelator.on_known_build(build, attempt)

          # Now raise on any failure.
          for result in response.get('results', []):
            _raise_if_response_error(result, 'put', attempt)
        return None
      except googleapiclient.errors.HttpError as e:
        if e.resp.status == 403:
          _raise_if_response_error_json(e.content, 'put', attempt)
        raise
    except Exception as e:
      errors.report_error_to_mon('failed-to-trigger-tryjobs')
      logging.warning('Unexpected error triggering tryjobs for %s: %s',
                      attempt, e)
      return e

  def _fetch_buildset_try_jobs(self, attempt, buildset):
    """Fetches builds for a given buildset.

    Returns map of buildbucket build results indexed by their buildbucket id.
    """
    build_map = {}
    start_cursor = ''
    while True:
      with self._lease_service('search') as service:
        # Don't specify buckets in the query, as it doesn't make faster, but
        # slower. Not specifying buckets also avoids permission errors if CQ
        # has no access to at least one bucket. Since SCHEDULE permission
        # includes READ permission, if CQ lacks READ permission, it'll not be
        # able to schedule anyway. See also discussion on
        # https://chromereviews.googleplex.com/462847013/.
        req = service.search(
            tag=['buildset:%s' % buildset],
            include_experimental=True,
            max_builds=40,
            start_cursor=start_cursor,
        )
        response = req.execute(num_retries=5)
        _raise_if_response_error(response, 'search', attempt)
        for build in response.get('builds', []):
          build_map[build['id']] = build
        start_cursor = response.get('next_cursor', '')
        if not start_cursor:
          break
    return build_map

  def search_async(self, attempt, required_build_set):
    """Returns SearchFuture which calls |search| in background.

    A future can be polled for completion using |has_result| method,
    and actual result is provided by |get_result| method.
    """
    sync_call = lambda: self.search(attempt, required_build_set)
    return SearchFuture(sync_call, attempt)

  def search(self, attempt, required_build_set):
    """Fetch try job statuses for specified builders from Buildbucket.

    Args:
      attempt (Attempt): the patch of interest.
      required_build_set (RequiredBuildSet): which builders to search for.

    Returns:
      build_summaries_by_builder, error (dict, object):
        mapping of (bucket, builder) to list of BuildSummary objects, and the
        error if any.
    """
    if not required_build_set:
      return {}, None
    # There can be >1 CL in an attempt, and each CL may have >1 valid patchsets.
    # CQ needs to find tryjobs with 'buildset:' tag specified for each of the
    # CLs and pointing to one of valid patchsets. Querying for each possible
    # combination of valid patchsets scales expeontentially with number of CLs.
    # Instead, ask buildbucket for all tryjobs associated with any valid
    # patchset of just 1 CL, then filter resulting data to only those which
    # match valid patchsets in other CLs (done in `_check_buildsets_factory`).
    # TODO(tandrii): selecting CL with fewest valid patchsets is best,
    # but first CL will do for now.
    first_cl_patchsets = attempt.cls[0].get_try_job_valid_patchsets()
    with helpers.ScopedMeasureTime(
        self.fetch_durations_metric,
        extra_fields_values={'patchsets': len(first_cl_patchsets)}):
      return self._search(attempt, required_build_set, first_cl_patchsets)

  def _search(self, attempt, required_build_set, first_cl_patchsets):
    """Returns a summary of builds from all patchsets.

    Returns:
      See documentation for search().
    """
    build_map = {}
    build_summaries_by_builder = collections.defaultdict(list)
    try:
      for first_cl_patchset in first_cl_patchsets:
        buildset = attempt.cls[0].get_try_job_buildset(first_cl_patchset)
        cur_build_map = self._fetch_buildset_try_jobs(attempt, buildset)
        build_summary_by_builder_for_ps = self._convert_and_filter_results(
            cur_build_map, attempt, first_cl_patchset, required_build_set)
        build_map.update(cur_build_map)
        for builder, build_summary in (
            build_summary_by_builder_for_ps.iteritems()):
          build_summaries_by_builder[builder].extend(build_summary)

      if len(build_map) != sum(map(
          len, build_summaries_by_builder.itervalues())):
        logging.debug('%d fetched builds reduced to %d for %s', len(build_map),
                      sum(map(len, build_summaries_by_builder.itervalues())),
                      attempt)
      return build_summaries_by_builder, None
    except BuildbucketError as e:
      errors.report_error_to_mon('failed-to-fetch-tryjobs')
      return None, e
    except Exception as e:
      errors.report_error_to_mon('failed-to-fetch-tryjobs')
      logging.exception('Unexpected error fetching tryjobs for %s: %s',
                        attempt, e)
      return None, e

  def _convert_and_filter_results(
      self, build_map, attempt, first_cl_patchset, required_build_set):
    """Converts fetched results to CQ format and perform filtering.

    Returns list of BuildSummary objects indexed by (bucket, builder)
    """
    build_summaries_by_builder = collections.defaultdict(list)
    bids_by_error = collections.defaultdict(list)

    check_buildsets = _check_buildsets_factory(attempt)
    for bucket_result in build_map.itervalues():
      if not check_buildsets(bucket_result['tags']):
        bids_by_error['mismatching buildsets'].append(bucket_result['id'])
        continue
      if self._is_created_by_cq(bucket_result):
        self._cancelator.on_known_build(bucket_result, attempt)

      build_summary, error = self._convert_bucket_result(
          bucket_result, attempt, first_cl_patchset, required_build_set)
      if error:
        bids_by_error[error].append(bucket_result['id'])
        continue
      key = (build_summary['bucket'], build_summary['builder'])
      build_summaries_by_builder[key].append(build_summary)

    for error, bids in sorted(bids_by_error.items()):
      logging.debug(
          'Skipping %d builds for %s @ patchset %d due to %s (ids: %s)',
          len(bids), attempt, first_cl_patchset, error, sorted(map(int, bids)))
    return build_summaries_by_builder

  def cancel_batch(self, build_ids):
    """Cancels several builds given their IDs.

    Returns error if any.
    """
    assert build_ids, (type(build_ids), build_ids)
    with self._error_manager.capture_exceptions() as ctx:
      with self._lease_service('cancel_batch') as service:
        req = service.cancel_batch(
            body={'build_ids': map(str, build_ids)},
            # The requested fields will end up in CQ log, even though only
            # `error` ones are examined by CQ code directly below.
            fields='error,results(build(status),build_id,error)')
        response = req.execute(num_retries=0)
        _raise_if_response_error(response, 'cancel_batch', 'batch')
        for res in response['results']:
          _raise_if_response_error(res, 'cancel_batch', 'one of the batch')
    return ctx.error

  def get(self, build_id):
    """Fetches build from Buildbucket given its ID.

    Returns tuple of:
      build (dict): with keys {created_by,created_ts,id,status,tags}
      error (object|NoneType): error if any.
    """
    build = None
    with self._error_manager.capture_exceptions() as ctx:
      with self._lease_service('get') as service:
        req = service.get(
            id=str(build_id),
            # The requested fields will end up in CQ log, even though only
            # `error` ones are examined by CQ code directly below.
            fields='build(created_by,created_ts,id,status,tags),error')
        response = req.execute(num_retries=0)
        _raise_if_response_error(response, 'get', 'get')
        build = response['build']
    return build, ctx.error


class SearchFuture(threading.Thread):
  """Searches builds asynchronously by starting new thread."""

  # Special value when result isn't yet available.
  _waiting_for_result = object()

  # Keep track of instances for cleanliness of tests.
  _lock = threading.RLock()
  _all_finished = threading.Condition(_lock)
  _futures = {}

  @classmethod
  def _starting_hook(cls, obj):
    with cls._lock:
      cls._futures[id(obj)] = obj

  @classmethod
  def _ending_hook(cls, obj):
    with cls._lock:
      p = cls._futures.pop(id(obj))
      assert p is obj
      if not cls._futures:
        with cls._all_finished:
          cls._all_finished.notify_all()

  @classmethod
  def wait_for_all_futures_to_exit(cls, timeout):
    """Waits for futures to complete and returns if that has indeed happened.
    """
    with cls._all_finished:
      if cls._futures:
        cls._all_finished.wait(timeout=timeout)
      return not cls._futures

  def __init__(self, sync_call, attempt=None):
    super(SearchFuture, self).__init__(
        name='bb async%s' % (
          '-%s' % '-'.join(str(cl.number) for cl in attempt.cls)
          if attempt
          else ''))
    self._sync_call = sync_call
    self._lock = threading.RLock()
    self._ready = threading.Condition(self._lock)
    self._result = self._waiting_for_result
    self._started_time = zulu.now()
    self.daemon = True
    SearchFuture._starting_hook(self)
    self.start()

  def has_result(self):
    with self._lock:
      return self._result is not self._waiting_for_result

  def get_result(self):
    """Same return as |search| call of |Buildbucket| class."""
    assert self._result is not self._waiting_for_result
    self.join()
    if isinstance(self._result, Exception):
      raise self._result  # pylint: disable=raising-non-exception
    return self._result

  def elapsed(self):
    """Returns datetime.timedelta since the request start time."""
    return zulu.now() - self._started_time

  def run(self):
    try:
      try:
        result = self._sync_call()
      except Exception as e:
        result = e
      with self._lock:
        self._result = result
        self._ready.notifyAll()
    finally:
      SearchFuture._ending_hook(self)


def _check_buildsets_factory(attempt):
  """Returns callable checking if tags satisfy the attempt via buildsets.

  """
  # Challenge:
  #  each CL in the attempt has 1+ get_try_job_valid_patchsets(),
  #  so number of total possible valid buildsets grows exponentially.
  bs_to_cl_index = {}
  for i, cl in enumerate(attempt.cls):
    for ps in cl.get_try_job_valid_patchsets():
      bs_to_cl_index[cl.get_try_job_buildset(ps)] = i

  def check(tags):
    matched_cls = set()
    for t in tags:
      if not t.startswith('buildset:'):
        continue
      bs = t[len('buildset:'):]
      i = bs_to_cl_index.get(bs)
      if i is None or i in matched_cls:
        return False
      matched_cls.add(i)
    return len(matched_cls) == len(attempt.cls)
  return check
