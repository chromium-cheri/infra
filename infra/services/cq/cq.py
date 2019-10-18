# Copyright (c) 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Chromium Browser Commit Queue daemon entry point."""

import collections
import json
import logging
import logging.handlers
import os
import signal
import socket
import sys
import time

from google.cloud import bigquery
from google.oauth2 import service_account

from infra_libs import command_line
from infra_libs import ts_mon

from infra_internal.services.cq import alerts
from infra_internal.services.cq import async_push
from infra_internal.services.cq import buildbucket_util
from infra_internal.services.cq import tryjob_cancelator
from infra_internal.services.cq import cmdparser
from infra_internal.services.cq import constants
from infra_internal.services.cq import cria_cache
from infra_internal.services.cq import errors
from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq import project_utils
from infra_internal.services.cq import service_util
from infra_internal.services.cq import sig_handler
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.pending_manager import gerrit


def _load_pending_manager(options):
  """Loads config and instantiates PendingManager.

  Args:
    options (OptionParser.Values or argparse.Namespace): command-line options
      (value returned by optparse.OptionParser.parse_args() or argparse
      equivalent). A namedtuple can also be used here for testing purposes.

  Returns:
    PendingManager

  Raises:
    NotSupportedProjectError if config for a project is not found.
    ProjectConfigLoadError: if there was an error talking to luci-config.
    InvalidProjectConfig: if there was an error parsing one of the protos.
    IOError: if config can't be loaded from cache.
  """
  config = project_utils.load_config(options)
  logging.info('Loaded config for %s rev %s', config.project, config.revision)
  logging.debug('Project config: %s', config)
  code_review = gerrit_util.Gerrit(config, options.dry_run)

  bigquery_client = None
  if not options.dry_run and options.credential_file:
    bigquery_client = bigquery.client.Client(
        project='chrome-infra-events',
        credentials=service_account.Credentials.from_service_account_file(
            options.credential_file))

  if options.dry_run or not config.cq_status_host:
    logging.info('No CQ status apbured')
    url = password = None
  else:
    logging.info('Using https://%s CQ status app', config.cq_status_host)
    url = 'https://' + config.cq_status_host
    password = _get_cq_status_password(options.work_dir)
  status_app = async_push.AsyncPush(
      url=url, password=password,
      bigquery_client=bigquery_client)

  cancelator = tryjob_cancelator.Cancelator(config, options.work_dir)

  buildbucket = buildbucket_util.Buildbucket(
      options.buildbucket_hostname, options.credential_file, cancelator)
  cria = cria_cache.CachingCrIAProxy(
      options.cia_hostname, options.credential_file)

  rpc_clients = service_util.RPCClients(
      status_app, code_review, buildbucket, cria)

  cancelator.start(rpc_clients)

  # Special verifier that is enabled for all projects automatically
  # (see http://crbug.com/625858).
  for config_group in config.config_groups:
    config_group.verifiers.cqlinter.CopyFrom(cq_pb2.Verifiers.CQLinter())

  # Finally, instantiate PendingManager.
  return gerrit.GerritPendingManager(
      config=config,
      rpc_clients=rpc_clients,
      tryjob_cancelator=cancelator)


def _load_pending_manager_with_retries(options, tries=24*60):
  last_alert = None
  while True:
    tries -= 1
    try:
      return _load_pending_manager(options)
    except project_utils.NotSupportedProjectError: # pragma: no-cover
      logging.error('project %s not found', options.project)
      if tries <= 0:
        raise
      # Send alert every 12 hours and otherwise sleep waiting for config to
      # appear. This is temporary workaround to reduce number of alerts.
      # https://crbug.com/740942 should resolve this, but it's non trivial.
      # TODO(tandrii): remove this hack.
      if last_alert is None or time.time() - last_alert > 12 * 3600:
        last_alert = time.time()
        alerts.SendWarning(
            'Project %s not found' % options.project,
            '\n'.join([
                'exception type: %r' % sys.exc_info()[0],
                'exception value: %r' % sys.exc_info()[1]]),
            fmt_exc=True)
      time.sleep(60)


def _get_cq_status_password(work_dir):
  """Get the password for a CQ status app.

  Args:
    work_dir: directory containing the password file.
  """
  # TODO(tandrii): remove this horror and re-use CQ service account instead.
  filepath = os.path.join(work_dir, '.chromium_cq_status_pwd')
  try:
    with open(filepath) as f:
      return f.readlines()[0].strip()
  except IOError:
    raise errors.ConfigurationError(
        'Put the CQ status password in %s' % filepath)


class Version(collections.namedtuple(
    '_Version', ['package_name', 'instance_id', 'message'])):
  """Version of CQ based on CIPD package."""

  def is_known(self):
    return self.package_name and self.instance_id

  def url(self):
    assert self.is_known()
    return 'https://chrome-infra-packages.appspot.com/p/%s/+/%s' % (
        self.package_name, self.instance_id)

  @classmethod
  def determine(cls, cipd_version_file=None):
    """Returns Version based on CIPD version file of a typical CQ installation.
    """
    # TODO(tandrii): report it to tsmon, too.
    if cipd_version_file is None:
      # The special CIPD_VERSION.json is located right above what is during
      # development this git repository, ie:
      # [ROOT]/CIPD_VERSION.json
      # [ROOT]/infra_internal/
      # [ROOT]/infra_internal/infra_internal/
      # [ROOT]/infra_internal/infra_internal/services/
      # [ROOT]/infra_internal/infra_internal/services/cq/
      # [ROOT]/infra_internal/infra_internal/services/cq/cq.py = this file.
      cipd_version_file = os.path.normpath(os.path.join(
          os.path.dirname(__file__), '../../../../CIPD_VERSION.json'))
    if not os.path.exists(cipd_version_file):
      return cls(
          package_name=None, instance_id=None,
          message='atypical CQ deployment, %r doesn\'t exist' %
              cipd_version_file)

    # File is expected to have this contents:
    # {
    #   "package_name": "infra_internal/cq/linux-amd64",
    #   "instance_id": "jBHll0WDcMBhExao-4ExbIijU0VgtnKXuK_825aq308C"
    # }
    try:
      with open(cipd_version_file) as f:
        data = json.load(f)
      return cls(data['package_name'], data['instance_id'], '')
    except:  # pylint: disable=bare-except
      logging.exception('malformed %r file' % cipd_version_file)
      return cls(
          package_name=None, instance_id=None,
          message='malformed %r file' % cipd_version_file)


def _quit_handler(_signal, _frame):
  raise errors.SignalQuit()


# CQ translates all exceptions based on Exception into error codes.
# Inherit from BaseException to propagate through such translation.
class _CleanShutdownForTests(BaseException):
  """Exception that tests can use to trigger a shutdown."""
  pass


def one_cq_iteration(pm, next_loop_start_time):
  _ = pm.look_for_new_attempts()
  pm.verify_attempts_incrementally()
  pm.scan_results()
  now = time.time()
  next_loop_start_time = max(now, next_loop_start_time)
  while True:
    # Abort if any signals are set
    if sig_handler.get_triggered_signals():
      raise errors.SignalInterrupt(
          signal_set=sig_handler.get_triggered_signals())
    delay = next_loop_start_time - now
    if delay <= 0:
      break
    if sys.stdout.isatty():
      sys.stdout.write('Sleeping for %1.1f seconds          \r' % delay)
      sys.stdout.flush()
    time.sleep(min(delay, 0.1))
    now = time.time()
  if sys.stdout.isatty():
    sys.stdout.write('Running (please do not interrupt)   \r')
    sys.stdout.flush()


def main(main_args):
  # Set a default timeout for sockets. This is critical when talking to remote
  # services like AppEngine and Gerrit.
  socket.setdefaulttimeout(constants.DEFAULT_SOCKET_TIMEOUT.total_seconds())
  parser = cmdparser.make()
  args = cmdparser.process(parser, main_args)

  command_line.set_command_line('CQ: %s (%s)' % (
      args.project, ' '.join(sys.argv)))
  logging.info('CQ starting')
  version = Version.determine()
  if version.is_known():
    logging.info('CIPD %s %s', version, version.url())
  else:
    logging.warn('CIPD version not known: %s', version.message)

  if not args.dry_run:
    logging.warn('The Commit Queue is going to commit stuff.')

  try:
    pm = _load_pending_manager_with_retries(args)
    try:
      now = time.time()
      loop_start_time = now
      next_loop_start_time = now + args.poll_interval
      cq_loop_distribution_metric = ts_mon.CumulativeDistributionMetric(
          'commit_queue/loop/durations',
          'CQ loop cycle times, in seconds',
          None,
          bucketer=ts_mon.GeometricBucketer(10**0.04))
      while True:
        logging.debug('CQ loop starting')
        if args.suicide_on_config_change:
          # TODO(tandrii): add minimal CQ run time before this check is made.
          if project_utils.should_commit_suicide_due_to_changed_config(
                args, pm.config_revision):
            logging.info('Terminating because config has changed')
            break
        one_cq_iteration(pm, next_loop_start_time)
        now = time.time()
        logging.info('CQ loop was running for %.1f seconds' % (
            now - loop_start_time))
        cq_loop_distribution_metric.add(now - loop_start_time)
        loop_start_time = now
        next_loop_start_time = now + args.poll_interval
    except (errors.SignalInterrupt, errors.SignalQuit, KeyboardInterrupt) as e:
      logging.debug('CQ loop terminating due to %s', type(e))
      raise
    except:  # Catch all fatal exit conditions.
      logging.exception('CQ loop terminating')
      raise
    finally:
      # This blocks until all async event senders send events. This is OK,
      # because CQ is deployed under service manager, which will kill
      # CQ process forcefully if it stays alive for too long after receiving the
      # first polite interrupt signal.
      # The amount of waiting is called `stop_time` in service manager
      # https://chromium.googlesource.com/infra/infra/+/master/infra/services/service_manager/README.md
      # under which CQ runs, and it is configured in puppet
      # http://shortn/_3n4UQ8LqH0.
      pm.close()
  except _CleanShutdownForTests:
    pass
  except errors.SignalQuit:
    logging.info('Bye bye (SignalQuit)')
    # 23 is an arbitrary value to signal that CQ was asked to stop.
    return 23
  except errors.SignalInterrupt:
    logging.info('Bye bye (SignalInterrupt)')
    # 23 is an arbitrary value to signal that CQ was asked to stop.
    return 23
  except KeyboardInterrupt:
    logging.info('Bye bye (KeyboardInterrupt)')
    # 23 is an arbitrary value to signal that CQ was asked to stop.
    return 23
  except errors.ConfigurationError as e:
    parser.error(str(e))
    return 1
  except:
    alerts.SendAlert(
        'uncaught exception',
        '\n'.join([
            'exception type: %r' % sys.exc_info()[0],
            'exception value: %r' % sys.exc_info()[1]]),
        fmt_exc=True)
    logging.debug('CQ crashing, alert sent.')
    raise

  return 0


def run(main_args):
  # TODO(tandrii): integrate 'version' mode into CQ's help.
  if ['version'] == main_args:
    logging.basicConfig(level=logging.ERROR)
    v = Version.determine()
    if v.is_known():
      print('package_name: %s' % v.package_name)
      print('intance_id:   %s' % v.instance_id)
      print('more info %s' % v.url())
      return 0
    else:
      print(v.message)
      return 1

  try:
    sig_handler.install_handlers(
        signal.SIGTERM,
        signal.SIGINT,
        signal.SIGHUP
    )
    signal.signal(signal.SIGQUIT, _quit_handler)
    code = main(main_args)
  except Exception:
    logging.exception('main() has crashed outside of critical loop.')
    raise
  logging.info('CQ exiting with code %s' % str(code))
  ts_mon.close()
  return code
