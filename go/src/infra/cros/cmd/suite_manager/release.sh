#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
BASEDIR=$(pwd)
echo "Running in $BASEDIR"

echo "Building GO binary"
go build -o "$(pwd)/suite_manager"

echo "Building Docker container"
docker build --tag test .
