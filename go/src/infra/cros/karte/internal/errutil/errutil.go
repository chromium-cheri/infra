// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Errutil contains error handling utilities that are useful in tests, but are
// not intended to be used for control flow within Karte.
package errutil

// Inspect gets the message contained in an error.
func Inspect(err error) (string, bool) {
	if err == nil {
		return "", false
	}
	return err.Error(), true
}
