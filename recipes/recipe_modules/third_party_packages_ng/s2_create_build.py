# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from . import run_script

def run_installation(api, workdir, spec):
  """
  Returns Path of installed prefix, ready to be packaged.
  """
  my_args = [workdir.output_prefix, workdir.deps_prefix]
  if spec.create.build.install:
    script = spec.create.build.install[0]
    rest = spec.create.build.install[1:] + my_args
  else:
    script = "install.sh"
    rest = my_args

  env_prefixes=env_prefixes={'PATH': [workdir.tools_prefix]}
  with api.context(cwd=workdir.checkout, env_prefixes=env_prefixes):
    # TODO(iannucci): Actually just build toolchains (in 3pp) to run natively
    # on all the different platforms, instead of relying on dockcross.
    # TODO(iannucci): Add options to configure toolchain in 3pp.pb, e.g. to
    # use clang instead of doccross, etc.
    if spec.platform.startswith('linux-'):
      # dockerbuild platform names are different from CIPD's name for them.
      dockerbuild_platform = {
        'linux-armv6l': 'linux-armv6',
        'linux-armv64': 'linux-armv64',
        'linux-mips32': 'linux-mipsel',
        'linux-mips64': 'linux-mips64',
        'linux-amd64': 'manylinux-x64',
        'linux-386': 'manylinux-x86',
      }[spec.platform]

      interpreter = {
        'py': 'python',
        'sh': 'bash',
      }[script.rsplit('.', 1)[-1]]

      cmd = [
        'infra.tools.dockerbuild', 'run', '--platform', dockerbuild_platform,
        '--workdir', workdir.base,
      ]

      for key, values in api.context.env_prefixes.iteritems():
        for val in values:
          cmd += ['--env-prefix', key, str(val)]

      for key, values in api.context.env_suffixes.iteritems():
        for val in values:
          cmd += ['--env-suffix', key, str(val)]

      for key, value in api.context.env.iteritems():
        cmd += ['--env', key, str(value)]

      cmd += [
        '--', interpreter, workdir.script_dir(spec.name).join(script),
      ] + rest

      api.python('do install',
        api.third_party_packages_ng.package_repo_resource('run.py'), cmd)
      return

    if spec.platform.startswith('mac-'):
      ctx = api.osx_sdk('mac')
    elif spec.platform.startswith('windows-'):
      ctx = api.windows_sdk()
    else:
      assert False, (
        'Do not know which toolchain to use for %r' % (spec.platform,))

    with ctx:
      run_script.run_script(api, spec.guest_dir(workdir).join(script), *rest)
