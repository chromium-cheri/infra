# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Utilities for loading project based on commit-queue.cfg configs exposed by
LUCI config service."""

import base64
import collections
import cPickle
import functools
import hashlib
import logging
import os
import random
import re
import shutil
import tempfile
import time

from google.protobuf import text_format

import googleapiclient.errors

from infra_libs import ts_mon

from infra_internal.services.cq import alerts
from infra_internal.services.cq import service_util
from infra_internal.services.cq.pb import cq_pb2


_config_cache_age = ts_mon.CumulativeDistributionMetric(
    'commit_queue/config_cache/age',
    'Distribution of the ages of config cache measured at the beginning of '
    'each CQ loop.',
    [ts_mon.StringField('status')],
    bucketer=ts_mon.GeometricBucketer(growth_factor=10**0.04),
    units=ts_mon.MetricsDataUnits.SECONDS)


class Error(Exception):
  pass


class ProjectConfigLoadError(Error):
  pass


class InvalidProjectConfig(Error):
  pass


class NotSupportedProjectError(Error):
  def __init__(self, project):
    super(NotSupportedProjectError, self).__init__()
    self.project = project

  def __str__(self):
    return ('Project %s is not supported (forgot to add recently removed CQ to '
            'list of removed CQs in puppet `default.yaml`?)' % self.project)


class ProjectConfig(object):
  """Encapsulates cq.cfg with utility functions.

  During ref-scoped to project-scoped cq.cfg migration, accepts ref-scoped proto
  and converts it to project-scoped proto.
  Only project-scoped config is exposed since the rest of CQ guts speaks only
  project-scoped proto now.

  Args:
    project_proto_config (cq_pb2.Config): config as proto
    project (string): which project (in namespace of LUCI Config, not Gerrit)
      this config is for.
    revision (string): which revision this config was fetched from.
  """
  def __init__(self, project_proto_config, project, revision):
    assert project_proto_config or ref_proto_config
    assert isinstance(project_proto_config, cq_pb2.Config)
    assert project
    assert revision, revision
    self._project_proto = project_proto_config
    self._project = project
    self._revision = revision

    # Speed up get_config_group lookups by computing a map
    # (gerrit url, gerrit_project) => [(compiled ref regexp, config_group), ...]
    self._config_group_map = collections.defaultdict(list)
    for config_group in self._project_proto.config_groups:
      for gerrit_group in config_group.gerrit:
        for gerrit_repo in gerrit_group.projects:
          # Combine all regexp into one.
          regexp = '^%s$' % ('|'.join(
              '(%s)' % r for r in gerrit_repo.ref_regexp))
          if not gerrit_repo.ref_regexp:
            regexp = '^refs/heads/master$'  # default.
          self._config_group_map[(gerrit_group.url, gerrit_repo.name)].append(
              (re.compile(regexp), config_group))
    assert self._config_group_map, 'at least one config_group is required'

  @property
  def revision(self):
    return self._revision

  @property
  def project(self):
    """Project as registered LUCI config from which CQ config was loaded.

    Not to be confused with Gerrit Project.
    """
    return self._project

  # Expose top-level proto config options.
  @property
  def config_groups(self):
    return self._project_proto.config_groups

  @property
  def cq_status_host(self):
    return self._project_proto.cq_status_host

  @property
  def draining_start_time(self):
    return self._project_proto.draining_start_time

  @property
  def submit_options(self):
    return self._project_proto.submit_options

  def get_config_group(self, gerrit_url, gerrit_project, target_ref):
    """Returns cq_pb2.ConfigGroup matching given arguments or None if not found.
    """
    matching = []
    for cre, group in self._config_group_map[(gerrit_url, gerrit_project)]:
      if cre.match(target_ref):
        matching.append(group)
    if not matching:
      return None
    if len(matching) == 1:
      return matching[0]
    without_fallback = [m for m in matching if m.fallback != cq_pb2.YES]
    if len(without_fallback) == 1:
      return without_fallback[0]

    # Even though config loaded into ProjectConfig must have been validated by
    # CQ GAE app, it doesn't ensure that ref_regexp over different config_groups
    # don't happen to match the same ref.
    alerts.SendWarning(
        subject='Overlapping config_groups',
        # used to void too frequent emails by deduping them.
        alert_key='invalid config %s' % target_ref,
        message=(
          'CQ project %s found overlapping config_groups:\n'
          '%s\non (%s, %s, %s)') % (
            self.project,
            ''.join(str(cg) for cg in matching),
            gerrit_url, gerrit_project, target_ref))
    # Refuse temptation to guess.
    return None

  def __str__(self):
    return str(self._project_proto)


def _config_cacher(cache_dir, recent_seconds=1.0, stale_warning_seconds=1.0):
  """Decorator for caching LUCI config data on disk.

  The behavior of decorated function is:
  1. Return cached value if it's recent.
  2. Call decorated function. If no error, update cache and return result.
  3. Safe fallback: return cached value, whatever the age, but warn or alert,
     as this should be exceptional.
  """
  if not os.path.isdir(cache_dir):
    try:
      os.makedirs(cache_dir)
    except OSError as e:
      alerts.SendWarning(
          'Failed to create config cache dir, but continuing anyway.',
          'Directory %s doesn\'t exist and couldn\'t be created: %s' % (
              cache_dir, str(e)
          ),
          alert_key='failed to create config cache dir',  # for de-dup.
      )

  def get_filename(args, kwargs):
    digest = hashlib.sha1(cPickle.dumps((args, kwargs, 'v3'))).hexdigest()
    return os.path.join(cache_dir, digest)

  def cache_result(result, args, kwargs):
    fname = get_filename(args, kwargs)
    # There could be several concurrent processes writing cache at the same
    # time. So, use a unique tempdir to write to first.
    temp_dir = tempfile.mkdtemp(prefix=os.path.basename(fname), dir=cache_dir)
    try:
      temp_fname = os.path.join(temp_dir, 'cache')
      with open(temp_fname, 'wb') as f:
        cPickle.dump((time.time(), result), f)
      os.rename(temp_fname, fname)
    finally:
      shutil.rmtree(temp_dir)

  def load_from_cache(args, kwargs):
    fname = get_filename(args, kwargs)
    with open(fname, 'rb') as f:
      updated, result = cPickle.load(f)
    return time.time() - updated, result

  def decorator(func):
    @functools.wraps(func)
    def wrapper(*args, **kwargs):
      # Step 1: return cached value if recent enough.
      try:
        cache_age, result = load_from_cache(args, kwargs)
        if cache_age < recent_seconds:
          logging.info('loaded %.0fs old config, bypassing luci-config',
                       cache_age)
          _config_cache_age.add(cache_age, {'status': 'cached'})
          return result
      except (TypeError, ValueError, OSError, IOError), e:
        pass

      # Step 2: call function to get new value. and cache on success.
      try:
        result = func(*args, **kwargs)
        try:
          cache_result(result, args, kwargs)
        except (TypeError, ValueError, OSError, IOError) as e:
          alerts.SendWarning(
              'Failed to cache luci-config result, but continuing anyway.',
              str(e),
              alert_key='failed to cache luci-config result')
        _config_cache_age.add(0.0, {'status': 'refreshed'})
        return result
      except Exception as original_error:
        pass  # avoid indentation hell.

      # Step 3: failsafe to loading config from cache.
      try:
        cache_age, result = load_from_cache(args, kwargs)
        if cache_age < stale_warning_seconds:
          logging.warn(
              'Failed to retrieve CQ config from luci-config, but '
              'loaded cache (cache age: %.0f seconds, luci-config error %s)',
              cache_age, original_error)
        else:
          alerts.SendWarning(
              ('Failed to retrieve CQ config from luci-config, but loaded '
               'from old cache.'),
              ('Failed to retrieve luci-config CQ config:\n%s\n'
               'Loaded %.0f seconds old cached values instead.' % (
                   original_error, cache_age)),
              alert_key='failed to retrieve CQ config, stale cache')
        _config_cache_age.add(cache_age, {'status': 'stale'})
        return result
      except (TypeError, ValueError, OSError, IOError) as e:
        alerts.SendAlert(
            'Failed to retrieve CQ config from luci-config. Cache failed too.',
            'Failed to retrieve luci-config CQ config:\n%s\n'
            'Failed to retrieve latest value from cache:\n%s\n' % (
                 original_error, e),
            alert_key='failed to retrieve CQ config, failed to load cache')
        raise original_error
    return wrapper
  return decorator


DEFAULT_MAX_CACHE_AGE_SECONDS = 5 * 60


def load_config(options, max_cache_age_seconds=DEFAULT_MAX_CACHE_AGE_SECONDS):
  """Load a given project config.

  Args:
    options (OptionParser.Values or argparse.Namespace): command-line options
      (value returned by optparse.OptionParser.parse_args() or argparse
      equivalent). A namedtuple can also be used here for testing purposes.
    max_cache_age_seconds (int): local disk cache is checked first and returned
      immediately if its age is within this value. Otherwise, RPC is made to
      LUCI config service.
  Returns:
    ProjectConfig
  Raises:
    NotSupportedProjectError if config for a project is not found.
    ProjectConfigLoadError: if there was an error talking to luci-config.
    InvalidProjectConfig: if there was an error parsing one of the protos.
    IOError: if config can't be loaded from cache.
  """
  if not os.path.isabs(options.work_dir):
    raise ValueError('root directory must be an absolute path: %s' %
                     options.work_dir)

  cacher = _config_cacher(
      os.path.join(options.work_dir, '.luci-config-cache'),
      recent_seconds=max_cache_age_seconds if options.use_cached_config else 0,
      stale_warning_seconds=2*60*60)
  text_proto, revision = cacher(_fetch_raw_config)(
        options.project, options.luci_config_hostname, options.credential_file)

  proto = cq_pb2.Config()
  try:
    text_format.Merge(text_proto, proto)
  except text_format.ParseError as e:
    raise InvalidProjectConfig('failed to parse project config @ %s: %s' %
                               (revision, e))
  return ProjectConfig(
      project_proto_config=proto,
      project=options.project,
      revision=revision)


def _fetch_raw_config(project, luci_config_hostname, credential_file):
  """Fetches commit-queue.cfg protobuf from LUCI config service.

  Returns:
    tuple of:
      text_proto (string): contents of commit-queue.cfg.
      revision (string): revision of the config file.

  Raises:
    ProjectConfigLoadError: if there was an error talking to luci-config.
  """
  with service_util.lease(
      luci_config_hostname, 'config', 'v1', credential_file) as client:
    try:
      res = client.get_config(
          config_set='projects/%s' % project,
          # TODO(tandrii): support -dev configs.
          path='commit-queue.cfg',
      ).execute(num_retries=5)
      content = res['content']
      revision = res['revision']
    except googleapiclient.errors.HttpError as e:
      if e.resp.status == 404:
        raise NotSupportedProjectError(project)
      logging.exception('failed to load project %r commit-queue.cfg', project)
      raise ProjectConfigLoadError('failed to load commit-queue.cfg: %s' % e)
    except Exception as e:
      # Defense in depth, since there are a ton of different exceptions which
      # could be raised.
      logging.exception('failed to load project %r commit-queue.cfg', project)
      raise ProjectConfigLoadError('failed to load commit-queue.cfg: %s' % e)
  try:
    text_proto = base64.b64decode(content)
  except (TypeError, ValueError):
    # We tend to trust LUCI config API, but be resillient.
    raise ProjectConfigLoadError('failed to decode config content @ %s' %
                                 revision)
  return text_proto, revision


def should_commit_suicide_due_to_changed_config(options, running_revision):
  """Returns True if another revision of LUCI config is available.

  Intended use:
    recurrent calls to this function while it returns False.

  Special cases:
    False if there was a problem talking to LUCI config.
      Callers are expected to call this function repeatedly.
    True if project is no longer defined in LUCI config.
    True if LUCI config returns revision that is not valid.
      Just because this CQ release can't understand newer config doesn't mean
      that new config is wrong.
  """
  try:
    # This will query LUCI config at most every ~60s.
    config = load_config(options, max_cache_age_seconds=60)
  except (IOError, ProjectConfigLoadError):
    logging.warn('Ignoring likely transient failure to refresh LUCI config')
    return False
  except NotSupportedProjectError as e:
    logging.warn('CQ config no longer exists for project %s in LUCI config',
                 e.project)
    return True
  except InvalidProjectConfig as e:
    logging.warn('failed to process latest LUCI config (running %s): %s',
                 running_revision, e)
    return True

  if config.revision == running_revision:
    return False

  logging.warn('Available LUCI config revision for `%s` is %s != running %s',
               config.project, config.revision, running_revision)
  return True
