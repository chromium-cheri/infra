// Copyright 2020 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package plugsupport

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

type shell struct {
	ctx  context.Context
	root string
	cwd  string // relative to root
}

func (s *shell) Cd(path string) {
	newRel := s.computeRepoRelative(path)

	abs := filepath.Join(s.root, newRel)
	st, err := os.Stat(abs)
	if err != nil {
		panic(errors.Fmt("Cd(%q) -> /%s: %w", path, newRel, err))
	}
	if !st.IsDir() {
		panic(errors.Fmt("Cd(%q) -> /%s: not a directory", path, newRel))
	}

	s.cwd = newRel
}

func (s *shell) computeRepoRelative(path string) string {
	if len(path) == 0 {
		return s.cwd
	}
	var newRel string
	if strings.HasPrefix(path, "/") {
		newRel = filepath.Clean(path)
	} else {
		newRel = filepath.Join(s.cwd, path)
	}
	if strings.HasPrefix(newRel, ".."+string(filepath.Separator)) {
		panic(errors.Fmt("computeRepoRelative(%q) would leave the repo", path))
	}
	return newRel
}

func (s *shell) ModifyFile(path string, modify func(oldContents string) string, mode ...os.FileMode) {
	abspath := filepath.Join(s.root, s.computeRepoRelative(path))

	newMode := os.FileMode(0666)

	oldContent, err := os.ReadFile(abspath)
	if err == nil {
		if len(mode) == 0 {
			st, err := os.Stat(abspath)
			if err != nil {
				panic(errors.Fmt("statting %q: %w", abspath, err))
			}
			newMode = st.Mode()
		}
	} else if !os.IsNotExist(err) {
		panic(errors.Fmt("while attempting to read/modify/write %q: %w", abspath, err))
	}

	newContent := []byte(modify(string(oldContent)))
	os.MkdirAll(filepath.Dir(abspath), 0777)
	err = os.WriteFile(abspath, newContent, newMode)
	if err != nil {
		panic(errors.Fmt("writing file %q: %w", abspath, err))
	}
}

func (s *shell) Stat(path string) os.FileInfo {
	relpath := s.computeRepoRelative(path)
	abspath := filepath.Join(s.root, relpath)
	st, err := os.Stat(abspath)
	if os.IsNotExist(err) {
		return nil
	}
	if err == nil {
		return st
	}
	panic(errors.Fmt("Stat(%q): %w", relpath, err))
}

func (s *shell) Run(name string, args ...string) {
	cmd := exec.CommandContext(s.ctx, name, args...)
	cmd.Dir = filepath.Join(s.root, s.cwd)
	logging.Infof(s.ctx, "%q: Run(%q %q)", cmd.Dir, name, args)
	if err := redirectIOAndWait(cmd, defaultLogger(s.ctx)); err != nil {
		panic(errors.Fmt("Run(%q, %q): %w", name, args, err))
	}
}

func (s *shell) Retval(name string, args ...string) int {
	cmd := exec.CommandContext(s.ctx, name, args...)
	cmd.Dir = filepath.Join(s.root, s.cwd)
	logging.Infof(s.ctx, "%q: Retval(%q %q)", cmd.Dir, name, args)
	if err := redirectIOAndWait(cmd, defaultLogger(s.ctx)); err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			return exitError.ExitCode()
		}
		panic(errors.Fmt("Retval(%q, %q): %w", name, args, err))
	}
	return 0
}

func (s *shell) Stdout(name string, args ...string) string {
	cmd := exec.CommandContext(s.ctx, name, args...)
	cmd.Dir = filepath.Join(s.root, s.cwd)
	var buffer bytes.Buffer
	cmd.Stdout = &buffer
	logging.Infof(s.ctx, "%q: Stdout(%q %q)", cmd.Dir, name, args)
	if err := redirectIOAndWait(cmd, defaultLogger(s.ctx)); err != nil {
		panic(errors.Fmt("Stdout(%q, %q): %w", name, args, err))
	}
	return buffer.String()
}

func defaultLogger(ctx context.Context) func(bool, string) {
	return func(fromStdout bool, line string) {
		if fromStdout {
			logging.Infof(ctx, "%s", line)
		} else {
			logging.Errorf(ctx, "%s", line)
		}
	}
}
