// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package inv provides option to build connection to Inventory server service.
package inv

import (
	"net"

	"go.chromium.org/luci/common/errors"
	"google.golang.org/grpc"

	invAPI "go.chromium.org/chromiumos/config/go/test/lab/api"
)

// NewClient initialize and return new client to work with Inventory server service.
func NewClient() (invAPI.InventoryServiceClient, error) {
	l, err := net.Listen("tcp", ":1485")
	if err != nil {
		return nil, errors.Annotate(err, "Create a net listener").Err()
	}

	conn, err := grpc.Dial(l.Addr().String(), grpc.WithInsecure())
	if err != nil {
		return nil, errors.Annotate(err, "Dial").Err()
	}
	defer conn.Close()

	cl := invAPI.NewInventoryServiceClient(conn)

	return cl, nil
}
