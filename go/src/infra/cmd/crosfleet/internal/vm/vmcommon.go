// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package vm

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	croscommon "infra/cros/cmd/common_lib/common"
	"infra/vm_leaser/client"

	"go.chromium.org/chromiumos/config/go/test/api"
)

// listLeases lists all active leases for the current user.
func listLeases(vmLeaser *client.Client, ctx context.Context) ([]*api.VM, error) {
	// Convert email to label value.
	email := vmLeaser.Email
	re := regexp.MustCompile(`[^a-z0-9-]`)
	email = re.ReplaceAllString(email, "_")

	resp, err := vmLeaser.VMLeaserClient.ListLeases(ctx, &api.ListLeasesRequest{
		Parent: fmt.Sprintf("projects/%s", croscommon.GceProject),
		Filter: fmt.Sprintf("labels.client:crosfleet AND labels.leased-by:%s AND status:RUNNING", email),
	})

	vms := resp.GetVms()
	for _, vm := range vms {
		// GceRegion is in full URL format https://www.googleapis.com/compute/v1/projects/chromeos-gce-tests/zones/us-west1-b
		splits := strings.Split(vm.GetGceRegion(), "/")
		vm.GceRegion = splits[len(splits)-1]
	}

	return resp.GetVms(), err
}

// printVMList pretty prints the list of VMs to a io.Writer.
func printVMList(vms []*api.VM, w io.Writer) {
	tw := tabwriter.NewWriter(w, 1, 1, 2, ' ', 0)
	fmt.Fprintln(tw, "Name\tZone\tIP Address\tSSH Port\tTime remaining\t")
	for _, vm := range vms {
		remainTime := ""
		if vm.GetExpirationTime() != "" {
			if unixTime, err := strconv.ParseInt(vm.GetExpirationTime(), 10, 64); err == nil {
				expiry := time.Unix(unixTime, 0)
				remainTime = expiry.Sub(time.Now()).Round(time.Second).String()
			}
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%s\t\n", vm.GetId(), vm.GetGceRegion(), vm.GetAddress().GetHost(), vm.GetAddress().GetPort(), remainTime)
	}
	tw.Flush()
}
