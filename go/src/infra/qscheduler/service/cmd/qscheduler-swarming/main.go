// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Command qscheduler-swarming implements a qscheduler server process for GKE
// environment.
package main

import (
	"context"
	"flag"
	"time"

	"infra/qscheduler/service/app/config"
	"infra/qscheduler/service/app/eventlog"
	"infra/qscheduler/service/app/frontend"
	snapshotlog "infra/qscheduler/service/app/snapshot"
	"infra/qscheduler/service/app/state/nodestore"

	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server"
)

func main() {
	cfgLoader := config.Loader{}
	cfgLoader.RegisterFlags(flag.CommandLine)

	server.Main(nil, func(srv *server.Server) error {
		// Don't check groups when running in dev mode, for simplicity.
		frontend.SkipAuthorization = !srv.Options.Prod

		// Load qscheduler service config form a local file (deployed via GKE),
		// periodically reread it to pick up changes without full restart.
		if _, err := cfgLoader.Load(); err != nil {
			return err
		}
		srv.RunInBackground("qscheduler.config", cfgLoader.ReloadLoop)

		// housekeeping peridicallly does below jobs:
		// - cleanup old nodestore
		// - upload the snapshot of the schduler state to Bigquery.
		srv.RunInBackground("qscheduler.housekeeping", houseKeeping)

		eventlogInserter, err := eventlog.NewRAMBufferedBQInserter(srv.Context,
			srv.Options.CloudProject, eventlog.DatasetID, eventlog.TableID)
		if err != nil {
			return err
		}
		srv.RegisterCleanup(func() { eventlogInserter.CloseAndDrain(srv.Context) })

		// Create a inserter to stream snapshotlog entites to Bigquery.
		snapshotlogInserter, err := eventlog.NewRAMBufferedBQInserter(srv.Context,
			srv.Options.CloudProject, snapshotlog.DatasetID, snapshotlog.TableID)
		if err != nil {
			return err
		}
		srv.RegisterCleanup(func() { snapshotlogInserter.CloseAndDrain(srv.Context) })

		// Make config and eventlog implementations available to all handlers.
		srv.Context = config.Use(srv.Context, cfgLoader.Config)
		srv.Context = eventlog.Use(srv.Context, bi)
		srv.Context = snapshot.Use(srv.Context, biSnapshot)

		// Install main API services.
		frontend.InstallServices(srv.PRPC)
		return nil
	})
}

// houseKeeping runs as a background goroutine to cleanup old entities.
func houseKeeping(ctx context.Context) {
	for {
		clockResult := <-clock.After(ctx, 1*time.Minute)
		if clockResult.Err != nil {
			// Context was cancelled.
			logging.Errorf(ctx, "cleanup loop terminating: %s", clockResult.Err)
			return
		}

		IDs, err := nodestore.List(ctx)
		if err != nil {
			logging.Errorf(ctx, "cleanup loop: list: %s", err.Error())
			continue
		}

		for _, ID := range IDs {
			s := nodestore.For(ID)

			if qscheduler, err := s.Get(ctx); err == nil {
				if biErr := snapshotlog.SchedulerStates(ctx, qscheduler.Scheduler.ToSnapshot(ID)); biErr == nil {
					logging.Infof(ctx, "upload snapshot: pool %s: uploaded", ID)
				} else {
					logging.Errorf(ctx, "failed to upload the scheduler state: pool %s: %s", ID, biErr.Error())
				}
			} else {
				logging.Errorf(ctx, "failed to get the scheduler state: pool %s: %s", ID, err.Error())
			}

			cctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
			cleaned, err := s.Clean(cctx)
			cancel()

			if err == nil {
				logging.Infof(ctx, "cleanup loop: pool %s: cleaned %d entities", ID, cleaned)
			} else {
				logging.Errorf(ctx, "cleanup loop: pool %s: %s", ID, err.Error())
			}
		}
	}
}

func logSnapshot(ctx context.Context, poolID string) error {
	s := nodestore.For(poolID)
	qscheduler, err := s.Get(ctx)
	if err != nil {
	  return err
	}
	err = snapshot.SchedulerStates(...)
	if err != nil {
	  return err
	}
	
	// log success
  }