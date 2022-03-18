// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main implements the tls registration service.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"infra/cros/cmd/cros-test-libs/libsserver"
)

// createLogFile creates a file and its parent directory for logging purpose.
func createLogFile() (*os.File, error) {
	t := time.Now()
	fullPath := filepath.Join("/tmp/test_libs_server/", t.Format("20060102-150405"))
	if err := os.MkdirAll(fullPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %v: %v", fullPath, err)
	}

	logFullPathName := filepath.Join(fullPath, "log.txt")

	// Log the full output of the command to disk.
	logFile, err := os.Create(logFullPathName)
	if err != nil {
		return nil, fmt.Errorf("failed to create file %v: %v", fullPath, err)
	}
	return logFile, nil
}

// newLogger creates a logger. Using go default logger for now.
func newLogger(logFile *os.File) *log.Logger {
	mw := io.MultiWriter(logFile, os.Stderr)
	return log.New(mw, "", log.LstdFlags|log.LUTC)
}

func main() {
	var libsListPath, port string
	flag.StringVar(&libsListPath, "libs_list_path", "",
		"Location of the registered library data file.")
	flag.StringVar(&port, "port", "1108", "the port used to start service.")
	flag.Parse()

	logFile, err := createLogFile()
	if err != nil {
		log.Fatalln("Failed to create log file: ", err)
	}
	defer logFile.Close()
	logger := newLogger(logFile)

	s, err := libsserver.New(libsListPath, port, logger)
	if err != nil {
		logger.Fatalln(err)
	}

	go func() {
		if err = s.Serve(); err != nil {
			logger.Fatalln("Server error: ", err)
		}
	}()
	defer s.Stop(context.Background())

	// Press enter to exit the server - used for local debugging.
	stdin := bufio.NewReader(os.Stdin)
	_, _ = stdin.ReadString('\n')

}
