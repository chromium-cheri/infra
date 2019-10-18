# coding=utf8
# Copyright (c) 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Defines base classes for attempt change verification classes."""

import collections
import enum
import hashlib
import logging
import re
import struct

from infra_internal.services.cq.utils import git_footers


# TAGS_ARE_LIKE_THIS, While-tHIS-Could-BE-F00ter.
_proper_footer_key_or_tag = re.compile('^[\w\-]+$')


def get_footer_or_tag_values(description, key):
  """Returns list of values for a given footer (Key: xxx) or tag (KEY=xxx).

  Key must be a CQ constant, not a user supplied thing.
  """
  assert _proper_footer_key_or_tag.match(key), 'bad key: `%s`' % key
  values = re.findall(r'^%s=(?P<values>.*)$' % re.escape(key),
                      description, re.IGNORECASE | re.MULTILINE)
  footers = git_footers.parse_footers(description)
  values += footers[git_footers.normalize_name(key)]
  return values


def _match_footer_or_tag(description, key, value):
  """Returns if footer (Key: value) or tag (KEY=value) is in description.

  Key must be a CQ constant, not user supplied thing.
  """
  assert _proper_footer_key_or_tag.match(key)
  if re.search(r'^%s=%s(\s.*)?$' % (re.escape(key), re.escape(value)),
               description, re.IGNORECASE | re.MULTILINE):
    return True
  footers = git_footers.parse_footers(description)
  values = footers[git_footers.normalize_name(key)]
  return bool(values and values[0].lower() == value.lower())


def get_misplaced_footer_directive(description, key):
  """Returns line starting with given key if it is not a footer.

  Returns None otherwise.
  """
  assert _proper_footer_key_or_tag.match(key), 'bad key: `%s`' % key
  footers = git_footers.parse_footers(description)
  if footers[git_footers.normalize_name(key)]:
    return None


  match = re.search(r'^(%s\s*:[^$]*?$)' % re.escape(key), description,
                    re.IGNORECASE | re.MULTILINE)
  return match.group() if match else None


def has_commit_false(cl):
  """Returns true if description contains COMMIT=false."""
  return _match_footer_or_tag(cl.description, 'commit', 'false')

# TODO(tandrii): should_* operating on descriptions must iterate over all CLs in
# an attempt.

def should_skip_equivalent_builders(attempt):
  return (
      _match_footer_or_tag(attempt.description,
                           'NO_EQUIVALENT_BUILDERS', 'true')
      or
      _match_footer_or_tag(attempt.description,
                           'No-Equivalent-Builders', 'true'))


def should_avoid_canceling_tryjobs(attempt_or_cl_or_change_info):
  return _match_footer_or_tag(attempt_or_cl_or_change_info.description,
                              'CQ-Do-Not-Cancel-Tryjobs', 'true')


def should_skip_tree_checks(attempt):
  return (_match_footer_or_tag(attempt.description, 'NOTREECHECKS', 'true') or
          _match_footer_or_tag(attempt.description, 'No-Tree-Checks', 'true'))


def should_skip_try_job(attempt):
  return (_match_footer_or_tag(attempt.description, 'NOTRY', 'true') or
          _match_footer_or_tag(attempt.description, 'No-Try', 'true'))


def should_skip_presubmit(attempt):
  return (_match_footer_or_tag(attempt.description, 'NOPRESUBMIT', 'true') or
          _match_footer_or_tag(attempt.description, 'No-Presubmit', 'true'))


def is_in_experiment(percentage, *criteria):
  assert isinstance(percentage, (int, long, float)), percentage
  assert 0 <= percentage <= 100, percentage
  # Necessary condition is immutable criteria, but having basic types only is
  # sufficient to ensure this.
  assert all(isinstance(c, (int, long, basestring)) for c in criteria), criteria
  s = ''.join(map(str, criteria))
  short = struct.unpack_from('<H', hashlib.sha1(s).digest())[0]
  assert 0 <= short <= 65535
  return percentage * 65535 >= short * 100


@enum.unique
class VerifierState(enum.IntEnum):
  """States of a single verifier during one CQ attempt."""
  # This verifier has succeeded, so far. Not necessarily final state,
  # e.g. the verifier may still be doing re-checking in subsequent
  # Verifier.update() calls, potentially changing its state to FAILED.
  SUCCEEDED = 1

  # This verifier next intends to do privileged checks such as triggering
  # tryjobs.
  PRIVILEGED_PROCESSING = 2

  # This verifier job now is checking trust, ie whether other validations should
  # proceed for this attempt. Used by GerritCQAbilityVerifier and
  # CQLinterVerifier to do checks before TryjobVerifier triggers tryjobs.
  UNTRUSTED_PROCESSING = 3

  # Final state, attempt should be aborted regardless of other verifiers.
  FAILED = 4

  def is_processing(self):
    return self in (VerifierState.PRIVILEGED_PROCESSING,
                    VerifierState.UNTRUSTED_PROCESSING)


class Verified(object):
  """A set of verifications that are for a specific patch."""

  def __init__(self):
    self._verifications = {}

  def add_verification(self, name, v):
    """Adds given verification."""
    assert name not in self._verifications
    self._verifications[name] = v

  def get_verification(self, name):
    """Returns verification with a given name or None if not exists."""
    return self._verifications.get(name)

  def get_state(self):
    """Returns current state.

    Computed as the worst state among all verifications.
    The order from worst to best:
      FAILED, UNTRUSTED_PROCESSING, PRIVILEGED_PROCESSING, SUCCEEDED
    """
    if not self._verifications:
      return VerifierState.UNTRUSTED_PROCESSING
    return max(v.state for v in self._verifications.itervalues())

  def has_reached_privileged_processing(self):
    """Returns whether all verifiers moved to at least PRIVILEGED_PROCESSING."""
    return self.get_state() <= VerifierState.PRIVILEGED_PROCESSING

  def postpone(self):
    """Checks if this item shouldn't be committed right now.

    Call repeatedly until it returns False. This is a potentially slow call so
    only call it when get_state() returns SUCCEEDED.
    """
    return any(v.postpone() for v in self._verifications.itervalues())

  def get_error_message(self):
    """Returns all the error messages concatenated if any."""
    out = (i.error_message for i in self._verifications.itervalues())
    return '\n\n'.join(filter(None, out))

  def why_postpone(self):
    """Returns a string of all the reasons this CL can't be committed yet."""
    why_nots = sorted((k, v.why_postpone())
                      for k, v in self._verifications.iteritems())
    return '\n'.join('%s: %s' % (k, w) for k, w in why_nots if w)


# TODO(tandrii): rename to Verification.
class Verifier(object):
  """A specific verification for a single verified object.

  One time use only.

  A failed state implies error_message is also set.
  """
  def __init__(self, name, attempt,
               state=VerifierState.UNTRUSTED_PROCESSING,
               error_message=None):
    assert name
    assert state in VerifierState
    if state == VerifierState.FAILED:
      assert error_message
    else:
      assert error_message is None
    self.__name = name
    self.__attempt = attempt
    self.__state = state
    self.__error_message = error_message

  @property
  def name(self):
    return self.__name

  @property
  def error_message(self):
    return self.__error_message

  @classmethod
  def from_config(cls, config, rpc_clients, attempt):
    """Used by verification.factory to construct Verifier instances."""
    raise NotImplementedError

  def _set_state(self, new_state, error_message=None):
    """Sets state to new_state and returns whether there was a change."""
    assert new_state in VerifierState
    if new_state == VerifierState.FAILED:
      assert error_message
    else:
      assert self.__state != VerifierState.FAILED
      assert error_message is None
    old = (self.__state, self.__error_message)
    self.__error_message = error_message
    self.__state = new_state
    return old != (new_state, error_message)

  @property
  def state(self):
    return self.__state

  def why_postpone(self):
    if self.postpone():
      return 'Processing'
    return None

  def postpone(self):
    return self.__state.is_processing()

  def update(self):
    """Called repeatedly for incremental verification."""
    raise NotImplementedError()

  @property
  def _attempt(self):
    # For use by descendant classes only.
    return self.__attempt
