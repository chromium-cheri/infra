// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package util

import (
	ufspb "infra/unifiedfleet/api/v1/models"
	"strings"

	"go.chromium.org/luci/common/errors"
)

const (
	// Default flag values.
	UFSDev   string = "staging.ufs.api.cr.dev"
	GCEPDev  string = "gce-provider-dev.appspot.com"
	ConfigID string = "cloudbots-dev"

	// Common prefix for machineLSE keys.
	machineLSEPrefix string = "machineLSEs/"
)

// CutHostnames cuts "machineLSEs/" prefix from DUT names.
func CutHostnames(lses []*ufspb.MachineLSE) ([]string, error) {
	hns := make([]string, len(lses))
	for i, lse := range lses {
		hn, ok := strings.CutPrefix(lse.GetName(), machineLSEPrefix)
		if !ok {
			errors.Reason("could not parse DUT hostname: %s", lse)
		}
		hns[i] = hn
	}
	return hns, nil
}

// TODO: Implement.
func IsSatlab() bool {
	return false
}
