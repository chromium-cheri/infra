package analyzer

import (
	"sort"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	bbpb "go.chromium.org/luci/buildbucket/proto"
	"golang.org/x/net/context"
	"infra/monitoring/messages"
)

type mockBuildBucket struct {
	ret []*bbpb.Build
	err error
}

func (bb *mockBuildBucket) LatestBuilds(ctx context.Context, project, bucket, builder string) ([]*bbpb.Build, error) {
	return bb.ret, bb.err
}

func TestBuildBucketAlerts(t *testing.T) {
	Convey("smoke", t, func() {
		a := New(0, 100)
		a.BuildBucket = &mockBuildBucket{
			ret: []*bbpb.Build{
				{
					Steps: []*bbpb.Step{
						{
							Name:   "a",
							Status: bbpb.Status_SUCCESS,
						},
					},
				},
			},
			err: nil,
		}
		ctx := context.Background()
		alerts, err := a.BuildBucketAlerts(ctx, "chromium", "ci", "linux-rel")
		So(err, ShouldBeNil)
		So(alerts, ShouldBeEmpty)
	})

	Convey("single failure, single step", t, func() {
		a := New(0, 100)
		a.BuildBucket = &mockBuildBucket{
			ret: []*bbpb.Build{
				{
					Number: 42,
					Steps: []*bbpb.Step{
						{
							Name:   "step-name",
							Status: bbpb.Status_FAILURE,
						},
					},
					Builder: &bbpb.BuilderID{
						Builder: "linux-rel",
					},
				},
			},
			err: nil,
		}
		ctx := context.Background()
		failures, err := a.BuildBucketAlerts(ctx, "chromium", "ci", "linux-rel")
		So(err, ShouldBeNil)
		So(failures, ShouldNotBeEmpty)
		So(failures[0].StepAtFault, ShouldNotBeNil)
		So(failures[0].StepAtFault.Step, ShouldNotBeNil)
		So(failures[0].StepAtFault.Step.Name, ShouldEqual, "step-name")

		So(failures[0].Builders, ShouldNotBeEmpty)
		So(failures[0].Builders[0].Name, ShouldEqual, "linux-rel")
		So(failures[0].Builders[0].FirstFailure, ShouldEqual, 42)
		So(failures[0].Builders[0].LatestFailure, ShouldEqual, 42)
	})

	Convey("multiple failures, single step", t, func() {
		a := New(0, 100)
		a.BuildBucket = &mockBuildBucket{
			ret: []*bbpb.Build{
				{
					// Build numbers on waterfall builders reflect source order.
					Number: 9,
					Steps: []*bbpb.Step{
						{
							Name:   "step-name",
							Status: bbpb.Status_FAILURE,
						},
					},
					Builder: &bbpb.BuilderID{
						Builder: "linux-rel",
					},
				},
				{
					// Build numbers on waterfall builders reflect source order.
					Number: 8,
					Steps: []*bbpb.Step{
						{
							Name:   "step-name",
							Status: bbpb.Status_FAILURE,
						},
					},
					Builder: &bbpb.BuilderID{
						Builder: "linux-rel",
					},
				},
				{
					// Build numbers on waterfall builders reflect source order.
					Number: 7,
					Steps: []*bbpb.Step{
						{
							Name:   "step-name",
							Status: bbpb.Status_SUCCESS,
						},
					},
					Builder: &bbpb.BuilderID{
						Builder: "linux-rel",
					},
				},
			},
			err: nil,
		}
		ctx := context.Background()
		failures, err := a.BuildBucketAlerts(ctx, "chromium", "ci", "linux-rel")
		So(err, ShouldBeNil)
		So(failures, ShouldNotBeEmpty)
		So(failures[0].StepAtFault, ShouldNotBeNil)
		So(failures[0].StepAtFault.Step, ShouldNotBeNil)
		So(failures[0].StepAtFault.Step.Name, ShouldEqual, "step-name")

		So(failures[0].Builders, ShouldNotBeEmpty)
		So(failures[0].Builders[0].Name, ShouldEqual, "linux-rel")
		So(failures[0].Builders[0].FirstFailure, ShouldEqual, 8)
		So(failures[0].Builders[0].LatestFailure, ShouldEqual, 9)
	})

	Convey("multiple failures, multiple steps", t, func() {
		a := New(0, 100)
		// This test case checks the following scenario for a single builder:
		// build : 9 8 7
		// -------------
		// step-a: F F P
		// step-b: F F F
		// step-c: P F F

		a.BuildBucket = &mockBuildBucket{
			ret: []*bbpb.Build{
				{
					// Build numbers on waterfall builders reflect source order.
					Number: 9,
					Steps: []*bbpb.Step{
						{
							Name:   "step-a",
							Status: bbpb.Status_FAILURE,
						},
						{
							Name:   "step-b",
							Status: bbpb.Status_FAILURE,
						},
						{
							Name:   "step-c",
							Status: bbpb.Status_SUCCESS,
						},
					},
					Builder: &bbpb.BuilderID{
						Builder: "linux-rel",
					},
				},
				{
					// Build numbers on waterfall builders reflect source order.
					Number: 8,
					Steps: []*bbpb.Step{
						{
							Name:   "step-a",
							Status: bbpb.Status_FAILURE,
						},
						{
							Name:   "step-b",
							Status: bbpb.Status_FAILURE,
						},
						{
							Name:   "step-c",
							Status: bbpb.Status_FAILURE,
						},
					},
					Builder: &bbpb.BuilderID{
						Builder: "linux-rel",
					},
				},
				{
					// Build numbers on waterfall builders reflect source order.
					Number: 7,
					Steps: []*bbpb.Step{
						{
							Name:   "step-a",
							Status: bbpb.Status_SUCCESS,
						},
						{
							Name:   "step-b",
							Status: bbpb.Status_FAILURE,
						},
						{
							Name:   "step-c",
							Status: bbpb.Status_FAILURE,
						},
					},
					Builder: &bbpb.BuilderID{
						Builder: "linux-rel",
					},
				},
			},
			err: nil,
		}
		ctx := context.Background()
		failures, err := a.BuildBucketAlerts(ctx, "chromium", "ci", "linux-rel")
		// Sort these so the test doesn't flake.
		sort.Sort(buildFailuresByStepName(failures))

		So(err, ShouldBeNil)
		So(len(failures), ShouldEqual, 2)

		So(failures[0].StepAtFault, ShouldNotBeNil)
		So(failures[0].StepAtFault.Step, ShouldNotBeNil)
		So(failures[0].StepAtFault.Step.Name, ShouldEqual, "step-a")
		So(len(failures[0].Builders), ShouldEqual, 1)
		So(failures[0].Builders[0].Name, ShouldEqual, "linux-rel")
		So(failures[0].Builders[0].FirstFailure, ShouldEqual, 8)
		So(failures[0].Builders[0].LatestFailure, ShouldEqual, 9)

		So(failures[1].StepAtFault, ShouldNotBeNil)
		So(failures[1].StepAtFault.Step, ShouldNotBeNil)
		So(failures[1].StepAtFault.Step.Name, ShouldEqual, "step-b")
		So(len(failures[1].Builders), ShouldEqual, 1)
		So(failures[1].Builders[0].Name, ShouldEqual, "linux-rel")
		So(failures[1].Builders[0].FirstFailure, ShouldEqual, 7)
		So(failures[1].Builders[0].LatestFailure, ShouldEqual, 9)
	})
}

func TestMergeStepFailuresAcrossBuilders(t *testing.T) {
	Convey("smoke", t, func() {
		alerts := mergeStepFailuresAcrossBuilders(nil)
		So(alerts, ShouldBeEmpty)
	})

	Convey("single builder, single step", t, func() {
		failures := []messages.BuildFailure{
			{
				StepAtFault: &messages.BuildStep{
					Step: &messages.Step{
						Name: "step-a",
					},
				},
				Builders: []messages.AlertedBuilder{
					{
						Name:          "linux-rel",
						FirstFailure:  7,
						LatestFailure: 9,
					},
				},
			},
		}
		alerts := mergeStepFailuresAcrossBuilders(failures)
		So(len(alerts), ShouldEqual, 1)
	})

	Convey("multiple builders, single step", t, func() {
		failures := []messages.BuildFailure{
			{
				StepAtFault: &messages.BuildStep{
					Step: &messages.Step{
						Name: "step-a",
					},
				},
				Builders: []messages.AlertedBuilder{
					{
						Name:          "linux-rel",
						FirstFailure:  7,
						LatestFailure: 9,
					},
				},
			},
			{
				StepAtFault: &messages.BuildStep{
					Step: &messages.Step{
						Name: "step-a",
					},
				},
				Builders: []messages.AlertedBuilder{
					{
						Name:          "mac-rel",
						FirstFailure:  71,
						LatestFailure: 91,
					},
				},
			},
		}

		alerts := mergeStepFailuresAcrossBuilders(failures)
		So(len(alerts), ShouldEqual, 1)
		So(len(alerts[0].Extension.(messages.BuildFailure).Builders), ShouldEqual, 2)
	})

	Convey("multiple builders, multiple steps", t, func() {
		// This test case checks the following scenario:
		//     build: 9    8    7    6
		// --------------------------------
		// linux-rel: a,b  a,b  a
		//   mac-rel: a,b  b    a
		//   win-rel: a,c  a,c  a,c  c
		//
		// So we expect three alerts, one for each of the failing steps that
		// appear in the latest builds (step-a, step-b, step-c).
		failures := []messages.BuildFailure{
			{
				StepAtFault: &messages.BuildStep{
					Step: &messages.Step{
						Name: "step-a",
					},
				},
				Builders: []messages.AlertedBuilder{
					{
						Name:          "linux-rel",
						FirstFailure:  7,
						LatestFailure: 9,
					},
				},
			},
			{
				StepAtFault: &messages.BuildStep{
					Step: &messages.Step{
						Name: "step-b",
					},
				},
				Builders: []messages.AlertedBuilder{
					{
						Name:          "linux-rel",
						FirstFailure:  8,
						LatestFailure: 9,
					},
				},
			},
			{
				StepAtFault: &messages.BuildStep{
					Step: &messages.Step{
						Name: "step-a",
					},
				},
				Builders: []messages.AlertedBuilder{
					{
						Name:          "mac-rel",
						FirstFailure:  7,
						LatestFailure: 9,
					},
				},
			},
			{
				StepAtFault: &messages.BuildStep{
					Step: &messages.Step{
						Name: "step-b",
					},
				},
				Builders: []messages.AlertedBuilder{
					{
						Name:          "mac-rel",
						FirstFailure:  9,
						LatestFailure: 9,
					},
				},
			},
			{
				StepAtFault: &messages.BuildStep{
					Step: &messages.Step{
						Name: "step-a",
					},
				},
				Builders: []messages.AlertedBuilder{
					{
						Name:          "win-rel",
						FirstFailure:  7,
						LatestFailure: 9,
					},
				},
			},
			{
				StepAtFault: &messages.BuildStep{
					Step: &messages.Step{
						Name: "step-c",
					},
				},
				Builders: []messages.AlertedBuilder{
					{
						Name:          "win-rel",
						FirstFailure:  6,
						LatestFailure: 9,
					},
				},
			},
		}

		alerts := mergeStepFailuresAcrossBuilders(failures)
		sort.Sort(alertsByStepName(alerts))
		So(len(alerts), ShouldEqual, 3)

		aFailures, ok := alerts[0].Extension.(messages.BuildFailure)
		So(ok, ShouldBeTrue)
		So(aFailures.StepAtFault.Step.Name, ShouldEqual, "step-a")
		So(len(aFailures.Builders), ShouldEqual, 3)
		So(aFailures.Builders[0].Name, ShouldEqual, "linux-rel")
		So(aFailures.Builders[1].Name, ShouldEqual, "mac-rel")
		So(aFailures.Builders[2].Name, ShouldEqual, "win-rel")

		bFailures, ok := alerts[1].Extension.(messages.BuildFailure)
		So(ok, ShouldBeTrue)
		So(bFailures.StepAtFault.Step.Name, ShouldEqual, "step-b")
		So(len(bFailures.Builders), ShouldEqual, 2)
		So(bFailures.Builders[0].Name, ShouldEqual, "linux-rel")
		So(bFailures.Builders[1].Name, ShouldEqual, "mac-rel")

		cFailures, ok := alerts[2].Extension.(messages.BuildFailure)
		So(ok, ShouldBeTrue)
		So(cFailures.StepAtFault.Step.Name, ShouldEqual, "step-c")
		So(len(cFailures.Builders), ShouldEqual, 1)
		So(cFailures.Builders[0].Name, ShouldEqual, "win-rel")
	})
}

type buildFailuresByStepName []messages.BuildFailure

func (a buildFailuresByStepName) Len() int      { return len(a) }
func (a buildFailuresByStepName) Swap(i, j int) { a[i], a[j] = a[j], a[i] }
func (a buildFailuresByStepName) Less(i, j int) bool {
	return a[i].StepAtFault.Step.Name < a[j].StepAtFault.Step.Name
}

type alertsByStepName []messages.Alert

func (a alertsByStepName) Len() int      { return len(a) }
func (a alertsByStepName) Swap(i, j int) { a[i], a[j] = a[j], a[i] }
func (a alertsByStepName) Less(i, j int) bool {
	return a[i].Extension.(messages.BuildFailure).StepAtFault.Step.Name < a[j].Extension.(messages.BuildFailure).StepAtFault.Step.Name
}
