// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ctr

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/log"
)

// BaseContainer describe API to work with containers.
type BaseContainer interface {
	Name() string
	Exec(ctx context.Context, cmd string) (outstd, errstd string, err error)
	Stop(ctx context.Context, doItQuiet bool) error
	IsClosed() bool
}
type baseContainerImpl struct {
	name     string
	isCLosed bool
	ci       *serviceInfoImpl
}

// Name returns the name of container.
func (c *baseContainerImpl) Name() string {
	return c.name
}

// Exec executes docker command command for the container.
func (c *baseContainerImpl) Exec(ctx context.Context, cmd string) (outstd, errstd string, _ error) {
	return "", "", errors.Reason("run: not implemented").Err()
}

// Close stops container and mark it as closed.
func (c *baseContainerImpl) Stop(ctx context.Context, doItQuiet bool) error {
	if c.isCLosed || c.ci == nil || c.ci.ctr == nil {
		return nil
	}
	if err := c.ci.ctr.StopContainer(ctx, c.name); err != nil {
		if doItQuiet {
			log.Debugf(ctx, "Stop container %q: %s", c.name, err)
		}
		return errors.Annotate(err, "stop container").Err()
	}
	c.isCLosed = true
	return nil
}

// IsClosed tells if the container was closed.
func (c *baseContainerImpl) IsClosed() bool {
	return c.isCLosed
}
