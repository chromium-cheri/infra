# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from pkg_resources import parse_version
import re

from .run_script import run_script

def resolve_latest(api, spec):
  """Resolves the latest available version given a ResolvedSpec.

  This usually involves doing network operations, depending on the `source`
  type of the ResolvedSpec.

  Args:
    spec (ResolvedSpec) - The spec to resolve.

  Returns (str) the symver for the latest version of this package, e.g.
  '1.2.3'. This should always use '.' as the digit separator.
  """
  source, s, _ = spec.source
  if source == 'git':
    tag_re = re.escape(s.tag_pattern if s.tag_pattern else '%s')
    tag_re = '^%s$' % (tag_re.replace('\\%s', '(.*)'),)
    rx = re.compile(tag_re)

    step = api.git('ls-remote', '-t', s.repo, stdout=api.raw_io.output())
    highest = None
    for line in step.stdout.splitlines():
      _hash, ref = line.split('\t')
      if ref.startswith('refs/tags/'):
        tag = ref[len('refs/tags/'):]
        m = rx.match(tag)
        if m:
          v_str = m.group(1)
          if s.version_join:
            v_str = '.'.join(v_str.split(s.version_join))

          v = parse_version(v_str)
          if highest is None or v > highest:
            highest = v
    version = str(highest)

  elif source == 'script':
    version = run_script(api,
      spec.host_dir.join(s.name), 'latest',
      stdout=api.raw_io.output()).stdout.strip()

  elif source == 'cipd':
    version = s.default_version

  else:
    assert False, '"latest" version resolution not defined for %r' % source

  api.step.active_result.presentation.step_text = (
    'resolved version: %s' % (version,))
  return version


def prep_checkout(api, workdir, spec, version, spec_lookup, ensure_built):
  def _ensure_installed(root, cipd_pkgs):
    # TODO: once `cipd ensure` supports local package installation, use that.
    for pkg in cipd_pkgs:
      pkg.deploy(root)

  if spec.unpinned_tools or spec.pinned_tool_info:
    with api.step.nest('installing tools'):
      # ensure all our dependencies are built (should be handled by
      # ensure_uploaded, but just in case).
      _ensure_installed(workdir.tools_prefix, [
        ensure_built(tool, 'latest')
        for tool in spec.unpinned_tools
      ] + [
        spec_lookup(tool, spec.tool_platform).cipd_spec(version)
        for tool, version in spec.pinned_tool_info
      ])

  if spec.create.build.dep:
    with api.step.nest('installing deps'):
      _ensure_installed(workdir.deps_prefix, [
        ensure_built(spec_lookup(dep, spec.platform), 'latest')
        for dep in spec.create.build.dep
      ])

  _do_checkout(api, workdir, spec, version)

  # Copy all package definition stuff into the checkout
  api.file.copytree(
    'copy package definition',
    spec.base_path,
    workdir.script_dir_base)


def clean_checkout(api, workdir):
  # Remove package definition stuff from checkout dir when not needed.
  api.file.rmtree(
    'rm -rf package definitions',
    workdir.script_dir_base)


#### Private stuff


def _do_checkout(api, workdir, spec, version):
  source_name, s, pb = spec.source

  checkout_dir = workdir.checkout
  if pb.subdir:
    checkout_dir = checkout_dir.join(*(pb.subdir.split('/')))

  api.file.ensure_directory(
    'mkdir -p [workdir]/checkout/%s' % (str(pb.subdir),), checkout_dir)

  if source_name == 'git':
    tag_pattern = s.tag_pattern or '%s'
    tag_name = tag_pattern % ((s.version_join or '.').join(version.split('.')),)
    tag = 'refs/tags/%s' % (tag_name,)
    api.git.checkout(s.repo, tag, checkout_dir)

    if s.patch_dir:
      api.git('-C', checkout_dir, 'am', *[
        spec.host_dir.join(*(patch_dir.split('/')))
        for patch_dir in s.patch_dir
      ])

  elif source_name == 'cipd':
    api.cipd.ensure(
      checkout_dir,
      api.cipd.EnsureFile().
      add_package(str(s.pkg), 'version:'+str(version)))

  elif source_name == 'script':
    # version is already in env as $_3PP_VERSION
    run_script(api, spec.host_dir.join(s.name), 'checkout', checkout_dir)

  else:
    assert False, 'Unknown source type %r' % (source_name,)

  if pb.unpack_archive:
    with api.step.nest('unpack_archive'):
      paths = api.file.glob_paths(
        'find archive to unpack', checkout_dir, '*.*')
      assert len(paths) == 1, (
        'unpack_archive==true - expected single archive file')

      archive = paths[0]
      archive_name = archive.pieces[-1]
      api.step.active_result.presentation.step_text = (
        'found %r' % (archive_name,))

      tmpdir = api.path.mkdtemp()
      # Use copy instead of move because archive might be a symlink (e.g. when
      # using a "cipd" source mode).
      #
      # TODO: Have a way for `cipd pkg-deploy` to always deploy in copy mode and
      # change this to a move.
      api.file.copy('cp %r [tmpdir]' % archive_name,
                    archive, tmpdir.join(archive_name))

      # blow away any other files (e.g. .git)
      api.file.rmtree('rm -rf [checkout_dir]', checkout_dir)

      api.archive.extract('extracting [tmpdir]/%s' % archive_name,
                          tmpdir.join(archive_name),
                          checkout_dir)

      if not pb.no_archive_prune:
        api.file.flatten_single_directories(
          'prune archive subdirs', checkout_dir)
