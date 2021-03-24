// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ufs

import (
	"context"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"

	ufsmodels "infra/unifiedfleet/api/v1/models"
	ufschromeoslab "infra/unifiedfleet/api/v1/models/chromeos/lab"
	ufsapi "infra/unifiedfleet/api/v1/rpc"
	ufspb "infra/unifiedfleet/api/v1/rpc"
	ufsutil "infra/unifiedfleet/app/util"
)

var (
	ufsServiceAccountPath = "/creds/service_accounts/skylab-drone.json"
	ufsUserAgent          = "fleet-tlw/6.0.0"
)

// GetUFSClient gets the UFS client.
func GetUFSClient(ctx context.Context) (ufspb.FleetClient, error) {
	ufsClient, err := ufspb.NewClient(ctx, ufspb.ServiceAccountJSONPath(ufsServiceAccountPath), ufspb.UserAgent(ufsUserAgent))
	if err != nil {
		return nil, err
	}
	return ufsClient, nil
}

// MachineLSEResult is the return type for a UFS MachineLSE query.
type MachineLSEResult struct {
	Hostname string
	LSE      *ufsmodels.MachineLSE
	Error    error
}

// GetUFSDeviceLicenses looks up the licenses of a DUT based on the name
// specified.
func GetUFSDeviceLicenses(ctx context.Context, ufsClient ufspb.FleetClient, hostname string) []*LicenseResult {
	var licenseResults []*LicenseResult
	lseResults := getUFSMachineLSEsByHostnames(ctx, ufsClient, []string{hostname})
	for _, lseRes := range lseResults {
		if lseRes.Error != nil {
			logging.Infof(ctx, "Error when querying MachineLSE for %s", lseRes.Hostname)
			licenseResults = append(licenseResults, &LicenseResult{
				Hostname: lseRes.Hostname,
				Error:    lseRes.Error,
			})
			continue
		}

		licenses := lseRes.LSE.GetChromeosMachineLse().GetDeviceLse().GetDut().GetLicenses()
		if len(licenses) == 0 {
			logging.Infof(ctx, "No licenses found for hostname %s", lseRes.Hostname)
			licenseResults = append(licenseResults, &LicenseResult{
				Hostname: lseRes.Hostname,
			})
			continue
		}

		licenseResults = append(licenseResults, &LicenseResult{
			Hostname: lseRes.Hostname,
			Licenses: copyUFSLicensesToTLSLicenses(licenses),
		})
	}

	return licenseResults
}

// getUFSMachineLSEsByHostnames gets MachineLSEs from UFS by MachineLSE
// names/hostnames.
func getUFSMachineLSEsByHostnames(ctx context.Context, ufsClient ufspb.FleetClient, names []string) []*MachineLSEResult {
	var lseResults []*MachineLSEResult
	for _, name := range names {
		lse, err := ufsClient.GetMachineLSE(ctx, &ufsapi.GetMachineLSERequest{
			Name: ufsutil.AddPrefix(ufsutil.MachineLSECollection, name),
		})

		if err != nil {
			logging.Errorf(ctx, "No MachineLSE found for hostname %s", name)
			lseResults = append(lseResults, &MachineLSEResult{
				Hostname: name,
				Error:    errors.Reason("No MachineLSE found for hostname %s", name).Tag(grpcutil.NotFoundTag).Err(),
			})
			continue
		}

		lse.Name = ufsutil.RemovePrefix(lse.Name)
		lseResults = append(lseResults, &MachineLSEResult{
			Hostname: name,
			LSE:      lse,
		})
	}
	return lseResults
}

// LicenseResult is the return type for a UFS Device License query.
type LicenseResult struct {
	Hostname string
	Licenses []*tls.License
	Error    error
}

// copyUFSLicensesToTLSLicenses converts UFS Licenses to TLS Licenses proto format.
func copyUFSLicensesToTLSLicenses(licenses []*ufschromeoslab.License) []*tls.License {
	if licenses == nil {
		return nil
	}

	var tlsLicenses []*tls.License
	for _, l := range licenses {
		tlsLicenses = append(tlsLicenses, &tls.License{
			Name: l.GetIdentifier(),
			Type: copyUFSLicenseTypeToTLSLicenseType(l.GetType()),
		})
	}

	return tlsLicenses
}

// copyUFSLicenseTypeToTLSLicenseType converts UFS LicenseType to TLS
// License_Type proto format.
func copyUFSLicenseTypeToTLSLicenseType(lt ufschromeoslab.LicenseType) tls.License_Type {
	if lt == ufschromeoslab.LicenseType_LICENSE_TYPE_WINDOWS_10_PRO {
		return tls.License_WINDOWS_10_PRO
	} else if lt == ufschromeoslab.LicenseType_LICENSE_TYPE_MS_OFFICE_STANDARD {
		return tls.License_MS_OFFICE_STANDARD
	}

	return tls.License_TYPE_UNSPECIFIED
}
