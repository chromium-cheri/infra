# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import logging


def ConvertHotlist(hotlist):
  """Convert a protorpc Hotlist into a protoc Hotlist."""
  hotlist_resource_name = ''
  owner_resource_name = ''
  editor_resource_names = ''
  return features_objects_pb2.Hotlist(
      name=hotlist_resource_name,
      display_name=hotlist.name,
      owner=owner_resource_name,
      editors=editor_resource_names,
      summary=hotlist.summary,
      description=hotlist.description,
      default_columns='',
      hotlist_privacy='')
