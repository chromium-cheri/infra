# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from . import run_script

def run_test(api, workdir, spec, cipd_spec):
  script = spec.create.verify.test[0]
  rest = spec.create.verify.test[1:] + [cipd_spec.local_pkg_path]
  run_script.run_script(api, spec.guest_dir(workdir).join(script), *rest)
