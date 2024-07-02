// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build unix

package localexec

import (
	"os/exec"
	"syscall"
	"time"

	epb "infra/build/siso/execute/proto"
)

func rusage(cmd *exec.Cmd) *epb.Rusage {
	if u, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage); ok {
		return &epb.Rusage{
			// 32bit arch may use int32 for Maxrss etc.
			MaxRss:  int64(u.Maxrss),
			Majflt:  int64(u.Majflt),
			Inblock: int64(u.Inblock),
			Oublock: int64(u.Oublock),
			Utime:   time.Duration(u.Utime.Sec*time.Second + u.Utime.Usec*time.Microseconds),
			Stime:   time.Duration(u.Stime.Sec*time.Second + u.Stime.Usec*time.Microseconds),
		}
	}
	return nil
}
