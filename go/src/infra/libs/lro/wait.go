// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package lro

import (
	"context"

	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"google.golang.org/grpc"
)

// WaitUntilDone waits until the long-running operation specified by the
// provided WaitOperationRequest is done. If the operation is already done,
// it returns immediately.
// Unlike OperationsClient's WaitOperation(), it only returns on context
// timeout or completion of the operation.
func WaitUntilDone(ctx context.Context, client longrunning.OperationsClient, req *longrunning.WaitOperationRequest, opts ...grpc.CallOption) (*longrunning.Operation, error) {
	// WaitOperation() can return before the provided timeout even though the
	// underlying operation is in progress. Thus, we must loop until timeout
	// ourselves.
	for {
		// WaitOperation respects timeout in the RPC Context as well as through
		// an explicit field in WaitOperationRequest. We depend on Context
		// cancellation for timeouts (like everywhere else in this codebase).
		// On timeout, WaitOperation() will return an appropriate error
		// response.
		op, err := client.WaitOperation(ctx, req, opts...)
		if err != nil {
			return op, err
		}
		if op.Done {
			return op, nil
		}
	}
}
