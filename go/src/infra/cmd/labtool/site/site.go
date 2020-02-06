// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package site

import (
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/hardcoded/chromeinfra"
)

type Environment struct {
	InventoryService string
}

var Prod = Environment{
	InventoryService: "cros-lab-inventory.appspot.com",
}

var Dev = Environment{
	InventoryService: "cros-lab-inventory-dev.appspot.com",
}

var DefaultAuthOptions = chromeinfra.DefaultAuthOptions()

var DefaultPRPCOptions *prpc.Options
