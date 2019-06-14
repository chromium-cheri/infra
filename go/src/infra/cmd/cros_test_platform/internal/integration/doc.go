// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package integration contains acceptance tests for cros_test_platform.
//
// These tests may depend on external services. Thus they are not fast, nor safe
// to be run as part of a continuous integration system.
//
// These tests should be very simple, minimizing the need to modify these tests
// on small behavior tweaks for cros_test_platform. The tests should be used by
// developers to gain basic confidence that the tool works end-to-end.
package integration
