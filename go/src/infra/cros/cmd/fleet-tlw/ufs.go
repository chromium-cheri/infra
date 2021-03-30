// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"

	models "infra/unifiedfleet/api/v1/models"
	lab "infra/unifiedfleet/api/v1/models/chromeos/lab"
	ufsapi "infra/unifiedfleet/api/v1/rpc"
	ufsutil "infra/unifiedfleet/app/util"
)

// MachineLSEResult is the return type for a UFS MachineLSE query.
type MachineLSEResult struct {
	Hostname string
	LSE      *models.MachineLSE
	Error    error
}

// GetUFSDeviceLicenses looks up the licenses of a DUT based on the name
// specified.
func GetUFSDeviceLicenses(ctx context.Context, ufsClient ufsapi.FleetClient, hostname string) *LicenseResult {
	lseRes := getUFSMachineLSEsByHostname(ctx, ufsClient, hostname)
	if lseRes.Error != nil {
		logging.Infof(ctx, "GetUFSDeviceLicense: error when querying MachineLSE for %s", lseRes.Hostname)
		return &LicenseResult{
			Hostname: lseRes.Hostname,
			Error:    lseRes.Error,
		}
	}

	licenses := lseRes.LSE.GetChromeosMachineLse().GetDeviceLse().GetDut().GetLicenses()
	if len(licenses) == 0 {
		logging.Infof(ctx, "GetUFSDeviceLicense: no licenses found for hostname %s", lseRes.Hostname)
		return &LicenseResult{
			Hostname: lseRes.Hostname,
		}
	}

	return &LicenseResult{
		Hostname: lseRes.Hostname,
		Licenses: copyLicenses(licenses),
	}
}

// getUFSMachineLSEsByHostname gets MachineLSEs from UFS by MachineLSE
// name/hostname.
func getUFSMachineLSEsByHostname(ctx context.Context, ufsClient ufsapi.FleetClient, name string) *MachineLSEResult {
	lse, err := ufsClient.GetMachineLSE(ctx, &ufsapi.GetMachineLSERequest{
		Name: ufsutil.AddPrefix(ufsutil.MachineLSECollection, name),
	})

	if err != nil {
		logging.Errorf(ctx, "No MachineLSE found for hostname %s", name)
		return &MachineLSEResult{
			Hostname: name,
			Error:    errors.Reason("no MachineLSE found for hostname %s", name).Tag(grpcutil.NotFoundTag).Err(),
		}
	}

	lse.Name = ufsutil.RemovePrefix(lse.Name)
	return &MachineLSEResult{
		Hostname: name,
		LSE:      lse,
	}
}

// LicenseResult is the return type for a UFS Device License query.
type LicenseResult struct {
	Hostname string
	Licenses []*tls.License
	Error    error
}

// copyLicenses converts UFS Licenses to TLS Licenses proto format.
func copyLicenses(licenses []*lab.License) []*tls.License {
	if licenses == nil {
		return nil
	}

	var tlsLicenses []*tls.License
	for _, l := range licenses {
		tlsLicenses = append(tlsLicenses, &tls.License{
			Name: l.GetIdentifier(),
			Type: copyLicenseType(l.GetType()),
		})
	}

	return tlsLicenses
}

// copyLicenseType converts UFS LicenseType to TLS
// License_Type proto format.
func copyLicenseType(lt lab.LicenseType) tls.License_Type {
	if lt == lab.LicenseType_LICENSE_TYPE_WINDOWS_10_PRO {
		return tls.License_WINDOWS_10_PRO
	} else if lt == lab.LicenseType_LICENSE_TYPE_MS_OFFICE_STANDARD {
		return tls.License_MS_OFFICE_STANDARD
	}

	return tls.License_TYPE_UNSPECIFIED
}
