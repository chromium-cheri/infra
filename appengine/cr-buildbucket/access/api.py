# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from access import access_pb2
import acl
from google.protobuf import empty_pb2
from components.prpc import grpc


def create_action(comment):
  return access_pb2.DescriptionResponse.ResourceDescription.Action(
      comment=comment,
  )


def create_role(role, comment):
  return access_pb2.DescriptionResponse.ResourceDescription.Role(
    allowed_actions=[
      acl.ACTION_ANNOTATIONS[action][0]
      for action in acl.ACTIONS_FOR_ROLE[role]
    ],
    comment=comment,
  )


def create_resource_permissions(role):
  if role is None:
    return access_pb2.PermittedActionsResponse.ResourcePermissions()
  return access_pb2.PermittedActionsResponse.ResourcePermissions(
    actions=[
      acl.ACTION_ANNOTATIONS[action][0]
      for action in acl.ACTIONS_FOR_ROLE[role]
    ]
  )


class AccessServicer(object):
  """AccessServicer implements the pRPC server interface for the access API
  found in access.proto."""


  def PermittedActions(self, request, _context):
    """Returns a set of permitted actions for the requested resources."""
    if request.resource_kind != 'bucket':
      return access_pb2.PermittedActionsResponse()
    roles = {
      bucket: acl.get_role_async(bucket)
      for bucket in request.resource_ids
    }
    ret = access_pb2.PermittedActionsResponse(
      permitted={
        bucket: create_resource_permissions(role.get_result())
        for bucket, role in roles.iteritems()
      }
    )
    # TODO: make this some sane value.
    ret.validity_duration.FromNanoseconds(0)
    return ret


  def Description(self, _request, _context):
    """Returns a description of actions and roles available."""
    return access_pb2.DescriptionResponse(
      resources=[
        access_pb2.DescriptionResponse.ResourceDescription(
          kind='bucket',
          comment='A bucket of builds.',
          actions={
            annotations[0]: create_action(annotations[1])
            for annotations in acl.ACTION_ANNOTATIONS.values()
          },
          roles={
            annotations[0]: create_role(a, annotations[1])
            for a, annotations in acl.ROLE_ANNOTATIONS.iteritems()
          }
        )
      ]
    )


def create_routes(): # pragma: no cover
  """Instantiates a pRPC server and returns a list of webapp2 routes for the
  access API."""
  server = grpc.Server(service_modules=[access_pb2])
  servicer = AccessServicer()
  handler = grpc.method_handlers_generic_handler('access.Access', {
    'PermittedActions': grpc.unary_unary_rpc_method_handler(
      servicer.PermittedActions,
      request_deserializer=access_pb2.PermittedActionsRequest.FromString,
      response_serializer=access_pb2.PermittedActionsResponse.SerializeToString,
    ),
    'Description': grpc.unary_unary_rpc_method_handler(
      servicer.Description,
      request_deserializer=empty_pb2.Empty.FromString,
      response_serializer=access_pb2.DescriptionResponse.SerializeToString,
    ),
  })
  server.add_generic_rpc_handlers((handler,))
  return server.get_routes()
