// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dumper

import (
	"context"
	"time"

	"cloud.google.com/go/bigquery"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server"

	bqlib "infra/libs/cros/lab_inventory/bq"
	"infra/unifiedfleet/app/cron"
	"infra/unifiedfleet/app/model/configuration"
	"infra/unifiedfleet/app/util"
)

// browser data is stored in default namespace and os data in os namespace
var datastoreNamespaces = []string{"", util.OSNamespace}

// Options is the dumper server configuration.
type Options struct {
	// CronInterval setups the user-specific cron interval for data dumping
	CronInterval time.Duration
}

// InitServer initializes a purger server.
func InitServer(srv *server.Server, opts Options) {
	srv.RunInBackground("ufs.dumper", func(ctx context.Context) {
		minInterval := 24 * 60 * time.Minute
		if opts.CronInterval > 0 {
			minInterval = opts.CronInterval
		}
		run(ctx, minInterval)
	})
	srv.RunInBackground("ufs.cros_inventory.dump", func(ctx context.Context) {
		cron.Run(ctx, 60*time.Minute, dumpCrosInventory)
	})
	srv.RunInBackground("ufs.change_event.BqDump", func(ctx context.Context) {
		cron.Run(ctx, 10*time.Minute, dumpChangeEvent)
	})
	srv.RunInBackground("ufs.change_event.BqDump", func(ctx context.Context) {
		cron.Run(ctx, 10*time.Minute, dumpChangeSnapshots)
	})
	srv.RunInBackground("ufs.cros_network.dump", func(ctx context.Context) {
		cron.Run(ctx, 60*time.Minute, dumpCrosNetwork)
	})
	// TODO(anushruth): Disabled machine sync as it's broken currently. Will enable it later
	// srv.RunInBackground("ufs.sync_machines.sync", func(ctx context.Context) {
	// 	cron.Run(ctx, 60*time.Minute, SyncMachinesFromAssets)
	// })
	srv.RunInBackground("ufs.sync_devices.sync", func(ctx context.Context) {
		cron.Run(ctx, 60*time.Minute, SyncAssetInfoFromHaRT)
	})
	srv.RunInBackground("ufs.sync_assets.sync", func(ctx context.Context) {
		cron.Run(ctx, 60*time.Minute, SyncAssetsFromIV2)
	})
}

func run(ctx context.Context, minInterval time.Duration) {
	cron.Run(ctx, minInterval, dump)
}

func dump(ctx context.Context) error {
	var err error
	ctx = logging.SetLevel(ctx, logging.Info)
	// Execute importing before dumping
	err1 := importCrimson(ctx)
	if err1 != nil {
		err1 = errors.Annotate(err, "importCrimson failed").Err()
		err = errors.NewMultiError(err, err1)
	}
	for _, ns := range datastoreNamespaces {
		newCtx, err2 := util.SetupNamespace(ctx, ns)
		if ns == "" {
			// This is only for printing error message for default namespace.
			ns = "default"
		}
		if err2 != nil {
			err2 = errors.Annotate(err, "Setting namespace %s failed. BQ dump skipped for namespace %s", ns, ns).Err()
			err = errors.NewMultiError(err, err2)
			continue
		}
		err2 = dumpToBQ(newCtx)
		if err2 != nil {
			err2 = errors.Annotate(err, "BQ dump for namespace %s failed", ns).Err()
			err = errors.NewMultiError(err, err2)
		}
	}
	return err
}

func dumpToBQ(ctx context.Context) (err error) {
	defer func() {
		dumpToBQTick.Add(ctx, 1, err == nil)
	}()
	logging.Infof(ctx, "Dumping to BQ")
	curTime := time.Now()
	curTimeStr := bqlib.GetPSTTimeStamp(curTime)
	if err := configuration.SaveProjectConfig(ctx, &configuration.ProjectConfigEntity{
		Name:             getProject(ctx),
		DailyDumpTimeStr: curTimeStr,
	}); err != nil {
		return err
	}
	bqClient := get(ctx)
	if err := dumpConfigurations(ctx, bqClient, curTimeStr); err != nil {
		return errors.Annotate(err, "dump configurations").Err()
	}
	if err := dumpRegistration(ctx, bqClient, curTimeStr); err != nil {
		return errors.Annotate(err, "dump registrations").Err()
	}
	if err := dumpInventory(ctx, bqClient, curTimeStr); err != nil {
		return errors.Annotate(err, "dump inventories").Err()
	}
	if err := dumpState(ctx, bqClient, curTimeStr); err != nil {
		return errors.Annotate(err, "dump states").Err()
	}
	logging.Debugf(ctx, "Dump is successfully finished")
	return nil
}

func dumpChangeEvent(ctx context.Context) (err error) {
	defer func() {
		dumpChangeEventTick.Add(ctx, 1, err == nil)
	}()
	ctx = logging.SetLevel(ctx, logging.Info)
	for _, ns := range datastoreNamespaces {
		newCtx, err1 := util.SetupNamespace(ctx, ns)
		if ns == "" {
			// This is only for printing error message for default namespace.
			ns = "default"
		}
		logging.Debugf(newCtx, "Dumping change events to BQ for namesapce %s", ns)
		if err1 != nil {
			err1 = errors.Annotate(err, "Setting namespace %s failed. BQ dump for change events skipped for namespace %s", ns, ns).Err()
			err = errors.NewMultiError(err, err1)
			continue
		}
		err1 = dumpChangeEventHelper(newCtx, get(newCtx))
		if err1 != nil {
			err1 = errors.Annotate(err, "BQ dump for change events for namespace %s failed", ns).Err()
			err = errors.NewMultiError(err, err1)
		}
	}
	return err
}

func dumpChangeSnapshots(ctx context.Context) (err error) {
	defer func() {
		dumpChangeSnapshotTick.Add(ctx, 1, err == nil)
	}()
	ctx = logging.SetLevel(ctx, logging.Info)
	for _, ns := range datastoreNamespaces {
		newCtx, err1 := util.SetupNamespace(ctx, ns)
		if ns == "" {
			// This is only for printing error message for default namespace.
			ns = "default"
		}
		logging.Debugf(newCtx, "Dumping change snapshots to BQ for namesapce %s", ns)
		if err1 != nil {
			err1 = errors.Annotate(err, "Setting namespace %s failed. BQ dump for change snapshots skipped for namespace %s", ns, ns).Err()
			err = errors.NewMultiError(err, err1)
			continue
		}
		err1 = dumpChangeSnapshotHelper(newCtx, get(newCtx))
		if err1 != nil {
			err1 = errors.Annotate(err, "BQ dump for change snapshots for namespace %s failed", ns).Err()
			err = errors.NewMultiError(err, err1)
		}
	}
	return err
}

func dumpCrosInventory(ctx context.Context) (err error) {
	defer func() {
		dumpCrosInventoryTick.Add(ctx, 1, err == nil)
	}()
	// In UFS write to 'os' namespace
	ctx, err = util.SetupNamespace(ctx, util.OSNamespace)
	if err != nil {
		return err
	}
	ctx = logging.SetLevel(ctx, logging.Info)
	return importCrosInventory(ctx)
}

func dumpCrosNetwork(ctx context.Context) (err error) {
	defer func() {
		dumpCrosNetworkTick.Add(ctx, 1, err == nil)
	}()
	// In UFS write to 'os' namespace
	ctx, err = util.SetupNamespace(ctx, util.OSNamespace)
	if err != nil {
		return err
	}
	return importCrosNetwork(ctx)
}

// unique key used to store and retrieve context.
var contextKey = util.Key("ufs bigquery-client key")
var projectKey = util.Key("ufs project key")

// Use installs bigquery client to context.
func Use(ctx context.Context, bqClient *bigquery.Client) context.Context {
	return context.WithValue(ctx, contextKey, bqClient)
}

func get(ctx context.Context) *bigquery.Client {
	return ctx.Value(contextKey).(*bigquery.Client)
}

// UseProject installs project name to context.
func UseProject(ctx context.Context, project string) context.Context {
	return context.WithValue(ctx, projectKey, project)
}

func getProject(ctx context.Context) string {
	return ctx.Value(projectKey).(string)
}
