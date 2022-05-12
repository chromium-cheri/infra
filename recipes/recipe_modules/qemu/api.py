# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import recipe_api
from recipe_engine.recipe_api import Property

QEMU_PKG = 'experimental/anushruth_at_google_com/emulators/qemu/linux-amd64'


class QEMUAPI(recipe_api.RecipeApi):
  """ API to manage qemu VMs """

  def __init__(self, *args, **kwargs):
    super(QEMUAPI, self).__init__(*args, **kwargs)
    self._path = ''
    self._workdir = ''
    self._disks = ''

  def init(self, version, location, workdir):
    """ Initialize the module, ensure that qemu exists on the system """
    self._path = location.join('bin')
    self._workdir = workdir
    self._disks = workdir.join('disks')
    e = self.m.cipd.EnsureFile()
    e.add_package(QEMU_PKG, version)
    self.m.cipd.ensure(location, e, name="Download qemu")

  def create_disk(self, name, image_type, size):
    """ Create a virtual disk """
    with self.m.context(env_prefixes={'PATH': [self._path]}):
      self.m.step('create disk {}'.format(name), [
          'qemu-img', 'create', '-f', image_type,
          self._disks.join(name), '{}G'.format(size)
      ])

  def start_vm(self):
    with self.m.context(env_prefixes={'PATH': [self._path]}):
      self.m.step('start vm', ['qemu-system-x86_64'])
