// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package service

type Service struct {
	// Run the service. On Windows, will be in a new goroutine.
	// Return value will be returned by service.Run()
	Start func() int

	// Only used on Windows. Must cause the Start() function to return, running in another goroutine.
	Stop func()
}
