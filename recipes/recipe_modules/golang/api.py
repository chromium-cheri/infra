# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import contextlib

from recipe_engine import recipe_api


class GolangApi(recipe_api.RecipeApi):
  def __init__(self, **kwargs):
    super(GolangApi, self).__init__(**kwargs)
    self._installed = {}  # prefix => go version there

  @contextlib.contextmanager
  def __call__(self, version, prefix='sdk'):
    """Installs a Golang SDK and activates it in the environment.

    Installs it under [CACHE]/go/<prefix>.

    Args:
      * version (str) - Go version to install.
      * prefix (str) - a prefix to use in cache paths. May be useful if you
        need to support multiple SDKs side-by-side.
    """
    with self.m.context(infra_steps=True):
      env, env_pfx, env_sfx = self._ensure_installed(version, prefix)
    with self.m.context(env=env, env_prefixes=env_pfx, env_suffixes=env_sfx):
      yield

  @property
  def _root(self):
    return self.m.path['cache'].join('go')

  def _ensure_installed(self, version, prefix):
    go_root = self._root.join(prefix)

    if self._installed.get(prefix) != version:
      pkgs = self.m.cipd.EnsureFile()
      pkgs.add_package('infra/3pp/tools/go/${platform}', 'version:2@' + version)
      self.m.cipd.ensure(go_root, pkgs)
      self._installed[prefix] = version

    env = {
        'GOROOT': go_root,
        'GO111MODULE': 'on',
        'GOPROXY': None,
        'GOPATH': None,
        'GOPRIVATE': '*.googlesource.com,*.google.com',
        'GOPACKAGESDRIVER': 'off',

        # Caches and GOBIN are shared: Go is smart enough to share them across
        # versions (defaults are hardcoded paths '~', i.e. shared).
        'GOBIN': self._root.join('bin'),
        'GOCACHE': self._root.join('gocache'),
        'GOMODCACHE': self._root.join('gomodcache'),
    }

    # Disable cgo on Windows by default since it lacks a C compiler by default.
    if self.m.platform.is_win:
      env['CGO_ENABLED'] = '0'

    env_prefixes = {
        'PATH': [go_root.join('bin')],
    }

    env_suffixes = {
        'PATH': [env['GOBIN']],
    }

    return env, env_prefixes, env_suffixes
