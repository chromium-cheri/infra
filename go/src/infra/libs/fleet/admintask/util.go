package admintask

// import (
// 	"context"

// 	"go.chromium.org/luci/common/errors"

// 	"go.chromium.org/infra/libs/fleet/device"
// 	schedulingapi "go.chromium.org/infra/libs/fleet/scheduling/api"
// 	"go.chromium.org/infra/libs/fleet/scheduling/schedulers"
// 	"go.chromium.org/infra/libs/skylab/buildbucket"
// 	"go.chromium.org/infra/libs/skylab/common/heuristics"
// 	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
// 	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
// )

// type AdminParams struct {
// 	SchedukeClient   schedulingapi.TaskSchedulingAPI
// 	ContextNamespace string
// 	AdminService     string
// }

// func PrepareAdminParams(ctx context.Context, unitName, realBuilderName string, adminService string, ufsClient ufsAPI.FleetClient, env Env) (*AdminParams, error) {
// 	contextNamespace := env.Namespace
// 	if contextNamespace == ufsUtil.OSPartnerNamespace {
// 		adminService = ""
// 	}
// 	var sc schedulingapi.TaskSchedulingAPI
// 	if !buildbucket.IfUseScheduke(realBuilderName) {
// 		host := heuristics.NormalizeBotNameToDeviceName(unitName)
// 		pools, err := device.GetPools(ctx, ufsClient, host)
// 		if err != nil {
// 			return nil, errors.Annotate(err, "getting pools for device %s", host).Err()
// 		}
// 		if len(pools) == 0 {
// 			return nil, errors.Reason("found no pool for device %s", host).Err()
// 		}
// 		sc, err = schedulers.NewSchedukeClientForCLI(ctx, pools[0], env.AuthOptions)
// 		if err != nil {
// 			return nil, errors.Annotate(err, "initializing Scheduke client").Err()
// 		}
// 	}
// 	return &AdminParams{
// 		SchedukeClient:   sc,
// 		ContextNamespace: contextNamespace,
// 		AdminService:     adminService,
// 	}, nil
// }
