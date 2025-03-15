// internal/driver/driver.go
package driver

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"go.chromium.org/infra/fleet_pipeline/internal/pipelinedata"
)

const (
	DevInstance  = "staging.ufs.api.cr.dev"
	ProdInstance = "ufs.api.cr.dev"
)

// Driver defines the interface for data drivers.
type Driver interface {
	Drive(ctx context.Context, table *pipelinedata.Table) error
}

// UFS implements the Driver interface for the Unified Fleet System.
type UFS struct {
	dev       bool
	columnMap map[string]string
}

// NewUFS creates a new UFS driver.
func NewUFS(dev bool, columnMap map[string]string) *UFS {
	return &UFS{
		dev:       dev,
		columnMap: columnMap,
	}
}

// Drive implements the Drive method for UFS.
func (u *UFS) Drive(ctx context.Context, table *pipelinedata.Table) error {
	// Simulate processing table data.
	for _, row := range table.Rows {
		fmt.Printf("Processing row: %v\n", row)

		cmdArgs := []string{"/bin/echo", "shivas"}
		if u.dev {
			cmdArgs = append(cmdArgs, "-dev")
		}
		cmdArgs = append(cmdArgs, []string{"update", "dut"}...)

		for key, colName := range u.columnMap {
			val, err := row.GetValue(colName)
			if err != nil {
				return fmt.Errorf("error getting value for column %s: %w", colName, err)
			}
			cmdArgs = append(cmdArgs, fmt.Sprintf("-%s=%v", key, val))
		}

		fmt.Printf("Executing command: %s\n", strings.Join(cmdArgs, " "))

		cmd := exec.CommandContext(ctx, cmdArgs[0], cmdArgs[1:]...)
		output, err := cmd.CombinedOutput()

		if err != nil {
			return fmt.Errorf("error executing shivas command: %w, output: %s", err, string(output))
		}

		fmt.Printf("Command output: %s\n", output)
	}

	return nil
}
