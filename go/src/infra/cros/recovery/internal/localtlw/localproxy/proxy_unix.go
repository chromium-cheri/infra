// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package localproxy

import (
	"log"
	"syscall"
)

func (p *proxy) close() {
	if err := syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL); err != nil {
		log.Printf("Closing proxy for %q finished with error: %s\n", p.address(), err)
	} else {
		log.Printf("Closing proxy for %q:\n", p.address())
	}
}

func (p *proxy) initSystemProcAttr() {
	p.cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
}
