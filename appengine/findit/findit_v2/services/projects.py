# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from findit_v2.services import chromium

# Supported projects by Findit. The names here are defined by buildbucket.
# {
#   'project-name': {
#     'buildbucket-bucket-name': [
#       'supported-builder-name',
#     ]
#   }
# }
LUCI_PROJECTS = {
    'chromium': {
        'ci': ['Linux Builder'],
    },
    'chromeos': {
        'ci': ['no builder is supported yet'],
    }
}

# Mapping from a Luci project to its Gerrit/Gitiles project info.
GERRIT_PROJECTS = {
    'chromium': {
        'name': 'chromium/src',
        'gerrit': 'chromium-review.googlesource.com',
        'gitiles': 'chromium.googlesource.com',
        'dependencies': 'DEPS',
        'step-classifier-func': chromium.ClassifyStepFailureType,
    },
    'chromeos': {
        'dependencies': 'placeholder/path/to/the/manifest.xml',
    }
}
