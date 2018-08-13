# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


@property
def _host_platform(api):
  return '%s-%s' % (
    {
      'win': 'windows',
      'linux': 'linux',
      'mac': 'mac',
    }[api.platform.name],
    {
      ('intel', 32): '386',
      ('intel', 64): 'amd64',
    }[api.platform.arch, api.platform.bits]
  )

def _resolve_for(api, pkgname, platform):
  key = (pkgname, platform)
  if key not in api._resolved_packages:
    print  "resolving", key
    base_path, orig_spec = api._loaded_specs[pkgname]
    spec = spec_pb2.Spec()
    spec.CopyFrom(orig_spec)

    resolved_create = {}

    applied_any = False
    for create_msg in spec.create:
      plat_re = "^(%s)$" % (create_msg.platform_re or '.*')
      if re.match(plat_re, platform):
        if create_msg.unsupported:
          raise api.UnsupportedPackagePlatform("%s not supported for %s"
                                                % (pkgname, platform))

        # To get the effect of the documented dict.update behavior, round trip
        # through JSONPB.
        resolved_create.update(jsonpb.MessageToDict(
          create_msg, preserving_proto_field_name=True))

        applied_any = True
    if not applied_any:
      raise api.UnsupportedPackagePlatform("%s not supported for %s"
                                            % (pkgname, platform))

    # Clear list of create messages, and parse the resolved one into the sole
    # member of the list.
    del spec.create[:]
    jsonpb.ParseDict(resolved_create, spec.create.add())

    # Recursively resolve all deps
    deps = []
    for dep in spec.create.deps:
      deps.append(api._resolve_for(dep, platform))

    # Recursively resolve all unpinned tools. Pinned tools are always
    # installed from CIPD.
    unpinned_tools = []
    for tool in spec.create.tools:
      tool_name, tool_version = _parse_tool(tool)
      if tool_version == 'latest':
        unpinned_tools.append(api._resolve_for(
          tool_name, api._host_platform))

    api._resolved_packages[key] = api.ResolvedSpec(
      pkgname, platform, base_path, spec, deps, unpinned_tools)

  return api._resolved_packages[key]

def _do_checkout(api, spec, checkout_dir, version):
  source_name, s, pb = spec.source

  if pb.subdir:
    checkout_dir = checkout_dir.join(*('/'.split(pb.subdir)))
    api.file.ensure_directory('mkdir -p [checkout]/%s' % (pb.subdir,),
                                 checkout_dir)

  if source_name == 'git':
    tag_pattern = s.tag_pattern or '%s'
    tag_name = tag_pattern % (s.tag_join.join(version.split('.')),)
    tag = 'refs/tags/%s' % (tag_name,)
    api.git.checkout(s.repo, tag, checkout_dir)

    if s.patch_dirs:
      api.git('-C', checkout_dir, 'am', *[
        spec.host_dir.join(*(patch_dir.split('/')))
        for patch_dir in s.patch_dirs
      ])

  elif source_name == 'cipd_tar':
    assert version == 'implied', (
      'Attempted to checkout cipd_tar for version %r. Only "implied" is '
      'currently supported') % version

    tmpdir = api.path.mkdtemp(use_cleanup=True)
    api.cipd.ensure(
      tmpdir,
      api.cipd.EnsureFile().
        add_package(s.pkg, s.version))

  elif source_name == 'script':
    # version is already in env as $3PP_VERSION
    api._run_script(
      spec.host_dir.join(s.name), 'checkout', checkout_dir)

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

      tmpdir = api.path.mkdtemp(use_cleanup=True)
      api.file.move('mv %r [tmpdir]' % archive_name, archive,
                       tmpdir.join(archive_name))

      # blow away any other files (e.g. .git)
      api.file.rmtree('rm -rf [checkout_dir]', checkout_dir)

      api.archive.extract('extracting [tmpdir]/%s' % archive_name,
                             tmpdir.join(archive_name),
                             checkout_dir)



def _prep_checkout(api, workdir, spec, version):
  checkout = workdir.join('checkout')
  api.file.ensure_directory('mkdir -p [workdir]/checkout', checkout)
  api._do_checkout(spec, checkout, version)

  # Copy all package definition stuff into the checkout
  api.file.copytree(
    'copy package definition',
    spec.base_path,
    checkout.join('.3pp'))

  # ensure all our dependencies are built (should be handled by
  # ensure_uploaded, but just in case).
  tools_prefix = workdir.join('tools')
  api._ensure_installed(tools_prefix, [
    api._build_resolved_spec(tool, 'latest')
    for tool in spec.unpinned_tools
  ] + [
    api._cipd_ref_for(tool, version)
    for tool, version in spec.pinned_tool_info
  ])

  deps_prefix = workdir.join('deps')
  api._ensure_installed(deps_prefix, [
    api._build_resolved_spec(dep, 'implied')
    for dep in spec.deps
  ])

  return checkout, deps_prefix, tools_prefix

def _resolve_latest(api, spec):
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

    step = api.git(
      'ls-remote', '-t', s.repo, stdout=api.raw_io.output())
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
    version = api._run_script(
      spec.host_dir.join(s.name), 'latest',
      stdout=api.raw_io.output()).raw_io.output

  else:
    assert False, '"latest" version resolution not defined for %r' % source

  api.step.active_result.presentation.step_text = (
    'resolved version: %s' % (version,))
  return version
