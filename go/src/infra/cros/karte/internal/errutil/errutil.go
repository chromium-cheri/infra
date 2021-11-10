// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package errutil

// GetMessage gets the message contained in an error.
func GetMessage(err error) (string, bool) {
	if err == nil {
		return "", false
	}
	return err.Error(), true
}
