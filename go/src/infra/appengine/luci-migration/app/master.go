// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package app

import (
	"net/http"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/server/router"
	"github.com/luci/luci-go/server/templates"

	"infra/appengine/luci-migration/config"
	"infra/appengine/luci-migration/storage"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/auth"
)

type masterViewModel struct {
	Name     string
	Builders []masterBuilderViewModel
}

type masterBuilderViewModel struct {
	Name                  string
	StatusKnown           bool
	MigrationStatus       storage.MigrationStatus
	CorrectnessPercentage int
	SpeedPercentage       int
}

func handleMasterPage(c *router.Context) error {
	master := c.Params.ByName("master")
	if master == "" {
		http.Error(c.Writer, "master unspecified in URL", http.StatusBadRequest)
		return nil
	}

	viewModel, err := masterPage(c.Context, master)
	if err == errNotFound {
		http.NotFound(c.Writer, c.Request)
		return nil
	}
	if err != nil {
		return err
	}
	templates.MustRender(c.Context, c.Writer, "pages/master.html", templates.Args{"Model": viewModel})
	return nil
}

func masterPage(c context.Context, master string) (*masterViewModel, error) {
	model := &masterViewModel{Name: master}

	// Get master config.
	cfg, err := config.Get(c)
	if err != nil {
		return nil, err
	}
	var masterCfg *config.Buildbot_Master
	for _, m := range cfg.GetBuildbot().GetMasters() {
		if m.Name == master {
			masterCfg = m
			break
		}
	}
	if masterCfg == nil {
		return nil, errNotFound
	}

	// Check access.
	hasInternalAccess, err := auth.IsMember(c, internalAccessGroup)
	if err != nil {
		return nil, err
	}
	if !masterCfg.Public && !hasInternalAccess {
		return nil, errNotFound
	}

	// Fetch builders.
	q := datastore.NewQuery(storage.BuilderKind)
	q = storage.BuilderMasterFilter(c, q, master)
	if !hasInternalAccess {
		q = q.Eq("Public", true) // be paranoid
	}
	var builders []*storage.Builder
	if err := datastore.GetAll(c, q, &builders); err != nil {
		return nil, err
	}
	logging.Debugf(c, "fetched %d builders", len(builders))

	model.Builders = make([]masterBuilderViewModel, 0, len(builders))
	for _, b := range builders {
		if !b.Public && !hasInternalAccess {
			continue
		}

		model.Builders = append(model.Builders, masterBuilderViewModel{
			Name:                  b.ID.Builder,
			StatusKnown:           b.Migration.Status != storage.StatusUnknown,
			MigrationStatus:       b.Migration.Status,
			CorrectnessPercentage: int(100 * b.Migration.Correctness),
			SpeedPercentage:       int(100 * b.Migration.Speed),
		})
	}
	return model, nil
}
