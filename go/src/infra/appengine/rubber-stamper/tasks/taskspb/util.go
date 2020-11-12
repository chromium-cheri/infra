// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package taskspb

import (
	"fmt"
)

// GetChangeReviewTaskID returns a string used as the ChangeReviewTask's ID.
func GetChangeReviewTaskID(t *ChangeReviewTask) string {
	return fmt.Sprintf("change(%s,%d,%s)", t.Host, t.Number, t.CurrentRevision)
}
