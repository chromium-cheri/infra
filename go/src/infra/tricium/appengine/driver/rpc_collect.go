// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package driver

import (
	"golang.org/x/net/context"

	admin "infra/tricium/api/admin/v1"
)

// Collect processes one collect request to the Tricium driver.
func (r *driverServer) Collect(c context.Context, req *admin.CollectRequest) (*admin.CollectResponse, error) {
	/* ...
	if err != nil {
		return nil, grpc.Errorf(codes.Internal, "...: %v", err)
	}
	*/
	return &admin.CollectResponse{}, nil
}
