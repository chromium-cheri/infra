// Package outputdir implements Swarming exported results directory creation
// and exposing those dirs as envvars
package outputdir

import (
	"infra/cmd/skylab_swarming_worker/internal/swmbot"
	"os"

	"go.chromium.org/luci/common/errors"
)

const internOutdir = "INTERNAL_OUTPUT_DIR"
const clientOutdir = "CLIENT_OUTPUT_DIR"

// Open creates the derived output directories and aliases for them. These do
//  not need to be closed by the harness.
func Open(i *swmbot.Info) error {
	if err := os.MkdirAll(i.ClientOutputDirectory, 0755); err != nil {
		return errors.Annotate(err, "open output dir %s", i.ClientOutputDirectory).Err()
	}
	if err := os.Setenv(internOutdir, i.InternalOutputDirectory); err != nil {
		return errors.Annotate(err, "set output dir envvar %s: %s",
			internOutdir, i.InternalOutputDirectory).Err()
	}
	if err := os.Setenv(clientOutdir, i.ClientOutputDirectory); err != nil {
		return errors.Annotate(err, "set output dir envvar %s: %s",
			clientOutdir, i.ClientOutputDirectory).Err()
	}
	return nil
}
