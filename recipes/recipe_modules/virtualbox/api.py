# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import recipe_api

CIPD_URL = 'https://chrome-infra-packages.appspot.com/p/infra_internal/' +\
           'labs/emulators/vbox/windows-amd64/+/{}'

VBOX_PACKAGE = 'infra_internal/labs/emulators/vbox/windows-amd64'


class VBoxError(Exception):
  """ Error corresponding to VBox module """


class VirtualBox(recipe_api.RecipeApi):
  """API to ensure the correct version of VirtualBox is installed. """

  def __init__(self, *args, **kwargs):
    super(VirtualBox, self).__init__(*args, **kwargs)
    self._version = 'latest'
    self._cache = ''
    self._logs = ''
    self._installation = ''

  def init(self, version):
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
    if version:
      self._version = version
    # Use vbox dir in cache for installation
    self._cache = self.m.path['cache'].join('vbox')
    # install virtualbox in install dir
    self._installation = self._cache.join('install')
    # store installation logs in logs dir
    self._logs = self._cache.join('logs')
    url = CIPD_URL.format(self._version)
    with self.m.context(env_prefixes={'PATH': [self._installation]}):
      try:
        version_op = self.m.powershell(
            name='Get Vbox version',
            command='VBoxManage.exe',
            args=['--version'],
            ret_codes=[0, 1])
        if version_op['results']['ReturnCode'] == 0:
          # command executed successfully, check if the version installed
          # matches the required version
          installed_version = version_op['stdout_stderr'].strip()
          if installed_version != self._version:
            # _version can also be tagged 'latest'. Check if the latest
            # version is the one installed by querying cipd. virtualbox
            # installer is tagged with version:<vbox-version>
            desc = self.m.cipd.describe(
                package_name=VBOX_PACKAGE,
                version=self._version,
                test_data_tags=['version:match'])
            for tag in desc.tags:
              if tag.tag.strip('version:').strip() == installed_version:
                # correct version is installed
                return
            # TODO(anushruth): Implement uninstall functionality for the
            # offending version
            raise VBoxError(
                'Need to uninstall vbox[{}] first. Not yet implemented'.format(
                    installed_version))
        elif version_op['results']['ReturnCode'] == 1:
          # Probably failed because there is no VBoxManage binary on the system.
          # We install the correct version of virtualbox
          e_file = self.m.cipd.EnsureFile()
          e_file.add_package(str(VBOX_PACKAGE), self._version)
          # Download the VBox installer
          self.m.cipd.ensure(
              self._cache,
              e_file,
              name='Download virtualbox[{}]: {}'.format(self._version, url))
          with self.m.step.nest('Install VirtualBox'):
            # CIPD downloads the contents of package to a directory. Find the
            # msi installer in the directory
            files = self.m.file.listdir(
                'Check all the files for msi installer',
                self._cache,
                test_data=['vbox.msi'])
            for f in files:
              if str(f).endswith('.msi'):
                msi_file = self.m.path.basename(f)
                OPTIONS = [
                    'INSTALLDIR="{}"'.format(
                        self._installation),  # install in cache
                    '/i',  # do a normal install
                    f,  # virtual box msi installer file
                    '/qn',  # don't post any UI during install
                    '/L*V',  # log all messages to following file
                    self._logs.join('{}.install.log'.format(msi_file))
                ]
                # Workaround to install certificate on the bot
                self.m.powershell(
                    name='Workaround for driver cert issue',
                    command=self.resource('cert_workaround.ps1'),
                    args=['-PackagePath {}'.format(f)],
                    ret_codes=[0])
                # Install virtualbox using msiexec
                self.m.powershell(
                    name='Install VirtualBox {}'.format(self._version),
                    command='msiexec',
                    logs=[self._logs],
                    args=OPTIONS,
                    ret_codes=[0])

      except Exception as e:
        raise VBoxError(e)
