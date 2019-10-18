# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import datetime


DEFAULT_SOCKET_TIMEOUT = datetime.timedelta(seconds=70)

# The difference between is explained here:
# http://docs.python-requests.org/en/master/user/advanced/#timeouts
GERRIT_REQUEST_CONNECT_TIMEOUT = datetime.timedelta(seconds=3.05)
GERRIT_REQUEST_READ_TIMEOUT = datetime.timedelta(seconds=20)
# Submit is the slowest of Gerrit RPCs that CQ makes.
# Since it runs in a dedicated thread, it's OK to block for long time.
GERRIT_SUBMIT_REQUEST_READ_TIMEOUT = datetime.timedelta(minutes=2)
