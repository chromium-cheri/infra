#!/bin/bash
# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

mkdir grpc-go
tar -xvf raw_source_0.tar.gz -C grpc-go --strip-components=1

cd grpc-go/cmd/protoc-gen-go-grpc
go build google.golang.org/grpc/cmd/protoc-gen-go-grpc
cp ./protoc-gen-go-grpc $PREFIX
