#!/bin/bash -e
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

TARGETS=(
  'darwin-amd64'
  'darwin-arm64'
  'linux-amd64'
  'linux-arm64'
  'windows-amd64'
  'windows-arm64'
)

cd "$(cd "$(dirname "$0")" && pwd)"

for target in "${TARGETS[@]}"; do
  GOARCH="$(echo "${target}" | cut -d- -f2)"
  GOOS="$(echo "${target}" | cut -d- -f1)"
  export GOARCH
  export GOOS

  output_name='findswarm'
  if [[ "${GOOS}" == 'windows' ]]; then
    output_name="${output_name}.exe"
  fi

  # Create a temporary directory for this target
  tempdir=$(mktemp -d)

  echo "Building ${target} findswarm in ${tempdir}"
  go build -o "${tempdir}/${output_name}"
  echo "Uploading findswarm/${target} to CIPD..."
  cipd create -in="${tempdir}" \
    -name="infra_internal/labs/tools/findswarm/${target}" \
    -install-mode=copy \
    -ref latest

  echo "Removing ${tempdir}"
  rm -rf "${tempdir}"
done
