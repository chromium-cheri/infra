# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

from framework import permissions
from api.v1.api_proto import permission_objects_pb2

HOTLIST_PERMISSIONS_MAP = {
    permissions.EDIT_HOTLIST: permissions_pb2.Permission.Value('HOTLIST_EDIT')
}


def ConvertHotlistPermissions(hotlist_permissions):
  api_permissions = []
  for permission in hotlist_permissions:
    api_permission = HOTLIST_PERMISSIONS_MAP.get(permission)
    if not api_permission:
      raise InputException('bad permissions mapping')
    api_permissions.append(api_permission)

  return api_permissions


# TODO(crbug/monorail/7339): Implement all ConvertFooPermissions methods.
