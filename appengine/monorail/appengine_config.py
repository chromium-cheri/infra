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

from google.appengine.ext import vendor

# Enable third-party imports
current_directory = os.path.realpath(os.path.dirname(__file__))
sys.path.append(os.path.join(current_directory, 'third_party'))
vendor.add(os.path.join(current_directory, 'lib'))

import httplib2
import oauth2client
