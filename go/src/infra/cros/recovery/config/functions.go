// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"github.com/golang/protobuf/proto"
)

// RemoveRecoveries removes recovery actions.
func RemoveRecoveries(cfg *Configuration) (*Configuration, error) {
	out := proto.Clone(cfg).(*Configuration)
	err := out.Remove("recovery")
	return out, err
}
