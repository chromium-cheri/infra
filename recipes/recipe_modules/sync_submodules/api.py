# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import config_types
from recipe_engine import recipe_api

COMMIT_MESSAGE = """Update submodule references.

This is an artificial commit to make dependencies specified in the DEPS file
visible to Codesearch.
This commit does not exist in the underlying repository."""


def Humanish(url):
  if url.endswith('.git'):  # pragma: nocover
    url = url[:-4]
  slash = url.rfind('/')
  if slash != -1:
    url = url[slash + 1:]
  return url


# Work around some assertions in config_types.Path.__init__.
class AbsolutePath(config_types.BasePath):
  def __init__(self, path):
    self._path = path

  def resolve(self, test_enabled):
    if test_enabled:
      return "[HACK]"
    return self._path  # pragma: no cover


class SyncSubmodulesApi(recipe_api.RecipeApi):
  def __call__(self, source, dest, source_ref='refs/heads/master',
               dest_ref='refs/heads/master', extra_submodules=None,
               deps_path_prefix=None,
               disable_path_prefix=False):
    """
    Args:
      source: URL of the git repository to mirror.
      dest: URL of the git repository to push to.
      source_ref: git ref in the source repository to checkout.
      dest_ref: git ref in the destination repository to push to.
      extra_submodules: a list of "path=URL" strings.  These are added as extra
          submodules.
      deps_path_prefix: path prefix used to filter out DEPS. DEPS with the
          prefix are included.
      disable_path_prefix: disable filtering out DEPS by path prefix.
    """

    if extra_submodules is None:  # pragma: nocover
      extra_submodules = []

    solution_name = Humanish(source)
    if deps_path_prefix is None:
      deps_path_prefix = '%s/' % solution_name

    # remote_run creates a temporary directory for our pwd, but that means big
    # checkouts get thrown away every build, and take 15 minutes to re-fetch
    # even from the cache.
    # The chromium_tests module seems to hack around this by using a
    # 'builder_cache' path, but it's not clear where that's defined.  The
    # infra_paths module mentions it, but I can't figure out where it's
    # instantiated or how it's used.
    # For now, hardcode an absolute path of '/b/build/slave/cache_dir/'.
    sanitized_buildername = ''.join(
        c if c.isalnum() else '_' for c in self.m.properties['buildername'])
    checkout_dir = config_types.Path(AbsolutePath('/b/build/slave/cache_dir/'),
                                     sanitized_buildername)
    self.m.file.ensure_directory('makedirs checkout', checkout_dir)
    self.m.path['checkout'] = checkout_dir

    # Populate the git cache, get the path to the mirror.
    git_cache = self.m.infra_paths.default_git_cache_dir

    with self.m.context(cwd=checkout_dir):
      # Retrieve/refresh the source solution.
      self.m.gclient.use_mirror = True
      src_cfg = self.m.gclient.make_config(CACHE_DIR=git_cache)
      soln = src_cfg.solutions.add()
      soln.name = solution_name
      soln.url = source
      self.m.gclient.c = src_cfg
      self.m.bot_update.ensure_checkout()

      # Create a temp file, run `gclient revinfo` pointing the JSON output
      # there, so that we can pass the file name to the subprocess.
      revinfo_file_name = self.m.path.mkstemp('revinfo')
      self.m.gclient(
          'get revinfo', ('revinfo', '--output-json=%s' % revinfo_file_name))

    # Checkout the gitlink overlay repository.
    overlay_repo_dir = self.m.path['start_dir'].join('overlay')
    self.m.git.checkout(
        dest, ref='master', dir_path=overlay_repo_dir, submodules=False)

    # Create submodule references.
    deps2submodules_cmd = [
        'python',
        self.resource('deps2submodules.py'),
        '--path-prefix', deps_path_prefix,
        revinfo_file_name,
    ]
    if disable_path_prefix:
      deps2submodules_cmd.append('--disable-path-prefix')
    for extra_submodule in extra_submodules:
      deps2submodules_cmd.extend(['--extra-submodule', extra_submodule])
    with self.m.context(cwd=overlay_repo_dir):
      self.m.step('deps2submodules', deps2submodules_cmd)
      self.m.file.rmglob(
          'clean up temp revinfo', self.m.path['tmp_base'], 'revinfo*')

      # Check whether deps2submodules changed anything.
      try:
        self.m.git('diff-index', '--quiet', '--cached', 'HEAD')
      except self.m.step.StepFailure as f:
        # An exit code of 1 means there were differences.
        if f.retcode == 1:
          # Commit and push to the destination ref.
          self.m.git('commit', '-m', COMMIT_MESSAGE)
          # TODO(hinoka): Delete after luci migration
          if self.m.runtime.is_experimental:
            self.m.git('push', 'origin', '--dry-run', 'HEAD:%s' % dest_ref)
          else:
            self.m.git('push', 'origin', 'HEAD:%s' % dest_ref)
        else:
          raise
