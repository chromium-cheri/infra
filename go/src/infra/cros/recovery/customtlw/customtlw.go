// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package customtlw provides access to local implementation of TLW access.
// TODO(otabek@) remove it after migrate to real TLW api.
package customtlw

import (
	"infra/cros/recovery/internal/tlw"
)

// This is a temporary solution.
// Caller is required to provide initialized UFS and CSA client..
func New(ufs tlw.UFSClient, csa tlw.CSAClient) (tlw.Access, error) {
	return tlw.New(ufs, csa)
}
