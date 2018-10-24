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

# This module is broken, and seems to reference a non-existent symbol
# at compile time.
SETUP_LOCAL_SKIP=(_testcapi)
SETUP_LOCAL_ATTACH=(
  "$DEPS_PREFIX/lib/libbz2.a"
  "$DEPS_PREFIX/lib/libreadline.a"
  "$DEPS_PREFIX/lib/libpanelw.a"
  "$DEPS_PREFIX/lib/libncursesw.a"
  "$DEPS_PREFIX/lib/libsqlite3.a"
  "$DEPS_PREFIX/lib/libz.a"
  "$DEPS_PREFIX/lib/liblzma.a"
  "$DEPS_PREFIX/lib/libssl.a"
  "$DEPS_PREFIX/lib/libcrypto.a"
)

if [[ $_3PP_PLATFORM == mac* ]]; then
  # Flags gathered from stock Python installation.
  EXTRA_CONFIGURE_ARGS="--with-threads --enable-toolbox-glue"

  # Instruct Mac to prefer ".a" files in earlier library search paths
  # rather than search all of the paths for a ".dylib" and then, failing
  # that, do a second sweep for ".a".
  LDFLAGS="$LDFLAGS -Wl,-search_paths_first"

  export ac_cv_func_getentropy=n
  export ac_cv_func_clock_gettime=n

  # Our builder system is missing X11 headers, so this module does not build.
  SETUP_LOCAL_SKIP+=(_tkinter)
else
  EXTRA_CONFIGURE_ARGS="--with-fpectl --with-dbmliborder=bdb:gdbm"
  # NOTE: This can break building on Mac builder, causing it to freeze
  # during execution.
  #
  # Maybe look into this if we have time later.
  EXTRA_CONFIGURE_ARGS="$EXTRA_CONFIGURE_ARGS --enable-optimizations"

  # TODO(iannucci) This assumes we're building for linux under docker (which is
  # currently true).
  EXTRA_CONFIGURE_ARGS="$EXTRA_CONFIGURE_ARGS --build=x86_64-linux-gnu"

  # The "crypt" module needs to link against glibc's "crypt" function.
  #
  # TODO: Maybe consider implementing a static version using OpenSSL and
  # linking that in instead?
  SETUP_LOCAL_ATTACH+=('crypt::-lcrypt')

  # On Linux, we will statically compile OpenSSL into the binary, since we
  # want to be generally system/library agnostic.
  SETUP_LOCAL_ATTACH+=(
    "$DEPS_PREFIX/lib/libnsl.a"
  )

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
export LDLAST
# Configure our production Python build with our static configuration
# environment and generate our basic platform.
#
# We're going to use our system python interpreter to generate our static module
# list.
./configure --prefix "$PREFIX" --host="$CROSS_TRIPLE" \
  --disable-shared --without-system-ffi --enable-ipv6 \
  --enable-py-version-override="$PY_VERSION" \
  --with-openssl="$DEPS_PREFIX" \
  $EXTRA_CONFIGURE_ARGS

# Generate our "pybuilddir.txt" file. This also generates
# "_sysconfigdata.py" from our current Python, which we need to
# generate our module list, since it includes our "configure_env"'s
# CPPFLAGS, LDFLAGS, etc.
make platform

# Generate our static module list, "Modules/Setup.local". Python
# reads this during build and projects it into its Makefile.
#
# The "python_mod_gen.py" script extracts a list of modules by
# strategically invoking "setup.py", pretending that it's trying to
# build the modules, and capturing their output. It generates a
# "Setup.local" file.
#
# We need to run it with a Python interpreter that is compatible with
# this checkout. Enter the bootstrap interpreter! However, that is
# tailored to the bootstrap interpreter's environment ("bootstrap_dir"),
# not the production one ("checkout_dir"). We use the
# "python_build_bootstrap.py" script to strip that out and reorient
# it to point to our production directory prior to invoking
# "python_mod_gen.py".
#
# This is all a very elaborate (but adaptable) way to not hardcode
# "Setup.local" for each set of platforms that we support.
SETUP_LOCAL_FLAGS=()
for x in "${SETUP_LOCAL_SKIP[@]}"; do
  SETUP_LOCAL_FLAGS+=(--skip "$x")
done
for x in "${SETUP_LOCAL_ATTACH[@]}"; do
  SETUP_LOCAL_FLAGS+=(--attach "$x")
done
cp `which cpython3_bootstrap` ./python.exe
./python.exe -s -S "$SCRIPT_DIR/python_mod_gen.py" \
  --pybuilddir $(cat pybuilddir.txt) \
  --output ./Modules/Setup.local \
  "${SETUP_LOCAL_FLAGS[@]}"

# Build production Python.
make install

# Augment the Python installation.

# Read / augment / write the "ssl.py" module to implement custom SSL
# certificate loading logic.
#
# We do this here instead of "usercustomize.py" because the latter
# isn't propagated when a VirtualEnv is cut.
cat "$SCRIPT_DIR/python_ssl_suffix.py" >> $PREFIX/lib/python*/ssl.py

# TODO: maybe strip python executable?

pip_bootstrap.py "$PREFIX"

# Cleanup!
rm -rf $PREFIX/lib/*.a
rm -rf $PREFIX/lib/python*/test
rm -rf $PREFIX/lib/python*/config
rm -rf $PREFIX/lib/pkgconfig
rm -rf $PREFIX/share
rm $PREFIX/lib/python*/lib-dynload/*.{so,dylib} || true
