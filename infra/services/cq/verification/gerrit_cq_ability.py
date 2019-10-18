# Copyright (c) 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Verifies that a user triggering CQ on Gerrit has the right to do so."""
import datetime
import logging
import textwrap

from infra_internal.services.cq import alerts
from infra_internal.services.cq import cria_cache
from infra_internal.services.cq import cros_migration
from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.verification.base import Verifier
from infra_internal.services.cq.verification.base import VerifierState


# How long to cache for the state of Gerrit and chrome infra auth memberships,
# on which verifier bases its decisions.
# See GerritCQAbilityVerifier._update method for more details.
# This must be kept above the gerrit_util.gerrit.CHANGE_INFO_CACHE_DURATION,
# to take advantage of parallel refresh of this cache performed by
# get_candidates call in the beginning of each CQ loop, instead of sequentially
# by this verifier.
_CACHE_DURATION = (
    gerrit_util.CHANGE_INFO_CACHE_DURATION + datetime.timedelta(minutes=1))

# How many consencutive times can a check for a given attempt fail due to RPC
# error before CQ should abort the attempt.
_MAX_CONSECUTIVE_RPC_ERRORS = 10

_VERIFIER_NAME = 'gerrit_cq_ability'

# This is how OWNERS plugin for Gerrit manifests lack of approval.
_MISSING_OWNERS_LABEL = 'Owner-Review-Vote'


class _RPCError(Exception):
  """RPC request failed.

  This class is a wrapper for go-style errors returned by libraries like
  cria_cache.

  The idea behind this class is based on an observation that Python interpreter
  can propagate the errors through the stack so long as they are exceptions.
  """

  def __init__(self, where, error):
    super(_RPCError, self).__init__(where, error)

  def __str__(self):
    return 'Error executing RPC %s: %s' % self.args


def _maybe_negate(what, condition):
  if condition:
    return what
  return 'not ' + what


def _describe(attempt, cl=None, is_committer=None, is_dry_runner=None):
  parts = [
    str(attempt),
  ]
  if cl:
    parts.extend([
      ' CL %s ' % cl,
      'triggered_by %s' % cl.triggered_by,
    ])
    if cl.triggered_by == cl.owner:
      parts.append('CL owner')
    else:
      parts.append(' != CL owner (%s)' % cl.owner)
  else:
    parts.append('CL triggerers: [%s]' %
                 ' '.join(sorted(set(cl.triggered_by for cl in attempt.cls))))

  if is_committer is not None:
    parts.append(_maybe_negate('committer', is_committer))
  if is_dry_runner is not None:
    parts.append(_maybe_negate('dry_runner', is_dry_runner))
  return 'CQAbility [%s]' % ' '.join(parts)


class GerritCQAbilityVerifier(Verifier):
  """Ensures that Gerrit user triggering CQ is allowed to do so.

  While this code is THE source of truth for who/what/how is allowed and not,
  design doc could shed some light behind the choices made:
    go/gerrit-cq-for-contributors
  with the addition of
    go/cq-after-lgtm , which introduced `allow_owner_if_submittable` option.

  Caches/stores transient data between recurrent CQAbility checks.
  """

  def __init__(self, attempt, committer_lists, dry_run_access_lists,
               allow_submit_with_open_deps=False,
               allow_owner_if_submittable=None,
               caching_cria_proxy=None,
               gerrit=None,
               cache_duration=_CACHE_DURATION):
    super(GerritCQAbilityVerifier, self).__init__(
        _VERIFIER_NAME, attempt,
        # Crucially, starts in UNTRUSTED_PROCESSING tier.
        # TryjobVerifier will not start its processing until all other verifiers
        # reach at least VerifierState.PRIVILEGED_PROCESSING.
        VerifierState.UNTRUSTED_PROCESSING)

    assert not isinstance(committer_lists, basestring)
    assert not isinstance(dry_run_access_lists, basestring)
    self._allow_submit_with_open_deps = allow_submit_with_open_deps
    self._allow_owner_if_submittable = allow_owner_if_submittable
    self._cache_duration = cache_duration
    self._caching_cria_proxy = caching_cria_proxy
    self._committer_lists = committer_lists
    self._dry_run_access_lists = dry_run_access_lists or []
    self._gerrit = gerrit

    # State of the verification.

    self._failed_cls = {}  # Attempt's cl -> (fail_type, error message) if any.
    # Counts number of times the _update was aborted due to RPC error
    # since last successful _update.
    self._consecutive_rpc_errors = 0

  @classmethod
  def from_config(cls, config, rpc_clients, attempt):
    # TODO(tandrii): allow config-based customization of error messages.
    return cls(attempt=attempt,
               committer_lists=config.committer_list,
               dry_run_access_lists=config.dry_run_access_list,
               allow_submit_with_open_deps=config.allow_submit_with_open_deps,
               allow_owner_if_submittable=config.allow_owner_if_submittable,
               caching_cria_proxy=rpc_clients.cria,
               gerrit=rpc_clients.code_review)

  def update(self):
    """Checks if CQ run should continue processing an attempt.

    The check is done against the changing state of world, which consists of the
    states of:
      * Gerrit CLs forming the attempt and their dependencies if any
      * membership of triggering user for each CL in committer_list and
        dry_run_access_list.

    This check is expected to be called continuously to react to changes in the
    state of the world. However, for performance reasons of CQ and the systems
    providing this state such as Gerrit, the state of world is cached for a
    short time (see _CACHE_DURATION constant).

    This method sets state as SUCCEEDED if CQ should continue the run.
    Else, it sets state as FAILED, after which check will be forever
    skipped expecting CQ to abort the attempt.

    If this verifier experiences errors while querying the state of world,
    the attempt status is not changed, expecting the next call to succeed.
    """
    if self.state == VerifierState.FAILED:
      logging.warn('%s check has already failed', _describe(self._attempt))
      return
    for cl in self._attempt.cls:
      try:
        self._update_cl(cl)
      except _RPCError as rpc_error:
        return self._fail_attempt_if_too_many_rpc_errors(rpc_error)

    if self._failed_cls:
      return self._fail_attempt()

    # Hack to support gradual CrOS migration to LUCI CQ.
    if self._is_cros_legacy():
      return self._delegate_to_cros_legacy()

    return self._succeed()

  def _fail_attempt(self):
    # Once attempt is marked as failed, *for each CL of the attempt* CQ will
    # remove CQ vote and post the same comment. For better UX:
    #  * if there is just 1 CL, CQ should just report all details in the comment
    #    after CQ+2 removal.
    #  * for >1 CL per attempt, post detailed errors only to relevant CLs
    #    while common comment would just have URLs to the CLs with errors.

    if len(self._attempt.cls) == 1:
      cl = self._attempt.cls[0]
      fail_type, error_message = self._failed_cls[cl]
      logging.info(
          '%s: rejected [%s] %s', _describe(self._attempt, cl), fail_type,
          error_message)
      self._attempt.set_failed_verification(_VERIFIER_NAME, fail_type)
      self._set_state(VerifierState.FAILED, error_message)
      return

    # Choose the first fail_type among CLs as ultimate fail_type.
    # TODO(crbug/804289): with CQ BQ redesign, all fail_types can be reported.
    first_fail_type = None
    for cl in self._attempt.cls:
      if cl not in self._failed_cls:
        continue
      fail_type, error_message = self._failed_cls[cl]
      if first_fail_type is None:
        first_fail_type = fail_type
      logging.info(
          '%s: rejected [%s] %s', _describe(self._attempt, cl), fail_type,
          error_message)
      # TODO(tandrii): do not ignore error, but retry instead.
      cl.add_unique_comment_per_run(
          self._gerrit, error_message, send_email=True)

    common_error_message = (
        'CQ run can\'t continue due to errors on these CLs:\n'
        ' * ' + '\n * '.join(cl.get_url() for cl in sorted(self._failed_cls)))
    self._attempt.set_failed_verification(_VERIFIER_NAME, first_fail_type)
    self._set_state(VerifierState.FAILED, common_error_message)

  def _delegate_to_cros_legacy(self):
    logging.debug('delegating %d CLs to legacy CrOS CQ [LUCI CQ status: %s]',
                  len(self._attempt.cls), self.state)
    # If any CL in the attempt should be processed by legacy CrOS CQ.
    # then neither succeed nor fail but vote on Legacy-Commit-Queue label.
    # Once all CLs in the attempt have such label set, CQ will stop "seeing"
    # this attempt (see `pending_manager.gerrit._partition_cros_legacy`).
    for cl in self._attempt.cls:
      try:
        self._delegate_cl_to_cros_legacy(cl)
      except _RPCError as rpc_error:
        return self._fail_attempt_if_too_many_rpc_errors(rpc_error)

  def _update_cl(self, cl):
    """Re-checks whether CQ should continue on a given CL as a part of the
    current attempt.

    If CQ should stop, changes state to VerifierState.FAILED with
    the appropriate error message, which is a final state.
    Else, ie CQ may continue processing, changes nothing.

    Raises:
      _RPCError on presumably transient errors while querying the world.
    """
    assert self.state != VerifierState.FAILED
    if not self._is_committer(cl.triggered_by):
      # Fail-safe: non committer must be CL owner.
      if cl.triggered_by != cl.owner:
        logging.debug(_describe(self._attempt, cl, is_committer=False))
        return self._fail_cl_neither_committer_nor_owner(cl)
      # Per conclusions from http://crbug.com/692611 + go/cq-after-lgtm, either:
      #  * owner has explicit tryjob access,
      #  * CL has been approved (~LGTMed) according to Gerrit.
      if not self._is_dry_runner(cl.owner):
        if not self._is_configured_after_lgtm(cl):
          return self._fail_cl_owner_without_privileges(cl)
        fresh_ci, approved = self._check_approval(cl.change_info)
        if not approved:
          return self._fail_cl_owner_without_privileges(cl, fresh_ci)

    outofscope_deps = [d for d in cl.dependencies if d.outofscope]
    if outofscope_deps:
      return self._fail_cl_outofscope_deps(cl, outofscope_deps)

    check_open_deps = False
    if self._attempt.is_combine_cls_enabled():
      # This is ensured by CQ config validation.
      assert not self._allow_submit_with_open_deps
      check_open_deps = True
    elif not cl.dry_run and not self._allow_submit_with_open_deps:
      # Some Gerrit native projects like Fuchsia and BoringSSL like test and
      # submit stacks of CLs. This means that some CLs in the middle are
      # untested on their own.
      check_open_deps = True
    if check_open_deps:
      open_deps = self._get_open_dependencies(cl)
      if open_deps:
        return self._fail_cl_open_deps(cl, open_deps)

    if cl.dry_run:
      return self._check_dry_run(cl)

    fresh_ci, approved = self._check_approval(cl.change_info)
    if not approved:
      return self._fail_cl_not_approved_full_run(cl, fresh_ci)

  def _check_dry_run(self, cl):
    """Checks CQAbility for dry run.

    May raise _RPCError.
    """
    assert cl.dry_run
    # Dry runs are allowed with open dependencies, but CQ must ensure that
    # this CL and all open dependencies have trusted code in them.
    if cl.triggered_by == cl.owner and (
        self._is_committer(cl.owner) or self._is_dry_runner(cl.owner)):
      # CQ assumes the code is trusted if this CL was uploaded by committer or
      # dry-runner, who is now triggering CQ dry run on their own CL, and
      # hence implicitly declares trust in this CL and all its dependencies.
      return

    # Either:
    #  * triggered by non-owning committer, who may not be realizing that
    #    the CL may depend on other CLs.
    #  * triggered by CL owner, but who isn't trusted.
    assert cl.triggered_by == cl.owner or self._is_committer(cl.triggered_by)
    # In either case, ensure each of the dependencies is actually approved.
    untrusted_deps = [
        ci for ci in self._get_unapproved_dependencies(cl)
        if not self._is_committer(ci.owner_email)]
    if untrusted_deps:
      return self._fail_cl_need_deps_approval(cl, untrusted_deps)

  def _is_configured_after_lgtm(self, cl):
    Action = cq_pb2.Verifiers.GerritCQAbility
    if self._allow_owner_if_submittable == Action.DRY_RUN:
      return cl.dry_run
    return self._allow_owner_if_submittable == Action.COMMIT

  def _succeed(self):
    logging.debug('%s: granted', _describe(self._attempt))
    self._set_state(VerifierState.SUCCEEDED)
    self._consecutive_rpc_errors = 0

  def _fail_attempt_if_too_many_rpc_errors(self, rpc_error):
    self._consecutive_rpc_errors += 1
    logging.error('%s on %s (%d errors%s)',
                  rpc_error, self._attempt, self._consecutive_rpc_errors,
                  (' since last successful check'
                   if self.state == VerifierState.SUCCEEDED else
                   ', no successful check'))
    if self._consecutive_rpc_errors > _MAX_CONSECUTIVE_RPC_ERRORS:
      alerts.SendAlert(
          subject=('GerritCQAbilityVerifier failed %d consecutive times' %
                   self._consecutive_rpc_errors),
          message='On %s, latest error %s.' % (self._attempt, rpc_error),
          alert_key='GerritCQAbilityVerifier')
      msg = ('CQ experienced an internal error while processing your CL and '
             'the maintainers were notified. Sorry for inconvenience.')
      self._set_state(VerifierState.FAILED, msg)
      self._attempt.set_failed_verification(_VERIFIER_NAME, 'failed-unknown')

  def _fail_cl_not_approved_full_run(self, cl, fresh_ci):
    msg = 'CL %s must be approved before triggering CQ' % cl
    msg = self._explain_not_approved(msg, fresh_ci)
    self._failed_cls[cl] = ('not-approved', msg)

  def _fail_cl_neither_committer_nor_owner(self, cl):
    msg = ('Only full committers, or the CL owner of %s are allowed '
           'to trigger CQ %sruns.' % (cl, 'dry ' if cl.dry_run else ''))
    msg = self._append_groups_info(msg, committers=True)
    self._failed_cls[cl] = ('no-cq-access', msg)

  def _fail_cl_owner_without_privileges(self, cl, fresh_ci=None):
    assert (cl.triggered_by == cl.owner)
    # fresh_ci presence implies lack of approval.
    if self._is_configured_after_lgtm(cl):
      assert not _is_approved_change(fresh_ci)
      msg_not_lgtm = 'the CL is approved'
    else:
      assert fresh_ci is None
      msg_not_lgtm = None
    if self._dry_run_access_lists:
      msg_dryrunners = 'they have tryjob access'
    else:
      msg_dryrunners = None

    msg = 'Only full committers'
    if msg_dryrunners and msg_not_lgtm:
      msg += ' OR the CL owner if %s or %s' % (msg_dryrunners, msg_not_lgtm)
    elif msg_dryrunners or msg_not_lgtm:
      msg += ' OR the CL owner if %s' % (msg_dryrunners or msg_not_lgtm)

    msg += ' are allowed to trigger CQ %sruns.' % ('dry ' if cl.dry_run else '')
    if msg_not_lgtm:
      msg = self._explain_not_approved(msg, fresh_ci)
    msg = self._append_groups_info(msg, committers=True, dryrunners=True)
    self._failed_cls[cl] = ('no-cq-access', msg)

  def _fail_cl_need_deps_approval(self, cl, unapproved_deps):
    assert cl.dry_run
    assert all(isinstance(x, gerrit_util.ChangeInfo) for x in unapproved_deps)
    # Note: even though CQ may have access to the unapproved deps, the user
    # triggering CQ may not. So, we can't give detailed information of what
    # is missing for each unapproved_deps.
    parts = ['CQ dry run on CL %s with dependencies requires ' % cl]
    common = ('have each dependency authored by a committer OR '
              'approved (i.e. have proper votes on required labels, '
              'such as Code-Review, as well as OWNERS approval '
              '(as configured in your Gerrit project))')
    if self._is_committer(cl.owner) or self._is_dry_runner(cl.owner):
      # owner is trusted.
      parts.append(
        'either:\n'
        ' * to be triggered by the owner (user who created the CL), not %s\n'
        ' * or %s\n' % (cl.triggered_by, common))
    else:
      parts.append('to have dependencies lgtm-ed or authored by a committer.\n')
    parts.append(
        'The following CLs lack approval (usually, max Code-Review vote):\n'
        '     * %s' %
        '\n     * '.join(d.get_url() for d in unapproved_deps))
    msg = self._append_groups_info(''.join(parts), committers=True)
    self._failed_cls[cl] = ('unapproved-dependency', msg)

  def _fail_cl_open_deps(self, cl, open_deps):
    if self._attempt.is_combine_cls_enabled():
      msg = textwrap.dedent('''
          CQ run requires all CL dependencies to be either:
          * submitted first, or
          * have CQ+%d vote to be tested (and maybe submitted) with this CL.
          Not yet submitted nor CQ-ed dependencies:
          ''' % (1 if cl.dry_run else 2)).strip()
    else:
      assert not cl.dry_run
      assert not self._allow_submit_with_open_deps
      assert len(self._attempt.cls) == 1
      msg = 'CQ full run requires all CL dependencies to be submitted first.\n'
      # FIXME(tandrii): remove this HACK by either:
      #  * allow customizing errors in CQ config.
      #  * letting GerritCQAbilityVerifier somehow examine all config_groups
      #    (and not just attempt.config_group) to see if any allows combining
      #    CLs.
      # HACK: check if repo belongs to ChromeOS.
      if (self._attempt.cls[0].project.startswith('chromiumos/') or
          self._attempt.cls[0].project.startswith('chromeos/')):
        msg += (
            'Grouping CLs into one CQ attempt is not enabled for `%s` repo.\n' %
            self._attempt.cls[0].project)
      msg += 'Please, re-trigger CQ full run after these CLs are submitted:'

    msg += '\n  %s' % ('\n  '.join(d.get_url() for d in open_deps))
    self._failed_cls[cl] = ('open-dependency', msg)

  def _fail_cl_outofscope_deps(self, cl, outofscope_deps):
    # TODO(tandrii): improve messaging to post error specifically for CL which
    # directly depends on an out of scope dep(s).
    # TODO(tandrii): consider adding more information so long as it doesn't leak
    # possibly internal project and ref names.
    # TODO(tandrii): to avoid leaking a hostname, filter out hostnames not
    # matching those in CQ config.
    msg = ('CL %s depends, possibly transitively, on CLs out of scope '
           'for the current CQ service.\n'
           'Hint: double-check your `CQ-Depend:` lines.\n'
           'Out of scope dependencies:\n'
           '  %s' %
           (cl, '\n  '.join(d.get_url() for d in outofscope_deps)))
    self._failed_cls[cl] = ('outofscope-dependency', msg)

  def _append_groups_info(self, msg, committers=False, dryrunners=False):
    """Adds project group info to error message for human consumption."""
    lines = [msg]
    if committers:
      lines.append('Committers in this project are members of:')
      for g in self._committer_lists:
        lines.append(' * ' + self._caching_cria_proxy.make_group_url(g))
    if dryrunners:
      if self._dry_run_access_lists:
        lines.append('Tryjob access is additionally granted to members of:')
        for g in self._dry_run_access_lists:
          lines.append(' * ' + self._caching_cria_proxy.make_group_url(g))
      else:
        lines.append('This project grants tryjob access only to committers.')
    return '\n'.join(lines)

  def _explain_not_approved(self, msg, fresh_ci):
    assert not fresh_ci.submittable
    assert fresh_ci.status != gerrit_util.ChangeStatus.MERGED
    if fresh_ci.status == gerrit_util.ChangeStatus.ABANDONED:
      return msg + '\nCL is abandoned and should re-opened before CQ-ing'

    missing = fresh_ci.missing_votes_on
    if missing:
      if _MISSING_OWNERS_LABEL in missing:
        missing.remove(_MISSING_OWNERS_LABEL)
        msg += ('\nCL is missing OWNERS approval. Please press the '
                '[FIND OWNERS] button to find reviewers who may approve '
                'your change.')
        if not missing:
          return msg
      plural = 's' if len(missing) > 1 else ''
      return msg + '\nCL is missing the approving vote%s on %s label%s.' % (
          plural, ', '.join(missing), plural)

    not_oks = [r.fallback_text for r in fresh_ci.requirements if not r.ok()]
    if not_oks:
      return msg + '\n%s' % (', '.join(not_oks))

    logging.error(
        'crbug/949188: no missing labels but change not submittable. Raw\n%s',
        fresh_ci.raw_data)
    alerts.SendWarning(
        subject='Gerrit ChangeInfo: no missing labels yet not submittable',
        message='On %s; fresh_ci %s' % (self._attempt, fresh_ci),
        alert_key='no missing labels yet not submittable')  # dedups alerts.
    return msg + '\n' + textwrap.fill('''
        CL is not approved according to Gerrit, but all required labels
        appear approved. Your project and/or CQ may be misconfigured.
        Please, contact maintainers of your project's infrastructure
        and point them to https://crbug.com/949188.
    '''.strip())

  def _is_cros_legacy(self):
    """Returns whether this attempt should be handled by legacy CrOS CQ."""
    return any(cros_migration.is_for_legacy(cl, self._attempt.config_group)
               for cl in self._attempt.cls)

  # Methods that might result in an RPC.

  def _is_committer(self, email):
    try:
      return any(
          self._caching_cria_proxy.is_member(g, email)
          for g in self._committer_lists)
    except Exception as e:
      raise _RPCError('_is_committer', e)

  def _is_dry_runner(self, email):
    try:
      return any(
          self._caching_cria_proxy.is_member(g, email)
          for g in self._dry_run_access_lists)
    except Exception as e:
      raise _RPCError('_is_dry_runner', e)

  def _get_unapproved_dependencies(self, cl):
    """Returns list of gerrit_util.ChangeInfo objects for each not yet
    approved CL on which this CL depends excluding other CLs in current attempt.

    This CL may or may not be approved.
    """
    assert all(not dep.outofscope for dep in cl.dependencies)
    unapproved = []
    for dep in cl.dependencies:
      if self._part_of_attempt(dep):
        continue
      fresh_ci, approved = self._check_approval(dep.details)
      if not approved:
        unapproved.append(fresh_ci)
    return unapproved

  def _get_open_dependencies(self, cl):
    """Returns list of gerrit_util.Dependency objects for each not yet
    submitted CL on which given CL depends excluding other CLs in current
    attempt.
    """
    assert all(not dep.outofscope for dep in cl.dependencies)
    return [dep for dep in cl.dependencies
            if not self._part_of_attempt(dep) and self._is_dep_open(dep)]

  def _part_of_attempt(self, dep):
    """Returns whether dependency is actually among the attempt's CLs."""
    for cl in self._attempt.cls:
      if cl.hostname == dep.hostname and cl.number == dep.number:
        return True
    return False

  def _check_approval(self, ci):
    """Check if CL is approved for submit, regardless of dependencies.

    Args:
      ci (gerrit_util.ChangeInfo): which CL to check.

    Returns:
      tuple of
        gerrit_util.ChangeInfo: latest known to CQ change info.
        bool: whether it is approved.
    """
    assert isinstance(ci, gerrit_util.ChangeInfo), type(ci)
    fresh_ci = self._load_freshest_if_negative(ci, check=_is_approved_change)
    return fresh_ci, _is_approved_change(fresh_ci)

  # Helper RPC methods.

  def _is_dep_open(self, dep):
    """Returns whether given dep is not yet merged.

    Arguments:
      dep (gerrit_util.Dependency): change
    """
    def is_merged(ci):
      if ci is None:
        # A change might have been deleted. However, git commit history-wise,
        # this CL still depends on that other change. Hence, from CQ
        # perspective, this dependency is not yet merged.
        # TODO(tandrii): better message to the user that a rebase is necessary.
        logging.warn('dep %s no longer exists according to Gerrit', dep)
        return False
      return ci.status == gerrit_util.ChangeStatus.MERGED

    freshest = self._load_freshest_if_negative(dep, check=is_merged)
    return not is_merged(freshest)

  def _load_freshest_if_negative(self, ic, check):
    """Runs a check on a change, ensuring negative result was run on freshest
    data.

    First, runs a check on a change_info up to self._cache_duration stale.
    If check result is negative, fetches freshest data from Gerrit and reruns
    the check.

    Motivation:
      False negative causes bad UX by immediately aborting this CQ attempt. So,
      it's better to make 1 extra RPC to fetch freshest data from Gerrit.
      For example, consider this scenario:
        CL is not yet approved
        CQ attempt starts, CQ caches lack of approval, CQ aborts attempt.
        CL approval is granted
        CQ attempt #2 starts -> CQ aborts because of lack of approval
        User of CQ is confused and unhappy.

      OTH, false positives aren't costly, CQ will abort attempt after at most
      self._cache_duration.

    Arguments:
      ic (gerrit_util.IdentifiedChange): change.
      check (callable): a function taking a ChangeInfo and returning boolean.
    Returns:
      gerrit_util.ChangeInfo: latest known to CQ info subject to conditions
        described above.
    Raises:
      _RPCError
    """
    fresh_ci, err = self._gerrit.get_change_details_cached(
        ic, max_cache_age=self._cache_duration)
    if err:
      raise _RPCError('get_change_details_cached', err)
    if check(fresh_ci):
      return fresh_ci
    fresher_ci, err = self._gerrit.get_change_details_ignore_cache(ic)
    if err:
      # It's OK, we'll retry during next CQ loop.
      raise _RPCError('get_change_details_ignore_cache', err)
    return fresher_ci

  def _delegate_cl_to_cros_legacy(self, cl):
    if cros_migration.has_legacy_vote(cl.change_info):
      # Fast no RPC-path.
      return
    change_info = self._load_freshest_if_negative(
        cl.change_info, cros_migration.has_legacy_vote)
    if cros_migration.has_legacy_vote(change_info):
      return
    _, err = self._gerrit.add_labels(
        cl.change_info,
        labels={cros_migration.LEGACY_LABEL: 1},
        notify=gerrit_util.NotifyOptions.NONE)
    # Regardless of error, purge cache and refresh cached change details.
    self._gerrit.get_change_details_purge_cache(cl.change_info)
    if err:
      raise _RPCError('add_legacy_label', err)
    # At this point, CL log looks like this:
    #  (1) user XYZ voted CQ+2 (or CQ+1)
    #  (2) LUCI CQ: 'trying the patch'
    #  (3) LUCI CQ sets LCQ+1
    # TODO(tandrii): maybe add a text comment saying CL was delegated to legacy
    # CQ.


def _is_approved_change(change_info):
  """Checks if given change_info corresponds is approved and ready to land."""
  if change_info is None:
    # CL was deleted or CQ lost access to it. Assume the worst then.
    return False
  # Merged changes are also considered approved (see also
  # `_get_unapproved_dependencies`).
  # Submittable implies that necessary approval votes have been given.
  return ((change_info.status == gerrit_util.ChangeStatus.MERGED)
          or change_info.submittable)
