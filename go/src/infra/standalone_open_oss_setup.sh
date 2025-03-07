#!/bin/sh

# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

die() {
        printf '%s\n' "$@" 1>&2
        exit 1
}

nominal_self_dir="$(dirname -- "$0")" || die 'failed to determine nominal self dir'
my_basename="$(basename "$0")" || die 'failed to get basename'
self="$( cd "$nominal_self_dir" && printf '%s/%s' "$(pwd -P)" "$my_basename" )" || die 'failed to find self'
selfdir="$(dirname -- "$self")" || die 'cannot find own directory'
td="$(mktemp -d)" || die 'failed to make temporary directory'

cd -P -- "$td" || die 'failed to chdir to temporary directory'

if test -e "$selfdir"/../go.chromium.org; then
        : "do nothing"
else
        die \
"This script will create one directory '$selfdir/../go.chromium.org' outside of the current directory '$selfdir'.

This is necessary to get the replace directives to work. However, this is unexpected behavior for a setup script, so
please make the directory yourself via:

   mkdir -p '"$selfdir"/../go.chromium.org'

The line above is probably correct, except for possible quoting issues if your path contains '.
"
fi

# Check for go.chromium.org/chromiumos/config dependency
if test -f "$selfdir"/../go.chromium.org/chromiumos/config/migration_announcement_template.md; then
        echo 'chromiumos/config Reasonably Unique File™ exists. Nothing to do' 1>&2
else
        test -d "$selfdir"/../go.chromium.org/chromiumos/config/.git && die 'git directory already exists'
        git clone https://chromium.googlesource.com/chromiumos/config || die 'failed to clone chromiumos/.config'
        mkdir -p "$selfdir"/../go.chromium.org/chromiumos || die 'failed to preapre installation directory for git repo'
        mv config "$selfdir"/../go.chromium.org/chromiumos || die 'failed to move config repo'
fi

# Check for go.chromium.org/chromiumos/infra/proto dependency
if test -f "$selfdir"/../go.chromium.org/chromiumos/infra/proto/setup_cipd.sh; then
        echo 'chromiumos/infra/proto Reasonably Unique File™ exists. Nothing to do' 1>&2
else
        test -d "$selfdir"/../go.chromium.org/chromiumos/infra/proto/.git && die 'git directory already exists'
        git clone https://chromium.googlesource.com/chromiumos/infra/proto || die 'failed to clone chromiumos/infra/proto'
        mkdir -p "$selfdir"/../go.chromium.org/chromiumos/infra || die 'failed to prepare installation directory for git repo'
        mv proto "$selfdir"/../go.chromium.org/chromiumos/infra || die 'failed to move config repo'
fi

# Check for luci.go dependency
if test -f "$selfdir"/../go.chromium.org/luci/tools.go; then
        echo 'luci-go Reasonbly Unique File™ exists. Nothing to do' 1>&2
else
        test -d "$selfdir"/../go.chromium.org/luci/.git && die 'git directory already exists'
        git clone https://chromium.googlesource.com/infra/luci/luci-go || die 'failed to clone luci-go'
        # We don't want to place files at go.chromium.org/luci/luci.
        if test -e "$selfdir"/../go.chromium.org/luci; then
                rmdir "$selfdir"/../go.chromium.org/luci || die 'failed to remove luci directory'
        fi
        mv luci-go "$selfdir"/../go.chromium.org/luci || die 'failed to move config repo'
fi
