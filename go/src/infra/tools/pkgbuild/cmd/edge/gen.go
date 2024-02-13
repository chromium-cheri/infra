// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:generate cproto

// Package vpython contains `vpython` environment definition protobufs.
package main

import (
	"google.golang.org/protobuf/proto"
)

var _ = proto.Marshal
