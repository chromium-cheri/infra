# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import recipe_api
from recipe_engine.recipe_api import Property
# Windows command helpers
from . import offline_winpe_customization as offwinpecust
from . import online_windows_customization as onwincust
from . import sources
from . import helper
from PB.recipes.infra.windows_image_builder import windows_image_builder as wib
from PB.recipes.infra.windows_image_builder import sources as src_pb
from PB.recipes.infra.windows_image_builder import dest as dest_pb


class WindowsPSExecutorAPI(recipe_api.RecipeApi):
  """API for using Windows PowerShell scripts."""

  def __init__(self, *args, **kwargs):
    super(WindowsPSExecutorAPI, self).__init__(*args, **kwargs)
    self._scripts = self.resource
    self._workdir = ''
    self._sources = None
    self._configs_dir = None
    self._iso_dir = None
    self._key = 'DEADBEEF'
    self._customizations = []
    self._executable_cust = []
    self._config = wib.Image()

  @property
  def key(self):
    return self._key

  @key.setter
  def key(self, key):
    self._key = key

  def init(self):
    """ init initializes all the dirs and sub modules required.
    """
    with self.m.step.nest('Initialize the config engine'):
      self._sources = sources.Source(self.m.path['cache'].join('Pkgs'), self.m)

      self._configs_dir = self.m.path['cleanup'].join('configs')
      self._iso_dir = self.m.path['cleanup'].join('isos')
      helper.ensure_dirs(self.m.file, [self._configs_dir, self._iso_dir])

  def init_customizations(self, config):
    """ init_customizations initializes the given config and returns
    list of customizations

    Args:
      * config: wib.Image proto config
    """
    # ensure that arch is specified in the image
    if config.arch == wib.Arch.ARCH_UNSPECIFIED:
      raise self.m.step.StepFailure('Missing arch in config')

    arch = wib.Arch.Name(config.arch).replace('ARCH_', '').lower()

    custs = []  # list of customizations from customizations.py
    # initialize all customizations
    for cust in config.customizations:
      if cust.WhichOneof('customization') == 'offline_winpe_customization':
        custs.append(
            offwinpecust.OfflineWinPECustomization(
                image=config,
                cust=cust,
                arch=arch,
                scripts=self._scripts,
                configs=self._configs_dir,
                module=self.m,
                source=self._sources))
      if cust.WhichOneof('customization') == 'online_windows_customization':
        custs.append(
            onwincust.OnlineWindowsCustomization(
                image=config,
                cust=cust,
                arch=arch,
                scripts=self._scripts,
                configs=self._configs_dir,
                module=self.m,
                source=self._sources))

    return custs

  def process_customizations(self, custs, ctx):
    """ process_customizations pins all the volatile srcs, generates
    canonnical configs, filters customizations that need to be executed.

    Args:
      * custs: List of customizations from customization.py
      * ctx: dict containing the context for the customization

    Returns updated context after processing the customizations
    """
    with self.m.step.nest('Process the customizations'):
      self.pin_customizations(custs, ctx)
      self.gen_canonical_configs(custs)
      return self.update_context(custs, ctx)

  def update_context(self, custs, ctx):
    """ update_context returns an updated dict with all the contexts
    updated

    Args:
      * custs: List of customizations from customization.py
      * ctx: Current context

    Returns updated context dict
    """
    for cust in custs:
      ctx.update(cust.context())
    return ctx

  def pin_customizations(self, customizations, ctx):
    """ pin_customizations pins all the sources in the customizations

    Args:
      * customizations: List of Customizations object from customizations.py
      * ctx: dict containing the context for the customization
    """
    for cust in customizations:
      with self.m.step.nest('Pin resources from {}'.format(cust.name())):
        cust.pin_sources(ctx)

  def gen_canonical_configs(self, customizations):
    """ gen_canonical_configs strips all the names in the config and returns
    individual configs containing one customization per image.

    Example:
      Given an Image

        Image{
          arch: x86,
          name: "windows10_x86_GCE",
          customizations: [
            Customization{
              OfflineWinPECustomization{
                name: "winpe_networking"
                image_dest: GCSSrc{
                  bucket: "chrome-win-wim"
                  source: "rel/win10_networking.wim"
                }
                ...
              }
            },
            Customization{
              OfflineWinPECustomization{
                name: "winpe_diskpart"
                image_src: Src{
                  gcs_src: GCSSrc{
                    bucket: "chrome-win-wim"
                    source: "rel/win10_networking.wim"
                  }
                }
                ...
              }
            }
          ]
        }

      Writes two configs: windows10_x86_GCE-winpe_networking.cfg with

        Image{
          arch: x86,
          name: "",
          customizations: [
            Customization{
              OfflineWinPECustomization{
                name: ""
                image_dest: GCSSrc{
                  bucket: "chrome-win-wim"
                  source: "rel/win10_networking.wim"
                }
                ...
              }
           }
          ]
        }

      and windows10_x86_GCE-winpe_diskpart.cfg with

        Image{
          arch: x86,
          name: "",
          customizations: [
            Customization{
              OfflineWinPECustomization{
                name: ""
                image_src: Src{
                  gcs_src: GCSSrc{
                    bucket: "chrome-win-wim"
                    source: "rel/win10_networking.wim"
                  }
                }
                ...
              }
            }
          ]
        }

      to disk, calculates the hash for each config and sets the key for each
      of them. The strings representing name of the image, customization,...
      etc,. are set to empty before calculating the hash to maintain the
      uniqueness of the hash.

    Args:
      * customizations: List of Customizations object from customizations.py
    """
    for cust in customizations:
      # create a new image object, with same arch and containing only one
      # customization
      canon_image = wib.Image(
          arch=cust.image().arch, customizations=[cust.get_canonical_cfg()])
      name = cust.name()
      # write the config to disk
      cfg_file = self._configs_dir.join('{}-{}.cfg'.format(
          cust.image().name, name))
      self.m.file.write_proto(
          'Write config {}'.format(cfg_file),
          cfg_file,
          canon_image,
          codec='BINARY')
      # estimate the unique hash for the config (identifier for the image built
      # by this config)
      key = self.m.file.file_hash(cfg_file)
      cust.set_key(key)
      # save the config to disk as <key>.cfg
      key_file = self._configs_dir.join('{}.cfg'.format(key))
      self.m.file.copy('Copy {} to {}'.format(cfg_file, key_file), cfg_file,
                       key_file)

    return customizations

  def gen_canonical_config(self, image, custs):
    canon_image = wib.Image(arch=image.arch,
                            customizations=[cust.get_canonical_cfg() for cust in custs],
                            output=image.output)
    cfg_file = self._configs_dir.join('canon-{}.cfg'.format(image.name))
    self.m.file.write_proto('Write Config {}'.format(image.name),
                            cfg_file,
                            canon_image,
                            codec='BINARY')
    key = self.m.file.file_hash(cfg_file)
    self.key = key
    return canon_image

  def gen_canonical_output_config(self, image):
    canon_image = wib.Image(arch=image.arch,
                            output=image.output)
    cfg_file = self._configs_dir.join('canon-{}.cfg'.format(image.name))
    self.m.file.write_proto('Write Config {}'.format(image.name),
                            cfg_file,
                            canon_image,
                            codec='BINARY')
    key = self.m.file.file_hash(cfg_file)
    self.key = key
    return canon_image

  def get_output(self):
    """ return the output of executing this config. Doesn't guarantee that the
    output exists"""
    if self.key:
      output = src_pb.GCSSrc(
          bucket='chrome-gce-images',
          source='WIB/{}.iso'.format(self.key))
      return dest_pb.Dest(
          gcs_src=output,
          tags={'orig': self._sources.get_url(src_pb.Src(gcs_src=output))},
      )
    return None  # pragma: no cover

  def filter_executable_customizations(self, customizations):
    """ filter_executable_customizations generates a list of customizations
    that need to be executed.

    Args:
      * customizations: List of Customizations object from customizations.py
    """
    exec_customizations = []
    for cust in customizations:
      outputs = cust.get_output()
      for output in outputs:
        if output and not self._sources.exists(output):
          # add to executable list if the output doesn't exist
          exec_customizations.append(cust)
          break
    return exec_customizations

  def download_all_packages(self, custs):
    """ download_all_packages downloads all the packages referenced by given
    custs.

    Args:
      * custs: List of Customizations object from customizations.py
    """
    for cust in custs:
      with self.m.step.nest('Download resources for {}'.format(cust.name())):
        cust.download_sources()

  def execute_customizations(self, custs):
    """ Executes the windows image builder user config.

    Args:
      * custs: List of Customizations object from customizations.py
    """
    for cust in custs:
      with self.m.step.nest('execute config {}'.format(cust.image().name)):
        cust.execute_customization()

  def get_executable_configs(self, custs):  # pragma: no cover
    """ get_executable_config takes list of customizations and returns a list
    of wib.Image proto objects that can be used to trigger other builders

    Args:
      * custs: list of customizations refs generated by process_customizations
    """
    images = []
    for cust in custs:
      image = wib.Image()
      image.CopyFrom(cust.image())
      for _ in image.customizations:
        image.customizations.pop()
      image.customizations.append(cust.customization())
      images.append(image)
    return images

  def generate_output(self, output):
    """ generate_output creates a output image using wib.Output

    Args;
      * output: wib.Output proto object representing an iso image
    """
    output = output.windows_output
    with self.m.step.nest('Generate Output {}'.format(output.name)):
      iso_dir = self._iso_dir.join(output.name)
      # Download all the required artifacts
      if output.base_image:
        # Download the base image if given
        self._sources.download(output.base_image)
      for f in output.copy_files:
        # Download all the artifacts required
        self._sources.download(output.artifact)
      if output.boot_image:
        self._sources.download(output.boot_image)
      if output.base_image:
        loop, mount_loc = self.m.qemu.mount_disk_image(self._sources.get_local_src(output.base_image), partitions=None)
        # Copy the base image to the staging dir (iso_dir)
        self.m.file.copytree('Copy base image', mount_loc[0], iso_dir)
        self.m.qemu.unmount_disk_image(loop, partitions=None)
      for cf in output.copy_files:
        src = self._sources.get_local_src(cf.artifact)
        partitions = None
        loop=''
        if cf.mount:
          image = self._sources.get_local_src(output.base_image)
          # If we are copying from an iso. There are no partitions
          partitions = None if str(image).endswith('iso') else [1]
          loop, mount_loc = self.m.qemu.mount_disk(image,
                                                   partitions=partitions)
          # Copy the file from mounted location
          src = mount_loc[0] + cf.source
        dest = iso_dir.join(cf.dest)
        if self.m.path.isdir(src):
          self.m.file.copytree('Add {}'.format(src), src, dest)
        else:
          self.m.file.copy('Add {}'.format(src), src, dest)
        if cf.mount:
          self.m.qemu.unmount_disk_image(loop, partitions=partitions)
      if output.boot_image.WhichOneof('src'):
        src = self._sources.download(output.boot_image)
        # Copy the boot_image to /boot dir
        self.m.file.copy('Add {}'.format(src), src, iso_dir.join('boot'))
      output_image = self._iso_dir.join(output.name+'.iso')
      # package everything into an iso
      self.generate_iso_image(output.name, boot=None, directory=iso_dir, output=output_image)
      self.upload_output(self.get_output(), output_image)

  def generate_iso_image(self, name, boot, directory, output):
    """ generate_iso_image creates an iso image (output) from the given
    directory

    Args:
      * name: The name of the image
      * boot: The bootloader for the iso image
      * directory: The staging directory for the image
      * output: The output image to be generated
    """
    if not boot:
      # If no boot image is given, use the windows default
      boot='boot/etfsboot.com'
    # For info regarding el-torito boot image and genisoimage
    # See: https://wiki.osdev.org/El-Torito
    # See: https://wiki.osdev.org/Genisoimage
    cmd=['genisoimage', # use genisoimage to generate the iso image
         '-b{}'.format(boot), # use this as the bootloader image
         '-no-emul-boot', # dont emulate boot image as floppy
         '-boot-load-seg', '0', # load segment address for boot image
         '-boot-load-size', '8', # size of the bios image
         '-iso-level', '2', # Use level 2
         '-J', # Generate Joliet directory records
         '-l', # Allow full 31 character filenames
         '-D', # disable deep directory relocation
         '-N', # omit version numbers
         '-joliet-long', # Allow joliet filenames to be 103 unicode chars
         '-allow-limited-size', # support files larger than 2 GB
         '-relaxed-filenames', # allow filenames to include all 7-bit ASCII
         '-V', '"{}"'.format(name), # name for the iso being generated
         '-o', output, # write to this file
         directory # directory to be used for this image
         ]
    self.m.step('Generate iso image', cmd=cmd)

  def upload_output(self, dest, image_file):
    self._sources.upload_package(dest, image_file)
