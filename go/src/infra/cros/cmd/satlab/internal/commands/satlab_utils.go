// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"io/ioutil"

	"go.chromium.org/luci/common/errors"
)

// A classifier takes a line and determines whether to keep, remove, or modify it.
type classifier func(string) Decision

// A replacer takes a line that is selected to be modified and modifies it.
type replacer func(string) string

// ReplaceLineContents walks a sequence of lines and keeps, modifies, or removes each line
// according to the classifier and replacer.
func replaceLineContents(lines []string, classifier classifier, replacer replacer) ([]string, error) {
	var out []string
	for _, line := range lines {
		decision := classifier(line)
		switch decision {
		case Unknown:
			return nil, errors.New("unexpected decision")
		case Keep:
			out = append(out, line)
		case Modify:
			out = append(out, replacer(line))
		case Reject:
			continue
		default:
			return nil, errors.New("unrecongized decision")
		}
	}
	return out, nil
}

// MakeTempFile makes a temporary file.
func MakeTempFile(content string) (string, error) {
	f, err := ioutil.TempFile("", "")
	if err != nil {
		return "", errors.Annotate(err, "makeTempFile").Err()
	}
	name := f.Name()
	if err := f.Close(); err != nil {
		return "", errors.Annotate(err, "makeTempFile").Err()
	}
	if err := ioutil.WriteFile(name, []byte(content), 0o077); err != nil {
		return "", errors.Annotate(err, "makeTempFile").Err()
	}
	return name, nil
}
