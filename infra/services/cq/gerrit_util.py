# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Commit-queue specific utilities for accessing Gerrit."""

import base64
import collections
import contextlib
import datetime
import enum
import functools
import itertools
import json
import logging
import multiprocessing.pool
import Queue
import re
import threading
import time
import urlparse

import attr
import pytz
import requests
import requests.adapters
import requests.packages.urllib3

from infra_libs import infra_types
from infra_libs import instrumented_requests

from infra_internal.services.cq import alerts
from infra_internal.services.cq import constants
from infra_internal.services.cq import errors
from infra_internal.services.cq import zulu
# TODO(crbug/824492): use [LUCI-]project scoped service acconts insead of
# local .gitcookies/.netrc. Project name is available as config.project.
from infra_internal.services.cq.gerrit_creds import Credentials
from infra_internal.services.cq.gerrit_creds import get_default_credentials
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.utils import attr_types
from infra_internal.services.cq.utils import cqdepend


CQ_LABEL = 'Commit-Queue'


# This cache duration must be kept below that of GerritCQAbilityVerifier which
# relies heavily on this cache.
CHANGE_INFO_CACHE_DURATION = datetime.timedelta(minutes=20)


_GERRIT_TIMESTAMP_FMT = '%Y-%m-%d %H:%M:%S'


def parse_time(value):
  """Parses a Gerrit-formatted timestamp datetime.datetime.

  From Gerrit API documentation:
    `Timestamps are given in UTC and have the format
    "yyyy-mm-dd hh:mm:ss.fffffffff" where "ffffffffff" indicates the
    nanoseconds.`
  """
  parts = value.split('.')
  dt = datetime.datetime.strptime(parts[0], _GERRIT_TIMESTAMP_FMT)
  if len(parts) > 1:
    dt += datetime.timedelta(
        microseconds=int(float('0.%s' % parts[1]) * 1000000.0))
  return dt.replace(tzinfo=pytz.UTC)


# BEWARE of https://bugs.python.org/issue7980.
# strptime internal does lazy binding which is not thread safe.
# So, ensure it's called at import time.
parse_time('2014-02-11 12:10:14.311200000')


def format_time(value):
  """Formats datetime as Gerrit timestamp. Reverse of `parse_time`."""
  # Get nanoseconds (<= 10 characters)
  ns_str = '%06d' % (value.microsecond * 1000)
  return '%s.%s' % (value.strftime(_GERRIT_TIMESTAMP_FMT), ns_str)


def gerrit_host_from_url(gerrit_url):
  """Returns Gerrit hostname from Gerrit URL."""
  p = urlparse.urlparse(gerrit_url)
  assert p.scheme == 'https' and p.netloc, p
  assert not p.path and not p.fragment and not p.port, p
  return p.netloc


class CQVote(enum.IntEnum):
  NOT_READY = 0
  DRY_RUN = 1
  FULL_RUN = 2


@attr.s(frozen=True)
class VoteInfo(object):
  """Information of a given vote.

  Based on the Gerrit ApprovalInfo JSON object, which is used not just for given
  votes, but also for votes that may potentially be given later. See docs:
  https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#approval-info
  which includes
  https://gerrit-review.googlesource.com/Documentation/rest-api-accounts.html#account-info
  """

  value = attr.ib(validator=attr.validators.instance_of(int))
  date = attr.ib(validator=attr.validators.instance_of(datetime.datetime))
  account_id = attr.ib(validator=attr.validators.instance_of(int))
  # Gerrit doesn't prevent users from ending up with no preferred email,
  # in which case this field is None.
  email = attr.ib(default=None, validator=attr.validators.instance_of(
      (basestring, type(None))))

  @classmethod
  def from_raw(cls, raw):
    """Constructs instance from JSON-decoded Gerrit response."""
    return cls(value=int(raw['value']),
               date=parse_time(raw['date']),
               account_id=int(raw['_account_id']),
               email=raw.get('email'))


@attr.s(frozen=True)
class LabelInfo(object):
  """State of a label. Only known for a current revision (aka patchset).

  Based on Gerrit LabelInfo JSON object
  https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#label-info
  """
  possible_values = attr.ib(
      default=(), validator=attr.validators.instance_of(tuple))
  votes = attr.ib(default=(), validator=attr.validators.instance_of(tuple))
  approved = attr.ib(default=False, validator=attr.validators.instance_of(bool))
  optional = attr.ib(default=False, validator=attr.validators.instance_of(bool))

  @classmethod
  def from_raw(cls, raw):
    """Constructs instance from JSON-decoded Gerrit response."""
    return cls(possible_values=tuple(sorted(map(int, raw.get('values', [])))),
               votes=tuple(VoteInfo.from_raw(x)
                           for x in raw.get('all', [])
                           # Only actually given votes, not potential ones.
                           if 'date' in x and 'value' in x),
               # If approved, raw['approved'] is a dict with approving vote.
               # CQ only cares about 'approved' presence.
               approved = 'approved' in raw,
               # Optional is not set in raw if label is required.
               optional = raw.get('optional', False))


@attr.s(frozen=True)
class ChangeMessageInfo(object):
  """Change-level comment details relevant for CQ.

  Based on ChangeMessageInfo of Gerrit API
  https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#change-message-info
  """

  date = attr.ib(validator=attr.validators.instance_of(datetime.datetime))
  message = attr.ib(validator=attr.validators.instance_of(basestring))

  @classmethod
  def from_raw(cls, raw):
    """Constructs instance from JSON-decoded Gerrit response."""
    return cls(date=parse_time(raw['date']), message=raw['message'])


class RevisionKind(enum.Enum):
  """Gerrit category of a diff between consecutive patchsets of a single CL."""
  REWORK = 'REWORK'
  TRIVIAL_REBASE = 'TRIVIAL_REBASE'
  MERGE_FIRST_PARENT_UPDATE = 'MERGE_FIRST_PARENT_UPDATE'
  NO_CODE_CHANGE = 'NO_CODE_CHANGE'
  NO_CHANGE = 'NO_CHANGE'


@attr.s(frozen=True)
class RevisionInfo(object):
  """Info about particular CL revision (aka patchset).

  Based on 'RevisionInfo' Gerrit API object.
  https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#revision-info
  """

  patchset = attr.ib(validator=attr.validators.instance_of(int))
  kind = attr.ib(validator=attr.validators.instance_of(RevisionKind))
  # Aka revision description in Gerrit jargon.
  title = attr.ib(validator=attr.validators.instance_of(basestring))
  created = attr.ib(validator=attr.validators.instance_of(datetime.datetime))
  # Git ref to download a patch from.
  patch_ref = attr.ib(validator=attr.validators.instance_of(basestring))

  @classmethod
  def from_raw(cls, raw):
    """Constructs instance from JSON-decoded Gerrit response."""
    return cls(
        patchset=int(raw['_number']),
        kind=RevisionKind(raw['kind']),
        title=raw.get('description', ''),
        created=parse_time(raw['created']),
        patch_ref=raw['ref'],
    )


@attr.s(frozen=True, repr=False)
class Requirement(object):
  """Individual requirement blocking change submission.

  Doc:
    https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#requirement
  """
  class Status(enum.Enum):
    OK = 'OK'
    NOT_READY = 'NOT_READY'
    RULE_ERROR = 'RULE_ERROR'

  status = attr.ib(validator=attr.validators.instance_of(Status))
  fallback_text = attr.ib(validator=attr.validators.instance_of(basestring))

  def ok(self):
    return self.status == self.Status.OK

  @classmethod
  def from_raw(cls, raw):
    """Constructs instance from JSON-decoded Gerrit response."""
    return cls(
        status=cls.Status(raw['status']),
        fallback_text=raw['fallback_text'])


class ChangeStatus(enum.Enum):
  """Status of a Gerrit change."""
  NEW = 'NEW'
  ABANDONED = 'ABANDONED'
  MERGED = 'MERGED'  # Final state.


@attr.s(frozen=True, repr=False)
class IdentifiedChange(object):
  """Bare minimum required to identify a change."""
  hostname = attr.ib(validator=attr.validators.instance_of(basestring))
  number = attr.ib(validator=attr.validators.instance_of(int))

  def __repr__(self):
    return '%s(%s/%d)' % (self.__class__.__name__, self.hostname, self.number)

  def get_url(self):
    """Returns URL to this change."""
    return 'https://%s/%d' % (self.hostname, self.number)


@attr.s(frozen=True, repr=False)
class PinnedChange(IdentifiedChange):
  """Change with pinned revision (aka patchset)."""
  current_revision = attr.ib(validator=attr.validators.instance_of(basestring))

  def __repr__(self):
    return '%s(%s/%s/%s)' % (
        self.__class__.__name__,
        self.hostname, self.number, self.current_revision)


@attr.s(frozen=True, repr=False)
class PartialChangeInfo(PinnedChange):
  """Partial information about a change which CQ fetches from Gerrit Index.

  Based on Gerrit ChangeInfo JSON object
  https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#change-info
  but requested with just CURRENT_REVISION option from Gerrit because this is
  cheaper and faster for CQ.
  TODO(https://crbug.com/gerrit/10749): CURRENT_REVISION won't be necessary to
  provide 'current_revision' field.
  """

  project = attr.ib(validator=attr.validators.instance_of(basestring))
  target_ref = attr.ib(validator=attr.validators.instance_of(basestring))
  status = attr.ib(validator=attr.validators.instance_of(ChangeStatus))
  updated = attr.ib(validator=attr.validators.instance_of(datetime.datetime))

  @classmethod
  def _from_raw_kwargs(cls, hostname, raw):
    """Constructs instance from JSON-decoded Gerrit response."""
    target_ref = raw['branch']
    if not target_ref.startswith('refs/'):
      target_ref = 'refs/heads/' + target_ref
    return dict(
        hostname=hostname,
        number=int(raw['_number']),
        current_revision=raw['current_revision'],
        project=raw['project'],
        target_ref=target_ref,
        status=ChangeStatus(raw['status']),
        updated=parse_time(raw['updated']),
    )

  @classmethod
  def from_raw(cls, hostname, raw):
    """Constructs instance from JSON-decoded Gerrit response."""
    return cls(**cls._from_raw_kwargs(hostname, raw))


@attr.s(frozen=True, repr=False)
class ChangeInfo(PartialChangeInfo):
  """State of a change as seen by CQ.

  Based on a subset of fields relevant to CQ from the Gerrit ChangeInfo JSON
  object
  https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#change-info
  """

  owner_account_id = attr.ib(validator=attr.validators.instance_of(int))
  # Gerrit doesn't prevent users from ending up with no preferred email.
  owner_email = attr.ib(
      validator=attr.validators.instance_of((basestring, type(None))))

  # Submittable change means its requirements for submission have been met,
  # such as sufficient Code-Review score or Code-Review by all OWNERS of touched
  # files. Value is meaningless if CL status != NEW.
  submittable = attr.ib(validator=attr.validators.instance_of(bool))
  is_private = attr.ib(validator=attr.validators.instance_of(bool))

  # CL description as of current revision. Includes subject line.
  description = attr.ib(validator=attr.validators.instance_of(basestring))
  # Iterable of filenames changed by current revision.
  # Thus includes not just added/removed/modified, but also those with changed
  # permissions.
  filenames = attr.ib(validator=attr.validators.instance_of(tuple))

  # Maps label name to LabelInfo.
  labels = attr.ib(**attr_types.auto_frozen_dict)
  # Maps revision hash name to RevisionInfo.
  revisions = attr.ib(**attr_types.auto_frozen_dict)
  # Iterable of messages (aka Change-scope comments).
  messages = attr.ib(validator=attr.validators.instance_of(tuple))

  # List of the requirements to be met before this change can be submitted.
  requirements = attr.ib(validator=attr.validators.instance_of(tuple))

  # JSON-decoded Gerrit response data, if this object was constructed from it.
  raw_data = attr.ib(default=None, cmp=False, hash=False)

  @classmethod
  def from_raw(cls, hostname, raw):
    """Constructs instance from JSON-decoded Gerrit response."""
    raw_cur_rev_info = raw['revisions'][raw['current_revision']]
    return cls(
        owner_account_id=int(raw['owner']['_account_id']),
        owner_email=raw['owner'].get('email'),
        # Not set by Gerrit if CL is MERGED, default to pessimistic False.
        submittable=raw.get('submittable', False),
        is_private=raw.get('is_private', False),
        description=raw_cur_rev_info['commit']['message'],
        # 'files' are returned by Gerrit form a map from filename to diff state,
        # but we only care about filenames.
        filenames=tuple(sorted(raw_cur_rev_info['files'])),
        labels=infra_types.FrozenDict(sorted(
            (label_name, LabelInfo.from_raw(label_dict))
            for label_name, label_dict in raw.get('labels', {}).iteritems()
        )),
        revisions=infra_types.FrozenDict(sorted(
            (rev, RevisionInfo.from_raw(rev_dict))
            for rev, rev_dict in raw['revisions'].iteritems()
        )),
        messages=tuple(
            ChangeMessageInfo.from_raw(msg_dict)
            for msg_dict in raw.get('messages', ())),
        requirements=tuple(
            Requirement.from_raw(r_dict)
            for r_dict in raw.get('requirements', [])),
        raw_data=infra_types.freeze(raw),
        **cls._from_raw_kwargs(hostname, raw)
    )

  def __repr__(self):
    return 'ChangeInfo(%s/c/%s/%s)' % (
        self.hostname, self.number, self.current_revision_info.patchset)

  @property
  def current_revision_info(self):
    """RevisionInfo for the current revision of this change."""
    return self.revisions[self.current_revision]

  @property
  def earliest_equivalent_patchset(self):
    """Earliest patchset (int) which is functionally equivalent to the current
    patchset.
    """
    for revinfo in sorted(self.revisions.values(), key=lambda r: r.patchset,
                         reverse=True):
      if revinfo.kind not in (
          RevisionKind.TRIVIAL_REBASE,
          RevisionKind.NO_CODE_CHANGE,
          RevisionKind.NO_CHANGE):
        return revinfo.patchset
    assert False

  @property
  def max_cq_vote(self):
    """Max CQ vote or 0 if there are no votes."""
    cq_label = self.labels.get(CQ_LABEL)
    if cq_label is None or not cq_label.votes:
      return 0
    return max(vote.value for vote in cq_label.votes)

  @property
  def missing_votes_on(self):
    """List of labels names for which approval is missing but required.

    Best guess for reasons behind change being not submittable.
    WARNING: this is not an exhaustive set of reasons for Change being not
    submittable. For instance, empty list here doesn't mean that change is
    submittable.
    """
    return sorted(name for name, info in self.labels.iteritems()
                  if not info.optional and not info.approved)


@attr.s(frozen=True, repr=False)
class Dependency(IdentifiedChange):
  """Change on which another one depends, potentially out of scope of CQ.

  If in scope, details are set; else details may be None.
  MERGED changes are not considered dependencies in CQ.
  """
  # If True, CQ is not configured to watch this CL.
  outofscope = attr.ib(validator=attr.validators.instance_of(bool))
  # May be set if full details about this CL are known.
  details = attr.ib(
      type=ChangeInfo, default=None,
      validator=attr.validators.instance_of((ChangeInfo, type(None))))
  # If True, this dependency must be obeyed due to Git child->parent
  # relationship. Otherwise, this dependency may be ignored during submission,
  # though this is still undesirable.
  hard_requirement = attr.ib(
      type=bool, default=False,
      validator=attr.validators.instance_of(bool))

  @details.validator
  def check(self, _attribute, value):
    if not value:
      if not self.outofscope:
        raise ValueError('details must be given for in-scope CLs')
      return
    if value.hostname != self.hostname or value.number != self.number:
      raise ValueError(
          '`details` hostname and number must match that of Dependency')
    if value.status == ChangeStatus.MERGED:
      raise ValueError('Known MERGED CLs are not considered dependencies')

  def __repr__(self):
    if self.outofscope:
      return 'Dep(%s/%d outofscope)' % (self.hostname, self.number)
    return 'Dep(%s/c/%d/%d%s)' % (
        self.hostname, self.number, self.details.current_revision_info.patchset,
        ('!' if self.hard_requirement else ''))


class NotifyOptions(enum.Enum):
  """Notification options used by CQ.

  https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#review-input
  """
  NONE = 'NONE'
  OWNER = 'OWNER'
  OWNER_REVIEWERS = 'OWNER_REVIEWERS'
  ALL = 'ALL'


@attr.s
class _Response(object):
  """Gerrit response."""
  status_code = attr.ib(validator=attr.validators.instance_of(int))
  text = attr.ib(validator=attr.validators.instance_of(basestring))
  json = attr.ib()


class Error(Exception):
  _generic_body = re.compile(
      '.+<title>Error.+!!1</title>.+That.+s all we know.+',
      re.MULTILINE | re.DOTALL)

  def __init__(self, response):
    assert isinstance(response, _Response)
    super(Error, self).__init__()
    self.response = response
    self.text = None
    # It may be decoded JSON-ish object or just a string as given by Gerrit.
    if response.json:
      self.text = 'JSON `%s`' % response.json
    elif (response.status_code >= 500
          and self._generic_body.match(response.text)):
      # Truncate generic HTML errors to make logs easier to view.
      self.text = '<Generic %d error>' % self.response.status_code
    else:
      self.text = 'RAW `%s`' % response.text

  def __str__(self):
    return 'Gerrit response (HTTP %d): %s' % (
        self.response.status_code, self.text)


# How many workers may concurrently query Gerrit.
_CONCURRENT_WORKERS = 16


class _ApiNames(enum.Enum):
  """Enum of all custom gerrit api names set by CQ for monitoring purposes."""

  ADD_COMMENT = 'add_comment'
  ADD_LABELS = 'add_labels'
  GET_CANDIDATES = 'get_candidates'
  GET_CHANGE = 'get_change'
  GET_CHANGE_PARALLEL = 'get_change_parallel'  # see also _CONCURRENT_WORKERS.
  GET_FILES = 'get_files'
  GET_RELATED_CHANGES = 'get_related_changes'
  SUBMIT_REVISION = 'submit_revision'


class CQedChange(object):
  """Represents a change with corresponding config_group and CQ vote >0.

  See get_candidates method of parent class.
  """

  def __init__(self, from_index, config_group):
    self._from_index = from_index
    assert self._from_index.updated
    self._config_group = config_group
    self._detailed = None
    self._dependencies = None

  @classmethod
  def from_index(cls, from_index, config):
    """Constructs CQedChange based on Gerrit index ChangeInfo.

    A _fill_details method must be called later to fill missing details.
    """
    assert from_index.updated
    # HACK: reconstruct gerrit_url from host, because for now each gerrit_url
    # is exactly in this format (by means of CQ config validation).
    gerrit_url = 'https://%s' % from_index.hostname
    config_group = config.get_config_group(
        gerrit_url, from_index.project, from_index.target_ref)
    return cls(from_index, config_group)

  @classmethod
  def fake(cls, detailed, config_group, dependencies):
    """Constructs fake CQedChange with already filled details."""
    assert isinstance(detailed, ChangeInfo), type(detailed)
    assert isinstance(config_group, cq_pb2.ConfigGroup), type(config_group)
    assert isinstance(dependencies, (list, tuple)), type(dependencies)
    for dep in dependencies:
      assert isinstance(dep, Dependency), (type(dep), dep)
    c = cls(from_index=detailed, config_group=config_group)
    c._detailed = detailed
    c._dependencies = tuple(dependencies)
    return c

  @property
  def hostname(self):
    return self._from_index.hostname

  @property
  def number(self):
    return self._from_index.number

  @property
  def config_group(self):
    """cq_pb2.ConfigGroup corresponding to this change."""
    return self._config_group

  @property
  def change_info(self):
    # Set by fill_details call if successful. Outside users need not worry
    # about this because get_candidates guarantees that detailed change_info
    # is set before returning CQedChange.
    return self._detailed

  @property
  def dependencies(self):
    """Tuple of Dependency for each change on which this change depends."""
    # Set by fill_details call if successful. Outside users need not worry
    # about this because get_candidates guarantees that dependencies are set
    # before returning CQedChange.
    return tuple(self._dependencies)

  def __repr__(self):
    if self._detailed is None:
      ident = '%s/%s' % (self._from_index.hostname, self._from_index.number)
    else:
      ident = '%s/c/%s/%s' % (
          self._detailed.hostname, self._detailed.number,
          self._detailed.current_revision_info.patchset)

    if self._dependencies is None:
      deps = '<deps not computed yet>'
    else:
      deps = ', '.join(map(repr, self._dependencies))

    return 'CQed(%s %s)' % (ident, deps)

  def _fill_details(self, gerrit_obj):
    assert self._config_group
    # Partial change info is served by Gerrit index, which may be stale.
    # So, ask Gerrit itself (as source of truth) for state of the change,
    # caching results for CHANGE_INFO_CACHE_DURATION.
    # If Gerrit index has newer data than our cache, force a refresh
    # regardless of cache age to ensure that CQ really notices new CQ attempts
    # following shortly after previous ones.
    self._detailed, error = gerrit_obj.get_change_details_cached(
        self._from_index,
        max_cache_age=CHANGE_INFO_CACHE_DURATION,
        api_name=_ApiNames.GET_CHANGE_PARALLEL)
    if error is None and self._detailed:
      self._dependencies, error = gerrit_obj._get_dependencies(self._detailed)
    return error

  @staticmethod
  def fill_details(objects, gerrit_obj):
    """Sets detailed change_info and dependencies for each object by calling
    _fill_details.

    Returns tuple of:
      successes (list[CQedChange]): objects for which details were set.
      not_found (list[CQedChange]): objects for which Gerrit returned 404.
      errors (list[CQedChang, error from Gerrit.get_change_details_cached]):
        for each failure.
    """
    if len(objects) == 0:
      return ([], [], [])
    workers = min(_CONCURRENT_WORKERS, len(objects))
    with contextlib.closing(multiprocessing.pool.ThreadPool(workers)) as pool:
      errs = pool.map(lambda obj: obj._fill_details(gerrit_obj), objects)

    successes, not_found, with_errors = [], [], []
    for obj, err in itertools.izip(objects, errs):
      if err:
        # Assume it's transient. Since get_candidates is called every CQ loop
        # iteration, it's fine to ignore it for now.
        with_errors.append((obj, err))
      elif not obj.change_info:
        # Fetching from Gerrit directly gave 404, which is rare, but possible
        # if admins wiped it out or if change visibility ACL has just changed.
        # Sadly, it may also be spurious 404 from Gerrit itself.
        not_found.append(obj)
      else:
        successes.append(obj)
    return successes, not_found, with_errors


class Gerrit(object):
  """Thread-safe Gerrit accessor tailored to CQ needs.

  ErrorManager is installed on this class to keep an eye on exceptions raised by
  this class and alert if necessary using cq_alert.

  Args:
    config (projects_utils.ProjectConfig): configures which Gerrit
      hosts/projects/refs to work with.
    dry_run (bool): if true, disallows mutable operations.
  """

  def __init__(self, config, dry_run=False, creds=None):
    self._read_only = dry_run
    self._config = config
    self._host_projects_specs = _ProjectQuerySpec.partition_from_config(config)
    self._creds = creds or get_default_credentials()
    self._session = requests.Session()
    # Do not retry any failed query and limit pool size by exactly the number of
    # threads we intend to use to query Gerrit in parallel.
    self._session.mount('https://', requests.adapters.HTTPAdapter(
        pool_maxsize=_CONCURRENT_WORKERS, max_retries=0))

    self._change_info_cache = _Cache(max_age=CHANGE_INFO_CACHE_DURATION)
    # Data remains valid indefinitely, but its usefulness diminishes as new
    # patchsets are uploaded and/or CLs are landed or abandoned.
    # So, expire after 2x common attempt duration of chomium/src (the slowest CQ
    # as of Apr 2019).
    self._related_cache = _Cache(max_age=datetime.timedelta(hours=6))

    # Prior candidate results per host_project_spec.
    # See `_do_one_query()`.
    self._prior_candidates = {}
    self._prior_candidates_lock = threading.RLock()

    # Use of `errors.capture_exceptions` decorator requires ErrorManager to be
    # in 'error_manager' attribute.
    self.error_manager = errors.ErrorManager('Gerrit')

    logging.info(
        'Using %s Gerrit: %s (luci-config project: %s)',
        'read-only' if self._read_only else 'writable',
        sorted(self._host_projects_specs), config.project)

  # Gerrit prepends )]}' to json response.
  _JSON_PREFIX = ')]}\'\n'

  def _request(self, api_name, method, hostname, path, params=None, body=None):
    """Sends request to Gerrit host.

    Returns:
      _Response object.
    Raises:
      Whatever `requests` and `json` libraries raise.
    """
    assert api_name in _ApiNames, api_name
    assert method in ('GET', 'POST'), method
    assert path.startswith('/'), path
    assert not path.startswith('/a/'), path
    assert not hostname.endswith('/'), hostname
    # Note: these timeouts don't bound total time a request may last,
    # thus during nasty network disruption, total time may be a lot more
    # than the sum of durations below. See this doc for more info:
    # http://docs.python-requests.org/en/master/user/advanced/#timeouts
    timeout = [constants.GERRIT_REQUEST_CONNECT_TIMEOUT.total_seconds(),
               constants.GERRIT_REQUEST_READ_TIMEOUT.total_seconds()]
    if api_name == _ApiNames.SUBMIT_REVISION:
      timeout[1] = constants.GERRIT_SUBMIT_REQUEST_READ_TIMEOUT.total_seconds()
    headers = {
      'Accept': 'application/json',
      'Accept-encoding': 'gzip',
      'Authorization':
        'Basic %s' % base64.b64encode('%s:%s' % self._creds[hostname]),
    }
    if body is not None:
      body = json.dumps(body)
      headers['Content-Type'] = 'application/json;charset=UTF-8'
    response = self._session.request(
        method=method,
        url='https://%s/a%s' % (hostname, path),
        params=params,
        data=body,
        headers=headers,
        hooks={'response': instrumented_requests.instrumentation_hook(
          'gerrit/%s' % api_name.value)},
        timeout=tuple(timeout))
    data = None
    if response.text and response.text.startswith(self._JSON_PREFIX):
      data = json.loads(response.text[len(self._JSON_PREFIX):])
    return _Response(response.status_code, response.text, data)

  def _get_change_files(self, ci):
    """Returns iterable of filenames for a CL.

    Works for all CLs, but for CLs with >1 parent commit, relies on Gerrit
    ensuring that such a CL always has first parent from the target branch.
    """
    # TODO(tandrii): the result can be cached as it is unique determined based
    # on CL's revision, however, currently it's called only on merge CLs,
    # which are too rare to care to optimize.
    assert isinstance(ci, PinnedChange), type(ci)
    # For example,
    # https://chromium-review.googlesource.com/changes/1817639/revisions/1/files?parent=1
    response = self._request(
        _ApiNames.GET_FILES, 'GET', ci.hostname,
        '/changes/%d/revisions/%s/files?parent=1' % (
            ci.number, ci.current_revision))
    if response.status_code == 404:
      logging.warn('change %s not found', ci)
      return None
    if response.status_code != 200 or not response.json:
      raise Error(response)
    # Gerrit response is a dict like:
    # {'/MERGE_LIST': {..}, '/COMMIT_MSG': {...}, 'file/na.me': {..}, ...}
    return (path for path in response.json if not path.startswith('/'))

  class _CachePolicy(enum.Enum):
    """Cache usage policy of `_get_change_details` method."""
    USE_IF_AVAILABLE = 0
    IGNORE = 1
    PURGE = 2

  @errors.capture_exceptions
  def _get_change_details(
      self, change,
      max_cache_age=None,
      cache_policy=_CachePolicy.USE_IF_AVAILABLE,
      api_name=_ApiNames.GET_CHANGE):
    """Returns possibly cached ChangeInfo with full details.

    Args:
      change (IdentifiedChange): defines which change to get details for by its
        hostname and number.
      cache_policy (_CachePolicy): how to use cache of change details.
        USE_IF_AVAILABLE, default, will use cached item unless its age is above
          `max_cache_age`. If given `change` is also PartialChangeInfo,
          uses its updated timestamp as a hint to bypass cache if it is older.
        IGNORE will ignore cached values, perform RPC, and on success cache the
          result.
        PURGE same as IGNORE, but will also purge any cached value after RPC
          regardless of the result.
      max_cache_age (datetime.timedelta|None): if given, cached value is ignored
        if it was cached for longer than `max_cache_age`.
        Default is None.
      api_name (_ApiNames): overwrite API name reported to metrics. The only
        allowed values are GET_CHANGE_PARALLEL and GET_CHANGE (default).

    Returns tuple of:
      ChangeInfo with full information about a change. None if change no longer
        exists or not accessible (Gerrit gives 404).
      error
    """
    assert api_name in (_ApiNames.GET_CHANGE_PARALLEL, _ApiNames.GET_CHANGE)
    cache_key = (change.hostname, change.number)
    if cache_policy == self._CachePolicy.USE_IF_AVAILABLE:
      cached = self._change_info_cache.get(cache_key)
      if cached:
        if (isinstance(change, PartialChangeInfo)
            and change.updated > cached.value.updated):
          cached = None
        elif max_cache_age and cached.cached_at + max_cache_age < zulu.now():
          cached = None
        if cached:
          return cached.value
    else:
      assert max_cache_age is None, 'requires USE_IF_AVAILABLE cache policy'

    cached_at = zulu.now()
    # Doc:
    # https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#get-change-detail
    params = {
      'o': [
        # To find all revisions with are trivial rebase away from current
        # revision in order to re-use tryjobs.
        'ALL_REVISIONS',
        # To get CL description.
        'CURRENT_COMMIT',
        # To differentiate sub-project (for blink CLs inside chromium).
        'CURRENT_FILES',
        # To get email of author.
        'DETAILED_ACCOUNTS',
        # To get CQ and other label state to check if CQ is triggered.
        'DETAILED_LABELS',
        # To avoid posting the same message many times.
        'MESSAGES',
        # To check if change has necessary approvals.
        'SUBMITTABLE',
        # To avoid asking Gerrit to perform expensive operation, see
        # https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#skip_mergeable
        'SKIP_MERGEABLE',
      ],
    }
    try:
      response = self._request(
          api_name, 'GET', change.hostname,
          '/changes/%d/detail' % change.number, params=params)
    finally:
      if cache_policy == self._CachePolicy.PURGE:
        # Purge cache regardless of what happens with RPC.
        self._change_info_cache.purge(cache_key)

    if response.status_code == 404:
      logging.warn('change %s not found', change)
      return None
    if response.status_code != 200 or not response.json:
      raise Error(response)

    fresh_change_info = ChangeInfo.from_raw(change.hostname, response.json)
    if fresh_change_info.current_revision_info is None:
      logging.warn(
          'Gerrit unexpectedly omitted current_revisions in %s %s',
          change, response.json)
      errors.report_error_to_mon('get_change_details-bad-data')
      return None

    is_merge_commit = (len(response.json['revisions'][
        fresh_change_info.current_revision][ 'commit']['parents']) > 1)
    if not fresh_change_info.filenames and is_merge_commit:
      # Some CLs really have no diff and actually have no filenames.
      # However, CLs with >1 parent don't have filenames populated in
      # change/.../detail API. Need to make another RPC.
      fresh_change_info = attr.evolve(
          fresh_change_info,
          filenames=tuple(sorted(self._get_change_files(fresh_change_info))))
    self._change_info_cache.add(cache_key, fresh_change_info, cached_at)
    return fresh_change_info

  def get_change_details_cached(
      self, change,
      max_cache_age=None,
      api_name=_ApiNames.GET_CHANGE):
    """Returns possibly cached ChangeInfo with full details.

    Args:
      change (IdentifiedChange): defines which change to get details for by its
        hostname and number. If given `change` is also PartialChangeInfo,
        if change.updated timestamp is more recent than what is cached,
        cache is refreshed.
      max_cache_age (datetime.timedelta|None): if given, cached value is ignored
        if it was cached for longer than `max_cache_age`.
        Default is None.
      api_name (_ApiNames): overwrite API name reported to metrics. The only
        allowed values are GET_CHANGE_PARALLEL and GET_CHANGE (default).

    Returns tuple of:
      ChangeInfo with full information about a change. None if change no longer
        exists or not accessible (Gerrit gives 404).
      error
    """
    return self._get_change_details(
        change,
        max_cache_age=max_cache_age,
        cache_policy=self._CachePolicy.USE_IF_AVAILABLE,
        api_name=api_name)

  def get_change_details_ignore_cache(self, change):
    """Returns fresh ChangeInfo with full details from Gerrit.

    Args:
      change (IdentifiedChange): defines which change to get details for by its
        hostname and number.

    Returns tuple of:
      ChangeInfo with full information about a change. None if change no longer
        exists or not accessible (Gerrit gives 404).
      error
    """
    return self._get_change_details(
        change,
        cache_policy=self._CachePolicy.IGNORE)

  def get_change_details_purge_cache(self, change):
    """Fetches ChangeInfo bypassing and purging cache.

    Ignores existing cache, executes RPC, then:
     * on success, populates the cache with fetched data.
     * on failure, purges cache s.t. subsequent `get_change_details_cached` call
       doesn't find anything in cache.

    Args:
      change (IdentifiedChange): defines which change to get details for by its
        hostname and number.

    Returns tuple of:
      ChangeInfo with full information about a change. None if change no longer
        exists or not accessible (Gerrit gives 404).
      error
    """
    return self._get_change_details(
        change,
        cache_policy=self._CachePolicy.PURGE)

  # See _check_pending_changes_assumptions for explanation.
  ASK_FOR_AT_MOST_PENDING_CHANGES = 10000
  TOO_MANY_PENDING_CHANGES = 1000

  def _check_pending_changes_assumptions(self, prior, raw_results):
    """Checks assumptions of get_candidates inner workings are correct.

    If they don't hold, doesn't raise exception to ensure CQ continues working
    for those changes that were fetched, but sends appropriate metric and
    emails s.t. problem isn't sweeped under the rug.
    """

    # Queries in Gerrit have no concept to "cursor", see
    # https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#list-changes
    # If there are more results, the last change has `'_more_changes': true`
    # set. As of Sep 2019, Google's Gerrit caps 1 page of output to 500 CLs.
    #
    # Additionally, as of Dec 2018, Google's Gerrit instance will not look
    # beyond hardcoded (in Gerrit backend) maximum of 10k changes in the index
    # of changes.
    #
    # This means that if a query matches >10k changes, Gerrit backend wouldn't
    # even know that some  `_more_changes` are there. One may think that this is
    # easy to detect - just check that 10k changes are returned and if so, be
    # suspicious. However, there is post-filtering done after hardcoded limit
    # is applied, for example, change visibility check. As a result, it is
    # possible for Gerrit to return less than 10K even if more than 10K match.
    #
    # Therefore, detecting cases when some changes might be missing is
    # actually not straightforward, and perhaps requires careful use of
    # after: and before: parameters.
    #
    # On the other hand, CQ is not expecting >1000 changes active at any time
    # per any given project in the near future (Chromium gets to 300 changes at
    # peaks).
    #
    # In conclusion, CQ will ask Gerrit to return all 10k results it can,
    # but will alert if more than `TOO_MANY_PENDING_CHANGES` changes have been
    # returned.
    # If this alert ever happens, we should perhaps consider following up on
    # this per http://crbug.com/698625.
    if not raw_results:
      return
    more = raw_results[-1].get('_more_changes')
    if len(raw_results) < self.TOO_MANY_PENDING_CHANGES:
      if not more:
        return
      if prior:
        # What may be missing now behind "_more_changes" should have been
        # returned before (unless >500 CLs were suddently modified). So, union
        # of (now, before) should cover all CLs with CQ vote >0.
        # See also https://crbug.com/1002799#c6.
        return

    details = (
        'Changes requested: up to %d\n'
        'Changes fetched: %d\n'
        '_more_changes flag: %s') % (
            self.ASK_FOR_AT_MOST_PENDING_CHANGES, len(raw_results), more)
    logging.error(
        'CQ assumptions about Gerrit change fetching do not hold! '
        'Fetching logic may need to be reconsidered, see '
        'http://crbug.com/698625. Additional details: \n%s', details)
    alerts.SendAlert(
        subject='CQ might be missing Gerrit changes',
        message=(
          'This project has too many changes with CQ vote.\n'
          'Contact tAndrii@ and see http://crbug.com/698625.\n'
          '\n%s' % details))

  @errors.capture_exceptions
  def _do_one_query(self, hostname_and_project_spec):
    """Performs one search query for changes with CQ+1 or CQ+2 votes.

    Args:
      hostname_and_project_spec (tuple): defines which Gerrit to query and for
        which projects.

    Returns a tuple of:
      list of PartialChangeInfo, each representing a fetched change.
      error (errors.Error) if exception was caught, else None.
    """
    hostname, project_spec = hostname_and_project_spec
    with self._prior_candidates_lock:
      prior = self._prior_candidates.get(hostname_and_project_spec)

    started_at = zulu.now()
    query = ' '.join('%s:%s' % kv for kv in sorted({
      'status': 'NEW',
      'limit': self.ASK_FOR_AT_MOST_PENDING_CHANGES,
      'label': '%s>0' % CQ_LABEL,
      '-age':'1week',  # not (age>1w), meaning less than 1 week.
    }.items()))
    query += ' ' + project_spec.to_query()

    response = self._request(
        _ApiNames.GET_CANDIDATES, 'GET', hostname,
        '/changes/',
        params={
          'o': [
            'SKIP_MERGEABLE',
            # TODO(https://crbug.com/gerrit/10749): remove CURRENT_REVISION.
            'CURRENT_REVISION',
          ],
          'q': query,
        },
    )
    if response.status_code != 200 or not isinstance(response.json, list):
      raise Error(response)

    self._check_pending_changes_assumptions(prior, response.json)
    results = [PartialChangeInfo.from_raw(hostname, raw)
               for raw in response.json]
    if results and response.json[-1].get('_more_changes') and prior:
      # Merge current results with prior to avoid forgetting about older CLs not
      # returned in the first page by Gerrit.
      # NOTE: Gerrit returns results in DESC .updated order.
      must_be_older_than = min(r.updated for r in results)
      # Dedup by numbers because all CLs are from the same host.
      numbers = {r.number for r in results}
      for r in prior.results:
        if r.number not in numbers and r.updated < must_be_older_than:
          numbers.add(r.number)
          results.append(r)
      logging.debug('merged %d CLs from prior candidates with %d newly fetched',
                    len(results) - len(response.json), len(response.json))

    latest = _CandidateQueryResults(
        queried_at = started_at,
        full_scanned_at = started_at,
        results=tuple(results))
    with self._prior_candidates_lock:
      self._prior_candidates[hostname_and_project_spec] = latest
    return latest.results

  def _query_all_projects(self):
    results = []
    workers = min(_CONCURRENT_WORKERS, len(self._host_projects_specs))
    with contextlib.closing(multiprocessing.pool.ThreadPool(workers)) as pool:
      for changes, err in pool.map(
          self._do_one_query, self._host_projects_specs):
        if err:
          # For now, error in any query will block results from all others.
          # This shouldn't normally cause problems because even if CQ doesn't
          # have access to some projects, Gerrit doesn't return 403/404, but
          # empty list. However, in exceptional cases where something is wrong
          # but with only 1 project, this will block any CQ progress.
          #
          # Rational:
          # 1. discovering all dependent CLs following `CQ-Depend:` footers
          # across project boundaries. For now, optimize for typical case by
          # ensuring we either get all CLs in such dependency chain with CQ+1/2
          # votes OR none, s.t. CQ doesn't incorrectly reject CLs.
          # 2. For the most important current CQ users, this doesn't matter
          # because they only use 1 project.
          #
          # TODO(tandrii): revisit once CQ-Depends min-viable-impl is working.
          raise err.error_object
        results.extend(changes)
    return results

  @errors.capture_exceptions
  def get_candidates(self):
    """Finds all Gerrit changes with CQ vote +1 or +2 set.

    Limits search by at most 1 week old items.

    Returns list of CQedChange objects.
    """
    # Major complexity of this method stems from one fact:
    #   Gerrit queries are served by external to Gerrit index, which is not
    #   updated atomically with Gerrit's own per-Change state.
    #   In 2017-2018, index was known to miss some updates for >3 hours,
    #   discovering them only after some cron sweep inserts all changes in
    #   batch.
    #   TODO(tandrii): as of April 2019, Gerrit index has been more reliable
    #   on **good** days, so this code may be redesigned to be less pessimistic.
    #
    # Partial mitigation, as implemented below, is to use index for finding all
    # CLs with CQ vote >0, but individual CL details are fetched individually
    # from Gerrit, bypassing index for data freshness. This is partial
    # mitigation because it's possible CQ+1 vote never makes it to index (which
    # does happen). However, not using index at all means scanning a LOT more
    # CLs individually, hence current trade off.

    query_results = self._query_all_projects()

    # Filter out changes CQ isn't watching for. Even though data returned by
    # query may be stale, config_group is determined based on immutable change
    # properties of project & target_ref.
    to_fill = []
    ignored = 0
    for change_from_index in query_results:
      c = CQedChange.from_index(change_from_index, self._config)
      if c.config_group is None:
        ignored += 1
      else:
        to_fill.append(c)
    if ignored:
      # TODO(tandrii): add metric for ignored changes. If this number is too
      # high, we are querying Gerrit suboptimally or something is terribly
      # wrong.
      logging.debug('ignored %d changes not matching any config_group', ignored)

    # Get fresh(er) details for each change.
    successes, not_found, errored = CQedChange.fill_details(to_fill, self)
    if not_found:
      logging.warn(
          'Changes %s no longer exist in Gerrit', [c.number for c in not_found])
    if errored:
      logging.warn(
          'Failed to get details of %d changes %s',
          len(errored), [c.number for c, _ in errored])

    # Do yet another pass filtering out changes based on newest data.
    return [c for c in successes
            if (c.change_info.status == ChangeStatus.NEW and
                c.change_info.max_cq_vote > 0)]

  @errors.capture_exceptions
  def _get_dependencies(self, change_info):
    """Computes transitively expanded list of changes on which this one depends.

    It is expected to be called by get_candidates **before** CQ interacts with
    the CL.

    Follows Gerrit CL stacks and CQ-Depend: footers.
    In case of dependency cycles, doesn't return this change in the result.

    Returns tuple of
      list of Dependency on which this change depends
      error if any.
    """
    assert isinstance(change_info, ChangeInfo), (change_info, type(change_info))
    return _CQDependConnector(
        self, change_info, self._config).compute_dependencies()

  @errors.capture_exceptions
  def _get_related(self, change):
    """Expensive query to Gerrit to fetch list of changes on which this change
    depends on. Cached.

    Args:
      change: (PinnedChange) change to get dependencies for.

    Returns whatever Gerrit responded with.
    """
    key = (change.hostname, change.number, change.current_revision)
    entry = self._related_cache.get(key)
    if entry:
      return entry.value

    response = self._request(
        _ApiNames.GET_RELATED_CHANGES,
        'GET',
        change.hostname,
        '/changes/%d/revisions/%s/related' % (
            change.number, change.current_revision)
    )
    if response.status_code != 200 or not response.json:
      raise Error(response)
    self._related_cache.add(key, response.json)
    return response.json

  @errors.capture_exceptions
  def add_comment(
      self, change, message,
      notify=NotifyOptions.OWNER_REVIEWERS,
      tag='autogenerated:cq',
      to=None):
    """Adds a comment to a specific revision of a change list.

    Args:
      change: (PinnedChange) change to submit.
      message: (string) text of the comment.
      notify: (NotifyOptions) which parties of the CL to notify.
      tag: (string) used by Gerrit UI to filter comments.
      to: (None or list of ids) accounts ids to send notification email to.
    """
    assert isinstance(notify, NotifyOptions), (type(notify), notify)
    assert not to or all(isinstance(t, int) for t in to), (to, map(type, to))
    assert not self._read_only
    logging.debug('add_comment(%s: %s)', change, message)
    response = self._request(
        _ApiNames.ADD_COMMENT,
        'POST',
        change.hostname,
        '/changes/%d/revisions/%s/review' % (
            change.number, change.current_revision),
        body={
          'message': message,
          'notify': notify.value,
          'tag': tag,
          'notify_details': {'TO': {'accounts': to}} if to else None,
        },
    )
    if response.status_code != 200:
      raise Error(response)

  @errors.capture_exceptions
  def add_labels(self, change, labels,
                 notify=NotifyOptions.OWNER, tag='autogenerated:cq',
                 on_behalf_of=None):
    """Adds the labels to a specific revision of a change list.

    Args:
      change: (PinnedChange) change to submit.
      labels: (dict) mapping full label names to integer votes.
      notify: (NotifyOptions) which parties of the CL to notify.
      tag: (string) used by Gerrit UI to filter comments.
      on_behalf_of: (int) account id of a user on behalf of whom votes are
        changed for the given labels.
    """
    assert isinstance(notify, NotifyOptions), (type(notify), notify)
    assert not self._read_only
    body = {
      'labels': labels,
      'notify': notify.value,
      'tag': tag,
    }
    if on_behalf_of:
      assert isinstance(on_behalf_of, int), (on_behalf_of, type(on_behalf_of))
      body['on_behalf_of'] = on_behalf_of
    logging.debug('add_labels(%s: %s%s)', change, labels,
                  (' on_behalf_of' if on_behalf_of else ''))
    response = self._request(
        _ApiNames.ADD_LABELS,
        'POST',
        change.hostname,
        '/changes/%d/revisions/%s/review' % (
            change.number, change.current_revision),
        body=body,
    )
    if response.status_code != 200:
      raise Error(response)

  @errors.capture_exceptions
  def submit_revision(self, change):
    """Uses the Submit Revision endpoint of the Gerrit API to submit a CL.

    Documentation:
    https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#submit-revision

    Args:
      change: (PinnedChange) change to submit.

    Returns None and error, if any.
    """
    assert not self._read_only
    # Gerrit now returns partial ChangeInfo on successful submit, but on success
    # CQ doesn't actually care about up-to-date change info.
    response = self._request(
        _ApiNames.SUBMIT_REVISION,
        'POST',
        change.hostname,
        '/changes/%d/revisions/%s/submit' % (
            change.number, change.current_revision),
        body={'wait_for_merge': True},
    )
    if response.status_code != 200:
      raise Error(response)


class _Cache(object):
  """Thread-safe cache with best-effort pruning of items older than
  'max_age'.

  max_age ensures cache isn't growing indefinitely, but allows cache to grow in
  size with CQ working set (active CLs in max_age window of time).
  If RAM ever becomes a problem, CQ would need full featured sharding, not just
  limiting this cache size, hence number of cache items isn't limited.
  """

  @attr.s(frozen=True)
  class Entry(object):
    key = attr.ib()
    value = attr.ib()
    cached_at = attr.ib()

  def __init__(self, max_age):
    """Inits cache.

    Args:
      max_age (datetime.timedelta): instructs cache to prune itself of items
        older than this age from the cached_at time.
    """
    self._max_age = max_age
    self._map = {}   # key -> _Entry.
    self._added = collections.deque()
    self._lock = threading.RLock()

  def get(self, key):
    """Returns Entry(key, value, cached_at) if in cache, otherwise None."""
    with self._lock:
      return self._map.get(key)

  def add(self, key, value, cached_at=None):
    """Caches item if cache doesn't contain a newer value for the same key."""
    # Don't allow cached_at in the future, see _record_and_maybe_prune.
    now = zulu.now()
    cached_at = min(cached_at, now) if cached_at else now
    with self._lock:
      current = self._map.get(key)
      if current is None or current.cached_at < cached_at:
        new_entry = self.Entry(key, value, cached_at)
        self._map[key] = new_entry
        self._record_and_maybe_prune(new_entry)

  def purge(self, key):
    """Purges item with the given key from cache if any."""
    with self._lock:
      self._map.pop(key, None)

  def _record_and_maybe_prune(self, new_entry):
    with self._lock:
      # Record by appending to the end of queue. Even though cached_at is
      # provided by callers and can be arbitrary, cap it to be at most current
      # time. In practice, queue will be **almost** sorted by cached_at because
      # of multiple threads.
      self._added.append(new_entry)

      # Remove stale items from the front of the added queue. Even though the
      # queue may contain some expired entries "shielded" by not-yet-expired
      # front entry. This is OK since eventually the front entry will expire, we
      # just have to wait.
      # Also, to ensure O(1) runtime (since we are holding a lock), limit
      # pruning to at most 8 items per call. 8 still guarantees that size of the
      # cache stays within O(max items in window of max_age).
      expired = zulu.now() - self._max_age
      pruned = 0
      while pruned < 8 and self._added and self._added[0].cached_at < expired:
        pruned += 1
        old_entry = self._added.popleft()
        # The same key could have been overwritten with newer value,
        # so delete it from the _map only if it was exactly the same entry.
        if self._map.get(old_entry.key) == old_entry:
          self._map.pop(old_entry.key)


class _CQDependConnector(cqdepend.GerritAccessor):
  """Connects to cqdepend library to compute dependencies."""

  class _RPCError(Exception):
    """Wraps exception from @errors.capture_exceptions."""
    def __init__(self, error, cl, api_name):
      super(_CQDependConnector._RPCError, self).__init__()
      self._lazy_str = lambda: 'RPC Gerrit.%s(%s) failed: %s' % (
          api_name.name, cl, error)
    def __str__(self):
      return self._lazy_str()

  def __init__(self, gerrit, change_info, project_config):
    self._gerrit = gerrit
    self._ci = change_info
    self._project_config = project_config
    self._config_group = project_config.get_config_group(
        'https://' + self._ci.hostname, self._ci.project, self._ci.target_ref)
    assert self._config_group
    # captures Gerrit state as seen by cqdepend.
    self._accessed_details = {
      (self._ci.hostname, self._ci.number): self._ci,
    }

  def _is_watched(self, hostname, project=None, target_ref=None):
    """Returns whether change with given parameters is being watched under the
    same config_group as the CL whose dependencies are being computed.

    For example, consider computing dependencies of A with relationships
    below:
      A -> B -> C
        \-> D
    If D is in scope but B is not (say, different Gerrit project), then B's
    dependency will not be examined, resulting in [B(outofscope=True) and D]
    being dependencies of A.
    """
    gerrit_url = 'https://' + hostname
    if not project or not target_ref:
      # This check allows to catch typos in `CQ-Depend: <hostname>:num` before
      # querying invalid Gerrit hostname.
      return any(g.url == gerrit_url for g in self._config_group.gerrit)
    cg = self._project_config.get_config_group(gerrit_url, project, target_ref)
    return self._config_group is cg

  # Implements cqdepend.GerritAccessor interface.
  def get_change_details(self, cl):
    # cl.project and cl.target_ref may be not yet known,
    # but it's still useful to validate at least the hostname.
    if not self._is_watched(cl.host, cl.project, cl.target_ref):
      return cqdepend.GerritAccessor.OUTOFSCOPE
    key = (cl.host, cl.number)
    if key in self._accessed_details:
      return self._accessed_details[key].raw_data
    ci, err = self._gerrit.get_change_details_cached(
        IdentifiedChange(hostname=cl.host, number=cl.number))
    if err:
      if (isinstance(err.error_object, Error)
          and err.error_object.response.status_code == 403):
        logging.warn(
            'dep %s is outofscope due to 403 from Gerrit loading details', cl)
        return cqdepend.GerritAccessor.OUTOFSCOPE
      raise self._RPCError(err, cl, _ApiNames.GET_CHANGE)
    if ci is None:  # Change doesn't exist, may mean we have no access.
      return cqdepend.GerritAccessor.OUTOFSCOPE
    # Keep track of obtained ChangeInfo before checking for mergability s.t.
    # merged CLs can be filtered out later based on _accessed_details.
    self._accessed_details[key] = ci
    # All relevant details about the CL are known now.
    if (not self._is_watched(ci.hostname, ci.project, ci.target_ref)
        or ci.status == ChangeStatus.MERGED):
      return cqdepend.GerritAccessor.OUTOFSCOPE
    # ci is an instance of ChangeInfo, but GerritAccessor wants raw dict.
    return ci.raw_data

  # Implements cqdepend.GerritAccessor interface.
  def get_related(self, cl):
    assert cl.revision, (cl, 'revision must be known')
    resp, err = self._gerrit._get_related(
        PinnedChange(
            hostname=cl.host, number=cl.number, current_revision=cl.revision))
    if err:
      # `get_related` is called only after successful `get_change_details`.
      # It's thus very unlikely that 403 error happens here, so treat it as
      # as transient and no different from 5xx errors.
      raise self._RPCError(err, cl, _ApiNames.GET_RELATED_CHANGES)
    return resp

  def compute_dependencies(self):
    """Compute dependencies using cqdepend library.

    Returns:
      a list of Dependency objects for each dependency.
        MERGED dependencies are excluded because CQ doesn't care about them any
        more.
    Raises:
      _RPCError
    """
    cl_with_deps = cqdepend.compute_dependencies(
        root_cl=cqdepend.CL(
            host=self._ci.hostname,
            number=self._ci.number,
            revision=self._ci.current_revision),
        gerrit_accessor=self)
    # True because _accessed_details was seeded with self._ci in __init__.
    assert cl_with_deps.revision == self._ci.current_revision
    deps_to_submit_first = {(d.host, d.number)
                            for d in cl_with_deps.must_submit_after}
    deps = []
    for cl in cl_with_deps.flatten_transitive_deps():
      details = self._accessed_details.get((cl.host, cl.number))
      if details and details.status == ChangeStatus.MERGED:
        continue
      deps.append(Dependency(
          hostname=cl.host,
          number=cl.number,
          outofscope=cl.outofscope,
          details=details,
          hard_requirement=(cl.host, cl.number) in deps_to_submit_first))
    return deps


@attr.s(frozen=True, hash=True, cmp=True)
class _ProjectQuerySpec(object):
  """How and which projects to search Gerrit for in a single query."""
  # Tuple of exact project matches to be joined by OR operator.
  or_projects = attr.ib(
      default=(), validator=attr.validators.instance_of(tuple))
  # A single prefix.
  common_prefix = attr.ib(default=None)

  def to_query(self):
    # Even though it appears to work without, Gerrit doc says project names with
    # / in them must be surrounded by "" or {}:
    # https://gerrit-review.googlesource.com/Documentation/user-search.html#_argument_quoting
    if self.common_prefix:
      # Doc:
      # https://gerrit-review.googlesource.com/Documentation/user-search.html#projects
      assert not self.or_projects
      return 'projects:"%s"' % self.common_prefix
    assert self.or_projects
    # Doc:
    # https://gerrit-review.googlesource.com/Documentation/user-search.html#project
    if len(self.or_projects) == 1:
      return 'project:"%s"' % self.or_projects[0]
    # Docs:
    # https://gerrit-review.googlesource.com/Documentation/user-search.html#_or
    return '(%s)' % (' OR '.join('project:"%s"' % p for p in self.or_projects))

  @classmethod
  def partition_from_config(cls, project_config):
    """Splits configured projects into minimal number of Gerrit change queries.

    Returns:
      list of (hostname, _ProjectQuerySpec) tuples which would match
        **at least** all given configured projects, but possibly more.
    """
    by_hostname = collections.defaultdict(set)
    for cg in project_config.config_groups:
      for g in cg.gerrit:
        hostname = gerrit_host_from_url(g.url)
        for p in g.projects:
          by_hostname[hostname].add(p.name)

    specs = []
    for hostname in sorted(by_hostname):
      specs.extend(
          (hostname, spec)
          for spec in cls.partition_projects(by_hostname[hostname]))
    return specs

  # Gerrit-on-googlesource has a 100 term limit in query after expansion,
  # because some terms are actually composite. Thus, be careful when increasing
  # this number.
  MAX_PROJECTS_PER_QUERY = 20

  # Controls hueristic of replacing explicit query of this many projects
  # having the same prefix with query targeting this shared prefix.
  # Because prefix may match other projects not actually relevant to this CQ,
  # be careful of setting this constant too low.
  MIN_REPLACE_BY_PREFIX = 20

  @classmethod
  def partition_projects(cls, unique_projects):
    """Partitions projects into minimal number of `_ProjectQuerySpec`s"""
    # Heuristic targeting ChromeOS like structure with lots of repos under
    # chromiumos/ prefix.
    by_prefix = collections.defaultdict(list)
    for project in unique_projects:
      parts = project.split('/')
      by_prefix[parts[0]].append(project)

    specs = []
    remaining = []
    for prefix in sorted(by_prefix):
      # TODO(tandrii): consider query Gerrit host to see how many projects match
      # this prefix vs how many of them CQ cares about.
      if len(by_prefix[prefix]) > cls.MIN_REPLACE_BY_PREFIX:
        specs.append(_ProjectQuerySpec(common_prefix=prefix))
      else:
        remaining.extend(by_prefix[prefix])

    if not remaining:
      return specs

    remaining.sort()
    # minimize max among produced or_projects groups size.
    # note that rounding up positive int division is (x-1)/y + 1.
    necessary_groups = (len(remaining) - 1) / cls.MAX_PROJECTS_PER_QUERY + 1
    groups_max_size = (len(remaining) - 1) / necessary_groups + 1
    assert groups_max_size <= cls.MAX_PROJECTS_PER_QUERY
    while remaining:
      batch = remaining[:groups_max_size]
      remaining = remaining[groups_max_size:]
      specs.append(_ProjectQuerySpec(or_projects=tuple(batch)))
    return specs


@attr.s(frozen=True)
class _CandidateQueryResults(object):
  # Time (measured by CQ) right before it started the query.
  queried_at = attr.ib(validator=attr.validators.instance_of(datetime.datetime))
  # Time when CQ last did full rescan.
  full_scanned_at = attr.ib(
      validator=attr.validators.instance_of(datetime.datetime))
  # List of PartialChangeInfo, ordered by descending updated timestamp
  # (ie, most recent first).
  results = attr.ib(validator=attr.validators.instance_of(tuple))
