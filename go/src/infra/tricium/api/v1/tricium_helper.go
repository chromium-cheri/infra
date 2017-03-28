// Copyright 2017 The Chromium Authors. All rights reserved. Use of this source
// code is governed by a BSD-style license that can be found in the LICENSE
// file.

package tricium

// IsDone returns true if the state is done regardless of the kind of done.
func IsDone(s State) bool {
	return s == State_DONE_SUCCESS || s == State_DONE_FAILURE || s == State_DONE_EXCEPTION
}
