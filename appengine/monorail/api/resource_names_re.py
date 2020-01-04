# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Some constants for API resource names."""

import re

HOTLIST_NAME_RE = re.compile(r'hotlists\/(?P<hotlist_id>\d+)$')

USER_NAME_RE = re.compile(r'users\/(?P<user_id>\d+)')
