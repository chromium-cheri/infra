#!/bin/sh

# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
#
# This script is not a load-bearing wall.
# But it is easier to hack on than go code.

die() {
        1>&2 printf '%s\n' "$@"
        exit 1
}

first() {
        printf '%s' "$1"
}

port="$1"
case "$port" in
        '') die 'choose a port' ;;
        *) : 'do nothing' ;;
esac

dir="$(mktemp -d)" || die 'failed to make tempdir'
dir2="$(mktemp -d)" || die 'failed to make tempdir'
"$(first /usr/lib/postgresql/*/bin/initdb)" "$dir" || die 'failed to init'
echo "port = $port" > "$dir"/postgresql.conf || die 'failed to write conf'
echo "unix_socket_directories = '$dir2'" >> "$dir"/postgresql.conf || die 'failed to write conf'
"$(first /usr/lib/postgresql/*/bin/postgres)" -D "$dir" || die 'failed to init'
