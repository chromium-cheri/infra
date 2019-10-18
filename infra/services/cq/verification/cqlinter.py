# coding=utf8
# Copyright (c) 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Early verifier operating purely on CL's state known at CL discovery time.

Among others, detects usage of removed or not yet released features.
See _CHECKS for full list of checks.
"""

import collections
import itertools
import re

import attr

from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.utils import attr_types
from infra_internal.services.cq.utils import cqdepend
from infra_internal.services.cq.verification import base
from infra_internal.services.cq.verification import tryjob_utils


VERIFIER_NAME = 'cqlinter_verifier'

WARNING_PREFIX = 'Your CL may be incorrectly using CQ feature(s)'
ERROR_PREFIX = 'CQ can\'t continue processing your CL'


@attr.s
class CheckResult(object):
  # CL-specific errors and warnigns will be posted via a comment.
  # If present, aborts CQ attempt.
  cl_errors = attr.ib(factory=lambda: collections.defaultdict(list))
  # CL-specific warning. Doesn't abort attempt.
  # Deprecated or likely incorrect usage of a feature.
  cl_warnings = attr.ib(factory=lambda: collections.defaultdict(list))


# Each check function below must return CheckResult, and be registered in _CHECK
# list at the very end.


def _check_buildbot_builder(attempt):
  """Checks for usage of implicit or explicit buildbot tryserver builders.

  BUG: http://crbug.com/617627, https://crbug.com/969885.
  """
  result = CheckResult()
  for cl in attempt.cls:
    try:
      included = tryjob_utils.get_cq_include_trybots(cl.description)
    except tryjob_utils.InvalidCQIncludeTrybotsDirective as error:
      result.cl_errors[cl].append(
          'Failed to parse additional trybots: %s' % error.get_human_message())
      continue
    implicit = set(master for master in included.get_bucket_names()
                   if re.match(r'^tryserver.chromium(\..*)?', master))
    explicit = set(master for master in included.get_bucket_names()
                   if re.match(r'^master\..*', master))
    masters = implicit | explicit
    if not masters:
      continue
    result.cl_errors[cl].append(
        'Buildbot builders are no longer supported in CQ.\n'
        'Please, update your CQ_INCLUDE_TRYBOTS / Cq-Include-Trybots line(s) '
        'with equivalent LUCI builders.\n'
        'For help, contact your project\'s infrastructure maintainers.\n'
        'The following buildbot masters were referenced:\n'
        '  %s\n'
        'For more details, see http://crbug.com/969885.' %
        '\n  '.join(sorted(masters)))
  return result


def _check_metadata_not_in_last_paragraph(attempt):
  """Checks for usage of misplaced metadata keys like No-Try outside of the last
  paragraph.
  """
  result = CheckResult()
  keys = [
    # Note: misplaced CQ-Depend is checked by _check_cq_depend.
    'Cq-Include-Trybots',
    'Cq-Do-Not-Cancel-Tryjobs',
    'No-Equivalent-Builders',
    'No-Presubmit',
    'No-Tree-Checks',
    'No-Try',
  ]
  for key, cl in itertools.product(keys, attempt.cls):
    line = base.get_misplaced_footer_directive(cl.description, key)
    if not line:
      continue
    result.cl_warnings[cl].append(
        '%r should be in the last paragraph of CL description to have effect.\n'
        'If you didn\'t mean to use %s, either delete the line containing it, '
        'or add non-whitespace char in front of the line.\n'
        '\n'
        'For more details, see https://crbug.com/783391\n' % (line, key))
  return result


def _check_no_private_changes_for_full_run(attempt):
  """Checks for sending private changes to CQ.

  BUG: http://crbug.com/863631.
  """
  result = CheckResult()
  for cl in attempt.cls:
    if cl.is_private and not cl.dry_run:
      result.cl_errors[cl].append('\n'.join([
          'Please, change your CL visibility before submitting to CQ.',
          'Gerrit doc on private CLs: ',
          ('  https://gerrit-review.googlesource.com/'
           'Documentation/intro-user.html#private-changes'),
          'Rational for not CQ-ing private changes: https://crbug.com/863631',
      ]))
  return result


def _check_no_empty_changes(attempt):
  """Checks that CL has changed at least 1 file, not just description.

  BUG: http://crbug.com/892462.
  """
  result = CheckResult()
  for cl in attempt.cls:
    if not cl.filenames:
      result.cl_errors[cl].append(
          'Refusing to CQ CL without any modified files')
  return result


def _check_cq_depend_legacy(attempt):
  """Checks that CL doesn't have legacy CQ_DEPEND= lines.

  BUG: http://crbug.com/945884.
  """
  result = CheckResult()
  for cl in attempt.cls:
    for i, l in enumerate(cl.description.splitlines()):
      if not l.strip().upper().startswith('CQ_DEPEND='):
        continue
      result.cl_errors[cl].append(
          ('Line %d: %r uses no longer supported CQ_DEPEND=. '
           'Please, switch to "CQ-Depend: <host>:<cl number>" line '
           'in the last paragraph instead.') % (i, l))
  return result


def _check_cq_depend(attempt):
  """Checks that CL has correct CQ-Depend usage.

  BUG: http://crbug.com/912294.
  """
  def human_message(msg):
    return 'Line %d: %r: %s' % (msg.lineno, msg.badtext, msg.message)

  result = CheckResult()
  for cl in attempt.cls:
    for msg in cqdepend.lint_cq_depend(cl.description):
      if msg.level == 'WARNING':
        result.cl_warnings[cl].append(human_message(msg))
      elif msg.level == 'ERROR':
        result.cl_errors[cl].append(human_message(msg))
  return result


def _check_mode_mismatch(attempt):
  """Checks that CLs of the attempt have the same CQ mode."""
  result = CheckResult()
  if len(attempt.cls) == 1:
    return result

  mode = lambda cl: 'CQ+1' if cl.dry_run else 'CQ+2'
  first_cl = attempt.cls[0]
  for cl in attempt.cls[1:]:
    if cl.dry_run != first_cl.dry_run:
      result.cl_errors[cl].append(
          'this CL\'s %s does not match %s of %s' %
          (mode(cl), mode(first_cl), first_cl))
  return result


def _check_commit_eq_false(attempt):
  """Checks that CL has no COMMIT=FALSE directive in full run.

  BUG: crbug.com/470609 and crbug.com/482913
  """
  result = CheckResult()
  if attempt.mode != attempt.Mode.FULL_RUN:
    return result
  for cl in attempt.cls:
    if base.has_commit_false(cl):
      result.cl_errors[cl].append('full CQ run not allowed with COMMIT=false')
  return result


def _check_emails_are_known(attempt):
  """Checks that each CL in an attempt has an email associated with owner and
  triggerer accounts."""
  result = CheckResult()
  for cl in attempt.cls:
    kinds = []
    if cl.owner is None:
      kinds.append('the CL owner')
    if cl.triggered_by is None:
      kinds.append('the user triggering CQ')
    if kinds:
      kinds = ' and '.join(kinds)
      result.cl_errors[cl].append(
          'CQ requires account of %s to have an associated email.\n'
          'In Gerrit, check emails listed in your account settings page '
          'and make sure "preferred" email is set' % kinds)
  return result


_CHECKS = [
  _check_buildbot_builder,
  _check_metadata_not_in_last_paragraph,
  _check_no_private_changes_for_full_run,
  _check_no_empty_changes,
  _check_cq_depend,
  _check_cq_depend_legacy,
  _check_mode_mismatch,
  _check_commit_eq_false,
  _check_emails_are_known,
]


def _run_checks(attempt):
  results = CheckResult()
  for check in _CHECKS:
    one_result = check(attempt)
    assert isinstance(one_result, CheckResult), type(CheckResult)
    for cl, errors in one_result.cl_errors.iteritems():
      results.cl_errors[cl].extend(errors)
    for cl, warnings in one_result.cl_warnings.iteritems():
      results.cl_warnings[cl].extend(warnings)
  return results


class CQLinterVerifier(base.Verifier):
  """Special verifier to facilitate user-friendly deprecation of CQ features.

  The verifier runs checks from _CHECKS above and depending on severity of
  problems found, either posts a comment or aborts the CQ attempt.
  """
  def __init__(self, code_review, attempt):
    super(CQLinterVerifier, self).__init__(VERIFIER_NAME, attempt)
    self._code_review = code_review

  def update(self):
    """Updates state and error_message properties."""
    if not self.state.is_processing():
      return

    def _format_msg(prefix, messages):
      if not messages:
        return ''
      all_lines = [prefix + ':']
      for msg in sorted(messages):
        lines = msg.splitlines()
        all_lines.append(' * ' + lines[0])
        all_lines.extend('   ' + l for l in lines[1:])
      return '\n'.join(all_lines)

    result = _run_checks(self._attempt)
    # TODO(tandrii): if there is just one CL, post just 1 message.
    # Post per-CL errors/warnings first.
    for cl in self._attempt.cls:
      message = (
          _format_msg(ERROR_PREFIX, result.cl_errors[cl])
          + '\n' +
          _format_msg(WARNING_PREFIX, result.cl_warnings[cl])
      ).strip()
      if message:
        # TODO(tandrii): do not ignore, but retry commenting errors.
        cl.add_unique_comment_per_run(
            self._code_review, message, send_email=True)

    cl_with_errors = [cl for cl, errs in result.cl_errors.iteritems() if errs]
    if cl_with_errors:
      msg = '%s due to errors on these CLs:\n * %s' % (
          ERROR_PREFIX, '\n * '.join(cl.get_url() for cl in cl_with_errors))
      self._set_state(base.VerifierState.FAILED, msg)
      self._attempt.set_failed_verification(VERIFIER_NAME, 'cq-linter')
      return

    self._set_state(base.VerifierState.SUCCEEDED)
    return

  @classmethod
  def from_config(cls, config, rpc_clients, attempt):
    return cls(rpc_clients.code_review, attempt)
