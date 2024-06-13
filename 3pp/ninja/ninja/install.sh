#!/bin/bash
# Copyright 2018 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

README=$(cat <<EOF
Name: ninja
Short Name: ninja
URL: https://github.com/ninja-build/ninja
Version: v0
License: Apache License 2.0
License File: https://github.com/ninja-build/ninja/blob/master/COPYING
Security Critical: no
Shipped: no

Description:
Ninja is a small build system with a focus on speed, and is used to build
this project.

The CIPD packages are built using the 3pp pipeline.
https://chromium.googlesource.com/infra/infra/+/refs/heads/main/3pp/ninja/

Local Modifications:
None
EOF
)

if [[ $_3PP_PLATFORM == mac* ]]; then
  XCODE_SDK_PATH=$(xcrun --show-sdk-path)
  # the min version is configured in mac_sdk.gni
  # https://crrev.com/e840c4b48a861be294f206bd694ebce986ddbb88/build/config/mac/mac_sdk.gni#28
  MACOSX_VERSION_MIN="10.13"
  MACOSX_FLAGS="-isysroot${XCODE_SDK_PATH} -mmacosx-version-min=${MACOSX_VERSION_MIN}"
  CFLAGS="${CFLAGS} ${MACOSX_FLAGS}"
  LDFLAGS="${LDFLAGS} ${MACOSX_FLAGS}"
fi

if [[ $_3PP_TOOL_PLATFORM != $_3PP_PLATFORM ]]; then
  # Cross compiling; rely on `ninja` in $PATH.
  python3 ./configure.py
  ninja -j $(nproc)
  # Can't run tests when cross-compiling.
else
  CFLAGS="${CFLAGS}" LDFLAGS="${LDFLAGS}" cmake -Bbuild-cmake
  cmake --build build-cmake
  cd build-cmake

  if [[ $_3PP_PLATFORM == windows* ]]; then
    # Override the PATH to avoid using posix tools in ninja_test
    PATH="$(cygpath "${SYSTEMROOT}\\System32")" ./ninja_test
  else
    ./ninja_test
  fi
fi

if [[ $_3PP_PLATFORM == windows* ]]; then
  cp ninja.exe "$PREFIX"
else
  cp ninja "$PREFIX"
fi

# Add README.chromium file to the package.
echo $README > "$PREFIX/README.chromium"
