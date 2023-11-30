# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# setup sets up a server to run in the background and process requests
setup() {
  (timeout 10m "$fleetcostserver" 1>"$td"/server.out 2>"$td"/server.err)&
  printf '%s\n' "$!" >"$td"/serverpid.txt
  trap 'teardown' exit
}

# teardown kills the process
teardown() {
  kill -2 "$(cat -- "$td"/serverpid.txt)"
}
