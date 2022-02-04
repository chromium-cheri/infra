// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	api "infra/unifiedfleet/api/v1/rpc"
)

const (
	// LUCI Auth group which is used to verify if a service account has permissions to run public Chromium tests in ChromeOS lab
	PublicChromiumTestsAuthGroup = "public-chromium-in-chromeos-builders"
)

func IsPublicChromiumTest(ctx context.Context, req *api.CheckFleetTestsPolicyRequest) (bool, error) {
	logging.Errorf(ctx, "Request from crosfleet: %s", req)
	// Check chrome auth group membership
	isPublicGroupMember, err := auth.IsMember(ctx, PublicChromiumTestsAuthGroup)
	if err != nil {
		logging.Errorf(ctx, "Check group '%s' membership failed while verifying if the test is a public chromium test: %s", PublicChromiumTestsAuthGroup, err.Error())
		return false, status.Errorf(codes.Internal, "can't check access group membership: %s", err)
	}
	if isPublicGroupMember {
		return true, nil
	}

	// Validate Test Names
	for _, name := range req.TestNames {
		if contains(getValidPublicChromiumTestNames(), name) {
			return true, nil
		}
	}

	return false, nil
}

func IsValidPublicChromiumTest(ctx context.Context, req *api.CheckFleetTestsPolicyRequest) error {
	// Validate if the primary and secondary boards are public boards
	if !contains(getValidPublicChromiumTestBoards(), req.Board) {
		return status.Errorf(codes.InvalidArgument, "cannnot run public chromium tests on a private board : %s", req.Board)
	}
	for _, secondaryBoard := range req.SecondaryBoards {
		if !contains(getValidPublicChromiumTestBoards(), secondaryBoard) {
			return status.Errorf(codes.InvalidArgument, "cannnot run public chromium tests on a private board : %s", secondaryBoard)
		}
	}

	// Validate public models
	for _, model := range req.SecondaryModels {
		if !contains(getValidPublicChromiumTestModels(), model) {
			return status.Errorf(codes.InvalidArgument, "cannnot run public chromium tests on a private model : %s", model)
		}
	}
	for _, model := range req.Models {
		if !contains(getValidPublicChromiumTestModels(), model) {
			return status.Errorf(codes.InvalidArgument, "cannnot run public chromium tests on a private model : %s", model)
		}
	}

	// Check chrome auth group membership
	allow, err := auth.IsMember(ctx, PublicChromiumTestsAuthGroup)
	if err != nil {
		logging.Errorf(ctx, "Check group '%s' membership failed: %s", PublicChromiumTestsAuthGroup, err.Error())
		return status.Errorf(codes.Internal, "can't check access group membership: %s", err)
	}
	if !allow {
		return status.Errorf(codes.PermissionDenied, "%s is not a member of %s", auth.CurrentIdentity(ctx), PublicChromiumTestsAuthGroup)
	}

	// Validate Test Names
	for _, name := range req.TestNames {
		if !contains(getValidPublicChromiumTestNames(), name) {
			return status.Errorf(codes.InvalidArgument, "Test name not present in the allowlist for public chromium tests : %s", name)
		}
	}

	// Validate Image
	if !contains(getValidPublicChromiumTestImages(), req.Image) {
		return status.Errorf(codes.InvalidArgument, "Image name not present in the allowlist for public chromium tests : %s", req.Image)
	}

	return nil
}

func getValidPublicChromiumTestNames() []string {
	return []string{"tast.lacros"}
}

func getValidPublicChromiumTestBoards() []string {
	return []string{"eve", "kevin"}
}

func getValidPublicChromiumTestModels() []string {
	return []string{"eve", "kevin"}
}

func getValidPublicChromiumTestImages() []string {
	return []string{"R100-14495.0.0-rc1"}
}

func contains(listItems []string, name string) bool {
	for _, item := range listItems {
		if name == item {
			return true
		}
	}
	return false
}
