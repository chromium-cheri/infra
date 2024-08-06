# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os

from contextlib import contextmanager
from recipe_engine import recipe_api


class SecretManagerApi(recipe_api.RecipeApi):

  @contextmanager
  def fetch(self, project, secret):
    """Yield the latest version of the secret from Cloud Secret Manager.

    Args:
      project: GCP project name in string.
      secret: Secret name in the Secret Manager.
    """
    assert project, 'Project name is required.'
    assert secret, 'Must specify the secret name.'
    temp_file = self.m.path.mkstemp()
    try:
      s = self.m.step(
          'fetch content from secret manager', [
              'vpython3',
              self.resource('cloud_secret_manager.py'),
              '--project',
              project,
              '--secret',
              secret,
              '--output',
              temp_file,
          ],
          infra_step=True)
      secret = self.m.file.read_text(
      'read secret',
      temp_file,
      include_log=False,
      test_data='abcd1234')
      if secret:
        yield secret

    finally:
      del secret
      self.m.file.remove('remove temp file', temp_file)
