// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package wifirouter

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/tlw"
)

// activeHost finds active host related to the executed plan.
func activeHost(args *execs.RunArgs) (*tlw.WifiRouterHost, error) {
	for _, router := range args.DUT.WifiRouterHosts {
		if router.GetName() == args.ResourceName {
			return router, nil
		}
	}
	return nil, errors.Reason("router: router not found").Err()
}

// hostFileContentsMatch checks if the file at remoteFilePath on the remote
// host exists and that its contents match using the regex string matchRegex.
//
// Returns true if the file exists and its contents matches. Returns false
// with a nil error if the file does not exist.
func hostFileContentsMatch(ctx context.Context, hostRunner execs.Runner, remoteFilePath, matchRegex string) (bool, error) {
	// Verify that the file exists.
	fileExists, err := hostFileExists(ctx, hostRunner, remoteFilePath)
	if err != nil {
		return false, errors.Annotate(err, fmt.Sprintf("failed to check for the existence of file %q", remoteFilePath)).Err()
	}
	if !fileExists {
		return false, nil
	}

	// Verify that the file contents match.
	matcher, err := regexp.Compile(matchRegex)
	if err != nil {
		return false, errors.Annotate(err, fmt.Sprintf("failed to compile regex string %q", matchRegex)).Err()
	}
	fileContents, err := hostRunner(ctx, time.Second, "cat", remoteFilePath)
	return matcher.Match([]byte(fileContents)), nil
}

// hostFileExists checks the host for the file at remoteFilePath and returns
// true if remoteFilePath exists and is a regular file.
func hostFileExists(ctx context.Context, hostRunner execs.Runner, remoteFilePath string) (bool, error) {
	return hostTestPath(ctx, hostRunner, "-f", remoteFilePath)
}

// hostTestPath runs "test <testFlag> <remoteFilePath>" on the host and
// returns true if the test passes and false if the test fails.
func hostTestPath(ctx context.Context, hostRunner execs.Runner, testFlag, remotePath string) (bool, error) {
	if _, err := hostRunner(ctx, time.Second, "test", testFlag, remotePath); err != nil {
		errorTags := errors.GetTags(err)
		if exitCode, hasExitCodeTag := errorTags[execs.ErrCodeTag]; hasExitCodeTag && exitCode == 1 {
			// Test was successfully evaluated and returned false.
			return false, nil
		}
		return false, errors.Annotate(err, fmt.Sprintf("failed to run 'test %q %q' on remote host", testFlag, remotePath)).Err()
	}
	return true, nil
}
