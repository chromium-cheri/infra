import argparse
from datetime import datetime
import logging
import docker
import socket
import sys
import usb_device


_SUPPORTED_VENDORS = [
  '18d1',  # Nexus line of devices
]
_SUPPORTED_INTERFACES = [
  # (interface class, interface subclass, interface protocol)
  (255, 66, 1),  # It's like ADB or something.
]

_DOCKER_VOLUMES = {
    '/dev/': {'bind': '/my_dev/', 'mode': 'ro'},
    '/home/chrome-bot': {'bind': '/home/chrome-bot', 'mode': 'rw'},
    '/etc/passwd': {'bind': '/etc/passwd', 'mode': 'ro'},
    '/etc/group': {'bind': '/etc/group', 'mode': 'ro'},
    '/var/lib/luci_machine_tokend': {
        'bind': '/var/lib/luci_machine_tokend', 'mode': 'ro'},
    '/opt/infra-android': {'bind': '/opt/infra-android', 'mode': 'ro'},
}


def is_android_device(device):
  if device.vendor not in _SUPPORTED_VENDORS:
    return False
  if not any(i in _SUPPORTED_INTERFACES for i in device.interfaces):
    return False
  return True


def get_android_devices():
  devices = [
        d for d in usb_device.get_all_devices() if is_android_device(d)]
  
  # Based on sysfs port list, try to assign each device its physical port num.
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
  output = container.exec_run('lsof -t /b/swarm_slave/swarming.lck').strip()
  if 'rpc error:' in output:
    logging.error('Unable to get bot pid of %s: %s', container.name, output)
    return None
  try:
    return int(output)
  except ValueError:
    logging.exception('Unable to get bot pid of %s: %s', container.name, output)
    return None


def main():
  parser = argparse.ArgumentParser(
      description='Manage docker containers that wrap an android device.')
  parser.add_argument(
      'action', choices=['launch', 'shutdown'],
      help='launch: Ensures all devices have a running container. Will send '
           'kill signal to containers that exceed max uptime. shutdown: '
           'Shutsdown all running containers.')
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
  args = parser.parse_args()

  docker_client = docker.from_env()
  if args.action == 'launch':
    # Cleanup stopped containers.
    for container in docker_client.containers.list(filters={'status':'exited'}):
      container.remove()
    running_containers = docker_client.containers.list(
        filters={'status':'running'})

    # Send SIGTERM to bots in containers that have been running for too long.
    now = datetime.utcnow()
    for container in running_containers:
      uptime = get_container_uptime(container, now)
      if uptime is not None and uptime > args.max_uptime:
        pid = get_container_swarming_bot_pid(container)
        if pid is not None:
          # The swarming bot process will capture this signal and shut itself
          # down at the next opportunity. Once the process exits, its container
          # will exit as well.
          container.exec_run('kill -15 %d' % pid)

    # Create a container for each device that doesn't already have one.
    android_devices = get_android_devices()
    this_host = socket.gethostname()
    for device in android_devices:
      container_name = 'android_%s' % device.serial
      container_hostname = '%s--%s' % (this_host, device.serial)
      if not any(container_name == c.name for c in running_containers):
        new_container = docker_client.containers.create(
            image=args.image_name,
            hostname=container_hostname,
            volumes=_DOCKER_VOLUMES,
            name=container_name,
            detach=True,  # Don't block until it exits.
            privileged=True  # Give access to devices.
        )
        new_container.start()
    
  elif args.action == 'shutdown':
    # TODO(bpastene): Implement this.
    raise Exception(
        'Unable to shutdown containers. Consider running `docker stop ...`')

  return 0


if __name__ == '__main__':
  sys.exit(main())
