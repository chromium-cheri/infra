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

// cleanupLease ensures any existing lease for the DUT is released before running a new test.
func cleanupLease(ctx context.Context, client api.DeviceLeaseServiceClient, dutID string) {
	log.Printf("--- Cleaning up any existing lease for DUT: %s ---", dutID)
	listReq := &api.ListDeviceLeasesRequest{
		Id: &api.ListDeviceLeasesRequest_DutId{
			DutId: dutID,
		},
	}
	listRes, err := client.ListDeviceLeases(ctx, listReq)
	if err != nil {
		log.Printf("Could not list leases for device %s, assuming it is not leased.", dutID)
		return
	}

	if len(listRes.LeaseRecords) > 0 {
		var mostRecentLease *api.DeviceLeaseRecord
		for _, lease := range listRes.LeaseRecords {
			if mostRecentLease == nil || lease.LeasedTime.AsTime().After(mostRecentLease.LeasedTime.AsTime()) {
				mostRecentLease = lease
			}
		}

		if mostRecentLease != nil && mostRecentLease.ReleasedTime == nil {
			log.Printf("Attempting to release the most recent active lease (ID: %s).", mostRecentLease.Id)
			releaseReq := &api.ReleaseDeviceRequest{LeaseId: mostRecentLease.Id}
			_, err := client.ReleaseDevice(ctx, releaseReq)
			if err != nil {
				log.Printf("Attempt to release existing lease failed (this may be expected): %v", err)
			} else {
				log.Printf("Successfully sent release request for lease ID: %s", mostRecentLease.Id)
			}
			// Wait for the release to propagate.
			time.Sleep(2 * time.Second)
		}
	}
	log.Println("--- Cleanup complete ---")
}

// testLeaseWithPayloadExtension verifies that a user payload added during a lease extension is persisted.
func testLeaseWithPayloadExtension(ctx context.Context, client api.DeviceLeaseServiceClient, dutID string) {
	log.Println("--- Running Test Case: Lease with Payload Extension ---")
	// 1. Lease a device
	leaseReq := &api.LeaseDeviceRequest{
		LeaseDuration: durationpb.New(10 * time.Minute),
		HardwareDeviceReqs: &api.HardwareRequirements{
			SchedulableLabels: map[string]*api.HardwareRequirements_LabelValues{
				"dut_id": {Values: []string{dutID}},
			},
		},
		IdempotencyKey: uuid.New().String(),
	}
	leaseRes, err := client.LeaseDevice(ctx, leaseReq)
	if err != nil {
		log.Fatalf("Failed to lease device: %v. --- Test Case FAILED ---", err)
	}
	if leaseRes.DeviceLease == nil {
		log.Fatalf("LeaseDeviceResponse did not contain a DeviceLease. Full response: %v. --- Test Case FAILED ---", leaseRes)
	}
	log.Printf("Leased device with lease ID: %s", leaseRes.DeviceLease.Id)

	// 2. Extend the lease with a user payload.
	extendReq := &api.ExtendLeaseRequest{
		LeaseId:        leaseRes.DeviceLease.Id,
		ExtendDuration: durationpb.New(20 * time.Minute),
		UserPayload:    map[string]string{"user": "manual-tester", "reason": "testing payload extension"},
		IdempotencyKey: uuid.New().String(),
	}
	_, err = client.ExtendLease(ctx, extendReq)
	if err != nil {
		log.Fatalf("Failed to extend device lease: %v. --- Test Case FAILED ---", err)
	}
	log.Printf("Extended lease with user payload for lease ID: %s", leaseRes.DeviceLease.Id)

	// 3. Release the lease
	releaseReq := &api.ReleaseDeviceRequest{LeaseId: leaseRes.DeviceLease.Id}
	_, err = client.ReleaseDevice(ctx, releaseReq)
	if err != nil {
		log.Fatalf("Failed to release device: %v. --- Test Case FAILED ---", err)
	}
	log.Printf("Released device with lease ID: %s", leaseRes.DeviceLease.Id)

	// 4. List device leases to verify the payload
	listReqAfterRelease := &api.ListDeviceLeasesRequest{
		Id: &api.ListDeviceLeasesRequest_DutId{
			DutId: dutID,
		},
	}
	listResAfterRelease, err := client.ListDeviceLeases(ctx, listReqAfterRelease)
	if err != nil {
		log.Fatalf("Failed to list device leases: %v. --- Test Case FAILED ---", err)
	}

	log.Println("Final lease history check:")
	var foundLease *api.DeviceLeaseRecord
	for _, lease := range listResAfterRelease.LeaseRecords {
		if lease.Id == leaseRes.DeviceLease.Id {
			foundLease = lease
			break
		}
	}

	if foundLease == nil {
		log.Fatalf("Could not find the lease we just created (ID: %s) in the history. --- Test Case FAILED ---", leaseRes.DeviceLease.Id)
	}

	log.Printf("Verifying payload for Lease ID: %s, User Payload: %v", foundLease.Id, foundLease.UserPayload)
	if val, ok := foundLease.UserPayload["reason"]; !ok || val != "testing payload extension" {
		log.Fatalf("User payload was not persisted correctly. Expected 'testing payload extension', got '%s'. --- Test Case FAILED ---", val)
	}

	log.Println("--- Test Case: Lease with Payload Extension PASSED ---")
}

// testUpdateUserPayloadWithExtension verifies an existing user payload can be updated during a lease extension.
func testUpdateUserPayloadWithExtension(ctx context.Context, client api.DeviceLeaseServiceClient, dutID string) {
	log.Println("--- Running Test Case: Update User Payload with Extension ---")
	// 1. Lease a device with an initial user_payload.
	leaseReq := &api.LeaseDeviceRequest{
		LeaseDuration: durationpb.New(10 * time.Minute),
		HardwareDeviceReqs: &api.HardwareRequirements{
			SchedulableLabels: map[string]*api.HardwareRequirements_LabelValues{
				"dut_id": {Values: []string{dutID}},
			},
		},
		UserPayload:    map[string]string{"user": "manual-tester", "reason": "initial payload"},
		IdempotencyKey: uuid.New().String(),
	}
	leaseRes, err := client.LeaseDevice(ctx, leaseReq)
	if err != nil {
		log.Fatalf("Failed to lease device: %v. --- Test Case FAILED ---", err)
	}
	if leaseRes.DeviceLease == nil {
		log.Fatalf("LeaseDeviceResponse did not contain a DeviceLease. Full response: %v. --- Test Case FAILED ---", leaseRes)
	}
	log.Printf("Leased device with lease ID: %s", leaseRes.DeviceLease.Id)

	// 2. Extend the lease with a new user_payload.
	extendReq := &api.ExtendLeaseRequest{
		LeaseId:        leaseRes.DeviceLease.Id,
		ExtendDuration: durationpb.New(20 * time.Minute),
		UserPayload:    map[string]string{"user": "manual-tester", "reason": "updated payload"},
		IdempotencyKey: uuid.New().String(),
	}
	_, err = client.ExtendLease(ctx, extendReq)
	if err != nil {
		log.Fatalf("Failed to extend device lease: %v. --- Test Case FAILED ---", err)
	}
	log.Printf("Extended lease with updated user payload for lease ID: %s", leaseRes.DeviceLease.Id)

	// 3. Release the lease.
	releaseReq := &api.ReleaseDeviceRequest{LeaseId: leaseRes.DeviceLease.Id}
	_, err = client.ReleaseDevice(ctx, releaseReq)
	if err != nil {
		log.Fatalf("Failed to release device: %v. --- Test Case FAILED ---", err)
	}
	log.Printf("Released device with lease ID: %s", leaseRes.DeviceLease.Id)

	// 4. List device leases to verify the payload.
	listReqAfterRelease := &api.ListDeviceLeasesRequest{
		Id: &api.ListDeviceLeasesRequest_DutId{
			DutId: dutID,
		},
	}
	listResAfterRelease, err := client.ListDeviceLeases(ctx, listReqAfterRelease)
	if err != nil {
		log.Fatalf("Failed to list device leases: %v. --- Test Case FAILED ---", err)
	}

	var foundLease *api.DeviceLeaseRecord
	for _, lease := range listResAfterRelease.LeaseRecords {
		if lease.Id == leaseRes.DeviceLease.Id {
			foundLease = lease
			break
		}
	}

	if foundLease == nil {
		log.Fatalf("Could not find the lease we just created (ID: %s) in the history. --- Test Case FAILED ---", leaseRes.DeviceLease.Id)
	}

	log.Printf("Verifying payload for Lease ID: %s, User Payload: %v", foundLease.Id, foundLease.UserPayload)
	if val, ok := foundLease.UserPayload["reason"]; !ok || val != "updated payload" {
		log.Fatalf("User payload was not updated correctly. Expected 'updated payload', got '%s'. --- Test Case FAILED ---", val)
	}

	log.Println("--- Test Case: Lease w/ Payload and Extend with New Payload PASSED ---")
}

// testListLeasesPaginationAndOrdering verifies that ListDeviceLeases paginates correctly and orders records by lease time descending.
func testListLeasesPaginationAndOrdering(ctx context.Context, client api.DeviceLeaseServiceClient, dutID string) {
	log.Println("--- Running Test Case: List Leases Pagination and Ordering ---")
	// 1. Lease and release a device multiple times to create a history.
	const leaseCount = 10
	for i := range leaseCount {
		leaseReq := &api.LeaseDeviceRequest{
			LeaseDuration: durationpb.New(1 * time.Minute),
			HardwareDeviceReqs: &api.HardwareRequirements{
				SchedulableLabels: map[string]*api.HardwareRequirements_LabelValues{
					"dut_id": {Values: []string{dutID}},
				},
			},
			IdempotencyKey: uuid.New().String(),
		}
		leaseRes, err := client.LeaseDevice(ctx, leaseReq)
		if err != nil {
			log.Fatalf("Failed to lease device on iteration %d: %v. --- Test Case FAILED ---", i, err)
		}
		if leaseRes.DeviceLease == nil {
			log.Fatalf("LeaseDeviceResponse did not contain a DeviceLease on iteration %d. Full response: %v. --- Test Case FAILED ---", i, leaseRes)
		}
		log.Printf("Created lease %d/%d with ID: %s", i+1, leaseCount, leaseRes.DeviceLease.Id)

		releaseReq := &api.ReleaseDeviceRequest{LeaseId: leaseRes.DeviceLease.Id}
		_, err = client.ReleaseDevice(ctx, releaseReq)
		if err != nil {
			log.Fatalf("Failed to release device on iteration %d: %v. --- Test Case FAILED ---", i, err)
		}
		log.Printf("Released lease %d/%d with ID: %s", i+1, leaseCount, leaseRes.DeviceLease.Id)
		time.Sleep(1 * time.Second) // Ensure leased_time is distinct
	}

	// 2. Call ListDeviceLeases with a small page_size and paginate through results.
	var allLeases []*api.DeviceLeaseRecord
	var nextPageToken string
	const pageSize = 3

	for {
		listReq := &api.ListDeviceLeasesRequest{
			Id: &api.ListDeviceLeasesRequest_DutId{
				DutId: dutID,
			},
			PageSize:  pageSize,
			PageToken: nextPageToken,
		}
		listRes, err := client.ListDeviceLeases(ctx, listReq)
		if err != nil {
			log.Fatalf("Failed to list device leases: %v. --- Test Case FAILED ---", err)
		}
		allLeases = append(allLeases, listRes.LeaseRecords...)
		log.Printf("Retrieved page with %d leases.", len(listRes.LeaseRecords))

		if listRes.NextPageToken == "" {
			break
		}
		nextPageToken = listRes.NextPageToken
	}

	// 3. Verify results.
	if len(allLeases) < leaseCount {
		log.Fatalf("Pagination failed. Expected at least %d leases, but got %d. --- Test Case FAILED ---", leaseCount, len(allLeases))
	}

	var lastLeaseTime time.Time
	for i, lease := range allLeases {
		if i > 0 {
			if lease.LeasedTime.AsTime().After(lastLeaseTime) {
				log.Fatalf("Leases are not ordered correctly. Lease %d at %v is after previous lease at %v. --- Test Case FAILED ---", i, lease.LeasedTime.AsTime(), lastLeaseTime)
			}
		}
		lastLeaseTime = lease.LeasedTime.AsTime()
	}

	log.Println("--- Test Case: List Leases Pagination and Ordering PASSED ---")
}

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

	// Run Test Cases
	cleanupLease(ctx, serviceClient, *dutID)
	testLeaseWithPayloadExtension(ctx, serviceClient, *dutID)
	cleanupLease(ctx, serviceClient, *dutID)
	testUpdateUserPayloadWithExtension(ctx, serviceClient, *dutID)
	cleanupLease(ctx, serviceClient, *dutID)
	testListLeasesPaginationAndOrdering(ctx, serviceClient, *dutID)
}
