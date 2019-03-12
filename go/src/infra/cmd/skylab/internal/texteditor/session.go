// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package texteditor implements an interactive session for user input from CLI.
//
// - A session begins with some initial text provided to the user in their
//   faviourite EDITOR.
// - The user may edit and save this text. Eventually the user quits the
//   EDITOR.
// - The resulting text is returned.
package texteditor

import (
	"io"
	"io/ioutil"
	"os"
	"os/exec"

	"go.chromium.org/luci/common/errors"
)

func Run(initial io.Reader) (io.Reader, error) {
	p, err := writeTempFile(initial)
	if err != nil {
		return nil, errors.Annotate(err, "text editor").Err()
	}
	c := editorCmd(p)
	if err := c.Run(); err != nil {
		return nil, errors.Annotate(err, "text editor").Err()
	}
	return os.Open(p)
}

func writeTempFile(r io.Reader) (string, error) {
	f, err := ioutil.TempFile("", "editor")
	if err != nil {
		return "", errors.Annotate(err, "write temp file").Err()
	}
	if _, err := io.Copy(f, r); err != nil {
		return "", errors.Annotate(err, "write temp file").Err()
	}
	if err := f.Close(); err != nil {
		return "", errors.Annotate(err, "write temp file").Err()
	}
	return f.Name(), nil
}

const defaultEditor = "vim"

func editorCmd(filePath string) *exec.Cmd {
	p := os.Getenv("EDITOR")
	if p == "" {
		p = defaultEditor
	}

	c := exec.Command(p, filePath)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c
}
