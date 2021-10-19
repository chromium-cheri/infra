#!/bin/bash -e

# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

COMMIT_RANGE_START=$1
COMMIT_RANGE_END=$2

if [ -z "$1" ] || [ -z "$2" ]; then
  echo "USAGE: get_commits_info.sh <START_COMMIT> <END_COMMIT>"
  exit 1
fi

COMMIT_RANGE=$(git --no-pager log --pretty=format:"%H" ${COMMIT_RANGE_START}..${COMMIT_RANGE_END} go/src/infra/tools/vpython/)

DEPS_TEMP=$(mktemp)
get-luci-go-commit() {
  git show $1:DEPS > ${DEPS_TEMP}
  gclient getdep --deps-file=${DEPS_TEMP} --revision='infra/go/src/go.chromium.org/luci'
}

COMMIT_PREVIOUS=${COMMIT_RANGE_END}
for COMMIT_CURRENT in ${COMMIT_RANGE}; do
  LUCI_GO_COMMIT_PREVIOUS=$(get-luci-go-commit ${COMMIT_PREVIOUS})
  LUCI_GO_COMMIT_CURRENT=$(get-luci-go-commit ${COMMIT_CURRENT})
  (cd go/src/go.chromium.org/luci && git --no-pager log --pretty=oneline ${LUCI_GO_COMMIT_CURRENT}..${LUCI_GO_COMMIT_PREVIOUS} vpython)
  git --no-pager show -s --pretty=oneline ${COMMIT_CURRENT}
  COMMIT_PREVIOUS=${COMMIT_CURRENT}
done
