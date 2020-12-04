package util

import (
	"context"
	"fmt"
	"net/http"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/info"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"
	"google.golang.org/grpc"

	iv2api "infra/appengine/cros/lab_inventory/api/v1"
	"infra/unifiedfleet/app/config"
)

// InventoryV2Client interface is used to call RPCs in InventoryV2
//
// Note: run `mockgen -source=inventory_v2.go -destination=fake/inventory_v2.mock.go` if you update the interface.
//	 See app/controller/dut_test.go for mocking inventory client
type InventoryV2Client interface {
	DeviceConfigsExists(ctx context.Context, in *iv2api.DeviceConfigsExistsRequest, opts ...grpc.CallOption) (*iv2api.DeviceConfigsExistsResponse, error)
}

// NewInventoryV2Client creates a new inventory V2 client for RPCs.
func NewInventoryV2Client(ctx context.Context) (InventoryV2Client, error) {
	host := config.Get(ctx).CrosInventoryHost
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get RPC transport to inventory service").Err()
	}
	ic := iv2api.NewInventoryPRPCClient(&prpc.Client{
		C:    &http.Client{Transport: t},
		Host: host,
		Options: &prpc.Options{
			UserAgent: fmt.Sprintf("%s/%s", info.AppID(ctx), info.VersionID(ctx)),
		},
	})
	return ic, nil
}
