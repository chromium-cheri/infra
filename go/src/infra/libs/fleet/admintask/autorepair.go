package admintask

import (
	"context"
	"fmt"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	"go.chromium.org/infra/libs/fleet/device"
	"go.chromium.org/infra/libs/skylab/buildbucket"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
)

const (
	ClientTag = "client:fleet-admin-lib"
)

// Env holds the environment variables needed for scheduling an autorepair task
type Env struct {
	AdminService        string
	UnifiedFleetService string
	SwarmingService     string
	Namespace           string
	PRPCOptions         *prpc.Options
	AuthOptions         auth.Options
}

type CIPDVersion int32

const (
	CIPDVersionUnknown CIPDVersion = iota
	CIPDVersionProd
	CIPDVersionLatest
)

// AutorepairOptions holds the params for scheduling an autorepair task
type AutorepairOptions struct {
	Version       CIPDVersion
	TaskName      string
	BuilderName   string
	BuilderBucket string
	AllowRecovery bool
}

func ScheduleAutorepairTask(
	ctx context.Context,
	ufsClient ufsAPI.FleetClient,
	bbClient buildbucket.Client,
	envDetails Env,
	dutName string,
	dutHive string,
	options AutorepairOptions,
	sessionTag string,
) (taskURL string, err error) {
	builderName := options.BuilderName
	taskName := options.TaskName
	realBuilderName := buildbucket.BuilderNamePerHive(builderName, dutHive)
	adminParams, err := PrepareAdminParams(ctx, dutName, realBuilderName, envDetails.AdminService, ufsClient, envDetails)
	if err != nil {
		return "", errors.Annotate(err, "failed to prepare admin params").Err()
	}

	di, err := device.GetDeviceInfo(ctx, ufsClient, dutName)
	if err != nil {
		return "", errors.Annotate(err, "failed to get device info").Err()
	}

	extraTags := []string{
		sessionTag,
		"task:recovery",
		ClientTag,
		"qs_account:unmanaged_p0",
		fmt.Sprintf("version:%s", buildbucket.CipdVersion(options.Version == CIPDVersionLatest)),
	}

	url, _, err := buildbucket.CreateTask(
		ctx,
		bbClient,
		adminParams.SchedukeClient,
		buildbucket.CipdVersion(options.Version == CIPDVersionLatest),
		&buildbucket.Params{
			UnitName:           dutName,
			UnitID:             di.ID,
			TaskName:           taskName,
			BuilderName:        realBuilderName,
			BuilderBucket:      options.BuilderBucket,
			EnableRecovery:     options.AllowRecovery,
			AdminService:       adminParams.AdminService,
			InventoryService:   envDetails.UnifiedFleetService,
			InventoryNamespace: adminParams.ContextNamespace,
			UpdateInventory:    true,
			ExtraTags:          extraTags,
		},
		ClientTag,
	)

	if err != nil {
		return "", errors.Annotate(err, "failed to create task").Err()
	}
	return url, nil
}
