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

// Package cron implements handlers for appengine cron targets in this app.
//
// All actual logic related to inventory management should be implemented in the
// main inventory API.
package cron

import (
	"net/http"
	// fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"go.chromium.org/luci/appengine/gaemiddleware"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"

	"infra/appengine/cros-inventory/api"
	"infra/appengine/cros-inventory/app/frontend"
)

// InstallHandlers installs handlers for cron jobs that are part of this app.
//
// All handlers serve paths under /internal/cron/*
// These handlers can only be called by appengine's cron service.
func InstallHandlers(r *router.Router, mwBase router.MiddlewareChain) {
	mwCron := mwBase.Extend(gaemiddleware.RequireCron)
	// This is a temporary cron job to update device configs for all devices.
	// After this cron starts running, device config updating will be banned
	// in repair tasks.
	r.GET("/internal/cron/update-device-configs", mwCron, logAndSetHTTPErr(UpdateDeviceConfigCronHandler))
	// This is a temporary cron job to sync lab configs from git inventory.
	r.GET("/internal/cron/sync-git-inventory", mwCron, logAndSetHTTPErr(SyncGitInventoryCronHandler))
}

// SyncGitInventoryCronHandler sync lab configs from git inventory.
func SyncGitInventoryCronHandler(c *router.Context) (err error) {
	defer func() {
		SyncGitInventoryTick.Add(c.Context, 1, err == nil)
	}()
	is := frontend.InventoryServerImpl{}
	req := &api.SyncRequest{}
	_, err = is.Sync(c.Context, req)
	if err != nil {
		return err
	}
	logging.Infof(c.Context, "successfully sync git inventory")
	return nil
}

// UpdateDeviceConfigCronHandler updates device config of all DUTs.
func UpdateDeviceConfigCronHandler(c *router.Context) (err error) {
	defer func() {
		UpdateDeviceConfigTick.Add(c.Context, 1, err == nil)
	}()
	is := frontend.InventoryServerImpl{}
	req := &api.UpdateDeviceConfigRequest{
		InventorySource: api.InventorySource_INVENTORY_GIT,
	}
	_, err = is.UpdateDeviceConfig(c.Context, req)
	if err != nil {
		return err
	}
	logging.Infof(c.Context, "successfully update device config")
	return nil
}

func logAndSetHTTPErr(f func(c *router.Context) error) func(*router.Context) {
	return func(c *router.Context) {
		if err := f(c); err != nil {
			http.Error(c.Writer, "Internal server error", http.StatusInternalServerError)
		}
	}
}
