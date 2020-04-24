#!/bin/bash -e
#
# Copyright 2020 The Chromium OS Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
#
# Runs protoc over the protos in this repo to produce generated proto code.
# protoc and protoc-gen-go are already installed in chops go env.

# Regenerate .pb.go files.
find v1 -name '*.pb.go' -exec rm '{}' \;
while read -r dir; do
  ls "$dir"/*.proto > /dev/null 2> /dev/null && cproto "$dir"
done < <(find v1 -type d)