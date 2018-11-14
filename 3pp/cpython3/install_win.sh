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

# This is full of .exe shims which don't work correctly unless you put
# python.exe on %PATH% (via a hack in pip_bootstrap.py). Currently (2018/11/12)
# we don't put python.exe on %PATH% for devs, and we don't use these shims on
# bots.
#
# Rather than have a folder full of maybe-broken exes, we remove them here.
#
# However, when https://bitbucket.org/vinay.sajip/simple_launcher/issues/4 is
# fixed, we can stop doing this (but will maybe have to tweak pip_boostrap
# somehow to take advantage of the new syntax).
rm -vrf "$PREFIX/bin/Scripts"
