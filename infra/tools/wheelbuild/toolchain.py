# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import contextlib
import multiprocessing
import os
import subprocess
import tempfile

from . import dockcross
from . import source
from . import util


class System(object):
  """Represents the local system facillities."""

  class SubcommandError(Exception):
    def __init__(self, returncode, output):
      super(System.SubcommandError, self).__init__(
          'subcommand returned %d' % (returncode,))
      self.returncode = returncode
      self.output = output

  def __init__(self, root, repo, bin_dir, wheel_dir, leak):
    self._root = root
    self._repo = repo
    self._bin_dir = bin_dir
    self._wheel_dir = wheel_dir
    self._leak = leak

    self._dockcross_images = {}

  @classmethod
  def initialize(cls, root, leak=False):
    repo = source.Repository(util.ensure_directory(root, 'source_cache'))
    bin_dir = util.ensure_directory(root, 'bin')
    wheel_dir = util.ensure_directory(root, 'wheels')
    return cls(root, repo, bin_dir, wheel_dir, leak)

  @property
  def root(self):
    return self._root

  @property
  def bin_dir(self):
    return self._bin_dir

  @property
  def wheel_dir(self):
    return self._wheel_dir

  @property
  def repo(self):
    return self._repo

  @property
  def numcpu(self):
    return multiprocessing.cpu_count()

  def dockcross_image(self, plat, rebuild=False):
    if not rebuild:
      dx = self._dockcross_images.get(plat.name)
      if dx is not None:
        return dx

    with self.temp_subdir('dockcross_builder') as tdir:
      builder = dockcross.Builder(self, tdir)
      dx = builder.build(plat, rebuild=rebuild)

    self._dockcross_images[plat.name] = dx
    return dx

  @contextlib.contextmanager
  def temp_subdir(self, prefix):
    tdir = tempfile.mkdtemp(dir=self.root, prefix=prefix)
    try:
      yield tdir
    finally:
      if self._leak:
        util.LOGGER.info('(--leak): Leaking temporary subdirectory: %s', tdir)
      else:
        util.LOGGER.debug('Removing temporary subdirectory: %s', tdir)
        util.removeall(tdir)

  def run(self, args, cwd=None, env=None, stdout=None, retcodes=None):
    kwargs = {
        'cwd': cwd or os.getcwd(),
        'env': env,
        'stdout': stdout or subprocess.PIPE,
    }
    if stdout is None:
      kwargs['stderr'] = subprocess.STDOUT

    util.LOGGER.debug('Running command: %s (cwd=%s)', args, cwd)
    proc = subprocess.Popen(args, **kwargs)

    stdout_lines = []
    if kwargs['stdout'] is subprocess.PIPE:
      for stdout_line in iter(proc.stdout.readline, ""):
        stdout_line = stdout_line.rstrip()
        util.LOGGER.debug('STDOUT: "%s"', stdout_line)
        stdout_lines.append(stdout_line)

    returncode = proc.wait()
    stdout = '\n'.join(stdout_lines)

    util.LOGGER.debug('Command finished with return code %d.', returncode)
    if retcodes is not None and proc.returncode not in retcodes:
      util.LOGGER.error('Command failed (rc=%d):\n%s', returncode, stdout)
      raise self.SubcommandError(returncode, stdout)
    return returncode, stdout

  def check_run(self, args, **kwargs):
    kwargs.setdefault(retcodes=[0])
    return self.run(args, **kwargs)

  def docker(self, args, **kwargs):
    cmd = ['docker']
    cmd += args
    return self.run(cmd, **kwargs)


class Toolchain(object):
  """A Python binary wheel building toolchain environment built on Docker.

  XXX: namedtuple?
  """

  def __init__(self, system, dockcross_image):
    self._system = system
    self._dockcross_image = dockcross_image

  @property
  def system(self):
    return self._system

  @property
  def dockcross(self):
    return self._dockcross_image
