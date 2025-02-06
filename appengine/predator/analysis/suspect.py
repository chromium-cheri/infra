# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from collections import namedtuple
import re

from libs.gitiles.commit_util import DistanceBetweenLineRanges


# TODO(wrengr): maybe break this into separate unanalyzed suspect,
# and analyzed suspect; so we can distinguish the input to
# ``ChangelistClassifier`` from the output of it (which will amend each
# suspect with extra metadata like the confidence and reasons).
class Suspect(object):
  """A suspected changelog to be classified as a possible ``Culprit``.

  That is, for each ``CrashReport`` the ``Predator.FindCulprit`` method
  receives, it will generate a bunch of these suspects and then inspect
  them to determine the ``Culprit`` it returns.
  """

  def __init__(
      self,
      changelog,
      dep_path,
      confidence=None,
      reasons=None,
      changed_files=None,
      rollback_cl=None,
  ):
    if not isinstance(confidence, (int, float, type(None))):  # pragma: no cover
      raise TypeError(
          'In the ``confidence`` argument to the Suspect constructor, '
          'expected a number or None, but got a %s object instead.'
          % confidence.__class__.__name__
      )
    self.changelog = changelog
    self.dep_path = dep_path
    self.confidence = None if confidence is None else float(confidence)
    self.reasons = reasons
    self.changed_files = changed_files
    self.rollback_cl = rollback_cl

  def ToDict(self):
    return {
        'url': self.changelog.commit_url,
        'review_url': self.changelog.code_review_url,
        'revision': self.changelog.revision,
        'project_path': self.dep_path,
        'author': self.changelog.author.email,
        'time': str(self.changelog.author.time),
        'reasons': self.reasons,
        'changed_files': self.changed_files,
        'confidence': self.confidence,
        'description': self.changelog.message,
        'rollback_cl': self.rollback_cl,
    }

  def ToString(self):
    return str(self.ToDict())

  def ToChangeID(self):
    match = re.search(
        r'Change-Id:\s*(I[a-fA-F0-9]{8,100})\s*', self.changelog.message
    )
    return match.group(1) if match else None

  def ToRevertURL(self, change_number):
    review_url = self.changelog.code_review_url
    if not review_url:
      return None
    # the review_url shares the same prefix as the review_url,
    # except the change number.
    # e.g. https://chromium-review.googlesource.com/c/chromium/src/+/123456
    return review_url.split('+')[0] + '+/' + str(change_number)

  def __str__(self):
    return self.ToString()
