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
NORMAL_INSTALL = '/i {}'  #Specifies normal installation
LOG_OPTS = '/L*V {}'  #include all logging information, includes verbose output

# Path to vbox binaries
VBOX_DIR = 'C:\Program Files\Oracle\VirtualBox'

VBOX_PACKAGE = 'infra_internal/labs/emulators/vbox/windows-amd64'


class VBoxError(Exception):
  """ Error corresponding to VBox module """


class VirtualBox(recipe_api.RecipeApi):
  """API to ensure the correct version of VirtualBox is installed. """

  def __init__(self, version, *args, **kwargs):
    super(VirtualBox, self).__init__(*args, **kwargs)
    self._version = version
    self._cache = ''
    self._logs = ''

  def init(self):
    """ VirtualBox supports using virtual box virtual machine. This call checks
        if there is any existing installation. If there is no virtualbox on the
        system, it downloads and installs it from cipd.
        Note:
          1. VirtualBox installation on windows will fire up an UI prompt if
             windows hasn't seen the driver certificate before. This module
             implements a workaround for that.
          2. CIPD VirtualBox package needs to be tagged with the version:xxxx
             representing the virtualbox version. The installation fails
             otherwise.
    """
    self._cache = self.m.path['cache'].join('vbox')
    self._logs = self._cache.join('logs')
    url = CIPD_URL.format(self._version)
    with self.m.context(env_prefixes={'PATH': [VBOX_DIR]}):
      try:
        version_op = self.m.powershell(
            name='Get Vbox version',
            command='VBoxManage.exe',
            args=['--version'])
        installed_version = version_op['stdout_stderr'].strip()
        if installed_version != self._version:
          # Check if the set version has same version tag for VBox
          # that is on the disk
          desc = self.m.cipd.describe(
              package_name=VBOX_PACKAGE,
              version=self._version,
              test_data_tags=['version:match'])
          for tag in desc.tags:
            if tag.tag.strip('version:').strip() == installed_version:
              return
          # TODO(anushruth): Implement uninstall functionality for the
          # offending version
          raise VBoxError(
              'Need to uninstall vbox[{}] first. Not yet implemented'.format(
                  installed_version))
      except self.m.step.StepFailure:
        # There is no virtual box installation
        # Download the VBox installer
        e_file = self.m.cipd.EnsureFile()
        e_file.add_package(str(VBOX_PACKAGE), self._version, '')
        self.m.cipd.ensure(
            self._cache,
            e_file,
            name='Download virtualbox[{}]: {}'.format(self._version, url))
        with self.m.step.nest('Install VirtualBox'):
          files = self.m.file.listdir(
              'Check all the files for msi installer',
              self._cache,
              test_data=['vbox.msi'])
          for f in files:
            if str(f).endswith('.msi'):
              msi_file = self.m.path.basename(f)
              OPTIONS = [
                  NORMAL_INSTALL.format(f), NOUI,
                  LOG_OPTS.format(
                      self._logs.join('{}.install.log'.format(msi_file)))
              ]
              try:
                # Workaround to install certificate on the bot
                self.m.powershell(
                    name='Workaround for driver cert issue',
                    command=self.resource('cert_workaround.ps1'),
                    args=['-PackagePath {}'.format(f)],
                    ret_codes=[0])
                self.m.powershell(
                    name='Install VirtualBox {}'.format(self._version),
                    command=CMD,
                    logs=[self._cache.join('logs')],
                    args=OPTIONS,
                    ret_codes=[0])
              except Exception as e:
                raise VBoxError(e)
