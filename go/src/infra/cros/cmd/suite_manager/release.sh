#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
BASEDIR=$(pwd)
echo "$BASEDIR"


export COPYTEMPLOCATION="/tmp/infrago"
export COPYTEMPLOCATIONINFRA="/tmp/infrago/infra"
export COPYTEMPLOCATIONCHROMIUM="/tmp/infrago/go.chromium.org"
export DOCKERWORKDIR="./tmpdocker/"
export PROJECTROOT="${BASEDIR}/../../../../"


echo "Copy all files to a tmp location"

echo "Clean tempdir"
rm -rf $COPYTEMPLOCATION

echo "Clean $DOCKERWORKDIR"
rm -rf $DOCKERWORKDIR

echo "making $COPYTEMPLOCATION"
mkdir $COPYTEMPLOCATION

echo "COPY infra/infra/go/src/ to $COPYTEMPLOCATION"
cp -r $PROJECTROOT $COPYTEMPLOCATION

# echo "COPY infra/infra/go/src/go.chromium.org to $COPYTEMPLOCATIONCHROMIUM"
# cp -r $CHROMIUMROOT $COPYTEMPLOCATIONCHROMIUM

echo "COPY $COPYTEMPLOCATION to $DOCKERWORKDIR"
cp -r $COPYTEMPLOCATION $DOCKERWORKDIR

echo "Clean tempdir"
rm -rf $COPYTEMPLOCATION

echo "Building Docker container"
docker build --tag test .