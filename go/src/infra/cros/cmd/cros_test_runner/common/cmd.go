package common

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os/exec"

	"go.chromium.org/luci/common/logging"
)

// RunCommand runs command
func RunCommand(ctx context.Context, cmdName string, cmd *exec.Cmd) error {
	var se, so bytes.Buffer
	cmd.Stderr = &se
	cmd.Stdout = &so
	defer func() {
		stdout := so.String()
		stderr := se.String()
		PrintToLog(ctx, cmdName, stdout, stderr)
	}()

	logging.Infof(ctx, fmt.Sprintf("Run cmd: %q", cmd))
	err := cmd.Run()

	if err != nil {
		log.Printf("error found with cmd: %q: %s", cmd, err)
	}
	return err
}
