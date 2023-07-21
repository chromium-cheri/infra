# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import pkg_resources

from google.appengine.ext import vendor


_THIS_DIR = os.path.realpath(os.path.dirname(__file__))
_LIB = os.path.join(_THIS_DIR, 'lib')

vendor.add(os.path.realpath(_LIB))
pkg_resources.working_set.add_entry(_LIB)

# Add all the first-party and third-party libraries.
vendor.add(os.path.realpath(os.path.join(_THIS_DIR, 'first_party')))
vendor.add(os.path.realpath(os.path.join(_THIS_DIR, 'third_party')))
vendor.add(os.path.realpath(os.path.join(_THIS_DIR, 'third_party', 'pipeline', 'python', 'src')))
