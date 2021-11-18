# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import contextlib

from recipe_engine import recipe_api


class GolangApi(recipe_api.RecipeApi):
  def __init__(self, **kwargs):
    super(GolangApi, self).__init__(**kwargs)
    self._installed = {}  # {Path: installed Go version there}

  @contextlib.contextmanager
  def __call__(self, version, path=None):
    """Installs a Golang SDK and activates it in the environment.

    Installs it under given path, defaulting to `[CACHE]/golang`. Various cache
    directories used by Go are placed under `[CACHE]/gocache/...`.

    To reuse Go SDK deployment and caches across builds, declare the
    corresponding named caches in Buildbucket configs (e.g. `golang` and
    `gocache`).

    Args:
      * version (str) - a Go version to install (e.g. `1.16.10`).
      * path (Path) - a path to install Go into.
    """
    path = path or self.m.path['cache'].join('golang')
    with self.m.context(infra_steps=True):
      env, env_pfx, env_sfx = self._ensure_installed(version, path)
    with self.m.context(env=env, env_prefixes=env_pfx, env_suffixes=env_sfx):
      yield

  def _ensure_installed(self, version, path):
    if self._installed.get(path) != version:
      pkgs = self.m.cipd.EnsureFile()
      pkgs.add_package('infra/3pp/tools/go/${platform}', 'version:2@' + version)
      self.m.cipd.ensure(path, pkgs)
      self._installed[path] = version

    # Caches and GOBIN are shared: Go is smart enough to share them across
    # versions (defaults are shared hardcoded paths under '~').
    cache = self.m.path['cache'].join('gocache')

    env = {
        'GOROOT': path,
        'GO111MODULE': 'on',
        'GOPROXY': None,
        'GOPATH': None,
        'GOPRIVATE': '*.googlesource.com,*.google.com',
        'GOPACKAGESDRIVER': 'off',
        'GOBIN': cache.join('bin'),
        'GOCACHE': cache.join('cache'),
        'GOMODCACHE': cache.join('modcache'),
    }

    # Disable cgo on Windows by default since it lacks a C compiler by default.
    if self.m.platform.is_win:
      env['CGO_ENABLED'] = '0'

    env_prefixes = {
        'PATH': [path.join('bin')],
    }

    env_suffixes = {
        'PATH': [env['GOBIN']],
    }

    return env, env_prefixes, env_suffixes
