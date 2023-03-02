// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc/metadata"

	steps "infra/cros/cmd/labpack/internal/steps"
	ufsUtil "infra/unifiedfleet/app/util"
)

// TestSetNamespaceFromInput tests that the context is set correctly with UFS
// context based on the input from proto
func TestSetNamespaceFromInput(t *testing.T) {
	tests := []struct {
		name           string
		inputNamespace string
		wantNamespace  string
	}{
		{
			name:           "no namespace set",
			inputNamespace: "",
			wantNamespace:  ufsUtil.OSNamespace,
		},
		{
			name:           "namespace set",
			inputNamespace: ufsUtil.OSPartnerNamespace,
			wantNamespace:  ufsUtil.OSPartnerNamespace,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			labpackInput := &steps.LabpackInput{
				InventoryNamespace: tt.inputNamespace,
			}
			ctx = setNamespaceFromInput(ctx, labpackInput)

			got, err := getContextNamespace(ctx)
			if err != nil {
				t.Errorf("unexpected err: %s", err)
			}
			if got != tt.wantNamespace {
				t.Errorf("setNamespaceFromInput() = %v, want %v", got, tt.wantNamespace)
			}
		})
	}
}

// getContextNamespace read namespace value from the context.
func getContextNamespace(ctx context.Context) (string, error) {
	md, ok := metadata.FromOutgoingContext(ctx)
	if ok {
		for _, v := range md.Get(ufsUtil.Namespace) {
			if v != "" {
				return v, nil
			}
		}
	}

	return "", errors.New("no namespace in context")
}
