#!/bin/bash
# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

# Get latest release tag through github API
github_latest_release() {
  curl --silent "https://api.github.com/repos/$1/releases/latest" |
    grep '"tag_name":' |
    sed -E 's/.*"([^"]+)".*/\1/'
}

CMD="$1"

latest_grpc_go=$(github_latest_release grpc/grpc-go)

if [[ "${CMD}" == "latest" ]]; then
   echo "${latest_grpc_go}"
   exit 0
fi

if [[ "${CMD}" = "get_url" ]]; then
  echo "{\"url\" : ["
  echo "  \"https://github.com/grpc/grpc-go/archive/refs/tags/${latest_grpc_go}.tar.gz\""
  echo " ],"
  echo " \"ext\" : \".tar.gz\""
  echo "}"
  exit 0
fi
