#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

CMD="$1"
PUPPET_VERSION='7.25.0'

if [[ "${CMD}" == "latest" ]]; then
   echo "${PUPPET_VERSION}"
   exit 0
fi

if [[ "${CMD}" = "get_url" ]]; then
  echo "{\"url\" : ["
  if [[ $_3PP_PLATFORM == 'mac-amd64' ]]; then
    # 7.9.0 is the latest for 10.14
    echo "  \"https://downloads.puppetlabs.com/mac/puppet7/10.14/x86_64/puppet-agent-7.9.0-1.osx10.14.dmg\","
    # 7.24.0 is the latest for 10.15
    echo "  \"https://downloads.puppetlabs.com/mac/puppet7/10.15/x86_64/puppet-agent-7.24.0-1.osx10.15.dmg\","
    echo "  \"https://downloads.puppetlabs.com/mac/puppet7/11/x86_64/puppet-agent-${PUPPET_VERSION}-1.osx11.dmg\","
    echo "  \"https://downloads.puppetlabs.com/mac/puppet7/12/x86_64/puppet-agent-${PUPPET_VERSION}-1.osx12.dmg\""
  elif [[ $_3PP_PLATFORM == 'mac-arm64' ]]; then
    echo "  \"https://downloads.puppetlabs.com/mac/puppet7/11/arm64/puppet-agent-${PUPPET_VERSION}-1.osx11.dmg\","
    echo "  \"https://downloads.puppetlabs.com/mac/puppet7/12/arm64/puppet-agent-${PUPPET_VERSION}-1.osx12.dmg\""
  fi
  echo " ],"
  echo " \"ext\" : \".dmg\""
  echo "}"
  exit 0
fi
