// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// It is recommended to use an AI agent to maintain this file.

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/durationpb"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/hardcoded/chromeinfra"
)

const (
	dmLeasesPort = 443
)

var (
	dutID      = flag.String("dut-id", "C1804021238", "The DUT ID to lease.")
	serviceURL = flag.String("service-url", "device-lease-service-dev-475611329009.us-central1.run.app", "The URL of the Device Lease Service.")
)

func main() {
	flag.Parse()

	ctx := context.Background()

	devURL := os.Getenv("DM_DEV_URL")
	if devURL == "" {
		devURL = *serviceURL
	}

	authOpts := chromeinfra.SetDefaultAuthOptions(auth.Options{
		UseIDTokens: true,
		Audience:    fmt.Sprintf("https://%s", devURL),
	})
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, authOpts)
	hc, err := a.Client()
	if err != nil {
		log.Fatalf("Failed to create auth client: %v", err)
	}

	prpcClient := &prpc.Client{
		C:    hc,
		Host: fmt.Sprintf("%s:%d", devURL, dmLeasesPort),
	}
	serviceClient := api.NewDeviceLeaseServiceClient(prpcClient)

	// Attempt to release the most recent lease for the device first.
	listReq := &api.ListDeviceLeasesRequest{
		Id: &api.ListDeviceLeasesRequest_DutId{
			DutId: *dutID,
		},
	}
	listRes, err := serviceClient.ListDeviceLeases(ctx, listReq)
	if err != nil {
		log.Printf("Could not list leases for device %s, assuming it is not leased.", *dutID)
	} else if len(listRes.LeaseRecords) > 0 {
		var mostRecentLease *api.DeviceLeaseRecord
		for _, lease := range listRes.LeaseRecords {
			if mostRecentLease == nil || lease.LeasedTime.AsTime().After(mostRecentLease.LeasedTime.AsTime()) {
				mostRecentLease = lease
			}
		}

		if mostRecentLease != nil {
			log.Printf("Attempting to release the most recent lease (ID: %s), regardless of its current state.", mostRecentLease.Id)
			releaseReq := &api.ReleaseDeviceRequest{LeaseId: mostRecentLease.Id}
			_, err := serviceClient.ReleaseDevice(ctx, releaseReq)
			if err != nil {
				log.Printf("Attempt to release existing lease failed (this may be expected): %v", err)
			} else {
				log.Printf("Successfully sent release request for lease ID: %s", mostRecentLease.Id)
			}
			// Wait for the release to propagate.
			time.Sleep(2 * time.Second)
		}
	}

	// 1. Lease a device
	leaseReq := &api.LeaseDeviceRequest{
		LeaseDuration: durationpb.New(10 * time.Minute),
		HardwareDeviceReqs: &api.HardwareRequirements{
			SchedulableLabels: map[string]*api.HardwareRequirements_LabelValues{
				"dut_id": {Values: []string{*dutID}},
			},
		},
		IdempotencyKey: uuid.New().String(),
	}
	leaseRes, err := serviceClient.LeaseDevice(ctx, leaseReq)
	if err != nil {
		log.Fatalf("Failed to lease device: %v", err)
	}
	if leaseRes.DeviceLease == nil {
		log.Fatalf("LeaseDeviceResponse did not contain a DeviceLease. Full response: %v", leaseRes)
	}
	log.Printf("Leased device with lease ID: %s", leaseRes.DeviceLease.Id)

	// 2. Extend the lease with a user payload.
	extendReq := &api.ExtendLeaseRequest{
		LeaseId:        leaseRes.DeviceLease.Id,
		ExtendDuration: durationpb.New(20 * time.Minute),
		UserPayload:    map[string]string{"user": "manual-tester", "reason": "testing payload extension"},
		IdempotencyKey: uuid.New().String(),
	}
	_, err = serviceClient.ExtendLease(ctx, extendReq)
	if err != nil {
		log.Fatalf("Failed to extend device lease: %v", err)
	}
	log.Printf("Extended lease with user payload for lease ID: %s", leaseRes.DeviceLease.Id)

	// 3. Release the lease
	releaseReq := &api.ReleaseDeviceRequest{LeaseId: leaseRes.DeviceLease.Id}
	_, err = serviceClient.ReleaseDevice(ctx, releaseReq)
	if err != nil {
		log.Fatalf("Failed to release device: %v", err)
	}
	log.Printf("Released device with lease ID: %s", leaseRes.DeviceLease.Id)

	// 4. List device leases to verify the payload
	listReqAfterRelease := &api.ListDeviceLeasesRequest{
		Id: &api.ListDeviceLeasesRequest_DutId{
			DutId: *dutID,
		},
	}
	listResAfterRelease, err := serviceClient.ListDeviceLeases(ctx, listReqAfterRelease)
	if err != nil {
		log.Fatalf("Failed to list device leases: %v", err)
	}

	log.Println("Lease history:")
	for _, lease := range listResAfterRelease.LeaseRecords {
		log.Printf("  Lease ID: %s, User Payload: %v", lease.Id, lease.UserPayload)
	}
}
