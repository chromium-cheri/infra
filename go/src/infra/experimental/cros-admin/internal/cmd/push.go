package cmd

import (
	"fmt"
	"io"
	"log"
	"os"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/errors"
)

// Push subcommand: push Chrome OS Infra to prod.
var Push = &subcommands.Command{
	UsageLine: "push [-dryrun]",
	ShortDesc: "push Chrome OS Infra to prod",
	LongDesc:  "Push Chrome OS Infra to prod.",
	CommandRun: func() subcommands.CommandRun {
		c := &pushRun{}
		c.Flags.BoolVar(&c.dryrun, "dryrun", false, "Dry run")
		return c
	},
}

type pushRun struct {
	subcommands.CommandRunBase

	dryrun bool
}

func (c *pushRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	defer printFeedbackRequest()
	// TODO(ayatane): Add Friday check
	// TODO(ayatane): Add afternoon check
	cl := changeLog{}
	if err := updateCIPDPackageRefs(&cl, c.dryrun); err != nil {
		log.Printf("Failed to update CIPD packages: %+v", err)
		return 1
	}
	// if err := updateGitBranches(&cl); err != nil {
	// 	log.Printf("Failed to update Git branches: %+v", err)
	// 	return subcommands.ExitFailure
	// }
	// TODO(ayatane): Put changes for email into file
	cl.WriteTo(os.Stdout)
	fmt.Printf("OK\n")
	return 0
}

var cipdPackages = []string{
	"chromiumos/infra/lucifer",
	"chromiumos/infra/skylab-inventory",
}

// changeRecorder describes the interface for something that can
// record changes.
type changeRecorder interface {
	RecordChange(changeEntry)
	io.WriterTo
}

// updateCIPDPackageRefs updates CIPD package refs for push.  An error
// is returned if any CIPD packages failed to be updated.
func updateCIPDPackageRefs(cr changeRecorder, dryrun bool) error {
	if err := checkCIPDAvailable(); err != nil {
		return errors.Annotate(err, "CIPD not available").Err()
	}
	for _, pkg := range cipdPackages {
		if !dryrun {
			if err := setCIPDRef(pkg, "prod", "prod-next"); err != nil {
				return errors.Annotate(err, "failed to push CIPD package %s", pkg).Err()
			}
		}
		cr.RecordChange(cipdChange{
			Package: pkg,
		})
	}
	return nil
}

type gitRepo struct {
	Name string
	URL  string
}

// gitRepos lists the Git repositories to push.
var gitRepos = []gitRepo{
	{Name: "autotest", URL: "https://chromium.googlesource.com/chromiumos/third_party/autotest"},
	{Name: "chromite", URL: "https://chromium.googlesource.com/chromiumos/chromite"},
}

// // updateGitBranches updates Git branches for push.
// func updateGitBranches(cr changeRecorder) error {
// 	d, err := xdgCacheDir()
// 	if err != nil {
// 		return errors.Wrap(err, "failed to prepare cache directory")
// 	}
// 	for _, r := range gitRepos {
// 		p := filepath.Join(d, r.Name)
// 		r, err := ensureGitRepo(r.URL, p)
// 		if err != nil {
// 			fmt.Printf("Failed to clone local cache of %s repository: %s\n", p.Name, err)
// 			return err
// 		}
// 		// TODO(ayatane): update prod branch
// 		// TODO(ayatane): print update log
// 	}
// 	return nil
// }

func printFeedbackRequest() {
	fmt.Println()
	fmt.Println("Please submit improvement feedback to go/cros-admin-tool-bug")
}
