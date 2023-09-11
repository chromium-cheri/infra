// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package configs

import (
	"context"
	"infra/cros/cmd/cros_test_runner/data"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/logging"
)

const (
	androidProvisionRequestMetadata = "type.googleapis.com/chromiumos.test.api.AndroidProvisionRequestMetadata"
)

func (trv2cfg *Trv2ExecutionConfig) isAndroidProvisioningRequired(ctx context.Context) bool {
	companionDuts := trv2cfg.CmdExecutionConfig.StateKeeper.(*data.HwTestStateKeeper).CftTestRequest.GetCompanionDuts()
	if companionDuts == nil {
		return false
	}
	for _, companionDut := range companionDuts {
		provisionMetadata := companionDut.GetProvisionState().GetProvisionMetadata()
		if provisionMetadata == nil {
			continue
		}
		metadataType := provisionMetadata.TypeUrl
		if metadataType != androidProvisionRequestMetadata {
			continue
		}
		var androidProvisionRequestMetadata api.AndroidProvisionRequestMetadata
		err := provisionMetadata.UnmarshalTo(&androidProvisionRequestMetadata)
		if err != nil {
			logging.Infof(ctx, "error during isAndroidProvisioningRequired: %s", err)
			return false
		}
		if androidProvisionRequestMetadata.GetAndroidOsImage() != nil || androidProvisionRequestMetadata.GetCipdPackages() != nil {
			return true
		}
	}
	return false
}
