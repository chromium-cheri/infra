// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package vmleaser

import (
	"testing"

	vmlabpb "infra/libs/vmlab/api"
)

func TestCreate_EmptyRequest(t *testing.T) {
	vmLeaser, err := New()
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	ins, err := vmLeaser.Create(&vmlabpb.CreateVmInstanceRequest{})
	if ins != nil {
		t.Errorf("VmInstance = %v, but want nil", ins)
	}
	if err == nil {
		t.Errorf("error should not be nil")
	}
}

func TestDelete_EmptyRequest(t *testing.T) {
	vmLeaser, err := New()
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	err = vmLeaser.Delete(&vmlabpb.VmInstance{})
	if err == nil {
		t.Errorf("error should not be nil")
	}
}

func TestList_EmptyRequest(t *testing.T) {
	vmLeaser, err := New()
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	_, err = vmLeaser.List(&vmlabpb.ListVmInstancesRequest{})
	if err == nil {
		t.Errorf("error should not be nil")
	}
}
