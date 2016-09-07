// Copyright 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testrm

import (
	"fmt"
	"os"
)

func rmrec(path string) error {
	fmt.Printf("Deleting %s", path)
	return os.RemoveAll(path)
}
