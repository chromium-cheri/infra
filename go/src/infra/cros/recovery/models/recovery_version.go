// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package models

type RecoveryVersion struct {
	Board   string `json:"board"`
	Model   string `json:"model"`
	Os      string `json:"os_image"`
	Fw      string `json:"fw_version"`
	FwImage string `json:"fw_image"`
}
