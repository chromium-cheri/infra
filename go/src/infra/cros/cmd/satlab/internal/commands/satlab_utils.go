// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"fmt"
	"io/ioutil"
)

// MakeTempFile makes a temporary file.
func MakeTempFile(content string) (string, error) {
	f, err := ioutil.TempFile("", "")
	if err != nil {
		return "", fmt.Errorf("makeTempFile: %s", err)
	}
	name := f.Name()
	if err := f.Close(); err != nil {
		return "", fmt.Errorf("makeTempFile: %s", err)
	}
	if err := ioutil.WriteFile(name, []byte(content), 0o077); err != nil {
		return "", fmt.Errorf("makeTempFile: %s", err)
	}
	return name, nil
}
