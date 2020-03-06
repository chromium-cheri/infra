#!/usr/bin/bash

cd /google/src/cloud/benhenry/chops-okrs/google3
teams=( chops-devprod-pmo chrome-infra-workflow chrome-infra-source
        chops-foundation chops-tfs chrome-speed-tooling swarming-team crash-team
        goma-team cros-ci-infra chromeos-build chromeos-test-platform
        chrome-fleet-software chromeos-labs chrome-validation-oncros
        chrome-platform-engprod chrome-media-engprod
        widevine-engprod chrome-browser-core-engprod chrome-brapp-engprod
        chromeos-platform-engprod chromeos-software-engprod
        chromeos-engprod-syd chops-platform-tpgm chrome-sre-ops
      chrome-desktop-engprod chrome-enterprise-engprod
      chrome-mobile-engprod chromeos-engprod)
from=2019Q3
to=2020Q2
cns_cell=vl-d

for team in "${teams[@]}"
do
  team_underscore=${team//-/_}
  fileutil rm -R -f /cns/$cns_cell/home/chops-okrs/okrs/raw/$team_underscore

  blaze run //experimental/users/franklinn/easyokrExport:easyokr_main -- --names $team --from $from --to $to --filename /cns/$cns_cell/home/chops-okrs/okrs/raw/$team_underscore
done

cd

/google/data/ro/teams/plx/plxutil run "_fae020bd_0724_4b43_b5b5_3c24fabeee37"
