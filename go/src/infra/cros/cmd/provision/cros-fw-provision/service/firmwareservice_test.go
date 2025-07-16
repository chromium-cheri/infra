// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package firmwareservice

import (
	"context"
	"errors"
	"io"
	"os"
	"runtime"
	"testing"

	"github.com/dustin/go-humanize"
)

type FakeServiceAdapter struct {
	PathExistsReturn bool
	RunCmdFailure    bool
}

// RunCmd takes a command and argument and executes it remotely in the DUT,
// returning the stdout as the string result and any execution error as the error.
// The args are not quoted in any way, so beware of spaces and shell variables.
func (fsa *FakeServiceAdapter) RunCmd(ctx context.Context, cmd string, args []string) (string, error) {
	if fsa.RunCmdFailure {
		return "Some error output blah blah", errors.New("intentional failure for testing")
	}
	return `{
  "bcs-overlay": "overlay-nissa-private",
  "build-targets": {
    "bmpblk": "nissa",
    "coreboot": "xivu",
    "depthcharge": "nissa",
    "libpayload": "nissa",
    "zephyr-ec": "xivu"
  },
  "ec-ro-image": "bcs://Xivu_EC.15217.156.0.tbz2",
  "firmware-config": 259,
  "image-name": "xivu",
  "main-ro-image": "bcs://Xivu.15217.156.0.tbz2",
  "main-rw-image": "bcs://Xivu.15217.544.0.tbz2"
}`, nil
}

// Restart restarts a DUT (allowing cros-dut to reconnect for connection caching).
func (fsa *FakeServiceAdapter) Restart(ctx context.Context) error { panic("Not implemented") }

// PathExists is a simple wrapper for RunCmd for the sake of simplicity. If
// the path exists True is returned, else False. An error implies a
// a communication failure.
func (fsa *FakeServiceAdapter) PathExists(ctx context.Context, path string) (bool, error) {
	return fsa.PathExistsReturn, nil
}

// PipeData uses the caching infrastructure to bring an image into the lab.
// Contrary to CopyData, the data here is pipeable to whatever is fed into
// pipeCommand, rather than directly placed locally.
func (fsa *FakeServiceAdapter) PipeData(ctx context.Context, sourceUrl string, pipeCommand string) error {
	panic("Not implemented")
}

// CopyData uses the caching infrastructure to copy a remote image to
// the local path specified by destPath.
func (fsa *FakeServiceAdapter) CopyData(ctx context.Context, sourceUrl string, destPath string) error {
	panic("Not implemented")
}

// DeleteDirectory is a simple wrapper for RunCmd for the sake of simplicity.
func (fsa *FakeServiceAdapter) DeleteDirectory(ctx context.Context, dir string) error {
	panic("Not implemented")
}

// CreateDirectory is a simple wrapper for RunCmd for the sake of simplicity.
// All directories specified in the array will be created.
// As this uses "-p" option, subdirs are created regardless of whether parents
// exist or not.
func (fsa *FakeServiceAdapter) CreateDirectories(ctx context.Context, dirs []string) error {
	panic("Not implemented")
}

// FetchFile downloads a file from the DUT.
func (fsa *FakeServiceAdapter) FetchFile(ctx context.Context, path string) (io.ReadCloser, error) {
	return os.Open(path)
}

// ForceReconnectWithBackoff waits for the DUT to come back up/reconnect.
func (fsa *FakeServiceAdapter) ForceReconnectWithBackoff(ctx context.Context) error {
	panic("Not implemented")
}

func TestParseConfigYamlAsJson(t *testing.T) {
	runtime.GC()
	fsa := FakeServiceAdapter{
		PathExistsReturn: true,
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	config, err := parseConfigYaml(context.Background(), "testdata/nissa.config.yaml", 14987, &fsa)
	runtime.ReadMemStats(&after)
	t.Logf("Mem before %s after %s, diff %s", humanize.Bytes(before.Alloc), humanize.Bytes(after.Alloc), humanize.Bytes(after.Alloc-before.Alloc))
	if err != nil {
		t.Fatal("parseConfigYaml failed: ", err)
	}
	if config.BuildTargets.Coreboot != "xivu" || config.BuildTargets.EC != "" || config.BuildTargets.ZephyrEC != "xivu" || config.ImageName != "xivu" {
		t.Fatalf("Unexpected config: %+v", config)
	}
	t.Logf("config = %+v", config)
	if after.Alloc-before.Alloc > 1_000_000 {
		t.Fatalf("Unexpectedly large amount of RAM used: %s", humanize.Bytes(after.Alloc-before.Alloc))
	}
}

func TestParseConfigYamlFallbackToYaml(t *testing.T) {
	runtime.GC()
	fsa := FakeServiceAdapter{
		PathExistsReturn: true,
		RunCmdFailure:    true,
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	config, err := parseConfigYaml(context.Background(), "testdata/nissa.config.yaml", 14987, &fsa)
	runtime.ReadMemStats(&after)
	t.Logf("Mem before %s after %s, diff %s", humanize.Bytes(before.Alloc), humanize.Bytes(after.Alloc), humanize.Bytes(after.Alloc-before.Alloc))
	if err != nil {
		t.Fatal("parseConfigYaml failed: ", err)
	}
	if config.BuildTargets.Coreboot != "xivu" || config.BuildTargets.EC != "" || config.BuildTargets.ZephyrEC != "xivu" || config.ImageName != "xivu" {
		t.Fatalf("Unexpected config: %+v", config)
	}
	t.Logf("config = %+v", config)
}

func TestParseConfigYamlNotExists(t *testing.T) {
	runtime.GC()
	fsa := FakeServiceAdapter{
		PathExistsReturn: false,
		RunCmdFailure:    true,
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	config, err := parseConfigYaml(context.Background(), "testdata/nissa.config.yaml", 14987, &fsa)
	runtime.ReadMemStats(&after)
	t.Logf("Mem before %s after %s, diff %s", humanize.Bytes(before.Alloc), humanize.Bytes(after.Alloc), humanize.Bytes(after.Alloc-before.Alloc))
	if err != nil {
		t.Fatal("parseConfigYaml failed: ", err)
	}
	if config != nil {
		t.Fatalf("Unexpected config: %+v", config)
	}
}
