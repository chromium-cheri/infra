#!/bin/bash
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" >/dev/null && pwd )"

# Determine our Python interpreter version. It will use PEP440's "local
# version identifier" to specify a local Python version based on our
# $PATCH_VERSION.
PY_VERSION="$_3PP_VERSION+${_3PP_PATCH_VERSION}"

CFLAGS="-I$DEPS_PREFIX/include"
CPPFLAGS="-I$DEPS_PREFIX/include"
LDFLAGS="-L$DEPS_PREFIX/lib"

export CONFIG_ARGS="--host $CROSS_TRIPLE"

if [[ $_3PP_PLATFORM == mac* ]]; then
  PYTHONEXE=python.exe

  # Flags gathered from stock Python installation.
  EXTRA_CONFIGURE_ARGS="--with-threads --enable-toolbox-glue"

  # Instruct Mac to prefer ".a" files in earlier library search paths
  # rather than search all of the paths for a ".dylib" and then, failing
  # that, do a second sweep for ".a".
  LDFLAGS="$LDFLAGS -Wl,-search_paths_first"

  # On Mac, we want to link as much statically as possible. However, Mac OSX
  # comes with an OpenSSL library that has Mac keychain support built in. In
  # order to have Python's SSL use the system keychain, we must link against the
  # native system OpenSSL libraries!
  #
  # (Note on Linux, the certificate authority is stored as a file, which we can
  # just point Python to; consequently, we compile OpenSSL statically).
  #
  # In order to link against the system OpenSSL dynamic library, we need headers
  # representing that library version. OSX doesn't come with those, so we build
  # and install an equivalent OpenSSL version and include *just its headers* in
  # our SSL module build.
  export ac_cv_func_getentropy=n
  export ac_cv_func_clock_gettime=n

  # On Mac, we want to link against the system OpenSSL libraries.
  #
  # Mac uses "-syslibroot", which takes ownership of library paths that
  # begin with paths matching those in the system library root, which
  # includes "/usr/lib". In order to circumvent this, we will create a
  # symlink to "/usr" called ".../systemusr", then reference it as
  # ".../systemusr/lib".
  rm -f $DEPS_PREFIX/lib/libcrypto.a
  rm -f $DEPS_PREFIX/lib/libssl.a
  ln -s /usr systemusr
  LDFLAGS="$LDFLAGS -L`pwd`/systemusr/lib"
else
  PYTHONEXE=python

  EXTRA_CONFIGURE_ARGS="--with-fpectl --with-dbmliborder=bdb:gdbm"
  # NOTE: This can break building on Mac builder, causing it to freeze
  # during execution.
  #
  # Maybe look into this if we have time later.
  EXTRA_CONFIGURE_ARGS="$EXTRA_CONFIGURE_ARGS --enable-optimizations"

  # TODO(iannucci) This assumes we're building for linux under docker (which is
  # currently true).
  EXTRA_CONFIGURE_ARGS="$EXTRA_CONFIGURE_ARGS --build=x86_64-linux-gnu"

  # On Linux, we need to manually configure the embedded 'libffi' package
  # so the '_ctypes' module can link against it.
  #
  # This mirrors the non-Darwin 'libffi' path in the '_ctypes' code in
  # '//setup.py'.
  mkdir tpp_libffi
  (cd tpp_libffi && ../Modules/_ctypes/libffi/configure --host="$CROSS_TRIPLE")
  CPPFLAGS="$CPPFLAGS -Itpp_libffi -Itpp_libffi/include"

  # On Linux, we need to ensure that most symbols from our static-embedded
  # libraries (notably OpenSSL) don't get exported. If they do, they can
  # conflict with the same libraries from wheels or other dynamically
  # linked sources.
  #
  # This set of symbols was determined by trial, see:
  # - crbug.com/763792
  LDFLAGS="$LDFLAGS -Wl,--version-script=$SCRIPT_DIR/gnu_version_script.txt"

  # Assert blindly that the target distro will have /dev/ptmx and not /dev/ptc.
  # This is likely to be true, since all linuxes that we know of have this
  # configuration.
  export ac_cv_file__dev_ptmx=y
  export ac_cv_file__dev_ptc=n
fi

# Generate our configure script.
autoconf

export LDFLAGS
export CPPFLAGS
# Configure our production Python build with our static configuration
# environment and generate our basic platform.
#
# We're going to use our system python interpreter to generate our static module
# list.
./configure --prefix "$PREFIX" --host="$CROSS_TRIPLE" \
  --disable-shared --without-system-ffi --enable-ipv6 \
  --enable-py-version-override="$PY_VERSION" \
  $EXTRA_CONFIGURE_ARGS

make $PYTHONEXE
cp -a $PYTHONEXE $PREFIX/cpython3_bootstrap
