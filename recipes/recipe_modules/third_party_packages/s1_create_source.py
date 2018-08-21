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
      stdout=api.raw_io.output()).raw_io.output

  else:
    assert False, '"latest" version resolution not defined for %r' % source

  api.step.active_result.presentation.step_text = (
    'resolved version: %s' % (version,))
  return version


def prep_checkout(api, workdir, spec, version, spec_lookup, ensure_built):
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

  if spec.dep:
    with api.step.nest('installing deps'):
      _ensure_installed(workdir.deps_prefix, [
        ensure_built(dep, 'implied')
        for dep in spec.dep
      ])

  _do_checkout(api, workdir, spec, version)

  # Copy all package definition stuff into the checkout
  api.file.copytree(
    'copy package definition',
    spec.base_path,
    workdir.script_dir_base)


#### Private stuff


def _do_checkout(api, workdir, spec, version):
  source_name, s, pb = spec.source

  checkout_dir = workdir.checkout
  if pb.subdir:
    checkout_dir = checkout_dir.join(*('/'.split(pb.subdir)))

  api.file.ensure_directory(
    'mkdir -p [workdir]/checkout/%s' % (pb.subdir,), checkout_dir)

  if source_name == 'git':
    tag_pattern = s.tag_pattern or '%s'
    tag_name = tag_pattern % (s.tag_join.join(version.split('.')),)
    tag = 'refs/tags/%s' % (tag_name,)
    api.git.checkout(s.repo, tag, checkout_dir)

    if s.patch_dir:
      api.git('-C', checkout_dir, 'am', *[
        spec.host_dir.join(*(patch_dir.split('/')))
        for patch_dir in s.patch_dir
      ])

  elif source_name == 'cipd_tar':
    assert version == 'implied', (
      'Attempted to checkout cipd_tar for version %r. Only "implied" is '
      'currently supported') % version

    tmpdir = api.path.mkdtemp()
    api.cipd.ensure(
      tmpdir,
      api.cipd.EnsureFile().
        add_package(s.pkg, s.version))

  elif source_name == 'script':
    # version is already in env as $3PP_VERSION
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
      archive_name = paths.pieces[-1]
      api.step.presentation.step_text = 'found %r' % (archive_name,)

      tmpdir = api.path.mkdtemp()
      api.file.move('mv %r [tmpdir]' % archive_name, archive,
                       tmpdir.join(archive_name))

      # blow away any other files (e.g. .git)
      api.file.rmtree('rm -rf [checkout_dir]', checkout_dir)

      api.archive.extract('extracting [tmpdir]/%s' % archive_name,
                             tmpdir.join(archive_name),
                             checkout_dir)

def _ensure_installed(root, cipd_pkgs):
  """Ensures the series of CIPDSpec's are installed at `root`.

  This always installs using cipd pkg-deploy instead of ensure so that
  built-but-not-uploaded packages can be used when doing a dry run.

  TODO: once `cipd ensure` supports local package installation, switch to
  that.

  Args:
    * root (str) - The Path to where we want stuff installed
    * cipd_pkgs (list[CIPDSpec]) - The packages we want installed
  """
  for pkg in cipd_pkgs:
    pkg.deploy(root)

