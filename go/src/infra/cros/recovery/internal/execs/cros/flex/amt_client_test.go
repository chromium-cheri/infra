// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package flex

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewAMTClient(t *testing.T) {
	cli := NewAMTClient("192.168.231.123", "admin", "P@ssword123")

	assert.Equal(t, cli.uri, "http://192.168.231.123:16992/wsman")
	assert.Equal(t, cli.username, "admin")
	assert.Equal(t, cli.password, "P@ssword123")
}
