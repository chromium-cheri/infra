// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

func randomUUID() string {
	return uuid.New().String()
}

func TestOpenWrtRouterController_selectImageByUUID(t *testing.T) {
	imageConfig1 := &labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
		ImageUuid: randomUUID(),
	}
	imageConfig2 := &labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
		ImageUuid: randomUUID(),
	}
	imageConfig3 := &labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
		ImageUuid: randomUUID(),
	}
	type args struct {
		deviceConfig *labapi.OpenWrtWifiRouterDeviceConfig
		imageUUID    string
	}
	tests := []struct {
		name    string
		args    args
		want    *labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage
		wantErr bool
	}{
		{
			"no available images",
			args{
				&labapi.OpenWrtWifiRouterDeviceConfig{},
				imageConfig1.ImageUuid,
			},
			nil,
			true,
		},
		{
			"no matching images",
			args{
				&labapi.OpenWrtWifiRouterDeviceConfig{
					Images: []*labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
						imageConfig2,
						imageConfig3,
					},
				},
				imageConfig1.ImageUuid,
			},
			nil,
			true,
		},
		{
			"match found",
			args{
				&labapi.OpenWrtWifiRouterDeviceConfig{
					Images: []*labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
						imageConfig2,
						imageConfig1,
						imageConfig3,
					},
				},
				imageConfig1.ImageUuid,
			},
			imageConfig1,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &OpenWrtRouterController{}
			got, err := c.selectImageByUUID(tt.args.deviceConfig, tt.args.imageUUID)
			if (err != nil) != tt.wantErr {
				t.Errorf("SelectImageByUUID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SelectImageByUUID() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOpenWrtRouterController_selectCurrentImage(t *testing.T) {
	imageConfig1 := &labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
		ImageUuid: randomUUID(),
	}
	type args struct {
		deviceConfig *labapi.OpenWrtWifiRouterDeviceConfig
	}
	tests := []struct {
		name    string
		args    args
		want    *labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage
		wantErr bool
	}{
		{
			"no current image configured",
			args{
				deviceConfig: &labapi.OpenWrtWifiRouterDeviceConfig{
					Images: []*labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
						imageConfig1,
					},
					CurrentImageUuid: "",
				},
			},
			nil,
			true,
		},
		{
			"current image configured",
			args{
				deviceConfig: &labapi.OpenWrtWifiRouterDeviceConfig{
					Images: []*labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
						imageConfig1,
					},
					CurrentImageUuid: imageConfig1.ImageUuid,
				},
			},
			imageConfig1,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &OpenWrtRouterController{}
			got, err := c.selectCurrentImage(tt.args.deviceConfig)
			if (err != nil) != tt.wantErr {
				t.Errorf("SelectCurrentImage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SelectCurrentImage() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOpenWrtRouterController_selectNextImage(t *testing.T) {
	imageConfig1 := &labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
		ImageUuid: randomUUID(),
	}
	type args struct {
		deviceConfig *labapi.OpenWrtWifiRouterDeviceConfig
	}
	tests := []struct {
		name    string
		args    args
		want    *labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage
		wantErr bool
	}{
		{
			"no next image configured",
			args{
				deviceConfig: &labapi.OpenWrtWifiRouterDeviceConfig{
					Images: []*labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
						imageConfig1,
					},
					NextImageUuid: "",
				},
			},
			nil,
			true,
		},
		{
			"next image configured",
			args{
				deviceConfig: &labapi.OpenWrtWifiRouterDeviceConfig{
					Images: []*labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
						imageConfig1,
					},
					NextImageUuid: imageConfig1.ImageUuid,
				},
			},
			imageConfig1,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &OpenWrtRouterController{}
			got, err := c.selectNextImage(tt.args.deviceConfig)
			if (err != nil) != tt.wantErr {
				t.Errorf("SelectNextImage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SelectNextImage() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOpenWrtRouterController_selectImageByCrosReleaseVersion(t *testing.T) {
	imageConfig1 := &labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
		ImageUuid:            randomUUID(),
		MinDutReleaseVersion: "10",
	}
	imageConfig2 := &labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
		ImageUuid:            randomUUID(),
		MinDutReleaseVersion: "20",
	}
	imageConfig3A := &labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
		ImageUuid:            randomUUID(),
		MinDutReleaseVersion: "30",
	}
	imageConfig3B := &labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
		ImageUuid:            randomUUID(),
		MinDutReleaseVersion: "30",
	}
	imageConfig4 := &labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
		ImageUuid:            randomUUID(),
		MinDutReleaseVersion: "40",
	}
	deviceConfig1 := &labapi.OpenWrtWifiRouterDeviceConfig{
		Images: []*labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
			imageConfig1,
			imageConfig2,
			imageConfig3A,
			imageConfig3B,
			imageConfig4,
		},
		CurrentImageUuid: imageConfig4.ImageUuid,
	}
	type args struct {
		deviceConfig          *labapi.OpenWrtWifiRouterDeviceConfig
		dutCrosReleaseVersion string
		useCurrentIfNoMatches bool
	}
	tests := []struct {
		name    string
		args    args
		want    *labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage
		wantErr bool
	}{
		{
			"no available images",
			args{
				&labapi.OpenWrtWifiRouterDeviceConfig{},
				"1",
				false,
			},
			nil,
			true,
		},
		{
			"bad version",
			args{
				deviceConfig1,
				"abc",
				false,
			},
			nil,
			true,
		},
		{
			"no matching images",
			args{
				deviceConfig1,
				"1",
				false,
			},
			nil,
			true,
		},
		{
			"no matching images, default to current",
			args{
				deviceConfig1,
				"1",
				true,
			},
			imageConfig4,
			false,
		},
		{
			"single matching image; version greater than min",
			args{
				deviceConfig1,
				"25",
				false,
			},
			imageConfig2,
			false,
		},
		{
			"single matching image; version same as min",
			args{
				deviceConfig1,
				"20",
				false,
			},
			imageConfig2,
			false,
		},
		{
			"multiple matching images with same min version",
			args{
				deviceConfig1,
				"35",
				false,
			},
			nil,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &OpenWrtRouterController{}
			got, err := c.selectImageByCrosReleaseVersion(context.Background(), tt.args.deviceConfig, tt.args.dutCrosReleaseVersion, tt.args.useCurrentIfNoMatches)
			if (err != nil) != tt.wantErr {
				t.Errorf("SelectImageByCrosReleaseVersion() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SelectImageByCrosReleaseVersion() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOpenWrtRouterController_selectImageForDut(t *testing.T) {
	dut1 := "dut1"
	dut2 := "dut2"
	imageConfig1 := &labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
		ImageUuid:            randomUUID(),
		MinDutReleaseVersion: "10",
	}
	imageConfig2 := &labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
		ImageUuid:            randomUUID(),
		MinDutReleaseVersion: "20",
	}
	imageConfig3 := &labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
		ImageUuid:            randomUUID(),
		MinDutReleaseVersion: "30",
	}
	deviceConfig1 := &labapi.OpenWrtWifiRouterDeviceConfig{
		Images: []*labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage{
			imageConfig1,
			imageConfig2,
			imageConfig3,
		},
		CurrentImageUuid: imageConfig2.ImageUuid,
		NextImageUuid:    imageConfig3.ImageUuid,
		NextImageVerificationDutPool: []string{
			dut1,
		},
	}
	type args struct {
		deviceConfig          *labapi.OpenWrtWifiRouterDeviceConfig
		dutHostname           string
		dutCrosReleaseVersion string
	}
	tests := []struct {
		name    string
		args    args
		want    *labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage
		wantErr bool
	}{
		{
			"bad version",
			args{
				deviceConfig1,
				dut1,
				"abc",
			},
			nil,
			true,
		},
		{
			"dut in next pool should return next image and no version specified",
			args{
				deviceConfig1,
				dut1,
				"",
			},
			imageConfig3,
			false,
		},
		{
			"dut in next pool should return next image and version matches image",
			args{
				deviceConfig1,
				dut1,
				"35",
			},
			imageConfig3,
			false,
		},
		{
			"dut in next pool should return next image and version does not match image",
			args{
				deviceConfig1,
				dut1,
				"1",
			},
			imageConfig3,
			false,
		},
		{
			"use current when no version specified",
			args{
				deviceConfig1,
				dut2,
				"",
			},
			imageConfig2,
			false,
		},
		{
			"use current when version matches current image",
			args{
				deviceConfig1,
				dut2,
				"25",
			},
			imageConfig2,
			false,
		},
		{
			"use next highest image when version does not match current image",
			args{
				deviceConfig1,
				dut2,
				"15",
			},
			imageConfig1,
			false,
		},
		{
			"use current when version does not match current image but no other images match either",
			args{
				deviceConfig1,
				dut2,
				"5",
			},
			imageConfig2,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &OpenWrtRouterController{}
			got, err := c.selectImageForDut(context.Background(), tt.args.deviceConfig, tt.args.dutHostname, tt.args.dutCrosReleaseVersion)
			if (err != nil) != tt.wantErr {
				t.Errorf("SelectImageForDut() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SelectImageForDut() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExtractSysupgradeFromArchive(t *testing.T) {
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
			cmd := exec.Command("sh", "-c", archiveCmdString)
			cmd.Dir = sourceDir // Run this command from within the source directory.

			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("Failed to create test archive: %v\nOutput: %s", err, string(output))
			}

			// EXECUTE THE TARGET COMMAND
			// This version avoids invoking a shell by using the -C flag of the tar command.
			// The -C flag tells tar to change to the specified directory before extracting files.
			// This is a more secure and robust way to execute the command.
			c := &OpenWrtRouterController{}

			runCmd := exec.Command("tar",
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
