# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import recipe_api
from recipe_engine.recipe_api import Property
from . import cipd_manager
from . import git_manager
from . import gcs_manager
# Windows command helpers
from . import offline_winpe_customization as offwinpecust

from PB.recipes.infra.windows_image_builder import windows_image_builder as wib


class WindowsPSExecutorAPI(recipe_api.RecipeApi):
  """API for using Windows PowerShell scripts."""

  def __init__(self, *args, **kwargs):
    super(WindowsPSExecutorAPI, self).__init__(*args, **kwargs)
    self._scripts = self.resource('WindowsPowerShell\Scripts')
    self._workdir = ''
    self._cipd = None
    self._git = None
    self._gcs = None
    self._configs_dir = None
    self._customizations = []

  def init(self, config):
    """ init initializes all the dirs and sub modules required."""
    # ensure that arch is specified in the image
    if config.arch == wib.Arch.ARCH_UNSPECIFIED:
      raise self.m.step.StepFailure('Missing arch in config')
    arch = wib.Arch.Name(config.arch).replace('ARCH_', '').lower()

    # dirs to generate for the builder operation
    dirs = []
    # Use configs dir in cleanup to store all the pinned configs
    self._configs_dir = self.m.path['cleanup'].join('configs')
    dirs.append(self._configs_dir)
    # Using a dir in cache to download all cipd artifacts
    cipd_packages = self.m.path['cache'].join('CIPDPkgs')
    dirs.append(cipd_packages)
    # Using a dir in cache to download all git artifacts
    git_packages = self.m.path['cache'].join('GITPkgs')
    dirs.append(git_packages)
    # Using a dir in cache to download all the GCS artifacts
    gcs_packages = self.m.path['cache'].join('GCSPkgs')
    dirs.append(gcs_packages)
    # TODO(anushruth): move this to gcs_manager
    dirs.append(gcs_packages.join('chrome-gce-images', 'WIB-WIM'))
    # Initialize cipd downloader
    self._cipd = cipd_manager.CIPDManager(self.m.step, self.m.cipd, self.m.path,
                                          cipd_packages)
    # Initialize git downloader
    self._git = git_manager.GITManager(self.m.step, self.m.gitiles, self.m.file,
                                       self.m.path, git_packages)
    # Initialize the gcs downloader
    self._gcs = gcs_manager.GCSManager(self.m.step, self.m.gsutil, self.m.path,
                                       self.m.file, self.m.raw_io, gcs_packages)
    # Generate all the required directories
    self.ensure_dirs(dirs)

    # initialize all customizations
    for cust in config.customizations:
      if cust.WhichOneof('customization') == 'offline_winpe_customization':
        self._customizations.append(
            offwinpecust.OfflineWinPECustomization(
                cust,
                arch=arch,
                scripts=self._scripts,
                configs=self._configs_dir,
                step=self.m.step,
                path=self.m.path,
                powershell=self.m.powershell,
                m_file=self.m.file,
                cipd=self._cipd,
                git=self._git,
                gcs=self._gcs))

  def ensure_dirs(self, dirs):
    """ ensure_dirs ensures that the correct dirs are created on the bot"""
    with self.m.step.nest('Create the necessary dirs'):
      for d in dirs:
        self.m.file.ensure_directory('Ensure {}'.format(d), d)

  def pin_available_sources(self):
    """ pin_wib_config pins the given config to current refs."""
    with self.m.step.nest('Pin all the required artifacts'):
      self._cipd.pin_packages()
      self._git.pin_packages()
      self._gcs.pin_packages()

  def gen_canonical_configs(self, config):
    """ gen_canonical_configs strips all the names in the config and returns
        individual configs containing one customization per image.
        example: Given an Image
          Image{
            arch: x86,
            name: "windows10_x86_GCE",
            customizations: [..]
          }
        Returns canonical image
          Image{
            arch: x86,
            name: "",
            customizations: [..]
          }
    """
    for cust in self._customizations:
      # create a new image object
      canon_image = wib.Image(arch=config.arch)
      canon_cust = cust.get_build_cfg()
      name = cust.name()
      # add the canonical customization to the config
      canon_image.customizations.append(canon_cust)
      # write the config to disk
      cfg_file = self._configs_dir.join('{}-{}.cfg'.format(config.name, name))
      self.m.file.write_proto(
          'Write config {}'.format(cfg_file),
          cfg_file,
          canon_image,
          codec='TEXTPB')
      # estimate the unique hash for the config (identifier for the image built
      # by this config)
      key = self.m.file.file_hash(cfg_file)
      cust.set_key(key)
      # save the config to disk as <key>.cfg
      key_file = self._configs_dir.join('{}.cfg'.format(key))
      self.m.file.copy('Copy {} to {}'.format(cfg_file, key_file), cfg_file,
                       key_file)

  def download_available_packages(self):
    """ download_available_packages downloads the src refs that are pinned """
    with self.m.step.nest('Download all available packages'):
      self._git.download_packages()
      self._gcs.download_packages()
      self._cipd.download_packages()

  def execute_config(self, config):
    """Executes the windows image builder user config."""
    with self.m.step.nest('execute config {}'.format(config.name)):
      for cust in self._customizations:
        cust.execute_customization()

  def upload_wib_artifacts(self):
    """ upload_wib_artifacts uploads all the available artifacts """
    self._gcs.upload_packages()
