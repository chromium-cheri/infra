#!/bin/sh
# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
#
# goapp wrapper for cr-audit-commits.appspot.com
# - set GOPATH to gopath
#
# Usage:
#  $ cd default
#  $ ../goenv.sh goapp serve
#
dir=$(cd $(dirname $0); pwd)
go_appengine_dir=$dir/../../../go_appengine
export GOPATH=$dir/gopath
cmd=$1
shift
$go_appengine_dir/$cmd "$@"
