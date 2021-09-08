#!/bin/bash

# Copyright 2021 The Chromium OS Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -o pipefail

die() {
        1>&2 printf '%s\n' "$@"
        exit 1
}

prpc show localhost:8800 || die 'failed to discover services'

(curl -X POST 'http://localhost:8800/prpc/discovery.Discovery/Describe' --output - | cat -v)|| die 'failed to discover services'

(curl -X POST 'http://localhost:8800/chromeos.karte.Karte/prpc/ListActions' --output - | cat -v) || die 'failed to curl karte prpc'
