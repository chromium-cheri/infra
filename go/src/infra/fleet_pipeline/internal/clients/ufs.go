package clients

import (
	"context"
	"fmt"
	"net/http"

	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"
)

const (
	devInstance  = "staging.ufs.api.cr.dev"
	prodInstance = "ufs.api.cr.dev"
)

func NewUFS(ctx context.Context, dev bool) (ufsAPI.FleetClient, error) {
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf, auth.WithScopes(auth.CloudOAuthScopes...))
	if err != nil {
		return nil, fmt.Errorf("newUFSClient: %w", err)
	}
	host := prodInstance
	if dev {
		host = devInstance
	}
	return ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C: &http.Client{
			Transport: t,
		},
		Host: host,
	}), nil
}
