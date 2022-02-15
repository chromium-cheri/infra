# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import recipe_api

CIPD_URL = 'https://chrome-infra-packages.appspot.com/p/infra_internal/' +\
           'labs/emulators/vbox/windows-amd64/+/{}'

# Installation is done using msi package.
# https://docs.microsoft.com/en-us/windows-server/administration/windows-commands/msiexec
CMD = 'msiexec'

NOUI = '/qn'  #Specifies there's no UI during the installation process
NORMAL_INSTALL = '/i'  #Specifies normal installation

OPTIONS = [NORMAL_INSTALL, NOUI]


class VirtualBox(recipe_api.RecipeApi):
  """API to ensure the correct version of VirtualBox is installed. """

  def __init__(self, version, *args, **kwargs):
    super(VirtualBox, self).__init__(*args, **kwargs)
    self._version = version
    self._cache = ''

  def __call__(self):
    """ VirtualBox supports using virtual box virtual machine. This call will
        download the virtual box package from cipd and install it on the bot.
    """
    self._cache = self.m.path['cache'].join('vbox')
    url = CIPD_URL.format(self._version)
    e_file = self.m.cipd.EnsureFile()
    package_name = 'infra_internal/labs/emulators/vbox/windows-amd64'
    e_file.add_package(str(package_name), self._version, '')
    self.m.cipd.ensure(
        self._cache, e_file, name='Download virtualbox: {}'.format(url))
    with self.m.step.nest('Install VirtualBox'):
      self.m.powershell(
          name='Install VirtualBox {}'.format(self._version),
          command=CMD,
          logs=[self._cache.join('logs')],
          args=OPTIONS,
          ret_codes=[0])
