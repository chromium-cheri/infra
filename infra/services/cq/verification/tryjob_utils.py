# coding=utf8
# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utility functions common to try job verifiers."""

import collections
import datetime
import enum
import itertools
import json
import logging
import re

from infra_libs import ts_mon

from infra_internal.services.cq import errors
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.verification import base


# Limit of failures with matching failure_hash that is still
# considered a transient failure.
TRANSIENT_FAILURE_HASH_THRESHOLD = 1

TRANSIENT_FAILURE = 'TRANSIENT_FAILURE'


# Time to wait before re-running old jobs for fresh results.
_TRYJOB_STALE_TIMEOUT = datetime.timedelta(hours=24)


class RequiredBuild(collections.namedtuple('RequiredBuild', [
    # TODO(tandrii): after v2 cq.cfg, combine bucket and builder name.
    'bucket_name',
    'builder_name',
    'triggered_by',
    'equivalent_to',
    'disable_reuse'])
  ):
  """Immutable spec of an individual build, potentially triggered indirectly by
  another builder in the same bucket.

  Corresponds to an individual Builder of TryJobVerifier config,
  but with extra logic, focusing on ease of manipulation, not configuration.

  Notes:
   * triggered_by is an instance of RequiredBuild, not just its builder_name.
   * equivalent_to is an instance of RequiredBuild if set.
   * at most one of triggered_by and equivalent_to is set.
  """

  def __new__(cls, bucket_name, builder_name,
              triggered_by=None, equivalent_to=None,
              disable_reuse=False):
    if triggered_by:
      assert isinstance(triggered_by, RequiredBuild)
      assert not equivalent_to
    if equivalent_to:
      assert isinstance(equivalent_to, RequiredBuild)
      assert not equivalent_to.equivalent_to  # No circular refs.
    return super(RequiredBuild, cls).__new__(
        cls, bucket_name, builder_name, triggered_by, equivalent_to,
        disable_reuse)

  @classmethod
  def from_v2_name(
      cls, v2_name, triggered_by=None, equivalent_to=None, disable_reuse=False):
    project, short_bucket, builder = v2_name.split('/')
    bucket = 'luci.%s.%s' % (project, short_bucket)
    return RequiredBuild(
        bucket, builder,
        triggered_by=triggered_by,
        equivalent_to=equivalent_to,
        disable_reuse=disable_reuse)

  def with_eq(self, to):
    assert self.triggered_by is None
    return RequiredBuild(
        self.bucket_name, self.builder_name,
        disable_reuse=self.disable_reuse,
        equivalent_to=to)

  def __str__(self):
    return 'RequiredBuild(%s, %s%s%s)' % (
        self.bucket_name, self.builder_name,
        (', %s' % self.triggered_by.builder_name if self.triggered_by else ''),
        (', eq2=%s' % (self.equivalent_to,) if self.equivalent_to else ''))

  @staticmethod
  def format_many(many, label=None):
    """Returns human readable list of given RequiredBuild grouped and sorted by
    their bucket name.
    """
    assert all(isinstance(rb, RequiredBuild) for rb in many), map(type, many)
    by_bucket = collections.defaultdict(set)
    for rb in many:
      by_bucket[rb.bucket_name].add(rb)

    def fmt_one(rb):
      if rb.triggered_by:
        return '%s/%s' % (rb.builder_name, rb.triggered_by.builder_name)
      return rb.builder_name

    def fmt_bucket(bucket_name):
      builders = ', '.join(sorted(map(fmt_one, by_bucket[bucket_name])))
      return '%s: [%s]' % (bucket_name, builders)

    s = ', '.join(map(fmt_bucket, sorted(by_bucket)))
    if not label:
      return s
    return '%d %s {%s}' % (len(many), label, s)

# TODO(tandrii): this encapsulates logic in standalone methods in this module,
# which should be made to use this code instead (example: get_child_builds).
class RequiredBuildSet(object):
  """Immutable set of RequiredBuild with domain logic."""

  @classmethod
  def from_builds_map(cls, bucket_to_builders):
    rbs = set()
    for bucket, builders in bucket_to_builders.iteritems():
      assert isinstance(bucket, basestring)
      for builder in builders:
        assert isinstance(builder, basestring)
        rbs.add(RequiredBuild(bucket, builder, None))
    return cls(rbs)

  _partition = collections.namedtuple('_partition', [
    'experiment_percentage',
    'equivalent_to',
    'triggered_by',
    'owner_whitelist_group',
    'location_regexp',
    'remaining',
  ])

  @classmethod
  def _partition_bucket_builders(cls, config):
    """Splits configured builders into 6 lists.

    CQ config validator must ensure that no builder can belong to more than 1
    set. It should also ensure that all builders have unique names.

    Args:
      config: (cq_pb2.Verifiers.Tryjob)

    Returns:
      _partition with 6 lists.
    """
    result = cls._partition([], [], [], [], [], [])
    for builder in config.builders:
      added_to = []
      def add(attr):
        added_to.append(attr)
        getattr(result, attr).append(builder)

      if (len(builder.location_regexp) +
          len(builder.location_regexp_exclude) > 0):
        add('location_regexp')
      if builder.owner_whitelist_group:
        add('owner_whitelist_group')
      if builder.triggered_by:
        add('triggered_by')
      if builder.experiment_percentage > 0:
        add('experiment_percentage')
      if builder.HasField('equivalent_to'):
        add('equivalent_to')
      if not added_to:
        add('remaining')

      assert len(added_to) == 1, 'builder %s has %s fields at the same time' % (
          builder, added_to)
    return result

  @classmethod
  def _matches_builder(cls, builder_config, locations):
    if not locations:
      # Gerrit treats CLs representing merged commits (ie CL's git commit has >2
      # parents) as having 0 filediff. Therefore, assume that the CL matches all
      # location(files)-conditioned builders. See also crbug/1006534.
      return True
    # First, remove all locations matched by location_regexp_exclude
    applicable = locations
    for regexp in builder_config.location_regexp_exclude:
      r = re.compile('^' + regexp + '$')
      applicable = [l for l in applicable if not r.match(l)]
    # Second, see if any remaining locations match by location_regexp.
    # if there are no location_regexp specified, default to ".*".
    for regexp in (builder_config.location_regexp or ['.*']):
      r = re.compile('^' + regexp + '$')
      if any(r.match(l) for l in applicable):
        return True
    return False

  @classmethod
  def _yield_location_based_builders(cls, builders_configs, locations):
    """Yields RequiredBuild objects for builders conditioned in matching
    touched locations (files in repos) by location_regexp or
    location_regexp_exclude.
    """
    for builder_config in builders_configs:
      if cls._matches_builder(builder_config, locations):
        yield RequiredBuild.from_v2_name(
            builder_config.name,
            disable_reuse=builder_config.disable_reuse)

  @classmethod
  def _yield_owner_based_builders(cls, builders_configs,
                                  is_owner_in_group):
    """Yields RequiredBuild objects for builders conditioned in matching
    CL owner.
    """
    for builder_config in builders_configs:
      assert builder_config.owner_whitelist_group
      for group in builder_config.owner_whitelist_group:
        if is_owner_in_group(group):
          yield RequiredBuild.from_v2_name(
              builder_config.name,
              disable_reuse=builder_config.disable_reuse)
          break

  @classmethod
  def _yield_triggerable(cls, roots, triggered_by):
    """Yields RequiredBuild objects given builders partitioned into roots
    (without triggered_by) and trigger_by builds.

    Assumes that all triggered_by builders can actually be triggered directly or
    indirectly by triggering roots.
    """
    # We must process builders in topological order of their triggering chain
    # because triggered_by field must contain a reference to RequiredBuild of
    # a parent.
    triggers_by_name = collections.defaultdict(list)
    for builder_config in triggered_by:
      triggers_by_name[builder_config.triggered_by].append(builder_config)
    q = []  # list of tuples of (builder_config, RequiredBuild).
    for r in roots:
      rb = RequiredBuild.from_v2_name(r.name, disable_reuse=r.disable_reuse)
      q.append((r, rb))
    while q:
      parent_config, parent_rb = q.pop()
      yield parent_rb
      for builder_config in triggers_by_name.pop(parent_config.name, []):
        # TODO(tandrii): s/AssertionError/<Proper>ExceptionClass
        assert builder_config.triggered_by
        assert not builder_config.disable_reuse  # only roots can disable re-use
        rb = RequiredBuild.from_v2_name(
            builder_config.name,
            triggered_by=parent_rb,
            disable_reuse=builder_config.disable_reuse)
        q.append((builder_config, rb))
    # TODO(tandrii): s/AssertionError/<Proper>ExceptionClass
    assert not triggers_by_name, (
        'Bad config: unsatisfiable triggered_by builders: [%s]' %
        ', '.join(sorted(b.name for b in itertools.chain(
              *triggers_by_name.values()))))

  @classmethod
  def _yield_from_equivalent_builders(
      cls, builders_configs, choose_equivalent_builder):
    for builder in builders_configs:
      assert builder.HasField('equivalent_to')
      main = RequiredBuild.from_v2_name(
          builder.name, disable_reuse=builder.disable_reuse)
      equi = RequiredBuild.from_v2_name(
          builder.equivalent_to.name, disable_reuse=builder.disable_reuse)
      rb = choose_equivalent_builder(builder.equivalent_to, main, equi)
      assert rb in (main, equi)
      yield RequiredBuild(rb.bucket_name, rb.builder_name,
                          equivalent_to=equi if rb == main else main,
                          disable_reuse=builder.disable_reuse)

  @classmethod
  def _yield_experimental_builders(cls, builders_configs, should_experiment):
    for builder_config in builders_configs:
      assert builder_config.experiment_percentage > 0
      if should_experiment(builder_config):
        yield RequiredBuild.from_v2_name(
            builder_config.name, disable_reuse=builder_config.disable_reuse)

  @classmethod
  def from_verifier_config(cls, config, locations=None,
                           should_experiment=None,
                           choose_equivalent_builder=None,
                           is_owner_in_group=None):
    """Returns RequiredBuildSet given verifier config.

    While this function allows processing experimental and other builders
    from config at the same time, it actually shouldn't be in practice
    because experimental and non-experimental verifiers should
    use separate Requirements.

    Args:
      cls: class to construct
      config: (cq_pb2.Verifiers.Tryjob)
      locations: list of touched locations.
      should_experiment: function or None
        If None, no experimental builders will be selected.
        Else, must be a function deciding whether to experiment.
          Args:
            config: cq_pb2.Verifiers.Tryjob.Builder with
              experiment_percentage field.
          Returns:
            True if builder should be used, False otherwise.
      choose_equivalent_builder: function or None
        If None, default function always choosing main builder is used.
        Else, must be a function choosing between two RequiredBuilds.
          Args:
            config: cq_pb2.Verifiers.Tryjob.EquivalentTo
            main: (RequiredBuild) the main builder to be chosen by default
            equi: (RequiredBuild) the builder defined by equivalent_to section
          Returns:
            either `main` or `equi` argument.
      is_owner_in_group: function or None.
        If None, owner_whitelist_group argument in config will be ignored.
        Else, must be a function that returns true if CL owner is a member of
        the passed group.
          Args:
            group: Group to check membership in.
          Returns:
            True if the CL owner is a member of the group, false otherwise.
    Returns:
      set(RequiredBuild)
    """
    assert isinstance(config, cq_pb2.Verifiers.Tryjob)
    partition = cls._partition_bucket_builders(config)
    # Note that equivalent builders are currently not allowed to be
    # part of triggering chain so that we can simply process them below
    # without caring about triggered_by references.
    rbs_normal = set(cls._yield_triggerable(
        partition.remaining, partition.triggered_by))
    rbs_equi = set(cls._yield_from_equivalent_builders(
        partition.equivalent_to,
        choose_equivalent_builder or (lambda _, main, __: main)))
    rbs_exp = set(cls._yield_experimental_builders(
        partition.experiment_percentage,
        should_experiment or (lambda _: False)))
    rbs_path = set(cls._yield_location_based_builders(
        partition.location_regexp, locations or []))
    rbs_owners_based = set(cls._yield_owner_based_builders(
        partition.owner_whitelist_group, is_owner_in_group))

    for a, b in itertools.combinations(
        [rbs_normal, rbs_equi, rbs_exp, rbs_path, rbs_owners_based],
        2):
      assert a.isdisjoint(b), 'Bad config: aliased [%s]' % (
          RequiredBuild.format_many(a & b))
    return cls(rbs_normal | rbs_equi | rbs_exp | rbs_path |
               rbs_owners_based)

  def __init__(self, required_builds_iterable=None):
    self._rbs = frozenset(required_builds_iterable or [])
    self._direct = frozenset(rb for rb in self._rbs if rb.triggered_by is None)
    self._indirect = frozenset(self._rbs.difference(self._direct))
    # RequiredBuild -> which [RequiredBuild] it triggers.
    self._triggers_map = collections.defaultdict(set)
    for rb in self._indirect:
      self._triggers_map[rb.triggered_by].add(rb)
    self._by_bucket_and_builder = {}
    for rb in self._rbs:
      keys = [(rb.bucket_name, rb.builder_name)]
      if rb.equivalent_to:
        # Searching by equivalent builder will return the main RequiredBuild.
        # This allows `summarize_all_builds` to combine builds of main and
        # equivalent_to builders as corresponding to main RequiredBuild.
        keys.append((rb.equivalent_to.bucket_name,
                     rb.equivalent_to.builder_name))
      for key in keys:
        assert key not in self._by_bucket_and_builder, (
            'Aliased builders %s and %s' %
            (rb, self._by_bucket_and_builder[key]))
        self._by_bucket_and_builder[key] = rb

  def get_bucket_names(self):
    """Returns sorted list of bucket names spanning all required builds."""
    return sorted(set(bucket for bucket, _ in self._by_bucket_and_builder))

  def get_directly_triggerable(self):
    """Returns subset of required builds which should be triggered by CQ."""
    return self._direct

  def get_indirectly_triggered(self):
    """Returns subset of required builds which are triggered by parent build.

    These builds should not be triggered by CQ.
    """
    return self._indirect

  def get_triggered_by(self, parent):
    """Returns subset of required builds which are immediate children of given
    parent, which itself must be in this RequiredBuildSet.
    """
    assert isinstance(parent, RequiredBuild)
    assert parent in self
    return frozenset(self._triggers_map.get(parent, []))

  def get_satisfied_by(self, parents):
    """Returns a subset of required builds which are satisfied by triggering
    directly or indirectly by given parents.
    """
    q = set(parents)
    assert not q.difference(self._rbs), 'some parents are not in this buildset'
    descendants = set()
    while q:
      rb = q.pop()
      if rb in descendants:
        # Escape hatch in case provided parents actually contained a parent and
        # child triggered by the parent.
        continue
      descendants.add(rb)
      q = q | self.get_triggered_by(rb)
    return descendants

  def reduce_to_unsatisfied(self, satisfied_required_builds):
    """Computes new RequiredBuildSet which remains to be satisfied.

    Args:
      satisfied_required_builds: (iterable of RequiredBuilds)
        All RequiredBuild which are triggerable by satisfied_required_builds are
        thus implicitly assumed to be satisfied as well.

    Returns:
      new RequiredBuildSet instance.
    """
    satisfied_expanded = self.get_satisfied_by(satisfied_required_builds)
    return RequiredBuildSet(self._rbs.difference(satisfied_expanded))

  def search(self, bucket_name, builder_name):
    """Search for RequiredBuild by bucket and builder names.

    Returns a RequiredBuild if found else None.
    """
    return self._by_bucket_and_builder.get((bucket_name, builder_name), None)

  # Pythonic convenience methods.

  def __eq__(self, other):
    if not isinstance(other, RequiredBuildSet):
      return False
    return self._rbs == other._rbs

  def __iter__(self):
    return iter(self._rbs)

  def __len__(self):
    return len(self._rbs)

  def __nonzero__(self):
    return bool(self._rbs)

  def __contains__(self, key):
    if isinstance(key, RequiredBuild):
      key = (key.bucket_name, key.builder_name)
    assert len(key) == 2
    assert all(isinstance(x, basestring) for x in key)
    return self.search(*key) is not None

  def __repr__(self):
    return 'RequiredBuildSet(%s)' % RequiredBuild.format_many(self._rbs,
                                                              label='builds')


class Requirement(RequiredBuildSet):
  """Immutable object containing RequiredBuildSet and metadata for an attempt.

  Requirement is custom if and only if attempt description specified trybots
  not already referenced in verifier config.
  """

  def __init__(self, from_config=None, custom=None,
               is_no_try=False, is_no_presubmit=False):
    from_config = frozenset(from_config or [])
    custom = set(custom or [])
    for rb in custom:
      # Custom builders must not have triggered_by or equivalent_to fields.
      assert rb.triggered_by is None and rb.equivalent_to is None
    # Remove from custom builders which are already in from_config, including
    # equivalent_to builders if any.
    for rb in from_config:
      for b in [RequiredBuild(rb.bucket_name, rb.builder_name),
                rb.equivalent_to]:
        custom.discard(b)

    skipped = set()
    builders = set()
    for b in (from_config | custom):
      # TODO(tandrii): No-Try and No-Presubmit directives need revisiting
      # given new disable_reuse flag. Right now, disable_reuse==True is the same
      # as presubmit builder, but it will not be guaranteed once clients use v2
      # cq.cfg exclusively.
      # assert isinstance(b, RequiredBuild), '%s %r' % (type(b), b)
      if is_no_try and not b.disable_reuse:
        skipped.add(b)
      elif is_no_presubmit and b.disable_reuse:
        skipped.add(b)
      else:
        builders.add(b)

    super(Requirement, self).__init__(builders)
    self._is_no_try = is_no_try
    self._is_no_presubmit = is_no_presubmit
    self._from_config = frozenset(from_config)
    self._skipped = frozenset(skipped)
    # Custom if and only if RequiredBuildSet has at least one RequiredBuild not
    # in from_config.
    self._is_custom = bool(self._rbs.difference(from_config))

  @property
  def is_no_try(self):
    return self._is_no_try

  @property
  def is_no_presubmit(self):
    return self._is_no_presubmit

  @property
  def is_custom(self):
    return self._is_custom

  def get_additional_builds(self):
    return self._rbs.difference(self._from_config)

  def get_skipped_builds(self):
    return self._skipped

  def __repr__(self):
    return 'Requirement(custom=%s, no_try=%s, no_presubmit=%s, %s)' % (
        self.is_custom, self.is_no_try, self.is_no_presubmit,
        ('<no builds required>' if not self else
         RequiredBuild.format_many(self._rbs, 'builds')))


class InvalidCQIncludeTrybotsDirective(Exception):
  CORRECT_SYNTAX = ('Correct syntax is "bucket1:bot1,bot2;bucket2:bot3,bot4".')

  def __init__(self, message, subline):
    self.subline = subline
    super(InvalidCQIncludeTrybotsDirective, self).__init__(message)

  def get_human_message(self):
    return '%s in `%s`. %s' % (self.message, self.subline, self.CORRECT_SYNTAX)


def get_cq_include_trybots(description):
  """Returns CQ_INCLUDE_TRYBOTS as RequiredBuildSet.

  Allows multiple CQ_INCLUDE_TRYBOTS and CQ-Include-Trybots keys ignoring the
  case. Each directive must have a value line like this:
    bucketX:builder1,builder2;bucketZ:builder3,builder4

  Raises:
    InvalidCQIncludeTrybotsDirective
  """
  included = set()
  for subline in (
    base.get_footer_or_tag_values(description, 'CQ_INCLUDE_TRYBOTS') +
    base.get_footer_or_tag_values(description, 'CQ-Include-Trybots')
  ):
    for bucket_builders in subline.strip().split(';'):
      if not bucket_builders.strip():
        raise InvalidCQIncludeTrybotsDirective(
            'missing bucket and trybuilders', subline)
      parts = bucket_builders.strip().split(':')
      if len(parts) != 2:
        raise InvalidCQIncludeTrybotsDirective(
            'bucket and trybuilders must be separated by :', subline)
      bucket, builders = [s.strip() for s in parts]
      if not bucket:
        raise InvalidCQIncludeTrybotsDirective(
            'bucket must be non-empty', subline)
      builders = [x.strip() for x in builders.split(',') if x.strip()]
      if not builders:
        raise InvalidCQIncludeTrybotsDirective(
            'every bucket must have at least 1 trybuilder', subline)
      for builder in builders:
        included.add(RequiredBuild(bucket, builder))
  return RequiredBuildSet(included)


def compute_requirement(config, attempt, should_experiment=None,
                        choose_equivalent_builder=None,
                        is_owner_in_group=None):
  """Computes Requirement for a given attempt and verifier config.

  Args:
    config: A cq_pb2.Verifiers.Tryjob config.
    attempt: The attempt.
    should_experiment: function or None.
      If None, no experimental builders will be selected.
      Else, must be a function deciding whether to experiment.
        Args:
          config: cq_pb2.Verifiers.Tryjob.Builder with
            experiment_percentage field.
        Returns:
          True if builder should be used, False otherwise.
    choose_equivalent_builder: function or None
      If None, default function always choosing main builder is used.
      Else, must be a function choosing between two RequiredBuilds.
        Args:
          config: cq_pb2.Verifiers.Tryjob.EquivalentTo
          main: (RequiredBuild) the main builder to be chosen by default
          equi: (RequiredBuild) the builder defined by equivalent_to section
        Returns:
          either `main` or `equi` argument.
     is_owner_in_group: function or None.
       If None, owner_whitelist_group argument in config will be ignored.
       Else, must be a function that returns true if CL owner is a member of
       the passed group.
         Args:
           group: Group to check membership in.
         Returns:
           True if the CL owner is a member of the group, false otherwise.

  Returns:
    (Requirement, error)
  Raises:
    InvalidCQIncludeTrybotsDirective
    propagates whatever is raised by given functions.
  """
  # As for now, only experimental verifier specifies this, and experimental
  # verifier needs only experimental builders, in which case processing
  # CQ_INCLUDE_TRYBOTS shouldn't be done.
  if not should_experiment:
    custom = get_cq_include_trybots(attempt.description)
  else:
    custom = None

  if (choose_equivalent_builder is not None and
      base.should_skip_equivalent_builders(attempt)):
    logging.warn('%s manually opts out from equivalent builders', attempt)
    choose_equivalent_builder = None

  from_config = RequiredBuildSet.from_verifier_config(
      config, attempt.locations, should_experiment,
      choose_equivalent_builder, is_owner_in_group)
  return Requirement(from_config, custom,
                     is_no_try=base.should_skip_try_job(attempt),
                     is_no_presubmit=base.should_skip_presubmit(attempt))


class Job(object):
  """Represents a job summary based on multiple tries of the same builder.
  """
  class States(enum.Enum):
    NOT_TRIGGERED = 'JOB_NOT_TRIGGERED'
    PENDING = 'JOB_PENDING'
    RUNNING = 'JOB_RUNNING'
    SUCCEEDED = 'JOB_SUCCEEDED'
    FAILED = 'JOB_FAILED'
    TIMED_OUT = 'JOB_TIMED_OUT'

  NOT_TRIGGERED = States.NOT_TRIGGERED
  PENDING = States.PENDING
  RUNNING = States.RUNNING
  SUCCEEDED = States.SUCCEEDED
  FAILED = States.FAILED
  TIMED_OUT = States.TIMED_OUT

  def __init__(self, state=States.NOT_TRIGGERED, quota=None, builds=None,
               prev_builds=None, do_not_retry=False):
    """Constructor.

    Args:
      state (enum): job summary state.
      quota (int):  consumed retry quota for JOB_FAILED state.
      builds (list): builds that contributed to the state.
      prev_builds (list): builds that were retried.
      do_not_retry (boolean): Whether a job should be retried when it fails.
    """
    self.state = state
    self.quota = quota or 0
    self.builds = builds if builds is not None else []
    self.prev_builds = prev_builds if prev_builds is not None else []
    self.do_not_retry = do_not_retry

  def get_build_ids_set(self):
    return frozenset(int(b['build_id']) for b in self.builds)

  def get_prev_build_ids_set(self):
    return frozenset(int(b['build_id']) for b in self.prev_builds)

  def __repr__(self):
    params = ['state=%s' % self.state.value, 'quota=%d' % self.quota]
    return 'JobState(%s)' % ', '.join(params)

  def __eq__(self, other):
    """Equality ignores builds, since those are FYI."""
    if not isinstance(other, Job):
      return False
    return self.state == other.state and self.quota == other.quota

  def __ne__(self, other):
    # Yes, Python needs a separate one from __eq__.
    return not (self == other)


def filter_by_time(results, created_after_ts):
  """Filter try job results based on their creation time.

  Args:
    results (list): list of builds.
    timestamp (datetime): Filter results that are no older than the timestamp.
  Returns:
    List of matching results.
  """
  def generator():
    for result in results:
      if result['created_ts'] < created_after_ts:
        continue
      yield result

  return sorted(generator(), key=lambda x: x['created_ts'])


def filter_by_state(results, state, match=True):
  """Filter try job results based on their result.

  Args:
    results (list): list of builds from buildbucket augmented with job_state.
    state (Job): the job state to match.
    match (bool): returns all results that match state if true, else returns
                  all results that don't match state.
  Returns:
    List of matching results.
  """
  def generator():
    for result in results:
      if match == (result['job_state'].state != state):
        continue
      yield result

  return sorted(generator(), key=lambda r: r.get('build_id'))


def _job_state_from_build_summary(build_summary, failure_hashes, retry_config):
  """Helper function to derive Job from a BuildSummary."""
  # Earliest start time for a pending job to still be considered pending.
  state = build_summary['state']
  quota = None
  do_not_retry = build_summary.get('do_not_retry', False)
  if state == Job.TIMED_OUT:
    quota = retry_config.timeout_weight
  elif state == Job.FAILED:
    transient_failure = False
    build_properties = build_summary.get('build_properties', {})
    if build_properties.get('failure_type') == TRANSIENT_FAILURE:
      transient_failure = True
    else:
      failure_hash = build_properties.get('failure_hash')
      if (failure_hash and
          failure_hashes.get(failure_hash, 0) <=
              TRANSIENT_FAILURE_HASH_THRESHOLD):
        transient_failure = True

    if transient_failure:
      quota = retry_config.transient_failure_weight
    else:
      quota = retry_config.failure_weight

  return Job(state, quota, builds=[build_summary], do_not_retry=do_not_retry)


def _job_state_from_builds(state, builds, quota=None, prev_builds=None):
  """Helper function to construct a Job influenced by ``builds``.

  The assumption is that all the ``builds`` have contributed
  to a parent build's state (which is one of the builds), while all of the
  ``prev_builds`` are builds that were retried and disregarded.
  All the builds are expected to have job_state key.
  """
  contributing_builds = []
  do_not_retry = True
  for build in builds:
    contributing_builds.extend(build['job_state'].builds)

    if build.get('do_not_retry', False) is False:
      do_not_retry = False

  uncontributing_builds = []
  for build in prev_builds or []:
    uncontributing_builds.extend(build['job_state'].builds)
  return Job(state, quota=quota, builds=contributing_builds,
             prev_builds=uncontributing_builds, do_not_retry=do_not_retry)


def job_from_builder_summary(build_summaries, start_time):
  """Compute job state for a single builder.

  Looks at all the builds in the ``results`` (assumed to be for this builder)
  and summarizes their Job's into a single Job value.
  In particular, it is assumed that all the child builds and all the
  timeouts are already taken into account in each build's Job.

  Args:
    build_summaries (list): a list of BuildSummaries annotated with Job.
    start_time (datetime): start time of the current CQ attempt.

  Returns:
    Job.
  """
  # Filter out builds from previous attempts.
  attempt_builds = filter_by_time(build_summaries, start_time)

  # Compute quota based on all builds from the current attempt, otherwise a
  # build that has failed in an earlier attempt more times than retry quota
  # would prevent us from retrying this build in the current attempt.
  quota = 0
  for r in attempt_builds:
    if r['job_state'].quota:
      quota += r['job_state'].quota

  # We report builder as succeeded if any build is green even if scheduled as
  # part of an earlier attempt.
  succeded_builds = filter_by_state(build_summaries, Job.SUCCEEDED)
  if succeded_builds:
    # Also record any non-succeeded builds in this attempt.
    other_builds = filter_by_state(attempt_builds, Job.SUCCEEDED, match=False)
    return _job_state_from_builds(
        Job.SUCCEEDED, succeded_builds, quota, prev_builds=other_builds)

  # Some builds may have been triggered in earlier attempts and still be running
  # or pending in the current attempt. Despite the fact that they were triggered
  # in an earlier attempt, we still consider them in the current attempt since
  # their timestamp will be updated once they are finished and therefore will
  # make them belong to the current attempt.
  running_builds = filter_by_state(build_summaries, Job.RUNNING)
  if running_builds:
    return _job_state_from_builds(Job.RUNNING, running_builds, quota)

  pending_builds = filter_by_state(build_summaries, Job.PENDING)
  if pending_builds:
    return _job_state_from_builds(Job.PENDING, pending_builds, quota)

  # For timeouts and failures we consider builds scheduled in current attempt
  # only, otherwise CQ would not retry such builds after CQ bit is re-checked.
  if filter_by_state(attempt_builds, Job.TIMED_OUT):
    return _job_state_from_builds(Job.TIMED_OUT, attempt_builds, quota)

  if filter_by_state(attempt_builds, Job.FAILED):
    return _job_state_from_builds(Job.FAILED, attempt_builds, quota)

  return Job(Job.NOT_TRIGGERED, quota=quota)


# Used for testing only, but kept here to reuse code in various test files.
def _aggregate_try_job_results(individual_results):
  # Aggregate results by builder.
  job_results = {}
  for result in individual_results:
    builder = (result['bucket'], result['builder'])
    job_results.setdefault(builder, []).append(result)
  return job_results


def get_child_builds(parent_result, req_build_set, build_summaries_by_builder):
  """Given a specific build, find builds that it triggered.

  Args:
    parent_result (dict): parent build result from buildbucket.
    req_build_set (RequiredBuildSet): which builds to care for.
    build_summaries_by_builder (dict): (bucket, builder) to build summaries, as
      generated by fetch_try_jobs.

  Returns:
    child_builds (dict): a map of expected child builder names to builds.
      If a certain child build is not yet present, its builds is an empty list.
  """
  parent = req_build_set.search(
      parent_result['bucket'], parent_result['builder'])
  if not parent:
    return {}
  parent_props = parent_result['build_properties']
  try:
    children_ids = set(map(int, parent_props.get('triggered_build_ids', [])))
  except (ValueError, TypeError):
    # TODO(tandrii): these errors should be surfaced somehow to project
    # infrastructure owners. At the very least, maybe by failing attempt
    logging.warn(
        'Parent builder %d has invalid triggered_build_ids value %r',
        parent_result['build_id'], parent_props.get('triggered_build_ids'))
    return {}
  # TODO(tandrii): this should be indexed by full bucket + builder name, not
  # just builder_name, otherwise there may be collisions.
  ret = {}
  for child in req_build_set.get_triggered_by(parent):
    bs = []
    for child_result in build_summaries_by_builder.get(
        (child.bucket_name, child.builder_name), []):
      if child_result['build_id'] in children_ids:
        bs.append(child_result)
    ret[child.builder_name] = bs
    if len(bs) > 1:
      logging.warn(
          '>1 child build triggered for a single builder %s: %s',
          child.builder_name, [b['build_id'] for b in bs])

  # Perform diagnosis to assist in debugging complicated issues arising from
  # parent -> child builds.
  if parent_result['state'] != Job.States.SUCCEEDED:
    return ret
  # SUCCEEDED parent's children_ids must be complete,
  lacking = [name for name, bs in ret.iteritems() if not bs]
  if not lacking:
    return ret
  if len(ret) > len(children_ids):
    # If parent buld is finished, but has no property set or it has too few
    # items inside, that's a very likely bug somewhere, eiher in recipe or in
    # LUCI stack. See https://crbug.com/927129#c27 for one such example.
    logging.warn(
        'parent %s triggered too few children %s: %s builders have 0 builds',
        parent_result['build_id'], sorted(children_ids), sorted(lacking))
    errors.report_error_to_mon('insufficient triggered_build_ids')
    # TODO(tandrii): surprisingly, this case is covered by tests,
    # but this was never meant to be covered, so some existing tests are just
    # wrong.
    return ret
  # This is unexpected because once triggered, these jobs should be visible to
  # CQ. This can happen if ACLs are wrong and CQ can't see these jobs,
  # OR if something went wrong in buildbucket incl. someone wiping out builds
  # from its datastore.
  errors.report_error_to_mon('not yet visible triggered_build_ids')
  logging.error(
      'parent %s triggered %s, but %s builders have 0 builds',
      parent_result['build_id'], sorted(children_ids), sorted(lacking))
  # TODO(tandrii): surprisingly, this case is covered by tests,
  # but this was never meant to be covered, so some existing tests are just
  # wrong.
  return ret


def _get_failure_hashes(builds):
  """Returns a collections.Counter of failure hashes collected from |builds|."""
  def yielder():
    for build in builds:
      failure_hash = build.get('build_properties', {}).get('failure_hash')
      if failure_hash:
        yield failure_hash
  return collections.Counter(yielder())


def job_from_build_summary(
    build_summary, build_summaries_by_builder, req_build_set, current_time,
    retry_config, failure_hashes_per_builder, parent_build_summary=None):
  """Compute a BuildSummary's Job, accounting for its triggered builds.

  Args:
    build_summary (BuildSummary): summary of build result from buildbucket.
    build_summaries_by_builder (dict): result of fetch_try_jobs, a map from
      (bucket, builder) to the list of BuildSummary objects.
    req_build_set (RequiredBuildSet): which builds to care for.
    start_time (datetime): start time of the current CQ attempt.
    current_time (datetime): the time now.
    retry_config (cq_pb2.Verifiers.Tryjob.RetryConfig):
      retry configuration for tryjobs.
    failure_hashes_per_builder (dict): a collections.Counter of failure hashes
      for each RequiredBuild.
    parent_build_summary (BuildSummary): parent BuildSummary, if any.

  Returns:
    summary (Job): also caches it as 'job_state' value in build_summary.
  """
  # If a child build is not yet posted, it is considered pending
  # since its parent's last update, and is subject to pending timeout.
  # Note, that we only look at a child build if the parent succeeded.
  if not build_summary:
    if not parent_build_summary:
      return Job(Job.NOT_TRIGGERED)
    return Job(Job.PENDING)

  # Return the cached value if it's present.
  if 'job_state' in build_summary and build_summary['job_state']:
    return build_summary['job_state']

  # TODO(tandrii): pass actual RequiredBuild object directly.
  rb = req_build_set.search(build_summary.get('bucket'),
                            build_summary.get('builder'))
  job_state = _job_state_from_build_summary(
      build_summary,
      failure_hashes_per_builder.get(rb, {}),
      retry_config)
  if job_state.state != Job.SUCCEEDED:
    build_summary['job_state'] = job_state
    return job_state

  child_builds = get_child_builds(build_summary, req_build_set,
                                  build_summaries_by_builder)
  child_states = []
  for builds in child_builds.itervalues():
    # Since we're looking for builds matching parent buildnumber,
    # there should be at most one such build_summary per child builder.
    # assert len(builds) <= 1, builds
    child_build = builds[0] if builds else None

    child_states.append(job_from_build_summary(
        child_build, build_summaries_by_builder, req_build_set, current_time,
        retry_config, failure_hashes_per_builder,
        parent_build_summary=build_summary))

  if all(s.state == Job.SUCCEEDED for s in child_states):
    job_state = Job(Job.SUCCEEDED)
  elif any(s.state == Job.TIMED_OUT for s in child_states):
    quota = max(s.quota for s in child_states
                if s.state == Job.TIMED_OUT)
    job_state = Job(Job.TIMED_OUT, quota)
  elif any(s.state == Job.FAILED for s in child_states):
    quota = max(s.quota for s in child_states if s.state == Job.FAILED)
    job_state = Job(Job.FAILED, quota)
  else:
    job_state = Job(Job.RUNNING)

  job_state.builds = list(itertools.chain(
      [build_summary], *(b.builds for b in child_states)))
  build_summary['job_state'] = job_state
  return job_state


def summarize_all_builds(build_summaries_by_builder, req_build_set, start_time,
                         current_time, retry_config):
  """Walk over all builds and compute their summary (Job).

  This function is an end-to-end buildbucket adapter to the TryJobVerifier.
  It takes the raw job results as fetched by fetch_try_jobs(), and
  computes the current state of each (bucket, builder).

  Args:
    build_summaries_by_builder (dict): map of (bucket, builder) to list of
                                       BuildSummary objects.
    req_build_set (RequiredBuildSet): which builds to care for.
    start_time (datetime): start time of the current CQ attempt.
    current_time (datetime): the time now.
    retry_config (cq_pb2.Verifiers.Tryjob.RetryConfig):
      retry configuration for tryjobs.

  Returns:
    job_states (dict): map of (bucket, builder) to Job summary.
      Job summary may contain builds from equivalent builder.
  """
  # TODO(tandrii): job_states keys should be RequiredBuild.
  not_fresh = []
  not_reusable = []
  fresh_build_summaries_per_builder = {}
  for builder, build_summaries in build_summaries_by_builder.iteritems():
    # builder here is (bucket_name, builder_name).
    rb = req_build_set.search(*builder)
    if rb is None:
      # CQ isn't interested in this builder.
      continue
    # If there are no fresh builds, code below expects empty list, enforced by
    # tests which expect a JobState with no builds.
    # This is inconsistent from builders for which no build was ever triggered,
    # which currently end up w/o a job state.
    # TODO(tandrii): fix tests and simplify this code.
    # Note: several `builder`s may map to the same `rb` in case of equivalent
    # builders, so we set empty list only if rb is seen for the first time.
    fresh_build_summaries_per_builder.setdefault(rb, [])
    for bs in build_summaries:
      # TODO(tandrii): categorize these builders earlier, when creating
      # build_summaries objects in the first place.
      if current_time - bs['created_ts'] >= _TRYJOB_STALE_TIMEOUT:
        # Build must be created recently enough for CQ to use it.
        not_fresh.append(int(bs['build_id']))
      elif rb.disable_reuse and bs['created_ts'] < start_time:
        # For builders with disable_reuse, it must also have been created after
        # the start of the current CQ attempt.
        not_reusable.append(int(bs['build_id']))
      else:
        fresh_build_summaries_per_builder[rb].append(bs)

  if not_fresh:
    logging.debug(
        'ignoring %d too old builds (ids: %s)',
        len(not_fresh), sorted(not_fresh))
  if not_reusable:
    logging.debug(
        'ignoring %d builds due to disable_reuse (ids: %s)', len(not_reusable),
        sorted(not_reusable))

  failure_hashes_per_builder = {
      rb: _get_failure_hashes(fresh_build_summaries)
      for rb, fresh_build_summaries in
      fresh_build_summaries_per_builder.iteritems()}

  job_states = {}
  for rb, fresh_build_summaries in (
      fresh_build_summaries_per_builder.iteritems()):
    # Compute Job for each build and cache it in build['job_state'].
    for build_summary in fresh_build_summaries:
      job_from_build_summary(
          build_summary, build_summaries_by_builder, req_build_set,
          current_time, retry_config, failure_hashes_per_builder)
    # Compute overall builder Job based on individual build Jobs.
    job_states[(rb.bucket_name, rb.builder_name)] = job_from_builder_summary(
        fresh_build_summaries, start_time)
  return job_states


class TryjobMetricsMixin(object):
  counter_metric = ts_mon.CounterMetric(
      'commit_queue/try_jobs/triggered',
      'Number of try jobs triggered by CQ.', [
          ts_mon.StringField('type'), # Either "retry" or "trigger".
          ts_mon.StringField('project'),
          ts_mon.StringField('bucket'),
          ts_mon.StringField('builder'),
          ts_mon.BooleanField('experimental')])

  def _report_triggered(self, trigger_build_set, trigger_type, experimental):
    assert trigger_type in ('retry', 'trigger')
    for rb in trigger_build_set.get_directly_triggerable():
      fields = {
        'type': trigger_type,
        'builder': rb.builder_name,
        'experimental': experimental,
      }
      fields.update(self._project_bucket_for_report(rb.bucket_name))
      self.counter_metric.increment(fields)

  @staticmethod
  def _project_bucket_for_report(bucket):
    """Returns fields map for project and bucket.

    For pure LUCI buildbuckets, like luci.chromium.try,
     -> project='chromium', bucket='try'.
    For legacy buildbucket names, typically used by buildbot masters,
     -> project='', bucket='master.tryserver.chromium.linux'.
    """
    if bucket.startswith('luci.'):
      # Buildbucket guarantees that 'luci.'-prefixed buckets
      # are luci.<project>.<short bucket name>
      _, project, bucket = bucket.split('.', 2)
      return {'bucket': bucket, 'project': project}
    else:
      # Legacy: a.b.c -> project/a.b.c,
      # where a.b.c is usually "master.some.name".
      return {'bucket': bucket, 'project': ''}
