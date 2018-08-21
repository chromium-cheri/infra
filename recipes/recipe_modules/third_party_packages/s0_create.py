from . import s1_create_source

def build_resolved_spec(api, spec, version, spec_lookup, cache):
  keys = [(spec.name, version, spec.platform)]
  if keys[0] in cache:
    return cache[keys[0]]

  cipd_spec = None
  def set_cache():
    if not cipd_spec:
      return
    for k in keys:
      cache[k] = cipd_spec

  with api.step.nest('building %s' % (spec.name.encode('utf-8'),)):
    env = {
      '3PP_PLATFORM': spec.platform,
      '3PP_PACKAGE_NAME': spec.name,
    }
    if spec.create.source.patch_version:
      env['3PP_PATCH_VERSION'] = spec.create.source.patch_version

    with api.context(env=env):
      # Resolve 'latest' versions
      is_latest = version == 'latest'
      if is_latest:
        version = s1_create_source.resolve_latest(api, spec)
        keys.append((spec.name, version, spec.platform))
        if keys[1] in cache:
          cipd_spec = cache[keys[1]]
          set_cache()
          return cipd_spec

      # See if the specific version is uploaded
      cipd_spec = spec.cipd_spec(version)
      if cipd_spec.check():
        set_cache()
        return cipd_spec

      ### OK, we need to actually build this
      workdir = Workdir(api, spec, version)
      with api.context(env={'3PP_VERSION': version}):
        api.file.ensure_directory('mkdir -p [workdir]', workdir.base)

        with api.step.nest('prep checkout'):
          s1_create_source.prep_checkout(
            api, workdir, spec, version, spec_lookup,
            lambda spec, version: build_resolved_spec(
              api, spec, version, spec_lookup, cache))

        if spec.create.build:
          with api.step.nest('run installation'):
            self._run_installation(workdir, spec)
          installed_prefix = workdir.output_prefix
        else:
          installed_prefix = workdir.checkout

        # s2_create_package
        cipd_spec.build(installed_prefix,
                        spec_pb2.Spec.PackageCipd.InstallMode.Name(
                          spec.create.package.install_mode),
                        spec.create.package.version_file)

        if spec.create.verify:
          with api.step.nest('run test'):
            self._run_test(workdir, spec, cipd_spec)

        if not self.runtime.is_experimental:
          with api.step.nest('do upload'):
            cipd_spec.ensure_uploaded(is_latest)

        set_cache()
        return cipd_spec
