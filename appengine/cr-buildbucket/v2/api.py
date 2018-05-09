# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import functools

from components import auth
from components import prpc

# Some of these imports are required to populate proto symbol db.
from proto import rpc_pb2   # pylint: disable=unused-import
from proto import rpc_prpc_pb2
from proto import step_pb2  # pylint: disable=unused-import

from . import builds as v2_builds
import service
import swarming


def v1_bucket(builder_id):
  return 'luci.%s.%s' % (builder_id.project, builder_id.bucket)


class StatusCodeError(Exception):
  def __init__(self, code, details):
    super(StatusCodeError, self).__init__('%s: %s' % (code, details))
    self.code = code
    self.details = details


def status_code_error_class(code):
  code_name = code[1]

  class Error(StatusCodeError):
    def __init__(self, details=code_name):
      super(Error, self).__init__(code, details)

  return Error


NotFound = status_code_error_class(prpc.StatusCode.NOT_FOUND)
InvalidArgument = status_code_error_class(prpc.StatusCode.INVALID_ARGUMENT)


def api_method(fn):
  """Decorates an RPC implementation with error handling."""

  @functools.wraps(fn)
  def decorated(self, request, context):
    try:
      try:
        return fn(self, request, context)
      except auth.AuthorizationError:
        raise NotFound()
    except StatusCodeError as ex:
      context.set_code(ex.code)
      context.set_details(ex.details)
      return None

  return decorated


class BuildsApi(object):
  """Implements buildbucket.v2.Builds proto service."""

  DESCRIPTION = rpc_prpc_pb2.BuildsServiceDescription

  @api_method
  def GetBuild(self, request, ctx):
    """Retrieves a build by id or number."""
    if request.id:
      if request.HasField('builder') or request.build_number:
        raise InvalidArgument(
            'id is mutually exclusive with builder and build_number')
      build = service.get(request.id)
    elif request.HasField('builder') and request.build_number:
      build_address = swarming.build_address(
          v1_bucket(request.builder),
          request.builder.builder,
          request.build_number)
      builds = service.search(service.SearchQuery(
          tags=[
              '%s:%s' % (swarming.BUILD_ADDRESS_TAG_KEY, build_address),
          ],
      ))
      build = (builds or [None])[0]
    else:
      raise InvalidArgument('id or (builder and build_number) are required')

    if not build:
      raise NotFound()

    # TODO(nodir): add support for steps
    # TODO(nodir): add suport for request.build_fields.
    return v2_builds.build_to_v2_partial(build)
