// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"google.golang.org/grpc"
)

func provisionAndroid(tlsAddr string, labStationAddr string, phoneSerialNo string) {
	conn, err := grpc.Dial(tlsAddr, grpc.WithInsecure())
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	ctx := context.Background()

	req := tls.ProvisionAndroidRequest{
		Name:          labStationAddr,
		PhoneSerialNo: phoneSerialNo,
		GmsCore: &tls.ProvisionAndroidRequest_GMSCoreBundle{
			// PathOneof: &tls.ProvisionAndroidRequest_GMSCoreBundle_Channel{
			// 	// TODO: (jonfan) Channel should depend on the enum from Version_metadata_service.proto
			// 	Channel: "stable",
			// 	// Channel: "dogfood",
			// },
			// PathOneof: &tls.ProvisionAndroidRequest_GMSCoreBundle_Path{
			// 	Path: "/google/data/ro/teams/gmscore/gmscore_apks/prod/222104xxx/arm64-v8a/GmsCore_prodsc_arm64_alldpi_release.apk",
			// },
			PathOneof: &tls.ProvisionAndroidRequest_GMSCoreBundle_Version{
				// Version: "222112044",
				Version: "221514044",
			},
		},
	}

	c := tls.NewCommonClient(conn)
	op, err := c.ProvisionAndroid(ctx, &req)
	if err != nil {
		panic(err)
	}
	opName := op.Name

	// Polling for provisioning results
	c_lro := longrunning.NewOperationsClient(conn)
	op, err = c_lro.WaitOperation(ctx, &longrunning.WaitOperationRequest{
		Name: opName,
	})
	if err != nil {
		panic(err)
	}
}

func main() {
	var (
		tlsAddr string = "localhost:7152"

		// TODO: (jonfan) Figure out how to access lab station
		// labStationAddr resolved by s.getSSHtlsAddr does not take the SSH key and requires password
		// Workaround is to use port forwarding for now
		// labStationAddr string = "chromeos15-row3-metro4-labstation3.cros"
		labStationAddr string = "127.0.0.1:2226"

		// TODO: (jonfan) Where would this serial number be stored in the metadata?
		// Is that ok to make the assumption that the labStation is only connected to 1 phone, in which
		// case we do not need to pass in the phone serial number?
		phoneSerialNo string = "1C221FDF600GC3"
	)
	provisionAndroid(tlsAddr, labStationAddr, phoneSerialNo)
}
