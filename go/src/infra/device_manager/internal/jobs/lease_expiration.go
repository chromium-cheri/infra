// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package jobs

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/logging"

	"infra/device_manager/internal/controller"
	"infra/device_manager/internal/database"
	"infra/device_manager/internal/frontend"
	"infra/device_manager/internal/model"
)

// maxExpiryJobs sets the maximum concurrent jobs for this cron.
const maxExpiryJobs = 100

// ExpireLeases registers the cron to end all expired Leases and release the
// corresponding Devices.
func ExpireLeases(ctx context.Context, serviceClients frontend.ServiceClients) error {
	leases, err := getAllExpiredLeases(ctx, serviceClients)
	if err != nil {
		return err
	}
	logging.Debugf(ctx, "ExpireLeases: found %d expired leases", len(leases))

	// loop through all expired leases and release the Devices
	waitQueue := make(chan struct{}, maxExpiryJobs)
	wg := sync.WaitGroup{}
	for _, l := range leases {
		waitQueue <- struct{}{}
		wg.Add(1)
		go releaseDeviceAndLog(ctx, waitQueue, &wg, serviceClients, l)
	}
	wg.Wait()
	close(waitQueue)

	return nil
}

// getAllExpiredLeases retrieves all expired leases from db
func getAllExpiredLeases(ctx context.Context, serviceClients frontend.ServiceClients) ([]model.DeviceLeaseRecord, error) {
	timeNow := time.Now()
	logging.Debugf(ctx, "ExpireLeases: getting leases expired before %v", timeNow)

	var (
		leases        []model.DeviceLeaseRecord
		leasesBatch   []model.DeviceLeaseRecord
		nextPageToken database.PageToken
		err           error
	)

	filter := fmt.Sprintf("expiration_time <= %s AND released_time IS NULL", timeNow.Format(time.RFC3339Nano))
	for {
		leasesBatch, nextPageToken, err = model.ListLeases(ctx, serviceClients.DBClient.Conn, nextPageToken, 1, filter)
		if err != nil {
			return nil, err
		}
		logging.Debugf(ctx, "ExpireLeases: next page token: %s", nextPageToken)

		leases = append(leases, leasesBatch...)
		if nextPageToken == "" {
			break
		}
	}
	return leases, nil
}

// releaseDeviceAndLog releases a Device and logs the outcome
func releaseDeviceAndLog(ctx context.Context, queue chan struct{}, wg *sync.WaitGroup, serviceClients frontend.ServiceClients, lease model.DeviceLeaseRecord) {
	// catch panic and continue
	defer func() {
		if err := recover(); err != nil {
			logging.Debugf(ctx, "panic occurred: %s", err)
		}
		<-queue
		wg.Done()
	}()

	resp, err := controller.ReleaseDevice(ctx, serviceClients.DBClient.Conn, serviceClients.PubSubClient, &api.ReleaseDeviceRequest{
		LeaseId: lease.ID,
	})

	if err != nil {
		logging.Errorf(ctx, "ExpireLease: failed to release expired lease %s", lease.ID)
		return
	}
	logging.Debugf(ctx, "ExpireLease: released expired lease %s", resp.GetLeaseId())
}
