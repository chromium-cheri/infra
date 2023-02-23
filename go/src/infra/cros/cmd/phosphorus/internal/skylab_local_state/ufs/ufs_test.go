// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package ufs provides option t build connection to UFS service.
package ufs

import (
	"context"
	"testing"

	"infra/unifiedfleet/app/util"
	ufsutil "infra/unifiedfleet/app/util"

	"go.chromium.org/luci/common/errors"
	"google.golang.org/grpc/metadata"
)

func TestSetNamespaceWithDefault(t *testing.T) {
	tests := []struct {
		name          string
		inputNS       string
		defaultNS     string
		wantContextNS string
	}{
		{
			name:          "empty input",
			inputNS:       "",
			defaultNS:     ufsutil.OSNamespace,
			wantContextNS: ufsutil.OSNamespace,
		},
		{
			name:          "nonempty input",
			inputNS:       ufsutil.OSPartnerNamespace,
			defaultNS:     ufsutil.OSNamespace,
			wantContextNS: ufsutil.OSPartnerNamespace,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			ctx = SetNamespaceWithDefault(ctx, tt.inputNS, tt.defaultNS)
			gotNS, _ := fetchNamespaceFromContext(ctx)
			if gotNS != tt.wantContextNS {
				t.Errorf("SetNamespaceWithDefault() = %v, want %v", gotNS, tt.wantContextNS)
			}
		})
	}
}

func fetchNamespaceFromContext(ctx context.Context) (string, error) {
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		return "", errors.New("no metadata")
	}
	namespace, ok := md[util.Namespace]
	if !ok {
		return "", errors.New("no namespace in metadata")
	}

	return namespace[0], nil
}
