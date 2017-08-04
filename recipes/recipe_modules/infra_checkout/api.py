# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import recipe_api

# DEFAULT_NAMED_CACHE shared across various builders.
DEFAULT_NAMED_CACHE = 'infra_gclient_with_go'


class InfraCheckoutApi(recipe_api.RecipeApi):
  """API for interacting with public infra gclient checkout."""

  def checkout(self, gclient_config_name='infra', patch_root=None,
               named_cache=DEFAULT_NAMED_CACHE):
    path = self.m.path['cache'].join(named_cache)
    self.m.file.ensure_directory('ensure builder cache dir', path)

    with self.m.context(cwd=path):
      self.m.gclient.set_config(gclient_config_name)
      bot_update_step = self.m.bot_update.ensure_checkout(
          patch_root=patch_root)

    class Checkout(object):
      @property
      def path(_):
        return path

      @property
      def bot_update_step(_):
        return bot_update_step

      @property
      def patch_root_path(_):
        return path.join(patch_root)

      @staticmethod
      def commit_change():
        with self.m.context(cwd=path.join(patch_root)):
          self.m.git(
              '-c', 'user.email=commit-bot@chromium.org',
              '-c', 'user.name=The Commit Bot',
              'commit', '-a', '-m', 'Committed patch',
              name='commit git patch')

      @staticmethod
      def gclient_runhooks():
        with self.m.context(cwd=path):
          self.m.gclient.runhooks()

      @staticmethod
      def ensure_go_env():
        with self.m.context(cwd=path):
          return self.m.python(
              'init infra go env',
              path.join('infra', 'go', 'env.py'), ['go', 'version'],
              infra_step=True)

      @staticmethod
      def go_env_step(*args, **kwargs):
        # name lazily defaults to first two args, like "go test".
        name = kwargs.pop('name', None) or ' '.join(map(str, args[:2]))
        with self.m.context(cwd=path):
          return self.m.python(name, path.join('infra', 'go', 'env.py'),
                               args, **kwargs)

    return Checkout()
