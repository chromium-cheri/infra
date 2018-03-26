# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

from api import monorail_servicer
from api.api_proto import users_pb2
from api.api_proto import users_prpc_pb2


class UsersServicer(monorail_servicer.MonorailServicer):
  """Handle API requests related to User objects.
  """

  DESCRIPTION = users_prpc_pb2.UsersServiceDescription

  @monorail_servicer.monorail_v2_api_method()
  def GetUser(self, mr, request):
    return self.DoGetUser(mr, request)

  def DoGetUser(self, _mr, request):
    assert isinstance(request, users_pb2.GetUserRequest)
    assert request.email
    response = users_pb2.User()
    response.email = request.email
    response.id = hash(request.email)
    return response
