# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Util functions for flake detection handlers."""

from model.flake.flake import Flake
from model.flake.flake_issue import FlakeIssue
from model.flake.detection.flake_occurrence import (
    CQFalseRejectionFlakeOccurrence)


def GetFlakeInformation(flake, max_occurrence_count, with_occurrences=True):
  """Gets information for a detected flakes.
  Gets occurrences of the flake and the attached monorail issue.

  Args:
    flake(Flake): Flake object for a flaky test.
    max_occurrence_count(int): Maximum number of occurrences to fetch.
    with_occurrences(bool): If the flake must be with occurrences or not.

  Returns:
    flake_dict(dict): A dict of information for the test. Format like:
    {
        'luci_project': 'luci_project',
        'normalized_step_name': 'normalized_step_name',
        'normalized_test_name': 'normalized_test_name',
        'flake_issue_key': 'flake_issue_key',
        'flake_issue': {
            'monorail_project': 'monorail_project',
            'issue_id': 'issue_id',
            'last_updated_time': 'last_updated_time',
            'issue_link': 'issue_link'
        },
        'occurrences': [{
            'build_id': 'build_id',
            'step_name': 'step_name',
            'test_name': 'test_name',
            'build_configuration': {
                'luci_project': 'luci_project',
                'luci_bucket': 'luci_bucket',
                'luci_builder': 'luci_builder',
                'legacy_master_name': 'legacy_master_name',
                'legacy_build_number': 'legacy_build_number'
            },
            'reference_succeeded_build_id': 'reference_succeeded_build_id',
            'time_happened': 'time_happened',
            'time_detected': 'time_detected',
            'gerrit_cl_id': 'gerrit_cl_id'
        }],
    }
  """
  flake_dict = flake.to_dict()

  occurrences = CQFalseRejectionFlakeOccurrence.query(ancestor=flake.key).order(
      -CQFalseRejectionFlakeOccurrence.time_happened).fetch(
          max_occurrence_count)

  if not occurrences and with_occurrences:
    # Flake must be with occurrences, but there is no occurrence, bail out.
    return None

  flake_dict['occurrences'] = [
      occurrence.to_dict() for occurrence in occurrences
  ]

  # JavaScript numbers are always stored as double precision floating point
  # numbers, where the number (the fraction) is stored in bits 0 to 51, the
  # exponent in bits 52 to 62, and the sign in bit 63. So integers are
  # accurate up to 15 digits. To keep the precision of build ids (int 64),
  # convert them to string before rendering HTML pages.
  for occurrence in flake_dict['occurrences']:
    occurrence['build_id'] = str(occurrence['build_id'])
    occurrence['reference_succeeded_build_id'] = str(
        occurrence['reference_succeeded_build_id'])

  if flake.flake_issue_key:
    flake_issue = flake.flake_issue_key.get()
    flake_dict['flake_issue'] = flake_issue.to_dict()
    flake_dict['flake_issue']['issue_link'] = FlakeIssue.GetLinkForIssue(
        flake_issue.monorail_project, flake_issue.issue_id)

  return flake_dict
