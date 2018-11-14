#!/bin/bash
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

install.exe /quiet \
  TargetDir="$(cygpath -w "$PREFIX"/bin)" \
  AssociateFiles=0 \
  PrependPath=0 \
  CompileAll=1 \
  Include_launcher=0 \
  InstallLauncherAllUsers=0 \
  Include_pip=0 \
  Include_tcltk=0 \
  Include_test=0


"$PREFIX/bin/python.exe" $(where pip_bootstrap.py) "$PREFIX/bin"
