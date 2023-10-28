// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package executils

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// WriteContextualLogFile writes bytes to a log file with the specified name.
// The log file will be created in a directory specific to the exec's active
// resource under the main log root.
//
// Returns the file path of the log file, relative to the logging root.
func WriteContextualLogFile(ctx context.Context, info *execs.ExecInfo, logFileName string, fileContents []byte) (string, error) {
	filePath, file, err := OpenContextualLogFile(info, logFileName)
	if err != nil {
		return "", errors.Annotate(err, "write contextual log file: open file").Err()
	}
	defer func() {
		_ = file.Close()
	}()
	writtenBytes, err := file.Write(fileContents)
	if err != nil {
		return "", errors.Annotate(err, "write contextual log file: write to file").Err()
	}
	log.Debugf(ctx, "Wrote %d bytes to exec log file %q", writtenBytes, logFileName)
	return filePath, nil
}

// OpenContextualLogFile creates and opens a new file with the provided name in
// the contextual log directory for this exec resource. All dirs in the path
// are created if they do not exist.
//
// Returns the file path of the log file, relative to the logging root, and the
// open file.
func OpenContextualLogFile(info *execs.ExecInfo, logFileName string) (string, *os.File, error) {
	logFilePath := filepath.Join(info.GetLogRoot(), info.GetActiveResource(), logFileName)
	if err := os.MkdirAll(path.Dir(logFilePath), 0755); err != nil {
		return "", nil, errors.Annotate(err, "open contextual log file: failed to create basedir for %q", logFilePath).Err()
	}
	openFile, err := os.OpenFile(logFilePath, os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return logFilePath, nil, errors.Annotate(err, "open contextual log file: cannot open file %q", logFilePath).Err()
	}
	relativeLogFilePath := strings.TrimPrefix(info.GetLogRoot(), logFileName)
	return relativeLogFilePath, openFile, nil
}

// BuildLogFilename builds a log filename with a minimal timestamp prefix, all
// the name parts in the middle delimited by "_" with non-word characters
// replaced with underscores, and the provided file extension.
//
// This not only communicates the time of the log to users, but keeps similar
// files in chronological order within the same directory when displayed sorted
// by name (alphanumerical order) by most programs.
//
// Example result:
// ({"some", "log_name"}, "log") => "20220523-122753_some_log_name.log"
func BuildLogFilename(nameParts []string, ext string) string {
	// Build timestamp prefix.
	timestamp := time.Now().Format("20060102-150405")
	// Join and sanitize name parts.
	name := strings.Join(nameParts, "_")
	name = regexp.MustCompile(`\W`).ReplaceAllString(name, "_")
	name = regexp.MustCompile(`_+`).ReplaceAllString(name, "_")
	// Combine timestamp, name, and extension.
	if name != "" {
		name = "_" + name
	}
	return fmt.Sprintf("%s%s.%s", timestamp, name, ext)
}
