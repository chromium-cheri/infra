// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package customtlw provides access to local implementation of TLW access.
// TODO(otabek@) remove it after migrate to real TLW api.
package customtlw

import (
	"infra/cros/recovery/internal/tlw"
)

// That is temp solution to initialize local tlw implementation.
// Required provide UFS and CSA paths to services.
// For now the local implementation couple to internal services.
// After migrate to real TLW this will be agnostic from what to use.
func NewTlw(ufs tlw.UFSClient, csa tlw.CSAClient) tlw.Access {
	return tlw.NewTLW(ufs, csa)
}
