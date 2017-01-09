import argparse
from datetime import datetime
import fcntl
import docker
import logging
import logging.handlers
import os
import socket
import subprocess
import sys
import time
import usb_device


_SUPPORTED_VENDORS = [
  '18d1',  # Nexus line of devices
]
_SUPPORTED_INTERFACES = [
  # (interface class, interface subclass, interface protocol)
  (255, 66, 1),  # It's like ADB or something.
]

_DOCKER_VOLUMES = {
    '/home/chrome-bot': {'bind': '/home/chrome-bot', 'mode': 'rw'},
    '/etc/shadow': {'bind': '/etc/shadow', 'mode': 'ro'},
    '/etc/passwd': {'bind': '/etc/passwd', 'mode': 'ro'},
    '/etc/group': {'bind': '/etc/group', 'mode': 'ro'},
    '/var/lib/luci_machine_tokend': {'bind': '/var/lib/luci_machine_tokend', 'mode': 'ro'},
    '/opt/infra-android': {'bind': '/opt/infra-android', 'mode': 'ro'},
}
_DOCKER_CGROUP = '/sys/fs/cgroup/devices/docker'

_LOCK_FILE = '/tmp/android_docker.lock'


def is_android_device(device):
  if device.vendor not in _SUPPORTED_VENDORS:
    return False
  if not any(i in _SUPPORTED_INTERFACES for i in device.interfaces):
    return False
  if not device.serial:
    return False
  return True


def get_android_devices(filter_devices):
  devices = []
  for d in usb_device.get_all_devices():
    if is_android_device(d):
      if not filter_devices or d.serial in filter_devices:
        devices.append(d)
  
  if not devices:
    logging.error('Unable to find devices: %s', filter_devices or 'all')
    return devices

  # Based on usbfs port list, try to assign each device its physical port num.
  # This corresponds to the order in which they're plugged into the hub. Below
  # is an example of what the port list might look like for a batch of 7.
  # [1, 2, 1]     ==  physical port #1
  # [1, 2, 2]     ==  physical port #2
  # [1, 2, 3]     ==  physical port #3
  # [1, 2, 4, 1]  ==  physical port #4
  # [1, 2, 4, 2]  ==  physical port #5
  # [1, 2, 4, 3]  ==  physical port #6
  # [1, 2, 4, 4]  ==  physical port #7
  min_port_len = min(len(d.port_list) for d in devices)
  max_port_len = max(len(d.port_list) for d in devices)
  if min_port_len == max_port_len:
    # If all port lists are the same length, just assign each device its last
    # port. This doesn't really work when there are no devices in ports 1 - 3.
    for d in devices:
      d.physical_port = d.port_list[-1]
  elif max_port_len - min_port_len == 1:
    # If the length of any two port lists differ by only one (like the above
    # example), assign each device its last port, and add 3 to those with the
    # longer length,
    for d in devices:
      if len(d.port_list) == min_port_len:
        d.physical_port = d.port_list[-1]
      else:
        d.physical_port = d.port_list[-1] + 3
  else:
    # Just give up.
    logging.error(
        'Unknown usb setup. Falling back to using device serials as container '
        'host names.')

  return devices
  

def get_container_uptime(container, now):
  # Returns start time in format "%Y-%m-%dT%H:%M:%S.%f\d\d\dZ"
  # Chop off last 4 digits to convert from nanoseconds to micoseconds
  start_time_string = container.attrs['State']['StartedAt'][:-4]
  start_time = datetime.strptime(start_time_string, '%Y-%m-%dT%H:%M:%S.%f')
  return ((now - start_time).total_seconds())/60


def get_container_swarming_bot_pid(container):
  output = container.exec_run(
      'su chrome-bot -c "lsof -t /b/swarm_slave/swarming.lck"').strip()
  if 'rpc error:' in output:
    logging.error('Unable to get bot pid of %s: %s', container.name, output)
    return None
  try:
    return int(output)
  except ValueError:
    logging.exception('Unable to get bot pid of %s: %s', container.name, output)
    return None


def get_container_name(device):
  return 'android_%s' % device.serial


def get_container_hostname(device):
  this_host = socket.gethostname()
  if device.physical_port is not None:
    return '%s--device%d' % (this_host, device.physical_port)
  else:
    return '%s--%s' % (this_host, device.serial)


def main():
  parser = argparse.ArgumentParser(
      description='Manage docker containers that wrap an android device.')
  parser.add_argument(
      'action', choices=['launch', 'shutdown', 'add_device', 'remove_device'],
      help='launch: Ensures all devices have a running container. Will send '
           'kill signal to containers that exceed max uptime. shutdown: '
           'Shutsdown all running containers. add_device: Give a container '
           'access to its device. remove_device: Remove a contianer\'s access '
           'to its device (used for when a device just disconnects.)'
  )
  parser.add_argument(
      '--max-uptime', type=int, default=240,
      help='Max uptime of a container, in minutes.')
  parser.add_argument(
      '--skip-gracefull-shutdown', action='store_true', default=False,
      help='Skips the waiting period after sending the kill signal to the '
           'containers. Instead, it immediately tears down the container, '
           'even if it\'s running a task.')
  parser.add_argument(
      '--device', action='append', dest='devices',
      help='Serial number of device whose container is to be managed. Defaults '
           'to ALL local devices.')
  parser.add_argument(
      '--image-name', default='android_docker:latest',
      help='Name of docker image to launch from.')
  parser.add_argument(
      '--path-to-adb',
      default=os.path.join(os.path.dirname(os.path.realpath(__file__)), 'adb'),
      help='Path to adb binary. Used to reboot devices on container startup.')
  parser.add_argument(
      '-v', '--verbose', action='store_true', help='Enable verbose logging.')
  args = parser.parse_args()
  
  logger = logging.getLogger()
  logger.setLevel(logging.DEBUG if args.verbose else logging.WARNING)
  log_fmt = logging.Formatter('%(asctime)s %(levelname)s %(message)s',
                              datefmt='%y%m%d %H:%M:%S.%f')

  file_handler = logging.handlers.RotatingFileHandler(
      '/tmp/android_containers.log', maxBytes=10 * 1024 * 1024, backupCount=5)
  file_handler.setFormatter(log_fmt)
  logger.addHandler(file_handler)
  stdout_handler = logging.StreamHandler(sys.stdout)
  logger.addHandler(stdout_handler)

  if not os.path.exists(args.path_to_adb):
    logging.error('adb path %s does not exist.', args.path_to_adb)
    return 1

  logging.debug('running \'%s\' for devices %s', args.action, args.devices)

  docker_client = docker.from_env()
  android_devices = get_android_devices(args.devices)
  if args.action == 'launch':
    # Cleanup stopped containers.
    for container in docker_client.containers.list(filters={'status':'exited'}):
      if container.name.startswith('android'):
        logging.debug('Found stopped container %s. Removing it.', container.name)
        container.remove()
      else:
        logging.warning('Found unknown stopped container %s. Not removing it.',
                        container.name)

    running_containers = docker_client.containers.list(
        filters={'status':'running'})

    # Send SIGTERM to bots in containers that have been running for too long.
    now = datetime.utcnow()
    for container in running_containers:
      uptime = get_container_uptime(container, now)
      logging.debug('Container %s has uptime of %d minutes.',
                    container.name, uptime)
      if uptime is not None and uptime > args.max_uptime:
        pid = get_container_swarming_bot_pid(container)
        if pid is not None:
          # The swarming bot process will capture this signal and shut itself
          # down at the next opportunity. Once the process exits, its container
          # will exit as well.
          container.exec_run('kill -15 %d' % pid)
          logging.info(
              'Sent SIGTERM to swarming bot of %s due to an uptime of %dm.',
              container.name, uptime)

    # Create a container for each device that doesn't already have one.
    needs_reboot = []
    for device in android_devices:
      container_name = get_container_name(device)
      container_hostname = get_container_hostname(device)
      if not any(container_name == c.name for c in running_containers):
        new_container = docker_client.containers.create(
            image=args.image_name,
            hostname=container_hostname,
            volumes=_DOCKER_VOLUMES,
            name=container_name,
            detach=True,  # Don't block until it exits.
        )
        new_container.start()
        needs_reboot.append(device)
        logging.debug('Launched new container (%s) for device %s.',
                     new_container.name, device)

    # Reboot all devices to trigger the udev events below.
    if needs_reboot:
      subprocess.check_call([args.path_to_adb, 'start-server'])
      for device in needs_reboot:
        serial = device.serial
        if not serial:
          logging.warning('Unable to fetch serial for device %s', device)
        try:
          subprocess.check_call(
              [args.path_to_adb, '-s', serial, 'reboot'])
          logging.debug('Rebooting device %s.', device)
        except subprocess.CalledProcessError:
          logging.exception('Unable to reboot device %s', device.serial)
      subprocess.check_call([args.path_to_adb, 'kill-server'])
    
  elif args.action == 'shutdown':
    # TODO(bpastene): Implement this.
    raise Exception(
        'Unable to shutdown containers. Consider running `docker stop ...`')
  elif args.action == 'add_device':
    for device in android_devices:
      try:
        container = docker_client.containers.get(get_container_name(device))
      except docker.errors.NotFound:
        logging.exception('No running container for device %s.', device)
        continue

      # Create the device file in the container.
      # TODO(bpastene): In-line all this if overhead is too high.
      container.exec_run('rm -rf /dev/bus')

      time.sleep(1.0)
      container.pause()

      # Give the container permission to access the device.
      container_id = container.attrs['Id']
      path_to_cgroup = os.path.join(
          _DOCKER_CGROUP, container_id, 'devices.allow')
      if not os.path.exists(path_to_cgroup):
        logging.error(
            'cgroup file %s does not exist for device %s.',
            device, path_to_cgroup)
        continue
      try:
        cgroup_fd = os.open(path_to_cgroup, os.O_WRONLY)
      except OSError:
        logging.exception(
            'Unable to open cgroup file %s for device %s.',
            path_to_cgroup, device)
        continue
      try:
        os.write(cgroup_fd, 'c %d:%d rwm' % (device.major, device.minor))
      except OSError:
        logging.exception(
            'Unable to write device %s to cgroup whitelist %s.',
            device, path_to_cgroup)
      finally:
        os.close(cgroup_fd)
      
      time.sleep(1.0)

      container.unpause()
      container.exec_run('/bin/bash -c "mkdir -p /dev/bus/usb/%03d && mknod %s c %d %d && chgrp chrome-bot %s && chmod 664 %s"' % (
          device.bus, device.dev_file_path, device.major, device.minor, device.dev_file_path, device.dev_file_path))
      #container.exec_run('mknod %s c %d %d' % (
      #    device.dev_file_path, device.major, device.minor))
      #container.exec_run('chgrp chrome-bot %s' % device.dev_file_path)
      #container.exec_run('chmod 664 %s' % device.dev_file_path)

      logging.debug('Successfully gave container %s access to device %s. (major,minor): (%d,%d) at %s.',
                    container.name, device, device.major, device.minor, device.dev_file_path)
  elif args.action == 'remove_device':
    pass

  logging.debug('fin')
  return 0


def main_wrapper():
  if sys.platform != 'linux2':
    print 'Only supported on linux.'
    return 1

  try:
    # Use a file lock to prevent simultaneous udev events from hammering the
    # docker engine/usb devices.
    #lock_fd = os.open(_LOCK_FILE, os.O_CREAT)
    #fcntl.flock(lock_fd, fcntl.LOCK_EX)
    return main()
  except Exception:
    logging.exception('wtfffff')
    raise
  finally:
    #fcntl.flock(lock_fd, fcntl.LOCK_UN)
    #os.close(lock_fd)
    pass


if __name__ == '__main__':
  sys.exit(main_wrapper())
