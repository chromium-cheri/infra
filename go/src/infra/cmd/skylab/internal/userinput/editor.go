// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package userinput

import (
	"io/ioutil"
	"os"
	"os/exec"

	"go.chromium.org/luci/common/errors"
)

// externalEditor uses an external text editor to get user input.
type externalEditor struct{}

// InteractiveInput implements the TextEditor interface.
func (*externalEditor) InteractiveInput(initial []byte) ([]byte, error) {
	return runEditorSession(initial)
}

// runEditorSession gets text input from user using a text editor.
//
// - A session begins with some initial text provided to the user in their
//   faviourite EDITOR.
// - The user may edit and save this text. Eventually the user quits the
//   EDITOR.
// - The resulting text is returned.
func runEditorSession(initial []byte) ([]byte, error) {
	p, err := writeTempFile(initial)
	if err != nil {
		return nil, errors.Annotate(err, "text editor").Err()
	}
	defer os.Remove(p)

	c := editorCmd(p)
	if err := c.Run(); err != nil {
		return nil, errors.Annotate(err, "text editor").Err()
	}
	return ioutil.ReadFile(p)
}

// writeTempFile writes a new temporary file with the given data and returns
// the path to the new file.
//
// On successful return, caller is responsible for deleting the created temporary file.
func writeTempFile(data []byte) (string, error) {
	f, err := ioutil.TempFile("", "editor")
	if err != nil {
		return "", errors.Annotate(err, "write temp file").Err()
	}
	defer f.Close()

	if _, err := f.Write(data); err != nil {
		os.Remove(f.Name())
		return "", errors.Annotate(err, "write temp file").Err()
	}
	return f.Name(), nil
}

// Let's bikeshed on the best default. nano? ed?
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
