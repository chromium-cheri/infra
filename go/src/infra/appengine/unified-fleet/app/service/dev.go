// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build dev

// This file is intended for overriding environment values in this package when building for local testing.
//
//   go build -tags='dev'

package main

func init() {
	if true { // Change this to true.
		RunLocal = true
	}
}
