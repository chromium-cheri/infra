// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skylab

import (
	"bytes"
	"context"

	"github.com/golang/protobuf/jsonpb"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	swarming_api "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/isolated"

	"infra/cmd/cros_test_platform/internal/execution/isolate"
)

const resultsFileName = "results.json"

func getAutotestResult(ctx context.Context, outputRef *swarming_api.SwarmingRpcsFilesRef, getter isolate.Getter) (*skylab_test_runner.Result_Autotest, error) {
	if outputRef == nil {
		return nil, errors.Reason("get result: nil output ref").Err()
	}
	// TODO(akeshet): This call can't be right for the following reasons:
	// 1) We aren't specifing a specific file path (but I don't see an
	//   way to do so in the isolate service, yet).
	// 2) We are ignoring outputRef.Isolatedserver and outputRef.Namespace;
	//    but the former would seemingly be needed at isolate.Client creation
	//    time.
	content, err := getter.GetFile(ctx, isolated.HexDigest(outputRef.Isolated), resultsFileName)
	if err != nil {
		return nil, errors.Annotate(err, "get result").Err()
	}

	var result skylab_test_runner.Result

	err = jsonpb.Unmarshal(bytes.NewReader(content), &result)
	if err != nil {
		return nil, errors.Annotate(err, "get result").Err()
	}

	a := result.GetAutotestResult()
	if a == nil {
		return nil, errors.Reason("get result: no autotest result; other harnesses not yet supported").Err()
	}

	return a, nil
}
