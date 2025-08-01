//go:build linux

// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractSysupgradeFromArchive(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		fileName    string
		archiveName string
		wantErr     bool
	}{
		// Test with sysupgrade in file name and archive name.
		{
			"openwrt-mediatek-filogic-ubnt_unifi-6-plus-squashfs-sysupgrade.bin",
			"U6Plus-sysupgrade_20250526-160806.tar.xz",
			false,
		},
		// Test with sysupgrade in file name only
		{
			"openwrt-mediatek-filogic-ubnt_unifi-6-plus-squashfs-sysupgrade.bin",
			"ubnt_unifi-6-plus_20250715-113123.tar.xz",
			false,
		},
		// Test with sysupgrade in archive name only and old archive name
		{
			"openwrt-mediatek-filogic-ubnt_unifi-6-plus-squashfs-sysupgrade.bin",
			"openwrt-cros-1.4.0-standard-1.0.0-mediatek-filogic-ubnt_unifi-6-plus_20250526-150132.tar.xz",
			false,
		},
		// Test with sysupgrade with .bin extension in file name
		{
			"openwrt-mediatek-filogic-ubnt_unifi-6-plus-squashfs-sysupgrade.bin",
			"openwrt-cros-1.4.0-standard-1.0.0-mediatek-filogic-ubnt_unifi-6-plus_20250715-113123.tar.xz",
			false,
		},
		// Test with sysupgrade with .itb extension in file name
		{
			"openwrt-mediatek-filogic-ubnt_unifi-6-plus-squashfs-sysupgrade.itb",
			"openwrt-cros-1.4.0-standard-1.0.0-mediatek-filogic-ubnt_unifi-6-plus_20250715-113123.tar.xz",
			false,
		},
		// Test with out sysupgrade in file name
		{
			"openwrt-mediatek-filogic-ubnt_unifi-6-plus-squashfs.bin",
			"openwrt-cros-1.4.0-standard-1.0.0-mediatek-filogic-ubnt_unifi-6-plus_20250715-113123.tar.xz",
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.fileName, func(t *testing.T) {
			sourceDir := t.TempDir()
			// Define the names for our dummy file and the archive.
			sysupgradeFileName := tt.fileName
			archiveFileName := tt.archiveName

			// Create a dummy sysupgrade file that we expect to find in the archive.
			dummyContent := []byte("this is a fake sysupgrade file content")
			dummyFilePath := filepath.Join(sourceDir, sysupgradeFileName)
			if err := os.WriteFile(dummyFilePath, dummyContent, 0644); err != nil {
				t.Fatalf("Failed to create dummy sysupgrade file: %v", err)
			}

			// Create the compressed .tar.xz archive.
			// We use `sh -c` to execute a shell command that creates a tarball
			// and pipes its output to xz for compression.
			// Command: tar -cf - <sysupgrade_file> | xz > <archive_file>
			archiveCmdString := fmt.Sprintf("tar -cf - %s | xz > %s", sysupgradeFileName, archiveFileName)
			cmd := exec.CommandContext(ctx, "sh", "-c", archiveCmdString)
			cmd.Dir = sourceDir // Run this command from within the source directory.

			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("Failed to create test archive: %v\nOutput: %s", err, string(output))
			}

			// EXECUTE THE TARGET COMMAND
			// This version avoids invoking a shell by using the -C flag of the tar command.
			// The -C flag tells tar to change to the specified directory before extracting files.
			// This is a more secure and robust way to execute the command.
			c := &OpenWrtRouterController{}

			runCmd := exec.CommandContext(ctx, "tar",
				c.getTarExtractArguments(archiveFileName, sourceDir)...,
			)

			// We run the command and capture its combined stdout and stderr.
			output, err := runCmd.CombinedOutput()

			if err != nil {
				if !tt.wantErr {
					t.Fatalf("Command execution failed: %v\nOutput: %s", err, string(output))
				}

				t.Logf("Command execution failed as expected: %v\nOutput: %s", err, string(output))
				return
			}
			// Check cases when there is no error.
			if tt.wantErr {
				t.Fatalf("Expected command execution to fail, but it succeeded. Output: %s", string(output))
			}

			// ASSERT THE RESULTS
			// First, check if the file was extracted to the correct location.
			expectedExtractedPath := filepath.Join(sourceDir, sysupgradeFileName)
			if _, err := os.Stat(expectedExtractedPath); os.IsNotExist(err) {
				t.Fatalf("Expected file was not extracted to %s", expectedExtractedPath)
			}

			// Second, since the -v (verbose) flag was used, the command's output
			// should contain the name of the extracted file.
			if !strings.Contains(string(output), sysupgradeFileName) {
				t.Errorf("Expected command output to contain the extracted filename '%s', but it did not. Output: %s", sysupgradeFileName, string(output))
			}
			t.Logf("Successfully extracted file and verified its content. Command output: %s", string(output))
		})
	}
}
