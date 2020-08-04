# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Configuration."""
from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import os
import sys

# Enable third-party imports
sys.path.append(os.path.join(os.path.dirname(__file__), 'third_party'))

import httplib2
import oauth2client

from components import utils
utils.fix_protobuf_package()

# appengine_config.py
from google.appengine.ext import vendor

# Set path to your libraries folder.
lib_path = os.path.join(os.path.dirname(__file__), 'lib')

# Add libraries installed in the path folder.
vendor.add(lib_path)

from google.rpc import status_pb2 as google_dot_rpc_dot_status__pb2
print(google_dot_rpc_dot_status__pb2)

# Add libraries to pkg_resources working set to find the distribution.
import pkg_resources
pkg_resources.working_set.add_entry(lib_path)