// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ufs

import (
	"context"
	"os"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"

	"infra/cros/cmd/fleet-tlw/external"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufschromeoslab "infra/unifiedfleet/api/v1/models/chromeos/lab"
	ufsapi "infra/unifiedfleet/api/v1/rpc"
	ufsutil "infra/unifiedfleet/app/util"
)

var (
	// UFS Service URL specified during deployment.
	ufsServiceURL = os.Getenv("DOCKER_DRONE_UFS_SERVICE")
)

// GetUFSClient gets the UFS client.
func GetUFSClient(ctx context.Context) (external.UFSClient, error) {
	es, err := external.GetServerInterface(ctx)
	if err != nil {
		return nil, err
	}
	return es.NewUFSInterfaceFactory(ctx, ufsServiceURL)
}

// MachineLSEResult is the return type for a UFS MachineLSE query.
type MachineLSEResult struct {
	Hostname string
	LSE      *ufspb.MachineLSE
	Error    error
}

// GetUFSMachineLSEsByHostnames gets MachineLSEs from UFS by MachineLSE
// names/hostnames.
func GetUFSMachineLSEsByHostnames(ctx context.Context, ufsClient external.UFSClient, names []string) []*MachineLSEResult {
	var lseResults []*MachineLSEResult
	for _, name := range names {
		lse, err := ufsClient.GetMachineLSE(ctx, &ufsapi.GetMachineLSERequest{
			Name: ufsutil.AddPrefix(ufsutil.MachineLSECollection, name),
		})

		if err != nil {
			logging.Errorf(ctx, "MachineLSE not found for hostname %s", name)
			lseResults = append(lseResults, &MachineLSEResult{
				Hostname: name,
				Error:    err,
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

// GetUFSDeviceLicenses looks up the licenses of a DUT based on the name
// specified.
func GetUFSDeviceLicenses(ctx context.Context, ufsClient external.UFSClient, hostnames []string) []*LicenseResult {
	var licenseResults []*LicenseResult
	lseResults := GetUFSMachineLSEsByHostnames(ctx, ufsClient, hostnames)
	for _, lseRes := range lseResults {
		licenses := lseRes.LSE.GetChromeosMachineLse().GetDeviceLse().GetDut().GetLicenses()
		if len(licenses) == 0 {
			logging.Errorf(ctx, "No licenses found for hostname %s", lseRes.Hostname)
			licenseResults = append(licenseResults, &LicenseResult{
				Hostname: lseRes.Hostname,
				Error:    errors.Reason("No licenses found for hostname %s", lseRes.Hostname).Tag(grpcutil.NotFoundTag).Err(),
			})
			continue
		}

		licenseResults = append(licenseResults, &LicenseResult{
			Hostname: lseRes.Hostname,
			Licenses: CopyUFSLicensesToTLSLicenses(licenses),
		})
	}

	return licenseResults
}

// CopyUFSLicensesToTLSLicenses converts UFS Licenses to TLS Licenses proto format.
func CopyUFSLicensesToTLSLicenses(licenses []*ufschromeoslab.License) []*tls.License {
	if licenses == nil {
		return nil
	}

	var tlsLicenses []*tls.License
	for _, l := range licenses {
		tlsLicenses = append(tlsLicenses, &tls.License{
			Name: l.GetIdentifier(),
			Type: CopyUFSLicenseTypeToTLSLicenseType(l.GetType()),
		})
	}

	return tlsLicenses
}

// CopyUFSLicenseTypeToTLSLicenseType converts UFS LicenseType to TLS
// License_Type proto format.
func CopyUFSLicenseTypeToTLSLicenseType(lt ufschromeoslab.LicenseType) tls.License_Type {
	if lt == ufschromeoslab.LicenseType_LICENSE_TYPE_WINDOWS_10_PRO {
		return tls.License_WINDOWS_10_PRO
	} else if lt == ufschromeoslab.LicenseType_LICENSE_TYPE_MS_OFFICE_STANDARD {
		return tls.License_MS_OFFICE_STANDARD
	}

	return tls.License_TYPE_UNSPECIFIED
}
