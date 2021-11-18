# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import contextlib

from recipe_engine import recipe_api


class GolangApi(recipe_api.RecipeApi):
  def __init__(self, **kwargs):
    super(GolangApi, self).__init__(**kwargs)
    self._installed = {}  # prefix => installed go version there

  @contextlib.contextmanager
  def __call__(self, version, prefix='default'):
    """Installs a Golang SDK and activates it in the environment.

    Installs it under [CACHE]/golang/sdk/<prefix>. To reuse Go SDK deployment
    across builds, declare `golang` named cache in Buildbucket configs.

    Args:
      * version (str) - a Go version to install (e.g. `1.16.10`).
      * prefix (str) - a prefix to use in cache paths. Can be useful if you
        need to support multiple SDKs side-by-side.
    """
    with self.m.context(infra_steps=True):
      env, env_pfx, env_sfx = self._ensure_installed(version, prefix)
    with self.m.context(env=env, env_prefixes=env_pfx, env_suffixes=env_sfx):
      yield

  @property
  def _cache(self):
    return self.m.path['cache'].join('golang')

  def _ensure_installed(self, version, prefix):
    go_root = self._cache.join('sdk', prefix)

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
        # versions (defaults are shared hardcoded paths under '~').
        'GOBIN': self._cache.join('bin'),
        'GOCACHE': self._cache.join('gocache'),
        'GOMODCACHE': self._cache.join('gomodcache'),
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
