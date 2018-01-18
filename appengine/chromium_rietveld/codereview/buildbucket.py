# Copyright 2008 Google Inc.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

"""Rietveld-BuildBucket integration module."""

import datetime
import json
import logging

from google.appengine.api import users
from google.appengine.ext import ndb

from codereview import models


EPOCH = datetime.datetime.utcfromtimestamp(0)


class BuildbucketTryJobResult(models.TryJobResult):
  """A TryJobResult created from a BuildBucket build.

  Not stored, but only passed to pathset.html template.
  """

  build_id = ndb.StringProperty()

  @property
  def is_from_buildbucket(self):
    # Used in build_result.html template.
    return True

  @classmethod
  def convert_status_to_result(cls, build):
    """Converts build status to TryJobResult.result.

    See buildbucket docs here:
    https://chromium.googlesource.com/infra/infra/+/master/appengine/cr-buildbucket/doc/index.md#Build
    """
    status = build.get('status')
    if status == 'SCHEDULED':
      return cls.TRYPENDING

    if status == 'COMPLETED':
      if build.get('result') == 'SUCCESS':
        return cls.SUCCESS
      if build.get('result') == 'FAILURE':
        if build.get('failure_reason') == 'BUILD_FAILURE':
          return cls.FAILURE
      if build.get('result') == 'CANCELED':
        if build.get('cancelation_reason') == 'TIMEOUT':
          return cls.SKIPPED
      return cls.EXCEPTION

    if status == 'STARTED':
      return cls.STARTED

    logging.warning('Unexpected build %s status: %s', build.get('id'), status)
    return None

  @staticmethod
  def parse_tags(tag_list):
    """Parses a list of colon-delimited tags to a map."""
    return dict(tag.split(':', 1) for tag in tag_list)

  @classmethod
  def from_build(cls, build):
    """Converts a BuildBucket build to BuildBucketTryJobResult."""
    tags = cls.parse_tags(build.get('tags', []))
    result_details = load_json_dict_safe(build, 'result_details_json')
    parameters = load_json_dict_safe(build, 'parameters_json')
    properties = (
        result_details.get('properties') or parameters.get('properties'))
    if not isinstance(properties, dict):
      properties = {}

    def read_prop(name, expected_type):
      return dict_get_safe(properties, name, expected_type)

    requester = None
    requester_str = read_prop('requester', basestring)
    if requester_str:
      try:
        requester = users.User(requester_str)
      except users.UserNotFoundError:
        pass

    timestamp = timestamp_to_datetime(build.get('status_changed_ts'))
    if timestamp is None:
      logging.warning('Build %s has status_changed_ts=None', build['id'])

    return cls(
        id=build['id'],  # Required for to_dict() serialization.
        build_id=build['id'],
        url=dict_get_safe(build, 'url', basestring),
        result=cls.convert_status_to_result(build),
        master=tags.get('master'),
        builder=dict_get_safe(parameters, 'builder_name', basestring),
        slave=read_prop('slavename', basestring),
        buildnumber=read_prop('buildnumber', int),
        reason=read_prop('reason', basestring),
        revision=read_prop('revision', basestring),
        timestamp=timestamp,
        clobber=read_prop('clobber', bool),
        tests=read_prop('testfilter', list) or [],
        project=read_prop('patch_project', basestring),
        requester=requester,
        category=read_prop('category', basestring),
        build_properties=json.dumps(properties, sort_keys=True),
    )


################################################################################
## Utility functions.


def load_json_dict_safe(container_dict, key_name):
  """Tries to parse a json-encoded dict, otherwise returns {}."""
  possibly_json = container_dict.get(key_name)
  if not possibly_json:
    return {}
  try:
    result = json.loads(possibly_json)
    if result is None:
      return {}
    if not isinstance(result, dict):
      logging.warning(
          '%s expected to be a dict. Got %s instead', key_name, result)
      result = {}
  except ValueError as ex:
    logging.warning(
        'Could not parse %s as json: %s.\nInput: %s',
        key_name, ex, possibly_json)
    result = {}
  return result


def dict_get_safe(container_dict, key_name, expected_type):
  """Returns value if it is an instance of |expected_type|, otherwise None."""
  value = container_dict.get(key_name)
  if value is not None and not isinstance(value, expected_type):
    logging.warning(
        'Unexpected type for %s. Expected type: %s. Value: %r.',
        key_name, expected_type.__name__, value,
    )
    return None
  return value


def timestamp_to_datetime(timestamp):
  if timestamp is None:
    return None
  if isinstance(timestamp, basestring):
    timestamp = int(timestamp)
  return EPOCH + datetime.timedelta(microseconds=timestamp)
