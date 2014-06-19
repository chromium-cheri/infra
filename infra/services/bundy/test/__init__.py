# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
from . import git_test
from . import data_test
from . import config_test
from . import util_test

ALL_TESTS = [git_test, data_test, config_test, util_test]
