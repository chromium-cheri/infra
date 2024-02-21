// Copyright (c) 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// This allows "go test ./..." to successfully compile this package on Darwin
// when CGO_ENABLED=0. This is `*_test.go` because we want the compilation fail
// for non-test builds.

//go:build darwin && !cgo

package system

func cgoRequiredOnDarwin() {}
