// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package api

import (
	"errors"
	"fmt"

	api "go.chromium.org/chromiumos/config/go/test/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ValidateVmLeaserBackend validates inputs of CreateVmInstanceRequest to be
// used with VmLeaserBackend.
func (r *CreateVmInstanceRequest) ValidateVmLeaserBackend() error {
	if r.GetConfig() == nil {
		return errors.New("invalid argument: no config found")
	}
	vmLeaserBackend := r.GetConfig().GetVmLeaserBackend()
	if vmLeaserBackend == nil {
		return fmt.Errorf("invalid argument: bad backend: want vmleaser, got %v", r.GetConfig())
	}
	if err := ValidateVMRequirements(vmLeaserBackend.GetVmRequirements()); err != nil {
		return fmt.Errorf("invalid config argument: %w", err)
	}
	return nil
}

// ValidateVMRequirements validates the VMRequirements.
func ValidateVMRequirements(r *api.VMRequirements) error {
	if r.GetGceImage() == "" {
		return status.Errorf(codes.InvalidArgument, "GCE image must be set.")
	}
	if r.GetGceRegion() == "" {
		return status.Errorf(codes.InvalidArgument, "GCE region (zone) must be set.")
	}
	if r.GetGceProject() == "" {
		return status.Errorf(codes.InvalidArgument, "GCE project must be set.")
	}
	if r.GetGceMachineType() == "" {
		return status.Errorf(codes.InvalidArgument, "GCE machine type must be set.")
	}
	if r.GetGceDiskSize() == 0 {
		return status.Errorf(codes.InvalidArgument, "GCE machine disk size must be set (in GB).")
	}
	return nil
}
