// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:generate mockgen -source=controller.go -package repoimport -destination controller.mock.go Controller

package repoimport

import (
	"context"

	"infra/appengine/cr-rev/common"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/limiter"
)

const channelSize = 10000

// Controller is the main interface for importing entire Git repositories.
type Controller interface {
	// Index schedules import of repo and returns immediately (non blocking
	// operation). There are no guarentees if the import will be successful
	// and when will be done.
	Index(repo common.GitRepository)
	// Start continuously processes imports scheduled by Index function.
	// This function exists on context cancellation.
	Start(ctx context.Context)
}

type controller struct {
	ch      chan common.GitRepository
	limiter *limiter.Limiter
}

// NewController creates import controller that can import desired repositories
// one at the time.
func NewController() Controller {
	return &controller{
		ch: make(chan common.GitRepository, channelSize),
	}
}

// Index schedules import of repo and returns immediately.
func (c *controller) Index(repo common.GitRepository) {
	c.ch <- repo
}

// Start continuously processes imports scheduled by Index function. Only one
// repository will be indexed at the time.
func (c *controller) Start(ctx context.Context) {
	for {
		select {
		case repo := <-c.ch:
			ri, err := getImporter(ctx, repo)
			if err != nil {
				logging.WithError(err).Errorf(
					ctx,
					"error initializing import repository %s/%s",
					repo.Host, repo.Name)
				continue
			}
			err = ri.Run(ctx)
			if err != nil {
				logging.WithError(err).Errorf(ctx, "failed to import repository")
			}

		case <-ctx.Done():
			return
		}
	}
}
