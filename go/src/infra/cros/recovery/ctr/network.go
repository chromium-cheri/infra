// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ctr

import (
	"context"

	testapi "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/log"
)

// BaseContainer describe API to work with container manipulation.
type Network interface {
	Name() string
	Close(ctx context.Context, doItQuite bool) error
	IsClosed() bool
}
type networkImpl struct {
	name     string
	isClosed bool
	ci       *infoImpl
}

// Name returns the name of container.
func (c *networkImpl) Name() string {
	return c.name
}

// Stop stops conrtainer and mark it as closed.
func (c *networkImpl) Close(ctx context.Context, doItQuite bool) error {
	if c.isClosed {
		return nil
	}
	log.Debugf(ctx, "Close network %q!", c.name)
	c.isClosed = true
	return nil
}

// IsClosed tells if the container was closed.
func (c *networkImpl) IsClosed() bool {
	return c.isClosed
}

// GetNetwork find or create requested network.
func (c *infoImpl) GetNetwork(ctx context.Context, name string) (_ Network, rErr error) {
	if name == "" {
		return nil, errors.Reason("get network: invalid request").Err()
	} else if c.ctr.CtrClient == nil {
		return nil, errors.Reason("get network: ctr-client not found, probably server is not started").Err()
	}
	if item, ok := c.networkCache[name]; ok && !item.IsClosed() {
		log.Infof(ctx, "Got network %q from cache!", item.Name())
		return item, nil
	}
	n := &networkImpl{
		isClosed: false,
		name:     name,
		ci:       c,
	}

	// If network present in docker level then no need to create it.
	if res, err := c.ctr.CtrClient.GetNetwork(ctx, &testapi.GetNetworkRequest{Name: n.name}); err != nil {
		log.Debugf(ctx, "Network %q is not found in the docker level: %s", n.name, err)
	} else {
		log.Infof(ctx, "Network %q found: %v", n.name, res)
		c.networkCache[n.name] = n
		return n, nil
	}
	// So network was not exist before. Let's create it.
	if res, err := c.ctr.CtrClient.CreateNetwork(ctx, &testapi.CreateNetworkRequest{Name: n.name}); err != nil {
		return nil, errors.Annotate(err, "get network %q", n.name).Err()
	} else {
		log.Infof(ctx, "Network %q created: %v", n.name, res)
		c.networkCache[n.name] = n
		return n, nil
	}
}
