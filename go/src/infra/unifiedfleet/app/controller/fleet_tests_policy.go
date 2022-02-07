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
	PublicUsersToChromeOSAuthGroup = "public-chromium-in-chromeos-builders"
)

func HasValidTestParameters(ctx context.Context, req *api.CheckFleetTestsPolicyRequest) error {
	logging.Infof(ctx, "Request to check from crosfleet: %s", req)
	isPublicGroupMember, err := isPublicGroupMember(ctx)
	if err != nil {
		return err
	}

	isPublicTest := isPublicTest(req.TestName)

	if !isPublicGroupMember && !isPublicTest {
		return nil
	}

	// Validate if the board and model are public
	if !contains(getValidPublicBoards(), req.Board) {
		return status.Errorf(codes.InvalidArgument, "cannnot run public tests on a private board : %s", req.Board)
	}
	if !contains(getValidPublictModels(), req.Model) {
		return status.Errorf(codes.InvalidArgument, "cannnot run public tests on a private model : %s", req.Model)
	}

	// Check chrome auth group membership
	if !isPublicGroupMember {
		return status.Errorf(codes.PermissionDenied, "%s is not a member of %s", auth.CurrentIdentity(ctx), PublicUsersToChromeOSAuthGroup)
	}

	// Validate Test Name
	if !isPublicTest {
		return status.Errorf(codes.InvalidArgument, "Test name not present in the allowlist for public tests : %s", req.TestName)
	}

	// Validate Image
	if !contains(getValidPublicImages(), req.Image) {
		return status.Errorf(codes.InvalidArgument, "Image name not present in the allowlist for public tests : %s", req.Image)
	}

	return nil
}

func isPublicTest(testName string) bool {
	// Check Test Name
	if contains(getValidPublicTestNames(), testName) {
		return true
	}

	return false
}

func isPublicGroupMember(ctx context.Context) (bool, error) {
	isPublicGroupMember, err := auth.IsMember(ctx, PublicUsersToChromeOSAuthGroup)
	if err != nil {
		logging.Errorf(ctx, "Check group %q membership failed while verifying if the test is tiggered by public users: %s", PublicUsersToChromeOSAuthGroup, err.Error())
		return false, status.Errorf(codes.Internal, "can't check access group membership: %s", err)
	}
	return isPublicGroupMember, nil
}

func getValidPublicTestNames() []string {
	return []string{"tast.lacros"}
}

func getValidPublicBoards() []string {
	return []string{"eve", "kevin"}
}

func getValidPublictModels() []string {
	return []string{"eve", "kevin"}
}

func getValidPublicImages() []string {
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
