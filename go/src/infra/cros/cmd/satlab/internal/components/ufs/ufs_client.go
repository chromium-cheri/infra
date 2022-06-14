package ufs

import (
	"context"
	"infra/cmd/shivas/site"
	"infra/cmdsupport/cmdlib"
	ufsModels "infra/unifiedfleet/api/v1/models"
	ufsApi "infra/unifiedfleet/api/v1/rpc"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/grpc/prpc"
)

type UFSClient interface {
	GetDut(context.Context, *ufsApi.GetMachineLSERequest) (*ufsModels.MachineLSE, error)
	GetAsset(context.Context, *ufsApi.GetAssetRequest) (*ufsModels.Asset, error)
}

type clientImpl struct {
	client ufsApi.FleetClient
}

func (c *clientImpl) GetDut(ctx context.Context, req *ufsApi.GetMachineLSERequest) (*ufsModels.MachineLSE, error) {
	return c.client.GetMachineLSE(ctx, req)
}

func (c *clientImpl) GetAsset(ctx context.Context, req *ufsApi.GetAssetRequest) (*ufsModels.Asset, error) {
	return c.client.GetAsset(ctx, req)
}

func NewUFSClient(ctx context.Context, ufsService string, authFlags *authcli.Flags) (UFSClient, error) {
	httpClient, err := cmdlib.NewHTTPClient(ctx, authFlags)

	if err != nil {
		return nil, err
	}

	client := ufsApi.NewFleetPRPCClient(&prpc.Client{
		C:       httpClient,
		Host:    ufsService,
		Options: site.DefaultPRPCOptions,
	})

	return &clientImpl{client: client}, nil
}
