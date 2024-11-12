// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"errors"
	"fmt"
	"testing"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	lucierrs "go.chromium.org/luci/common/errors"
)

func TestIsTestRunnerError(t *testing.T) {
	original := errors.New("foo error")
	tre := TestRunnerError{
		Type: skylab_test_runner.TestRunnerErrorType_DUT_CONNECTION,
		Err:  original,
	}
	if tre.Unwrap() != original {
		t.Errorf("TestRunnerError [%v] won't unwrap correctly (wanted [%v], got [%v])", tre, original, tre.Unwrap())
	}
	if tre.Error() != original.Error() {
		t.Errorf("TestRunnerError [%v] won't display correct error string (wanted [%v], got [%v])", tre, original.Error(), tre.Error())
	}

	wrapped := fmt.Errorf("wrapped again: %w", lucierrs.Annotate(lucierrs.Append(errors.New("bar error"), fmt.Errorf("wrapped error: %w", tre)), "annotated err").Err())
	var unwrappedTRE TestRunnerError
	if ok := errors.As(wrapped, &unwrappedTRE); !ok {
		t.Errorf("wrapped error [%v] not unwrapping to TestRunnerError", wrapped)
	}
	if unwrappedTRE != tre {
		t.Errorf("wrapped TestRunnerError [%v] won't unwrap correctly (wanted [%v], got [%v])", wrapped, tre, unwrappedTRE)
	}
}
