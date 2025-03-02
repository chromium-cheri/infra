#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
# set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

pwd
# ls -l
# ls -l "${DEPS_PREFIX}"

# IFS=: bin_dirs=( ${PATH} )

# for bin_dir in "${bin_dirs[@]}"; do
#   echo "bin_dir: ${bin_dir}"
#   ls -l "${bin_dir}"
# done

ls -l /c/b/s/w/ir/cache/pkgbuild/

cl.exe /c sshbuf.c

# ls -l /c/b/s/w/ir/kitchen-checkout/infra/recipes/recipe_modules/support_3pp/resources/win_support
# ls -l /c/b/s/w/ir/cache/windows_sdk/win_sdk/bin/
# ls -l /c/b/s/w/ir/cache/windows_sdk/VC/Tools/MSVC/
# ls -l /c/Program\ Files

# echo "MSBuild: $(which MSBuild)"
# echo "MSBuild.exe: $(which MSBuild.exe)"
# echo "msbuild: $(which msbuild)"
# echo "msbuild.exe: $(which msbuild.exe)"
# echo "DEVENV: $(which DEVENV)"
# echo "CMake: $(which CMake)"
# echo "NMAKE: $(which NMAKE)"

# powershell -File ./contrib/win32/openssh/OpenSSH-build.ps1 -repolocation $(pwd)

# MSBuild ./contrib/win32/openssh/Win32-OpenSSH.sln /t:Rebuild /p:Platform=x64 /p:Configuration=Release /m /nologo /fl /flp:LogFile=./buildlog.txt

# ls -l