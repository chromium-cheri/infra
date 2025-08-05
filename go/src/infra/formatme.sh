#!/bin/bash

# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

die() {
        printf '%s\n' "$@" 1>&2
        exit 1
}

which golangci-lint 1>/dev/null || die 'need a golangci-lint'

oldpwd="$PWD"
nominal_self_dir="$(dirname -- "$0")" || die 'failed to determine nominal self dir'
my_basename="$(basename -- "$0")" || die 'failed to get basename'
self="$( cd "$nominal_self_dir" && printf '%s/%s' "$(pwd -P)" "$my_basename" )" || die 'failed to find self'
selfdir="$(dirname -- "$self")" || die 'cannot find own directory'

golangci-lint run --fix ./... || die 'cannot format stuffs'
