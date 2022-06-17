// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package externalssh

import (
	"bytes"
	"fmt"
	"os/exec"

	"infra/cros/recovery/tlw"
)

func RunExternal(addr string, cmd string) *tlw.RunResult {
	result := &tlw.RunResult{
		Command:  cmd,
		ExitCode: -1,
	}
	if addr == "" {
		result.Stderr = "run SSH: pool is not initialized"
		return result
	} else if cmd == "" {
		result.Stderr = fmt.Sprintf("run SSH %q: cmd is empty", addr)
		return result
	}
	stdoutBuf := new(bytes.Buffer)
	stderrBuf := new(bytes.Buffer)
	command := exec.Command("ssh", fmt.Sprintf("%s@%s", "root", addr), cmd)
	command.Stdout = stdoutBuf
	rErr := command.Run()
	ps := command.ProcessState
	result.Stdout = stdoutBuf.String()
	if rErr == nil {
		result.Stderr = stderrBuf.String()
	} else {
		result.Stderr = rErr.Error()
	}
	result.ExitCode = int32(ps.ExitCode())
	return result
}
