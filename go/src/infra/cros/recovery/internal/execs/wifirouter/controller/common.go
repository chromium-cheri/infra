// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"regexp"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/tlw"
	ufspb "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

func hostTestPath(ctx context.Context, hostAccess tlw.Access, testFlag, remotePath string) (bool, error) {
	runResult := hostAccess.Run(ctx, &tlw.RunRequest{
		Command: "test",
		Args:    []string{testFlag, remotePath},
	})
	if runResult.ExitCode == 0 {
		return true, nil
	}
	if runResult.ExitCode == 1 {
		return false, nil
	}
	return false, errors.Reason("failed to run 'test %s %q' on host: got unexpected exit code %d", testFlag, remotePath, runResult.ExitCode).Err()
}

// hostFileExists checks the host for the file at remoteFilePath and returns
// true if remoteFilePath exists and is a regular file.
func hostFileExists(ctx context.Context, hostAccess tlw.Access, remoteFilePath string) (bool, error) {
	return hostTestPath(ctx, hostAccess, "-f", remoteFilePath)
}

// hostCatFile returns the contents of a file on the remote host, as printed by
// the "cat" command.
func hostCatFile(ctx context.Context, hostAccess tlw.Access, remoteFilePath string) (string, error) {
	runResult := hostAccess.Run(ctx, &tlw.RunRequest{
		Command: "cat",
		Args:    []string{remoteFilePath},
	})
	if runResult.ExitCode == 0 {
		return runResult.Stdout, nil
	}
	return "", errors.Reason("failed to cat host file %q: got unexpected exit code %d", remoteFilePath, runResult.ExitCode).Err()
}

// hostFileContentsMatch checks if the file at remoteFilePath on the remote
// host exists and that its contents match using the regex string matchRegex.
//
// Returns true if the file exists and its contents matches. Returns false
// with a nil error if the file does not exist.
func hostFileContentsMatch(ctx context.Context, hostAccess tlw.Access, remoteFilePath, matchRegex string) (bool, error) {
	// Verify that the file exists.
	fileExists, err := hostFileExists(ctx, hostAccess, remoteFilePath)
	if err != nil {
		return false, errors.Annotate(err, "failed to check for the existence of file %q", remoteFilePath).Err()
	}
	if !fileExists {
		return false, nil
	}

	// Verify that the file contents match.
	matcher, err := regexp.Compile(matchRegex)
	if err != nil {
		return false, errors.Annotate(err, "failed to compile regex string %q", matchRegex).Err()
	}
	fileContents, err := hostCatFile(ctx, hostAccess, remoteFilePath)
	if err != nil {
		return false, err
	}
	return matcher.MatchString(fileContents), nil
}

func parseAPFeatures(features []string) []ufspb.WifiRouter_APFeature {
	var parsedFeatures []ufspb.WifiRouter_APFeature
	for _, feature := range features {
		enumValue, ok := ufspb.WifiRouter_APFeature_value[feature]
		var parsedFeature ufspb.WifiRouter_APFeature
		if ok {
			parsedFeature = ufspb.WifiRouter_APFeature(enumValue)
		} else {
			parsedFeature = ufspb.WifiRouter_AP_FEATURE_INVALID
		}
		parsedFeatures = append(parsedFeatures, parsedFeature)
	}
	return parsedFeatures
}
