// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"infra/tools/vpython_ng/pkg/common"

	"go.chromium.org/luci/cipd/client/cipd"
	"go.chromium.org/luci/common/errors"

	. "github.com/smartystreets/goconvey/convey"
)

const (
	VpythonTestReexec = "_VPYTHON_TEST_REEXEC"
	CPythonEnsureFile = `
@Subdir 2.7
infra/3pp/tools/cpython/${platform} version:2@2.7.18.chromium.44
@Subdir 3.8
infra/3pp/tools/cpython3/${platform} version:2@3.8.10.chromium.25
@Subdir 3.11
infra/3pp/tools/cpython3/${platform} version:2@3.11.1.chromium.23
`
)

func setupExecutable(tb testing.TB, root string) {
	tb.Helper()

	cmd := common.CIPDCommand("export", "-root", root, "-ensure-file", "-")
	cmd.Stdin = strings.NewReader(CPythonEnsureFile)
	if err := cmd.Run(); err != nil {
		tb.Fatalf("failed to export cpython packages: %v", err)
	}

	self, err := os.Executable()
	if err != nil {
		tb.Fatalf("failed to get self: %v", err)
	}
	src, err := os.Open(self)
	if err != nil {
		tb.Fatalf("failed to open src: %v", err)
	}
	defer src.Close()
	dstPath := filepath.Join(root, "vpython")
	dst, err := os.Create(dstPath)
	if err != nil {
		tb.Fatalf("failed to open dst: %v", err)
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		tb.Fatalf("failed to copy self: %v", err)
	}
	srcInfo, err := src.Stat()
	if err != nil {
		tb.Fatalf("failed to stat src: %v", err)
	}
	if err := dst.Chmod(srcInfo.Mode()); err != nil {
		tb.Fatalf("failed to chmod dst: %v", err)
	}
}

func generateSpec(tb testing.TB, dir, ver string) string {
	tb.Helper()

	spec := filepath.Join(dir, "test.vpython")
	f, err := os.Create(spec)
	defer f.Close()
	So(err, ShouldBeNil)
	_, err = fmt.Fprintf(f, `python_version: "%s"`, ver)
	So(err, ShouldBeNil)
	return spec
}

func vpython(root string, arg ...string) *exec.Cmd {
	arg = append([]string{"-vpython-root", filepath.Join(root, "vpython-root")}, arg...)
	cmd := exec.Command(filepath.Join(root, "vpython"), arg...)
	cmd.Env = append(os.Environ(), VpythonTestReexec+"=1")
	return cmd
}

func TestMain(m *testing.M) {
	if os.Getenv(VpythonTestReexec) != "" || os.Getenv("_CIPKG_EXEC_CMD") != "" {
		if err := os.Unsetenv(VpythonTestReexec); err != nil {
			panic(err)
		}
		if err := Main(context.Background()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	os.Exit(m.Run())
}

func TestPythonBasic(t *testing.T) {
	root := t.TempDir()
	setupExecutable(t, root)
	os.Setenv(cipd.EnvCacheDir, filepath.Join(root, ".cipd"))

	Convey("main", t, func() {
		for _, ver := range []string{"2.7", "3.8", "3.11"} {
			spec := generateSpec(t, t.TempDir(), ver)

			Convey(ver, func() {
				Convey("ok", func() {
					out, err := vpython(root, "-vpython-spec", spec, "-c", "print(123)").CombinedOutput()
					So(string(out), ShouldEqual, "123\n")
					So(err, ShouldBeNil)
				})

				Convey("exit code", func() {
					out, err := vpython(root, "-vpython-spec", spec, "-c", "exit(42)").CombinedOutput()
					So(string(out), ShouldBeEmpty)
					var exitErr *exec.ExitError
					So(errors.As(err, &exitErr), ShouldBeTrue)
					So(exitErr.ExitCode(), ShouldEqual, 42)
				})

				Convey("help", func() {
					out, err := vpython(root, "-vpython-spec", spec, "-help").CombinedOutput()
					So(string(out), ShouldContainSubstring, "Usage of vpython:\n")
					So(err, ShouldBeNil)
				})
			})
		}
	})
}
