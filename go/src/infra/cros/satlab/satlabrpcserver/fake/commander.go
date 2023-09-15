// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package fake

import (
	"log"
	"os/exec"
	"time"
)

type FakeCommander struct {
	CmdOutput string
	Err       error
}

func (f *FakeCommander) Exec(_ *exec.Cmd) ([]byte, error) {
	return []byte(f.CmdOutput), f.Err
}

func (f *FakeCommander) Start(c *exec.Cmd) error {
	return nil
}

func (f *FakeCommander) Wait(c *exec.Cmd) error {
	go func() {
		if _, err := c.Stdout.Write([]byte(f.CmdOutput)); err != nil {
			log.Println("Write data failed: ", err)
		}
	}()

	time.Sleep(time.Millisecond)
	return nil
}
