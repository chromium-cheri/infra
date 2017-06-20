# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import contextlib
import os
import shutil
import stat
import string
import tempfile

from . import source
from . import util


class Builder(object):

  # _Template contains the template parameters used in the "Dockerfile.template"
  # resource.
  _Template = collections.namedtuple('_Template', (
      'dockcross_base', 'image_tag',
      'cross_prefix', 'cross_python_prefix',
      'python27_relpath', 'python27_unicode', 'python_xcc_config_site_relpath',
      'perl5_relpath',
      'get_pip_relpath',
      'libffi_relpath', 'libffi_lib_dir',
      'cffi_relpath'))


  def __init__(self, system, root):
    self._system = system
    self._root = root

  @staticmethod
  def _gen_dockerfile(template):
    with open(util.resource_path('Dockerfile.template'), 'r') as fd:
      dockerfile = string.Template(fd.read())
    return dockerfile.safe_substitute(template._asdict())

  def _generic_template(self, dx):
    """Unpack our sources in the expected Docker system layout. Populate our
    Docker template with the result.

    Since all of our Dockerfiles use the same build enviornment, we only need
    to do this once per bulk build.
    """
    repo = self._system.repo

    python_xcc_config_site = os.path.join(self._root, 'config.site.xcc_python')
    shutil.copyfile(util.resource_path('config.site.xcc_python'),
                    python_xcc_config_site)

    # Install the sources that we use.
    src_dir = util.ensure_directory(self._root, 'sources')
    python = repo.ensure(source.SOURCES['python']['2.7.13'], src_dir)
    perl = repo.ensure(source.SOURCES['perl']['5.24.1'], src_dir)
    libffi_src = source.SOURCES['libffi']['3.2.1']
    libffi = repo.ensure(libffi_src, src_dir)
    cffi = repo.ensure(source.SOURCES['cffi']['1.10.0'], src_dir)
    get_pip = repo.ensure(source.SOURCES['get-pip'][None], src_dir)

    ucs4 = not dx.platform.wheel_abi or dx.platform.wheel_abi.endswith('mu')

    # ManyLinux base images come with multiple Pythons installed. Choose which
    # one to use, if configured.
    cross_prefix = '/usr/cross'
    if dx.platform.manylinux_name:
      cross_python_prefix = '/opt/python/%s' % (dx.platform.manylinux_name,)
    else:
      # Use the cross-compile Python that we built.
      cross_python_prefix = cross_prefix

    def rp(p):
      return os.path.relpath(p, self._root)
    return self._Template(
        dockcross_base=None,
        image_tag=dx.image_tag,
        cross_prefix=cross_prefix,
        cross_python_prefix=cross_python_prefix,
        python27_relpath=rp(python),
        python27_unicode='ucs4' if ucs4 else 'ucs2',
        python_xcc_config_site_relpath=rp(python_xcc_config_site),
        perl5_relpath=rp(perl),
        get_pip_relpath=rp(get_pip),
        libffi_relpath=rp(libffi),
        libffi_lib_dir='libffi-%s' % (libffi_src.version,),
        cffi_relpath=os.path.relpath(cffi, self._root),
    )

  def build(self, plat, rebuild=False, pull=False):
    dx = Image(
        system=self._system,
        platform=plat,
        bin=os.path.join(self._system.bin_dir,
                         'dockcross-%s' % (plat.name,)),
        image_tag=plat.dockcross_image_tag,
        basedir=None,
    )

    # Generate our Dockerfile for this platform.
    regenerated = False
    if rebuild or not dx.exists():
      dt = self._generic_template(dx)._replace(
          dockcross_base=plat.dockcross_base_image,
      )

      dockerfile = os.path.join(self._root, 'Dockerfile.%s' % (plat.name,))
      with open(dockerfile, 'w') as fd:
        fd.write(self._gen_dockerfile(dt))

      # Get the latest version of the Docker image.
      if pull:
        self._system.docker([
          'pull',
          '%s:latest' % (plat.dockcross_base_image,),
        ], retcodes=[0])

      # Build the Docker image.
      self._system.docker([
        'build',
        '-t', dx.image_tag,
        '-f', dockerfile,
        self._root,
      ], retcodes=[0])
      regenerated = True

    # Generate the "dockcross" script.
    if regenerated or not os.path.exists(dx.bin):
      with open(dx.bin, 'w') as fd:
        self._system.docker([
            'run',
            '--rm',
            dx.image_tag,
        ], stdout=fd)

        # Make the generated script executable.
        st = os.stat(dx.bin)
        os.chmod(dx.bin, st.st_mode | stat.S_IEXEC)

    return dx


_Image = collections.namedtuple('_Image', (
    'system', 'platform', 'bin', 'image_tag', 'basedir'))
class Image(_Image):

  def bind(self, basedir):
    return self._replace(basedir=basedir)

  def exists(self):
    rc, _, = self.system.docker(['image', 'inspect', self.image_tag])
    return rc == 0

  def run(self, cmd, **kwargs):
    assert self.basedir, 'Image is not bound to a base directory.'
    script = kwargs.pop('script', False)
    run_args = kwargs.pop('run_args', None)
    args = [
        self.bin,
    ]
    if run_args:
      args += ['-a', ' '.join(run_args)]
    if script:
      with util.anonfile(self.basedir, text=True) as fd:
        for line in cmd:
          fd.write(line)
          fd.write('\n')
      os.chmod(fd.name, 0755)

      util.LOGGER.debug('Running script (path=%s): %s', fd.name, cmd)
      args += [self.workrel(fd.name)]
    else:
      args += cmd
    return self.system.run(args, cwd=self.basedir, **kwargs)

  def check_run(self, cmd, **kwargs):
    kwargs.setdefault('retcodes', [0])
    return self.run(cmd, **kwargs)

  def rel(self, *path):
    return os.path.relpath(os.path.join(*path), self.basedir)

  def workrel(self, *path):
    return os.path.join('/work', self.rel(*path))
