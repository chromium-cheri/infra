// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package util

// UpdateHostError refers to the dhcp/ip updation error
type UpdateHostError struct {
	Err error
}

func (e UpdateHostError) Error() string {
	return e.Err.Error()
}

// IsUpdateHostError returns true if the given error is an UpdateHostError.
func IsUpdateHostError(e error) bool {
	_, ok := e.(UpdateHostError)
	return ok
}
