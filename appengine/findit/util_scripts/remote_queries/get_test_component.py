"""Local test for component, team from flake"""
import os
import sys

# Append paths so that dependencies would work.
_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
_THIRD_PARTY_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir, 'third_party')
_FIRST_PARTY_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir, 'first_party')
sys.path.insert(0, _FINDIT_DIR)
sys.path.insert(0, _THIRD_PARTY_DIR)
sys.path.insert(0, _FIRST_PARTY_DIR)

# Activate script as findit staging.
from local_libs import remote_api
remote_api.EnableRemoteApi(app_id='findit-for-me-staging')

# I don't know why, but gcs needs this system variable to work in a remote
# query.
os.environ['SERVER_SOFTWARE'] = 'remote_api'

from model.flake.detection.flake_occurrence import (
    CQFalseRejectionFlakeOccurrence)
from services.flake_reporting import test_location


def main():
  flake_occurrences = CQFalseRejectionFlakeOccurrence.query().order(
      -CQFalseRejectionFlakeOccurrence.time_happened)
  for flake_occurrence in flake_occurrences:
    component, team = test_location.GetComponentAndTeamForFlakeOccurrence(
        flake_occurrence)
    print(flake_occurrence.build_configuration.legacy_master_name,
          flake_occurrence.build_configuration.luci_builder,
          flake_occurrence.build_configuration.legacy_build_number,
          flake_occurrence.test_name)
    print component, team
    if team != 'Unknown':
      break


if __name__ == '__main__':
  sys.exit(main())
