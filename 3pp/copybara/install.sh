#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

ls $DEPS_PREFIX || true
ls $DEPS_PREFIX/include || true
bazel info java-home  || true
echo "JAVA_HOME: $JAVA_HOME" || true
which java || true
echo "PATH: $PATH" || true
# Bazel requires USER to be set (b/254253432)
MY_USER="unused_placeholder_user"
# The source is the GitHub repo: https://github.com/google/copybara
cd copybara
# Build copybara with Bazel and chromium/third_party/jdk
JAVA_HOME=$DEPS_PREFIX USER=$MY_USER bazel build --java_runtime_version=remotejdk_11 //java/com/google/copybara
# The copybara binary file is at bazel-bin/java/com/google/copybara/copybara
cp -r "$(bazel info bazel-bin)/java/com/google/copybara" "$PREFIX"
