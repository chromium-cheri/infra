# Copyright (c) 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os
import socket
import sys
import time

import yaml

from infra_libs import ts_mon

if sys.platform == 'win32':  # pragma: no cover
  from infra.services.sysmon import puppet_metrics_win32


config_version = ts_mon.GaugeMetric('puppet/version/config',
    description='The version of the puppet configuration.  By default this is '
                'the time that the configuration was parsed')
puppet_exit_status = ts_mon.GaugeMetric('puppet/exit_status',
    description='Exit status of the previous puppet agent run.')
puppet_version = ts_mon.StringMetric('puppet/version/puppet',
    description='Version of puppet client installed.')
events = ts_mon.GaugeMetric('puppet/events',
    description='Number of changes the puppet client made to the system in its '
                'last run, by success or failure')
resources = ts_mon.GaugeMetric('puppet/resources',
    description='Number of resources known by the puppet client in its last '
                'run')
times = ts_mon.FloatMetric('puppet/times',
    description='Time taken to perform various parts of the last puppet run',
    units=ts_mon.MetricsDataUnits.SECONDS)
age = ts_mon.FloatMetric('puppet/age',
                         description='Time since last run',
                         units=ts_mon.MetricsDataUnits.SECONDS)


def _last_run_file():  # pragma: no cover
  if sys.platform == 'win32':
    return os.path.join(puppet_metrics_win32.common_appdata_path(),
                        'PuppetLabs\\puppet\\var\\state\\last_run_summary.yaml')
  return '/var/lib/puppet_last_run_summary.yaml'


def _exit_status_file(root=''):
  filename = 'puppet_exit_status.txt'
  if sys.platform.startswith('win'):
    for drive in ['E', 'C']:
      if not root:  # pragma: no cover
        drive = drive + ':'
      path = os.path.join(root, drive, 'chrome-infra-logs', filename)
      if os.path.exists(path):
        return path
  else:
    path = os.path.join(os.path.sep, root, 'var', 'log', 'puppet', filename)
    if os.path.exists(path):
      return path


def get_puppet_summary(time_fn=time.time):
  path = _last_run_file()

  try:
    with open(path) as fh:
      data = yaml.safe_load(fh)
  except IOError:
    # This is fine - the system probably isn't managed by puppet.
    return
  except yaml.parser.ParserError:
    # This is less fine - the file exists but is invalid.
    logging.exception('Failed to read puppet lastrunfile %s', path)
    return

  if not isinstance(data, dict):
    return

  try:
    config_version.set(data['version']['config'])
  except ts_mon.MonitoringInvalidValueTypeError:
    # https://crbug.com/581749
    logging.exception('lastrunfile contains invalid "config" value. '
                      'Please fix Puppet.')
  except KeyError:
    logging.warning('version/config not found in %s', path)

  try:
    puppet_version.set(data['version']['puppet'])
  except ts_mon.MonitoringInvalidValueTypeError:
    # https://crbug.com/581749
    logging.exception('lastrunfile contains invalid puppet version. '
                      'Please fix Puppet.')
  except KeyError:
    logging.warning('version/puppet not found in %s', path)

  try:
    for key, value in data['events'].iteritems():
      if key != 'total':
        events.set(value, {'result': key})
  except KeyError:
    logging.warning('events not found in %s', path)

  try:
    for key, value in data['resources'].iteritems():
      resources.set(value, {'action': key})
  except KeyError:
    logging.warning('resources not found in %s', path)

  try:
    for key, value in data['time'].iteritems():
      if key == 'last_run':
        age.set(time_fn() - value)
      elif key != 'total':
        times.set(value, {'step': key})
  except KeyError:
    logging.warning('time not found in %s', path)


def get_puppet_exit_status(filename=''):
  if not filename:
    filename = _exit_status_file()
    if not filename:
      logging.warning('exit status file not found: %s', filename)
      return
  with open(filename) as f:
    exit_status = f.read()
  try:
    puppet_exit_status.set(int(exit_status))
  except ValueError:
    logging.warning('error casting (%s) to int.', repr(exit_status))
