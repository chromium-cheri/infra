# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""
The purpose of this recipe module is to expose some logic used in other
fleet recipes to enable code sharing.
"""

from recipe_engine import recipe_api


class FleetApi(recipe_api.RecipeApi):

  def __init__(self, *args, **kwargs):
    super().__init__(*args, **kwargs)
