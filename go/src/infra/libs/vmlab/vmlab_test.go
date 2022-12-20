// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package vmlab

import (
	"testing"

	"infra/libs/vmlab/api"
)

func TestNewInstanceApi_gcloud(t *testing.T) {
	ins, err := NewInstanceApi(api.ProviderId_GCLOUD)
	if ins == nil {
		t.Fatalf("API should not be nil")
	}
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewInstanceApi_unimplemented(t *testing.T) {
	ins, err := NewInstanceApi(api.ProviderId_UNKNOWN)
	if ins != nil {
		t.Fatalf("API should be nil: %v", ins)
	}
	if err == nil {
		t.Fatalf("error should not be nil")
	}
}
