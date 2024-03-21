// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package ufs contains the implementation of fetch data from UFS.
package ufs

import (
	"context"

	// UFS and shivas still uses deprecated "github.com/golang/protobuf/proto" package, hence we use the apater here.
	"google.golang.org/protobuf/protoadapt"

	shivasUtil "infra/cmd/shivas/utils"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

func GetAllChromeosDuts(ctx context.Context, ic ufsAPI.FleetClient) ([]*ufspb.MachineLSE, error) {
	ctx = shivasUtil.SetupContext(ctx, ufsUtil.OSNamespace)
	// TODO, move shared util to a standalone directory.
	res, err := shivasUtil.BatchList(ctx, ic, listMachineLSEs, []string{}, 0, false, false)
	if err != nil {
		return nil, err
	}
	lses := make([]*ufspb.MachineLSE, len(res))
	for i, r := range res {
		lses[i] = r.(*ufspb.MachineLSE)
	}
	return lses, nil
}

func GetChromeosDut(ctx context.Context, ic ufsAPI.FleetClient, name string) (*ufspb.MachineLSE, error) {
	ctx = shivasUtil.SetupContext(ctx, ufsUtil.OSNamespace)
	res, err := shivasUtil.GetSingleMachineLSE(ctx, ic, name)
	if err != nil {
		return nil, err
	}
	return res.(*ufspb.MachineLSE), nil
}

// ListHosts calls the list MachineLSE in UFS to get a list of MachineLSEs
func listMachineLSEs(ctx context.Context, ic ufsAPI.FleetClient, pageSize int32, pageToken, filter string, keysOnly, full bool) ([]protoadapt.MessageV1, string, error) {
	req := &ufsAPI.ListMachineLSEsRequest{
		PageSize:  pageSize,
		PageToken: pageToken,
		Filter:    filter,
		KeysOnly:  keysOnly,
		Full:      full,
	}
	res, err := ic.ListMachineLSEs(ctx, req)
	if err != nil {
		return nil, "", err
	}
	protos := make([]protoadapt.MessageV1, len(res.GetMachineLSEs()))
	for i, kvm := range res.GetMachineLSEs() {
		protos[i] = kvm
	}
	return protos, res.GetNextPageToken(), nil
}
