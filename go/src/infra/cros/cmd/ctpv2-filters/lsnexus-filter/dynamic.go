// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"go.chromium.org/chromiumos/config/go/test/api"
)

// GenerateDynamicInfo creates dynamic updates for provision
// requests, and adds their relevant information to each
// scheduling unit's dynamic lookup table.
func GenerateDynamicInfo(req *api.InternalTestplan) error {
	// Create Dynamic Updates.
	if err := generateLSNexusRequest(req); err != nil {
		return err
	}

	return nil
}

// generateLSNexusRequest creates the primary and companion cros-provision
// requests and sets the relevant placeholders.
func generateLSNexusRequest(req *api.InternalTestplan) (err error) {
	lsnexusHelper := NewDynamicLSNexusHelper()
	for _, targetOptions := range req.GetSuiteInfo().GetSuiteMetadata().GetSchedulingUnitOptions() {
		for _, target := range targetOptions.GetSchedulingUnits() {
			generateLSNexusRequestForSchedUnit(target, req, lsnexusHelper)
		}
	}
	return
}

// generateLSNexusRequestForSchedUnit generates provision request for provided scheduling unit
func generateLSNexusRequestForSchedUnit(schedulingUnit *api.SchedulingUnit, req *api.InternalTestplan,
	lsnexusHelper *DynamicLSNexusHelper) {
	// Create primary request.
	swarmingDef := schedulingUnit.GetPrimaryTarget().GetSwarmingDef()
	swReq := schedulingUnit.GetPrimaryTarget().GetSwReq()
	lsnexusHelper.GenerateLSNexusRequest(req, swarmingDef, swReq, true)

	// Create companion requests.
	for _, companion := range schedulingUnit.GetCompanionTargets() {
		swarmingDef := companion.GetSwarmingDef()
		swReq := companion.GetSwReq()
		lsnexusHelper.GenerateLSNexusRequest(req, swarmingDef, swReq, false)
	}
}
