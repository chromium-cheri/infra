# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from contextlib import contextmanager

from recipe_engine import recipe_api


class WindowsSDKApi(recipe_api.RecipeApi):
  """API for using Windows SDK distributed via CIPD."""

  def __init__(self, sdk_version, *args, **kwargs):
    super(WindowsSDKApi, self).__init__(*args, **kwargs)

    self._sdk_version = sdk_version
    self._sdk_dir = None

  def ensure_sdk(self, version=None):
    with self.m.step.nest('ensure_sdk'):
      with self.m.context(infra_steps=True):
        sdk_package = 'chrome_internal/third_party/sdk/windows'
        sdk_dir = self.m.path['start_dir'].join('cipd', 'sdk')
        self.m.cipd.ensure(sdk_dir, {
          sdk_package: version or self._sdk_version,
        })
        self._sdk_dir = sdk_dir
        return self._sdk_dir

  @property
  def sdk_dir(self):
    assert self._sdk_dir
    return self._sdk_dir

  @contextmanager
  def sdk_env(self, env, env_prefixes):
    assert self._sdk_dir
    # Load .../win_sdk/bin/SetEnv.x64.json to extract the required environment.
    # It contains a dict that looks like this:
    # {
    #   "env": {
    #     "VAR": [["..", "..", "x"], ["..", "..", "y"]],
    #     ...
    #   }
    # }
    # All these environment variables need to be added to the environment
    # for the compiler and linker to work.
    filename = 'SetEnv.%s.json' % {32: 'x86', 64: 'x64'}[self.m.platform.bits]
    step_result = self.m.json.read(
        'read %s' % filename, self._sdk_dir.join('win_sdk', 'bin', filename),
        step_test_data=lambda: self.m.json.test_api.output({
            'env': {
                'PATH': [['..', '..', 'win_sdk', 'bin', 'x64']],
                'VSINSTALLDIR': [['..', '..\\']],
            },
        }))
    environ = step_result.json.output.get('env')
    for key in environ:
      # recipes' Path() does not like .., ., \, or /, so this is cumbersome.
      # What we want to do is:
      #   [sdk_bin_dir.join(*e) for e in env[k]]
      # Instead do that badly, and rely (but verify) on the fact that the paths
      # are all specified relative to the root, but specified relative to
      # win_sdk/bin (i.e. everything starts with "../../".)
      results = []
      for value in environ[key]:
        assert value[0] == '..' and (value[1] == '..' or value[1] == '..\\')
        results.append('%s' % self._sdk_dir.join(*value[2:]))

      # PATH is special-cased because we don't want to overwrite other things
      # like C:\Windows\System32. Others are replacements because prepending
      # doesn't necessarily makes sense, like VSINSTALLDIR.
      if key.lower() == 'path':
        env_prefixes[key] = results
      else:
        env[key] = ';'.join(results)

    with self.m.context(env=env, env_prefixes=env_prefixes):
      yield

  def stop(self):
    """Stop any leftover processes."""
    if self.m.platform.name == 'win':
      # Swarming won't be able to tidy up after the compiler leaves this
      # daemon running, so we have to manually kill it.
      self.m.step('taskkill mspdbsrv',
                  ['taskkill.exe', '/f', '/t', '/im', 'mspdbsrv.exe'])

  @contextmanager
  def build_with_sdk(self, env={}, env_prefixes={}):
    """Setup the SDK environment on Windows, do nothing on other platforms.

    Raises:
        StepFailure or InfraFailure if it fails to build.
    """

    try:
      if self.m.platform.is_win:
        self.m.windows_sdk.ensure_sdk()
        with self.sdk_env(env, env_prefixes):
          yield
      else:
        yield
    finally:
      self.stop()
