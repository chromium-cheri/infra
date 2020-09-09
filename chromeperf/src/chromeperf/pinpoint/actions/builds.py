# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import dataclasses
import logging
import urllib
import json

from chromeperf.pinpoint import errors
from chromeperf.pinpoint.actions import updates
from chromeperf.pinpoint.models import change as change_module
from chromeperf.services import buildbucket_service
from chromeperf.services import gerrit_service
from chromeperf.services import request

FAILURE_MAPPING = {'FAILURE': 'failed', 'CANCELLED': 'cancelled'}


def _request_build(datastore_client,
                   builder_name,
                   change,
                   bucket,
                   build_tags,
                   task=None):
    base_as_dict = change.base_commit.AsDict(datastore_client)
    review_url = base_as_dict.get('review_url')
    if not review_url:
        raise errors.BuildGerritUrlNotFound(str(change.base_commit))

    url_parts = urllib.parse.urlparse(review_url)
    base_review_url = urllib.parse.urlunsplit(
        (url_parts.scheme, url_parts.netloc, '', '', ''))

    patch = change_module.GerritPatch.FromUrl(review_url)

    change_info = gerrit_service.get_change(base_review_url, patch.change)

    commit_url_parts = urllib.parse.urlparse(base_as_dict['url'])

    # Note: The ordering here for buildbucket v1 api is important.
    # crbug.com/937392
    builder_tags = []
    if change.patch:
        builder_tags.append(change.patch.BuildsetTags())
    builder_tags.append('buildset:commit/gitiles/%s/%s/+/%s' %
                        (commit_url_parts.netloc, change_info['project'],
                         change.base_commit.git_hash))
    builder_tags.extend(['%s:%s' % (k, v) for k, v in build_tags.items()])

    deps_overrides = {dep.repository_url: dep.git_hash for dep in change.deps}
    parameters = {
        'builder_name': builder_name,
        'properties': {
            # We're making Pinpoint use incremental builds to amortise the cost
            # of rebuilding the object files. Clobber builds indicate that a
            # builder will clean out previous build artifacts instead of re-using
            # potentially already-built object files from a previous checkout.
            # Incremental builds will be much faster especially with the help of
            # goma.
            'clobber': False,
            'revision': change.base_commit.git_hash,
            'deps_revision_overrides': deps_overrides,
        },
    }

    if change.patch:
        parameters['properties'].update(change.patch.BuildParameters())

    logging.debug('bucket: %s', bucket)
    logging.debug('builder_tags: %s', builder_tags)
    logging.debug('parameters: %s', parameters)

    pubsub_callback = None
    if build_tags:
        # This means we have access to Pinpoint job details, we should provide this
        # information to the attempts to build.
        pubsub_callback = {
            # TODO(dberris): Consolidate constants in environment vars?
            'topic':
            'projects/chromeperf/topics/pinpoint-swarming-updates',
            'auth_token':
            'UNUSED',
            'user_data':
            json.dumps({
                'job_id': build_tags.get('pinpoint_job_id'),
                'task': {
                    'type':
                    'build',
                    'id':
                    build_tags.get('pinpoint_task_id')
                    if not task else task.id,
                }
            })
        }
        logging.debug('pubsub_callback: %s', pubsub_callback)

    # TODO: Look up Buildbucket bucket from builder_name.
    # DO NOT SUBMIT: Figure out a way to depend directly on BuildBucket from
    # Pinpoint.
    return buildbucket_service.put(bucket, builder_tags, parameters,
                                   pubsub_callback)


def _build_tags_from_job(job):
    return collections.OrderedDict([
        ('pinpoint_job_id', job.job_id),
        ('pinpoint_user', job.user),
        ('pinpoint_url', job.url),
    ])


class ScheduleBuildBucketBuild(object):
    """Action to schedule a build via BuildBucket.

  This action will schedule a build via the BuildBucket API, and ensure that
  Pinpoint is getting updates via PubSub on request completions.

  Side Effects:

    - The Action will update the Task payload to include the build request
      information and the response from the BuildBucket service, and set the
      state to 'ongoing' on success, 'failed' otherwise.

  """
    def __init__(self, job, task, change, datastore_client):
        """Initializes a ScheduleBuildBucketBuild action.

    Args:
    - job: Details about a Pinpoint job.
    - task: The associated task that created this action.
    - change: A pinpoint.models.change.Change object.
    - datastore_client: A datastore.Client to use for updates.
    """
        self.job = job
        self.task = task
        self.change = change
        self.datastore_client = datastore_client

    @updates.log_transition_failures
    def __call__(self, context):
        # TODO(dberris): Maybe use a value in the context to check whether we
        # should bail?
        self.task.payload.update(
            {'tries': self.task.payload.get('tries', 0) + 1})
        updates.update_task(self.datastore_client,
                            self.job,
                            self.task.id,
                            new_state='ongoing',
                            payload=self.task.payload)
        result = _request_build(self.datastore_client,
                                self.task.payload.get('builder'), self.change,
                                self.task.payload.get('bucket'),
                                _build_tags_from_job(self.job), self.task)
        self.task.payload.update({'buildbucket_result': result})

        # TODO(dberris): Poll the ongoing build if the attempt to update fails, if
        # we have the data in payload?
        updates.update_task(self.datastore_client,
                            self.job,
                            self.task.id,
                            payload=self.task.payload)

    def __str__(self):
        return 'Build Action(job = %s, task = %s)' % (self.job.job_id,
                                                      self.task.id)


class UpdateBuildStatus(
        collections.namedtuple('UpdateBuildStatusAction',
                               ('datastore_client', 'job', 'task', 'change', 'event'))):
    __slots__ = ()

    @updates.log_transition_failures
    def __call__(self, accumulator):
        # The task contains the buildbucket_result which we need to update by
        # polling the status of the id.
        build_details = self.task.payload.get('buildbucket_result')
        if not build_details:
            logging.error(
                'No build details in attempt to update build status; task = %s',
                self.task)
            updates.update_task(self.datastore_client, self.job, self.task.id, new_state='failed')
            return None

        # Attempt to use the payload in a buildbucket pub/sub update to handle the
        # update without polling. Only poll as a last resort.
        build = self.event.payload
        if build is None or 'id' not in build:
            try:
                build_id = build_details.get('build', {}).get('id')
                if build_id is None:
                    logging.error(
                        'No build details stored in task payload; task = %s',
                        self.task)
                    self.task.payload.update({
                        'errors':
                        self.task.payload.get('errors', []) +
                        [{
                            'reason': 'MissingBuildDetails',
                            'message': 'Cannot find build details in task.',
                        }]
                    })
                    updates.update_task(self.datastore_client,
                                        self.job,
                                        self.task.id,
                                        new_state='failed',
                                        payload=self.task.payload)
                    return None

                build = buildbucket_service.get(build_id).get('build', {})
            except request.RequestError as e:
                logging.error('Failed getting Buildbucket Job status: %s', e)
                self.task.payload.update({
                    'errors':
                    self.task.payload.get('errors', []) +
                    [{
                        'reason': type(e).__name__,
                        'message': 'Service request error response: %s' %
                        (e, ),
                    }]
                })
                updates.update_task(self.datastore_client,
                                    self.job,
                                    self.task.id,
                                    new_state='failed',
                                    payload=self.task.payload)
                return None

        logging.debug('buildbucket response: %s', build)

        # Update the buildbucket result.
        self.task.payload.update({
            'buildbucket_job_status': build,
        })

        # Decide whether the build was successful or not.
        if build.get('status') != 'COMPLETED':
            # Skip this update.
            return None

        result = build.get('result')
        if not result:
            logging.debug('Missing result field in response, bailing.')
            self.task.payload.update({
                'errors':
                self.task.payload.get('errors', []) +
                [{
                    'reason': 'InvalidResponse',
                    'message': 'Response is missing the "result" field.'
                }]
            })
            updates.update_task(self.datastore_client,
                                self.job,
                                self.task.id,
                                new_state='failed',
                                payload=self.task.payload)
            return None

        self.task.payload.update({'build_url': build.get('url')})

        if result in FAILURE_MAPPING:
            self.task.payload.update({
                'errors':
                self.task.payload.get('errors', []) + [{
                    'reason':
                    'BuildFailed',
                    'message':
                    'Swarming task %s failed with status "%s"' %
                    (build.get('id'), result)
                }]
            })
            updates.update_task(self.datastore_client,
                                self.job,
                                self.task.id,
                                new_state=FAILURE_MAPPING[result],
                                payload=self.task.payload)
            return None

        # Parse the result and mark this task completed.
        if 'result_details_json' not in build:
            self.task.payload.update({
                'errors': [{
                    'reason':
                    'BuildIsolateNotFound',
                    'message':
                    'Could not find isolate for build at %s' % (self.change, )
                }]
            })
            updates.update_task(self.datastore_client, self.job,
                                self.task.id,
                                new_state='failed',
                                payload=self.task.payload)
            return None

        try:
            result_details = json.loads(build['result_details_json'])
        except ValueError as e:
            self.task.payload.update({
                'errors': [{
                    'reason': 'BuildIsolateNotFound',
                    'message': 'Invalid JSON response: %s' % (e, )
                }]
            })
            updates.update_task(self.datastore_client,
                                self.job,
                                self.task.id,
                                new_state='failed',
                                payload=self.task.payload)
            return None

        if 'properties' not in result_details:
            self.task.payload.update({
                'errors': [{
                    'reason':
                    'BuildIsolateNotFound',
                    'message':
                    'Could not find result details for build at %s' %
                    (self.change, )
                }]
            })
            updates.update_task(self.datastore_client,
                                self.job,
                                self.task.id,
                                new_state='failed',
                                payload=self.task.payload)
            return None

        properties = result_details['properties']

        # Validate whether the properties in the result include required data.
        required_keys = set(['isolate_server', 'got_revision_cp'])
        missing_keys = required_keys - set(properties)
        if missing_keys:
            self.task.payload.update({
                'errors': [{
                    'reason':
                    'BuildIsolateNotFound',
                    'message':
                    'Properties in result missing required data: %s' %
                    (missing_keys, )
                }]
            })
            updates.update_task(self.datastore_client,
                                self.job,
                                self.task.id,
                                new_state='failed',
                                payload=self.task.payload)
            return None

        commit_position = properties['got_revision_cp'].replace('@', '(at)')
        suffix = ('without_patch'
                  if 'patch_storage' not in properties else 'with_patch')
        key = '_'.join(('swarm_hashes', commit_position, suffix))

        if self.task.payload.get('target') not in properties.get(key, {}):
            # TODO(dberris): Update the job state with an exception, or set of
            # failures.
            self.task.payload.update({
                'errors': [{
                    'reason':
                    'BuildIsolateNotFound',
                    'message':
                    'Could not find isolate for build at %s' % (self.change, )
                }]
            })
            updates.update_task(self.datastore_client,
                                self.job,
                                self.task.id,
                                new_state='failed',
                                payload=self.task.payload)
            return None

        self.task.payload.update({
            'isolate_server':
            properties['isolate_server'],
            'isolate_hash':
            properties[key][self.task.payload.get('target')]
        })
        updates.update_task(self.datastore_client,
                            self.job,
                            self.task.id,
                            new_state='completed',
                            payload=self.task.payload)

    def __str__(self):
        return 'Update Build Action <job = %s, task = %s>' % (self.job.job_id,
                                                              self.task.id)
