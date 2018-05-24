# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import functools

from google.appengine.ext import ndb
from google.protobuf import symbol_database

from components import auth
from components import protoutil
from components import prpc

# Some of these imports are required to populate proto symbol db.
from proto import rpc_pb2  # pylint: disable=unused-import
from proto import rpc_prpc_pb2
from proto import step_pb2  # pylint: disable=unused-import

import buildtags
import model
import service
import v2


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


METHODS_BY_NAME = {
    m.name: m
    for m in rpc_prpc_pb2.BuildsServiceDescription['descriptor'].method
}


def api_method(default_mask=None):
  """Returns a decorator for a Builds RPC implementation.

  The decorator handles auth.AuthorizationError and StatusCodeError.

  If default_mask is not None, parses request.fields FieldMask into a segment
  tree and passes it to the method as "mask" keyword argument. It should not be
  modified. After the method returns a response, it is trimmed according to the
  mask.
  """

  def decorator(fn):

    method_desc = METHODS_BY_NAME[fn.__name__]
    res_class = symbol_database.Default().GetSymbol(method_desc.output_type[1:])

    @functools.wraps(fn)
    def decorated(self, req, context):
      try:
        kwargs = {}

        # Parse field mask if needed.
        mask = default_mask
        if mask is not None:
          if req.HasField('fields'):
            try:
              mask = protoutil.parse_segment_tree(
                  req.fields, res_class.DESCRIPTOR)
            except ValueError as ex:
              raise InvalidArgument('invalid fields: %s' % ex)
          kwargs['mask'] = mask

        try:
          res = fn(self, req, context, **kwargs)
          if mask:  # pragma: no branch
            protoutil.trim_message(res, mask)
          return res
        except auth.AuthorizationError:
          raise NotFound()

      except StatusCodeError as ex:
        context.set_code(ex.code)
        context.set_details(ex.details)
        return None

    return decorated

  return decorator


def v1_bucket(builder_id):
  return 'luci.%s.%s' % (builder_id.project, builder_id.bucket)


DEFAULT_BUILD_MASK = {
    'id': {},
    'builder': {},
    'number': {},
    'created_by': {},
    'view_url': {},
    'create_time': {},
    'start_time': {},
    'end_time': {},
    'update_time': {},
    'user_duration': {},
    'status': {},
    'input': {
        'gitiles_commits': {},
        'gerrit_changes': {},
        'experimental': {},
    },
}


def to_build_messages(builds, mask):
  """Converts model.Build instances to build_pb2.Build messages."""
  builds_msgs = map(v2.build_to_v2_partial, builds)

  if protoutil.include_field(mask, ('steps',)):  # pragma: no branch
    annotations = ndb.get_multi(
        [model.BuildAnnotations.key_for(b.key) for b in builds])
    for b, build_ann in zip(builds_msgs, annotations):
      if build_ann:  # pragma: no branch
        b.steps.extend(v2.parse_steps(build_ann))

  return builds_msgs


class BuildsApi(object):
  """Implements buildbucket.v2.Builds proto service."""

  DESCRIPTION = rpc_prpc_pb2.BuildsServiceDescription

  @api_method(default_mask=DEFAULT_BUILD_MASK)
  def GetBuild(self, req, ctx, mask):
    """Retrieves a build by id or number."""
    if req.id:
      if req.HasField('builder') or req.build_number:
        raise InvalidArgument(
            'id is mutually exclusive with builder and build_number')
      build = service.get(req.id)
    elif req.HasField('builder') and req.build_number:
      bucket = v1_bucket(req.builder)
      tag = buildtags.build_address_tag(bucket, req.builder.builder,
                                        req.build_number)
      builds, _ = service.search(
          service.SearchQuery(
              buckets=[bucket],
              tags=[tag],
          ))
      build = builds[0] if builds else None
    else:
      raise InvalidArgument('id or (builder and build_number) are required')

    if not build:
      raise NotFound()

    return to_build_messages([build], mask)[0]
