package basecommand

import (
	"os"

	"github.com/maruel/subcommands"
)

// CrosgrepBQProjectEnvvar is the environment variable to use for bigquery project.
const crosgrepBQProjectEnvvar = "CROSGREP_BQ_PROJECT"

// Subcommand is the common subcommand for crosgrep commands.
// It contains information like the logging verbosity and the current bigquery billing project// that is used for the underlying SQL query.
type Subcommand struct {
	subcommands.CommandRunBase
	Verbose   bool
	BQProject string
}

func (c *Subcommand) InitFlags() {
	c.Flags.StringVar(&c.BQProject, "bq-project", "", "BigQuery Project for use in queries, falls back to CROSGREP_BQ_PROJECT envvar")
	c.Flags.BoolVar(&c.Verbose, "verbose", false, `Set the verbosity of diagnostic messages.`)
}

// GetBQProject returns the cloud project for bigquery explicitly specified on the command line
// or taken from the CROSGREP_BQ_PROJECT environment variable if no flag is provided.
func (c *Subcommand) GetBQProject() string {
	if c.BQProject == "" {
		return os.Getenv(crosgrepBQProjectEnvvar)
	}
	return c.BQProject
}
