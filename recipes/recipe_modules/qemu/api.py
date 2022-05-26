# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import recipe_api
from recipe_engine.recipe_api import Property

#TODO(anushruth): Move the emulator to a proper cipd location
QEMU_PKG = 'experimental/anushruth_at_google_com/emulators/qemu/linux-amd64'

# disk formats available on our linux bots
DISK_FORMATS = [
    'btrfs', 'exfat', 'ext3', 'fat', 'msdos', 'vfat', 'bfs', 'cramfs', 'ext2',
    'ext4', 'minix', 'ntfs'
]


class QEMUAPI(recipe_api.RecipeApi):
  """ API to manage qemu VMs """

  def __init__(self, *args, **kwargs):
    super(QEMUAPI, self).__init__(*args, **kwargs)
    self._install_dir = ''
    self._workdir = ''
    self._path = ''
    self._disks = ''

  def init(self, version):
    """ Initialize the module, ensure that qemu exists on the system
        Args:
          version: the cipd version tag for qemu

        Note:
          - QEMU is installed in cache/qemu
          - Virtual disks are stored in cleanup/qemu/disks

    """
    # create a directory to store qemu tools
    self._install_dir = self.m.path['cache'].join('qemu')
    # path to qemu tools
    self._path = self._install_dir.join('bin')
    # directory to store qemu workdata
    self._workdir = self.m.path['cleanup'].join('qemu', 'workdir')
    self._disks = self._workdir.join('disks')
    self.m.file.ensure_directory(
        name='Ensure {}'.format(self._disks), dest=self._disks)

    # download the binaries to the install directory
    e = self.m.cipd.EnsureFile()
    e.add_package(QEMU_PKG, version)
    self.m.cipd.ensure(self._install_dir, e, name="Download qemu")

  def create_disk(self, disk_name, disk_format='fat', size=0, include=None):
    """ create_disk creates a virtual disk with the given name, format and size.
        Optionally it is possible to specify a list of paths to copy to the
        disk. If the size is deemed to be too small to copy the files it might
        be increased to fit all the files.
        Args:
          name: name of the disk image file
          disk_format: one of [btrfs, exfat, ext3, fat, msdos, vfat, bfs,
                       cramfs, ext2, ext4, minix, ntfs]
          size: size of the disk in bytes (bigger size used if required)
          include: list of files and directories to copy to image
    """
    # check if the given format is supported
    if disk_format not in DISK_FORMATS:
      raise self.m.step.StepFailure(
          'Disk format {} not supported'.format(disk_format))
    with self.m.step.nest(name='Create disk {}'.format(disk_name)):
      if include:
        with self.m.step.nest(name='Estimate size required'):
          total_size = 0
          # estimate the size required to include all the files
          for f in include:
            # mock output for testing
            test_res = '13245243 {}'.format(f)
            # use du to estimate the size on disk
            res = self.m.step(
                name='SizeOf({})'.format(f),
                cmd=['du', '-B', '1', '-d', '0', f],
                stdout=self.m.raw_io.output(),
                step_test_data=lambda: self.m.raw_io.test_api.stream_output(
                    test_res))
            total_size += int(res.stdout.split()[0])
          # bump up the size by 5% to ensure that all files can be copied
          total_size += (total_size // 20)
          if total_size > size:
            # if the given size is not enough, use the estimated size
            size = total_size
      self.create_empty_disk(disk_name, disk_format, size)
      if include:
        with self.m.step.nest(name='Copy files to disk'):
          loop_file, mount_loc = self.mount_disk_image(disk_name)
          for f in include:
            if self.m.path.isdir(f):
              self.m.file.copytree(
                  name='Copy {}'.format(f),
                  source=f,
                  dest='{}/{}'.format(mount_loc, self.m.path.basename(f)))
            if self.m.path.isfile(f):
              self.m.file.copy(
                  name='Copy {}'.format(f), source=f, dest=mount_loc)
          self.unmount_disk_image(loop_file)

  def create_empty_disk(self, disk_name, disk_format, size):
    """ create_empty_disk creates an empty disk image and formats it
        Args:
          disk_name: name of the disk image file
          disk_format: one of [btrfs, exfat, ext3, fat, msdos, vfat, bfs,
                       cramfs, ext2, ext4, minix, ntfs]
          size: size of the disk image in bytes
    """
    # check if the given format is supported
    if disk_format not in DISK_FORMATS:
      raise self.m.step.StepFailure(
          'Disk format {} not supported'.format(disk_format))
    with self.m.context(env_prefixes={'PATH': [self._path]}):
      # First create a blank image for given size
      self.m.step(
          name='Create blank image {} {}'.format(disk_name, self._disks),
          cmd=['qemu-img', 'create',
               self._disks.join(disk_name),
               str(size)])
      self.m.step(
          name='Format image',
          cmd=['mkfs.{}'.format(disk_format),
               self._disks.join(disk_name)])

  def mount_disk_image(self, disk_name):
    """ mount_disk_image mounts the given image and returns the mount location
        and loop file used for mounting
        Args:
          disk_name: name of the disk image file
        Returns: loop file used for the disk and mount location
    """
    res = self.m.step(
        name='Setup loop',
        cmd=['udisksctl', 'loop-setup', '-f',
             self._disks.join(disk_name)],
        stdout=self.m.raw_io.output(),
        step_test_data=lambda: self.m.raw_io.test_api.stream_output(
            'Mapped file {} to /dev/loop6'.format(self._disks.join(disk_name))))
    loop_file = res.stdout.split()[-1].decode('UTF-8').strip('.')
    res = self.m.step(
        name='Mount loop',
        cmd=['udisksctl', 'mount', '-b', loop_file],
        stdout=self.m.raw_io.output(),
        step_test_data=lambda: self.m.raw_io.test_api.stream_output(
            'Mounted /dev/loop6 at /media/chrome-bot/test'))
    mount_loc = res.stdout.split()[-1].decode('UTF-8').strip('.')
    return loop_file, mount_loc

  def unmount_disk_image(self, loop_file):
    """ unmount_disk_image unmounts the disk mounted using the given loop_file
        Args:
          loop_file: Loop device used to mount the image
    """
    # unmount the loop device
    self.m.step(
        name='Unmount loop', cmd=['udisksctl', 'unmount', '-b', loop_file])
    # delete the loop device
    self.m.step(
        name='Unmount image', cmd=['udisksctl', 'loop-delete', '-b', loop_file])

  def start_vm(self, name, arch, memory, disks):
    """ start_vm starts a qemu vm with given disks attached

        QEMU is started with qemu_monitor running a qmp service in a unix
        domain socket at [QEMU_WORKDIR]/<name>-mon. This will allow us to
        monitor and control the VM. VM is started as a daemon.

        Args:
          name: name of the new VM
          arch: architecture to run the VM on
          memory: RAM size on the VM
          disks: list of disks to attach to the VM (except boot)
    """
    QMP_SOCK_FILE = '{}-mon'.format(name)
    QMP_SOCKET = 'unix:{},server,nowait'.format(
        self._workdir.join(QMP_SOCK_FILE))
    cmd = [
        'qemu-system-{}'.format(arch), '-qmp', QMP_SOCKET, '-daemonize', '-m',
        memory
    ]
    for i, d in enumerate(disks):
      cmd.append('-drive')
      cmd.append('file={},format=raw,if=ide,media=disk,index={}'.format(
          self._disks.join(d), i))
    with self.m.context(env_prefixes={'PATH': [self._path]}):
      self.m.step(name='Start vm {}'.format(name), cmd=cmd)

  def powerdown_vm(self, name):
    """ powerdown_vm sends a shutdown signal to the given VM. Similar to power
        button on a physical device
        Args:
          name: name of the vm to shutdown
    """
    QMP_SOCK_FILE = '{}-mon'.format(name)
    try:
      res = self.m.step(
          name='Powerdown {}'.format(name),
          cmd=[
              'python3',
              self.resource('qmp.py'), '-c', 'system_powerdown', '-s',
              self._workdir.join(QMP_SOCK_FILE)
          ],
          stdout=self.m.json.output())
      return res.stdout
    except Exception as e:
      #Failed to power down. Is it already powered down?
      return {'return': {'Error': '{}'.format(e)}}

  def quit_vm(self, name):
    """ quit_vm sends a quit signal to the qemu process. Use this if you VM
        doesn't respond to powerdown signal.
        Args:
          name: name of the vm to quit
    """
    QMP_SOCK_FILE = '{}-mon'.format(name)
    try:
      res = self.m.step(
          name='Quit {}'.format(name),
          cmd=[
              'python3',
              self.resource('qmp.py'), '-c', 'quit', '-s',
              self._workdir.join(QMP_SOCK_FILE)
          ],
          stdout=self.m.json.output())
      return res
    except Exception as e:
      #Failed to power down. Is it already powered down?
      return {'return': {'Error': '{}'.format(e)}}

  def vm_status(self, name):
    """ vm_status returns a dict describing the status of the vm. The return
        value is the QMP response to `query-status`
        Args:
          name: name of the vm
    """
    QMP_SOCK_FILE = '{}-mon'.format(name)
    try:
      res = self.m.step(
          name='Status {}'.format(name),
          cmd=[
              'python3',
              self.resource('qmp.py'), '-c', 'query-status', '-s',
              self._workdir.join(QMP_SOCK_FILE)
          ],
          stdout=self.m.json.output())
      return res.stdout
    except Exception as e:
      #Failed to power down. Is it already powered down?
      return {'return': {'Error': '{}'.format(e)}}
