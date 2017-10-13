# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import contextlib
from datetime import datetime
import fcntl
import json
import logging
import logging.handlers
import os
import socket
import subprocess
import sys
import time
import threading

from infra.libs.service_utils import daemon
from infra.services.swarm_docker import containers


_REGISTRY_URL = 'gcr.io'

# Location of file that will prevent this script from spawning new containers.
# Useful when draining a host in order to debug failures. _BOT_SHUTDOWN_FILE
# drains the entire bot while _CONTAINER_SHUTDOWN_FILE drains only a specific
# container.
_BOT_SHUTDOWN_FILE = '/b/shutdown.stamp'
_CONTAINER_SHUTDOWN_FILE = '/b/%(container_name)s.shutdown.stamp'

# Time to wait for swarming bots to gracefully shutdown before triggering a
# host reboot. It should be at least as long as the longest expected task
# run time.
_REBOOT_GRACE_PERIOD_MIN = 240

_CONTAINER_LOCK_FILE = '/var/lock/swarm_docker.%(container_name)s.lock'

# Defined in
# https://chromium.googlesource.com/infra/infra/+/master/build/packages/swarm_docker.yaml
_CIPD_VERSION_FILE = os.path.abspath(os.path.join(
    os.path.dirname(__file__), '..', '..', '..', 'CIPD_VERSION.json'))


def get_cipd_version():
  if not os.path.exists(_CIPD_VERSION_FILE):
    logging.warning('Unable to find cipd version file %s', _CIPD_VERSION_FILE)
    return None
  try:
    with open(_CIPD_VERSION_FILE) as f:
      d = json.load(f)
    return d.get('instance_id')
  except (IOError, ValueError):
    logging.exception('Unable to read cipd version file %s', _CIPD_VERSION_FILE)
    return None


def get_host_uptime():
  """Returns host uptime in minutes."""
  with open('/proc/uptime') as f:
    uptime = float(f.readline().split()[0])
  return uptime / 60


def reboot_host():
  # Docker'ed hosts should have /sbin/reboot as password-less sudo.
  cmd = ['sudo', '-n', '/sbin/reboot']
  try:
    subprocess.check_call(cmd)
  except subprocess.CalledProcessError:
    logging.exception('Unable to reboot host.')


class FlockTimeoutError(Exception):
  pass


@contextlib.contextmanager
def flock(lock_file, retries=20, sleep_duration=3):
  logging.debug('Acquiring file lock on %s...', lock_file)
  i = 0
  while True:
    try:
      with daemon.flock(lock_file):
        logging.debug('Lock acquired on %s.', lock_file)
        try:
          yield
        finally:
          logging.debug('Releasing lock on %s.', lock_file)
      break
    except daemon.LockAlreadyLocked:
      if i == retries - 1:
        raise FlockTimeoutError()
      else:
        logging.debug('Lock on %s busy; sleeping for %d seconds.',
                      lock_file, sleep_duration)
        i += 1
        time.sleep(sleep_duration)


def launch(docker_client, container_names, args):
  draining_host = os.path.exists(_BOT_SHUTDOWN_FILE)
  draining_containers = [
      cn for cn in container_names if os.path.exists(
          _CONTAINER_SHUTDOWN_FILE % {'container_name': cn})
  ]
  if draining_host:
    logging.info(
        'In draining state due to existence of %s. No new containers will be '
        'created.', _BOT_SHUTDOWN_FILE)
  elif draining_containers:
    logging.info(
        'Draining containers %s due to existence of files: %s. They will not '
        'be granted new containers.', draining_containers,
        [_CONTAINER_SHUTDOWN_FILE % {'container_name': c}
            for c in draining_containers])

  running_containers = docker_client.get_running_containers()
  # Reboot the host if needed. Will attempt to kill all running containers
  # gracefully before triggering reboot.
  host_uptime = get_host_uptime()
  if host_uptime > args.max_host_uptime and not draining_host:
    logging.debug('Host uptime over max uptime (%d > %d)',
                  host_uptime, args.max_host_uptime)
    if len(running_containers) > 0:
      if host_uptime - args.max_host_uptime > _REBOOT_GRACE_PERIOD_MIN:
        logging.warning(
            'Host uptime exceeds grace period of %d min. Rebooting host now '
            'despite %d running containers.', _REBOOT_GRACE_PERIOD_MIN,
            len(running_containers))
        reboot_host()
      else:
        logging.debug(
            'Still %d containers running. Shutting them down first.',
            len(running_containers))
        for c in running_containers:
          c.kill_swarming_bot()
    else:
      logging.debug('No running containers. Rebooting host now.')
      reboot_host()
  else:  # Host uptime < max host uptime.
    # Fetch the image from the registry if it's not present locally.
    image_url = (_REGISTRY_URL + '/' + args.registry_project + '/' +
        args.image_name)
    if not docker_client.has_image(image_url):
      logging.debug('Local image missing. Fetching %s ...', image_url)
      docker_client.login(_REGISTRY_URL, args.credentials_file)
      docker_client.pull(image_url)
      logging.debug('Image %s fetched.', image_url)

    # Cleanup old containers that were stopped from a previous run.
    # TODO(bpastene): Maybe enable auto cleanup with the -rm option?
    docker_client.delete_stopped_containers()

    # Send SIGTERM to bots in containers that have been running for too long,
    # or all of them regardless of uptime if draining.
    current_cipd_version = get_cipd_version()
    if draining_host:
      for c in running_containers:
        c.kill_swarming_bot()
    else:
      for d in draining_containers:
        c = docker_client.get_container(d)
        if c is not None:
          c.kill_swarming_bot()
      docker_client.stop_old_containers(
          running_containers, args.max_container_uptime)

      # Also stop any outdated container.
      if current_cipd_version is not None:
        for c in running_containers:
          if c.labels.get('cipd_version') != current_cipd_version:
            logging.debug(
                'Container %s is out of date. Shutting it down.', c.name)
            c.kill_swarming_bot()

    # Make sure all requested containers are running.
    if not draining_host:
      def _create_container(container_name):
        try:
          with flock(_CONTAINER_LOCK_FILE % {'container_name': container_name}):
            c = docker_client.get_container(container_name)
            if c is None:
              labels = {}
              # Attach current cipd version to container's metadata so it can
              # be restarted if version changes.
              if current_cipd_version is not None:
                labels['cipd_version'] = current_cipd_version
              docker_client.create_container(
                  container_name, image_url, args.swarming_server, labels)
            elif c.state == 'paused':
              # Occasionally a container gets stuck in the paused state. Since
              # the logic here is thread safe, this shouldn't happen, so
              # explicitly unpause them before continuing.
              # TODO(bpastene): Find out how/why.
              logging.warning('Unpausing container %s.', c.name)
              c.unpause()
            else:
              logging.debug('Nothing to do for container %s.', c.name)
        except FlockTimeoutError:
          logging.error(
              'Timed out while waiting for lock on container %s.',
              container_name)

      threads = []
      for container_name in container_names:
        if container_name not in draining_containers:
          # Split this into threads so a blocking container doesn't block the
          # others (and also for speed!)
          t = threading.Thread(target=_create_container, args=(container_name,))
          threads.append(t)
          t.start()
      for t in threads:
        t.join()


def main():
  parser = argparse.ArgumentParser(
      description='Manage docker containers running on swarming.')
  parser.add_argument(
      '-v', '--verbose', action='store_true', help='Enable verbose logging.')
  parser.add_argument(
      '--num-containers', default=10, type=int,
      help='Number of containers to run.')
  subparsers = parser.add_subparsers()

  launch_subparser = subparsers.add_parser(
      'launch',
      help='Ensures the specified number of containers are running. Will send '
           'a kill signal to containers that exceed max uptime.'
  )
  launch_subparser.set_defaults(func=launch, name='launch')
  launch_subparser.add_argument(
      '--max-container-uptime', type=int, default=60 * 4,
      help='Max uptime of a container, in minutes.')
  launch_subparser.add_argument(
      '--max-host-uptime', type=int, default=60 * 24,
      help='Max uptime of the host, in minutes.')
  launch_subparser.add_argument(
      '--image-name', default='swarm_docker:latest',
      help='Name of docker image to launch from.')
  launch_subparser.add_argument(
      '--swarming-server', default='https://chromium-swarm.appspot.com',
      help='URL of the swarming server to connect to.')
  launch_subparser.add_argument(
      '--registry-project', default='chromium-container-registry',
      help='Name of gcloud project id for the container registry.')
  launch_subparser.add_argument(
      '--credentials-file',
      default='/creds/service_accounts/'
              'service-account-container_registry_puller.json',
      help='Path to service account json file used to access the gcloud '
           'container registry.')
  args = parser.parse_args()

  log_prefix = '%d %s' % (os.getpid(), args.name)
  logger = logging.getLogger()
  logger.setLevel(logging.DEBUG if args.verbose else logging.WARNING)
  log_fmt = logging.Formatter(
      '%(asctime)s.%(msecs)03d %(levelname)s ' + log_prefix + ' %(message)s' ,
      datefmt='%y%m%d %H:%M:%S')

  file_handler = logging.handlers.RotatingFileHandler(
      '/var/log/chrome-infra/swarm_containers.log',
      maxBytes=10 * 1024 * 1024, backupCount=5)
  file_handler.setFormatter(log_fmt)
  logger.addHandler(file_handler)
  stdout_handler = logging.StreamHandler(sys.stdout)
  logger.addHandler(stdout_handler)

  # Quiet some noisy modules.
  cmd_helper_logger = logging.getLogger('devil.utils.cmd_helper')
  cmd_helper_logger.setLevel(logging.ERROR)
  urllib3_logger = logging.getLogger('requests.packages.urllib3.connectionpool')
  urllib3_logger.setLevel(logging.WARNING)

  docker_client = containers.DockerClient()
  if not docker_client.ping():
    logging.error('Docker engine unresponsive. Quitting early.')
    return 1

  user_id = os.geteuid()
  if user_id != 0:
    logging.warning(
        'Current user (id: %d) is non-root. Subsequent cgroup '
        'modifications may fail.', user_id)

  container_names = map(str, range(args.num_containers))
  args.func(docker_client, container_names, args)

  return 0


if __name__ == '__main__':
  if sys.platform != 'linux2':
    print 'Only supported on linux.'
    sys.exit(1)
  try:
    sys.exit(main())
  except Exception as e:
    logging.exception('Exception:')
    raise e
