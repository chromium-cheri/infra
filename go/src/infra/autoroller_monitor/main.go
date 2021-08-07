package main

import (
	"context"
	"net/http"
	"os"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/common/tsmon"
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"
	"go.chromium.org/luci/common/tsmon/target"

	rpcpb "infra/autoroller_monitor/rpc"
)

var (
	numFailed = metric.NewIntWithTargetType(
		"autoroller/num_failed",
		target.TaskType,
		"Number of consecutive roll failures",
		nil,
		field.String("mode"),
	)
	numBehind = metric.NewIntWithTargetType(
		"autoroller/num_behind",
		target.TaskType,
		"Number of not-yet-rolled revisions",
		nil,
		field.String("mode"),
	)
	lastRoll = metric.NewIntWithTargetType(
		"autoroller/last_roll",
		target.TaskType,
		"Epoch time of the last roll attempted",
		nil,
		field.String("mode"),
		field.String("result"),
	)
	oldestNotRolledRev = metric.NewIntWithTargetType(
		"autoroller/oldest_not_rolled_revision",
		target.TaskType,
		"The creation time of the oldest revision that has not been rolled yet",
		nil,
	)
)

func initTSMon(ctx context.Context) error {
	tsmonFlags := tsmon.NewFlags()
	tsmonFlags.Flush = "manual"
	tsmonFlags.Endpoint = "https://prodxmon-pa.googleapis.com/v1:insert"
	//tsmonFlags.Endpoint = "file://"
	tsmonFlags.Credentials = "key.json"
	if err := tsmon.InitializeFromFlags(ctx, &tsmonFlags); err != nil {
		return errors.Annotate(err, "initTSMon").Err()
	}

	return nil
}

// Run the implementation in a local server
func main() {
	ctx := context.Background()
	loggingConfig := logging.Config{Level: logging.Error}
	ctx = gologger.StdConfig.Use(ctx)
	ctx = loggingConfig.Set(ctx)

	if err := initTSMon(ctx); err != nil {
		logging.Errorf(ctx, "%s", err)
		os.Exit(1)
	}

	cl := rpcpb.NewAutoRollServiceProtobufClient("https://autoroll.skia.org", &http.Client{})
	resp, err := cl.GetRollers(ctx, &rpcpb.GetRollersRequest{})
	if err != nil {
		logging.Errorf(ctx, "GetRollers: %s", err)
		return
	}

	for _, r := range resp.Rollers {
		tc := target.Set(ctx, &target.Task{
			ServiceName: "autoroller-monitor",
			DataCenter:  "hawaii",
			HostName:    "desktop",
			JobName:     r.RollerId,
		})
		numFailed.Set(tc, int64(r.NumFailed), r.Mode.String())
		numBehind.Set(tc, int64(r.NumBehind), r.Mode.String())

		res, err := cl.GetStatus(ctx, &rpcpb.GetStatusRequest{RollerId: r.RollerId})
		if err != nil {
			logging.Errorf(ctx, "GetStatus(%q): %s", r.RollerId, err)
			os.Exit(1)
		}
		rollStatus := res.Status
		if rollStatus.LastRoll == nil {
			continue
		}
		lastRoll.Set(
			tc, rollStatus.LastRoll.Modified.AsTime().Unix(),
			r.Mode.String(), rollStatus.LastRoll.Result.String(),
		)

		notRolled := rollStatus.NotRolledRevisions
		if len(notRolled) == 0 {
			continue
		}
		// Revisions are sorted in reverse chronological order.
		// : https://pkg.go.dev/go.skia.org/infra/autoroll/go/repo_manager#RepoManager
		oldestNotRolledRev.Set(tc, notRolled[len(notRolled)-1].Time.AsTime().Unix())
	}

	tsmon.Flush(ctx)
}
