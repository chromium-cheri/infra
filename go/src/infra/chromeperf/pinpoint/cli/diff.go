package cli

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"infra/chromeperf/pinpoint"
	pppb "infra/chromeperf/pinpoint/proto"

	"github.com/google/go-cmp/cmp"
	"github.com/maruel/subcommands"
	bbpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/genproto/protobuf/field_mask"
	"google.golang.org/protobuf/testing/protocmp"
)

const (
	TASK    = "task"
	BOT     = "bot"
	BUILD   = "build"
	ISOLATE = "isolate"
)

// customDiffReporter is a simple custom reporter that only records differences
// detected during comparison.
type customDiffReporter struct {
	path  cmp.Path
	diffs []string
}

func (r *customDiffReporter) PushStep(ps cmp.PathStep) {
	r.path = append(r.path, ps)
}

func valStr(v reflect.Value) string {
	if !v.IsValid() {
		return ""
	}
	return fmt.Sprintf("%+v", v)
}

func (r *customDiffReporter) Report(rs cmp.Result) {
	if !rs.Equal() {
		vx, vy := r.path.Last().Values()
		r.diffs = append(r.diffs, fmt.Sprintf("%s:\n\t-: %+v\n\t+: %+v\n", r.path.GoString(), valStr(vx), valStr(vy)))
	}
}

func (r *customDiffReporter) PopStep() {
	r.path = r.path[:len(r.path)-1]
}

func (r *customDiffReporter) String() string {
	return strings.Join(r.diffs, "\n")
}

type diffReportLine struct {
	label, message string
}

func (dc *diffCmd) newBuildsClient(ctx context.Context) (bbpb.BuildsClient, error) {
	httpClient, err := dc.baseCommandRun.httpClient(ctx)
	if err != nil {
		return nil, err
	}
	rpcOpts := prpc.DefaultOptions()
	buildsClient := bbpb.NewBuildsPRPCClient(&prpc.Client{
		C:       httpClient,
		Host:    "cr-buildbucket.appspot.com:443",
		Options: rpcOpts,
	})

	return buildsClient, nil
}

type diffCmd struct {
	baseCommandRun
	params Param
	name   string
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

func diffJob(job *pppb.Job) ([]diffReportLine, error) {
	e := job.GetJobSpec().GetExperiment()
	if e == nil {
		return nil, errors.Reason("unsupported job kind: %+v", job).Err()
	}
	comps := []struct {
		label       string
		left, right interface{}
	}{
		{"Commit", e.GetBaseCommit(), e.GetExperimentCommit()},
		{"Patch", e.GetBasePatch(), e.GetExperimentPatch()},
	}
	ret := []diffReportLine{}
	for _, c := range comps {
		r := &customDiffReporter{}
		cmp.Equal(c.left, c.right, protocmp.Transform(), protocmp.IgnoreEmptyMessages(), cmp.Reporter(r))
		ret = append(ret, diffReportLine{c.label, r.String()})
	}
	return ret, nil
}

type execution struct {
	task, bot, build string
}

func executionsForAttempts(attempts []*pppb.Attempt) ([]execution, []string, []string) {
	// TODO: replace this struct with a map? If the keys have well known names
	// and the values are all opaque strings anyways, I'm not sure we gain much
	// by having the compiler check this type.
	ret := []execution{}
	bots := map[string]interface{}{}
	builds := map[string]interface{}{}

	for _, a := range attempts {
		for _, e := range a.GetExecutions() {
			ex := execution{}
			for _, d := range e.GetDetails() {
				if d.Key == TASK {
					ex.task = d.GetValue()
				} else if d.Key == BOT {
					ex.bot = d.GetValue()
					bots[ex.bot] = nil
				} else if d.Key == BUILD {
					ex.build = d.GetValue()
					builds[ex.build] = nil
				}
			}
			ret = append(ret, ex)
		}
	}
	botNames := []string{}
	for k := range bots {
		botNames = append(botNames, k)
	}
	buildIDs := []string{}
	for k := range builds {
		buildIDs = append(buildIDs, k)
	}

	sort.Strings(botNames)
	sort.Strings(buildIDs)
	return ret, botNames, buildIDs
}

func diffTasks(job *pppb.Job) (string, string, error) {
	results := job.GetAbExperimentResults()
	aResult := results.GetAChangeResult()
	bResult := results.GetBChangeResult()
	// An attempt is analgous to a sample replica.
	// For one arm of an A/B experiment, you'll typically have 10 attempts.
	// Pinpoint executes each attempt with a swarming task.
	// Reality intervenes here, when infrastructure failures
	// or other problems cause attempt executions to fail, they have to be
	// retried or canceled.  So you may get more attempt executions
	// than the number of attempts you originally requested.
	aAttempts := aResult.GetAttempts()
	bAttempts := bResult.GetAttempts()

	aExes, aBots, aBuilds := executionsForAttempts(aAttempts)
	bExes, bBots, bBuilds := executionsForAttempts(bAttempts)

	initialAttemptCount := int(job.GetJobSpec().GetInitialAttemptCount())

	if len(aAttempts) != initialAttemptCount {
		fmt.Printf("arm A had %d attempts, but the job requested %d\n", len(aAttempts), initialAttemptCount)
	}

	if len(bAttempts) != initialAttemptCount {
		fmt.Printf("arm B had %d attempts, but the job requested %d\n", len(bAttempts), initialAttemptCount)
	}

	if len(aAttempts) != len(bAttempts) {
		fmt.Printf("arm A had %d attempts, while B had %d\n", len(aAttempts), len(bAttempts))
	}

	d := cmp.Diff(aBots, bBots)
	fmt.Printf("differences between ids of bots used:\n%s\n", d)

	if len(aExes) != len(bExes) {
		fmt.Printf("arm A had %d executionsm, while B had %d\n", len(aExes), len(bExes))
	}

	// Just debug info, we expect the builds to be different between the two arms.
	d = cmp.Diff(aBuilds, bBuilds)
	fmt.Printf("differences between ids of builds used:\n%s\n", d)

	// Now go get the build protos so we can compare more detailed info about inputs and outputs of the builds.
	return aBuilds[0], bBuilds[0], nil
}

func (dc *diffCmd) diffBuilds(ctx context.Context, a, b string) error {
	aBuild, err := dc.getBuild(ctx, a)
	if err != nil {
		return err
	}

	bBuild, err := dc.getBuild(ctx, b)
	if err != nil {
		return err
	}

	r := &customDiffReporter{}
	cmp.Equal(aBuild.GetTags(), bBuild.GetTags(), protocmp.Transform(), protocmp.IgnoreEmptyMessages(), cmp.Reporter(r))
	fmt.Printf("difference between build tags:\n%s\n", r.String())

	r = &customDiffReporter{}
	cmp.Equal(aBuild.GetInput().GetProperties(), bBuild.GetInput().GetProperties(), protocmp.Transform(), protocmp.IgnoreEmptyMessages(), cmp.Reporter(r))
	fmt.Printf("difference between build input:\n%s\n", r.String())

	r = &customDiffReporter{}
	cmp.Equal(aBuild.GetOutput(), bBuild.GetOutput(), protocmp.Transform(), protocmp.IgnoreEmptyMessages(), cmp.Reporter(r))
	fmt.Printf("difference between build output:\n%s\n", r.String())

	return nil
}

func (dc *diffCmd) getBuild(ctx context.Context, id string) (*bbpb.Build, error) {
	ID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, err
	}
	bb, err := dc.newBuildsClient(ctx)
	if err != nil {
		return nil, err
	}
	req := &bbpb.GetBuildRequest{
		Id: ID,
		Mask: &bbpb.BuildMask{
			Fields: &field_mask.FieldMask{
				Paths: []string{"tags", "input", "output"},
			},
		},
	}

	aBuild, err := bb.GetBuild(ctx, req)
	if err != nil {
		return nil, err
	}
	return aBuild, nil
}

func (dc *diffCmd) Run(ctx context.Context, a subcommands.Application, args []string) error {
	job, err := dc.getJob(ctx, dc.name)
	if err != nil {
		return err
	}
	e := job.GetJobSpec().GetExperiment()
	if e == nil {
		return errors.Reason("unsupported job kind: %+v", job).Err()
	}
	diffs, err := diffJob(job)
	if err != nil {
		return err
	}
	for _, c := range diffs {
		fmt.Printf("%s diff results (-base, +experiment):\n%v\n", c.label, c.message)
	}

	aBuild, bBuild, err := diffTasks(job)
	if err != nil {
		return err
	}

	err = dc.diffBuilds(ctx, aBuild, bBuild)
	if err != nil {
		return err
	}

	return nil
}

func (dc *diffCmd) RegisterFlags(p Param) {
	dc.baseCommandRun.RegisterFlags(p)
	dc.Flags.StringVar(&dc.name, "name", "", text.Doc(`
		Required; the name of the job to diff.
		Example: "-name=XXXXXXXXXXXXXX"
	`))
}

func cmdDiff(p Param) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "diff",
		ShortDesc: "Show differences between job specifications for each arm of an experiment.",
		CommandRun: wrapCommand(p, func() pinpointCommand {
			return &diffCmd{params: p}
		}),
	}
}
