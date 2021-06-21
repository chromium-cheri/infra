// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fakes

// Contents converts a string to the format required for fakes that
// store file contents.
func Contents(contents string) *string {
	return &contents
}
