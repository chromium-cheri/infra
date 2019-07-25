// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"testing"
)

func TestGetPathsEmpty(t *testing.T) {
	t.Parallel()
	var c *quickAddDutsRun
	c = &quickAddDutsRun{}
	_, err := c.getPaths()
	if err == nil {
		t.Errorf(`should have failed to split empty path`)
	}
}

func TestGetPathsMultiple(t *testing.T) {
	t.Parallel()
	var c *quickAddDutsRun
	c = &quickAddDutsRun{}
	c.newSpecsFiles = `a,b,c`
	res, err := c.getPaths()
	if err != nil {
		t.Errorf(`a,b,c should be splittable`)
	}
	{
		expected := []string{"a", "b", "c"}
		for idx, item := range res {
			if item != expected[idx] {
				t.Errorf(`a,b,c should split into "a", "b", "c"`)
			}
		}
	}
}
