# Copyright (c) 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import threading

# NOTE: The ONLY symbol used from gclient_utils.py is Error below, which depends
# only on the stdlib. This should be factored out into it's own file to minimize
# the number of dependencies we need to embed.

class Error(Exception):
    """gclient exception class."""
    def __init__(self, msg, *args, **kwargs):
        index = getattr(threading.currentThread(), 'index', 0)
        if index:
            msg = '\n'.join('%d> %s' % (index, l) for l in msg.splitlines())
        super(Error, self).__init__(msg, *args, **kwargs)


