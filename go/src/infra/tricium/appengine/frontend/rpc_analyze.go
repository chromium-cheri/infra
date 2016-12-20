// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"golang.org/x/net/context"

	"infra/tricium/api/v1"
)

// TriciumServer represents the Tricium pRPC server.
type TriciumServer struct{}

// Analyze processes one analysis request to Tricium.
//
// Launched a workflow customized to the project and listed paths.  The run ID
// in the response can be used to track the progress and results of the request
// via the Tricium UI.
func (r *TriciumServer) Analyze(c context.Context, req *tricium.TriciumRequest) (*tricium.TriciumResponse, error) {
	// TODO(emso): Move the service queue processing here and let the queue handler send a service request.
	return &tricium.TriciumResponse{ErrorCode: tricium.ErrorCode_SUCCESS}, nil
}
