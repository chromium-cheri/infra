# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
from recipe_engine.recipe_api import Property
from PB.recipe_modules.infra.virtualbox.proto import version

DEPS = [
    'recipe_engine/cipd', 'recipe_engine/path', 'recipe_engine/step',
    'recipe_engine/file', 'powershell'
]

PYTHON_VERSION_COMPATIBILITY = 'PY3'

PROPERTIES = {
    '$infra/virtualbox':
        Property(
            param_name='version',
            help='virtualbox version to use',
            kind=str,
            default='latest')
}
