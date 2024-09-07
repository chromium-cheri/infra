// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package env

import (
	"os"
	"testing"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

func TestRunningOnBot(t *testing.T) {
	os.Setenv("USER", "foo")
	assert.That(t, !RunningOnBot(), should.BeTrue)

	os.Setenv("USER", "chrome-bot")
	assert.That(t, RunningOnBot(), should.BeTrue)
}

func TestIsCloudBot(t *testing.T) {
	assert.That(t, !IsCloudBot(), should.BeTrue)

	os.Setenv("CLOUDBOTS_LAB_DOMAIN", "some lab domain")
	assert.That(t, IsCloudBot(), should.BeTrue)
}
