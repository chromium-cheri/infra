package cli

import (
	"context"
	"fmt"

	"infra/chromeperf/pinpoint"
	pppb "infra/chromeperf/pinpoint/proto"

	"github.com/google/go-cmp/cmp"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/protobuf/testing/protocmp"
)

type diffCmd struct {
	baseCommandRun
	params Param
}

func (dc *diffCmd) getJob(ctx context.Context, name string) (*pppb.Job, error) {
	c, err := dc.pinpointClient(ctx)
	if err != nil {
		return nil, err
	}

	req := &pppb.GetJobRequest{Name: pinpoint.LegacyJobName(name)}
	j, err := c.GetJob(ctx, req)
	if err != nil {
		return nil, errors.Annotate(err, "failed during GetJob").Err()
	}
	return j, nil
}

func (dc *diffCmd) Run(ctx context.Context, a subcommands.Application, args []string) error {
	logging.Infof(ctx, "running diff")

	leftName := "13e35eb8ca0000"
	rightName := "149eafb4ca0000"

	left, err := dc.getJob(ctx, leftName)
	if err != nil {
		return err
	}

	right, err := dc.getJob(ctx, rightName)
	if err != nil {
		return err
	}

	d := cmp.Diff(left, right, protocmp.Transform())
	logging.Infof(ctx, "diff results:\n%v\n", d)
	return nil
}

func (dc *diffCmd) RegisterFlags(p Param) {
	dc.baseCommandRun.RegisterFlags(p)
}

func cmdDiff(p Param) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "diff",
		ShortDesc: "Show differences between job specifications for each arm of an experiment.",
		LongDesc: text.Doc(fmt.Sprintf(`
		TODO.
		`)),
		CommandRun: wrapCommand(p, func() pinpointCommand {
			return &diffCmd{params: p}
		}),
	}
}
