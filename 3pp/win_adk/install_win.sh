#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

# By calling powershell we can use Start-Process and pass in -Wait to ensure we
# download all components, otherwise the process forks.
"C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe" "Start-Process -FilePath 'raw_source_0.exe' -ArgumentList '/quiet /layout ${PREFIX}' -Wait"
