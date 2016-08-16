# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd


import webapp2

from api import monorail_pb2

import grpc

from discovery import service_pb2


class UsersServicer(monorail_pb2.UsersServicer):

  def GetUser(self, request, context):
    ret = monorail_pb2.User()
    ret.email = request.email
    ret.id = hash(request.email)
    return ret


class DiscoveryServicer(service_pb2.DiscoveryServicer):

  def Describe(self, request, context):
    ret = service_pb2.DescribeResponse()
    # TODO(agable): Make this global if it seems useful later.
    _SERVICES = {
      'monorail.Users': monorail_pb2,
    }
    for name, module in _SERVICES.iteritems():
      ret.services.append(name)
      descriptor = ret.description.file.add()
      module.DESCRIPTOR.CopyToProto(descriptor)
    return ret


def RegisterApiHandlers(registry):
  server = grpc.Server()
  monorail_pb2.add_UsersServicer_to_server(UsersServicer(), server)
  service_pb2.add_DiscoveryServicer_to_server(DiscoveryServicer(), server)
  # Additional 'add_*Servicer_to_server' calls go here.
  registry.routes.extend(server.get_routes())
