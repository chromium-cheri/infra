// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"golang.org/x/net/context"

	admin "infra/tricium/api/admin/v1"
)

func (*configServer) ProjectDetails(c context.Context, req *admin.ProjectDetailsRequest) (*admin.ProjectDetailsResponse, error) {
	//TODO(emso): implement
	return &admin.ProjectDetailsResponse{}, nil
}
