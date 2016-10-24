package regrange

import (
	"testing"

	"infra/monitoring/messages"

	. "github.com/smartystreets/goconvey/convey"
)

func Test(t *testing.T) {
	t.Parallel()
	Convey("RegRange", t, func() {
		URLToNameMapping = map[string]string{
			"http://foo": "bar",
		}

		Convey("getNameForURL", func() {
			Convey("basic", func() {
				So(getNameForURL("http://foo"), ShouldEqual, "bar")
			})

			Convey(".git", func() {
				So(getNameForURL("http://foo.git"), ShouldEqual, "bar")
			})

			Convey("trailing slash", func() {
				So(getNameForURL("http://foo.git/"), ShouldEqual, "bar")
			})

			Convey("unknown", func() {
				So(getNameForURL("http://lolwat"), ShouldEqual, "unknown")
			})
		})

		Convey("Default", func() {
			b := &messages.Build{
				SourceStamp: messages.SourceStamp{
					Changes:    []messages.Change{},
					Repository: "http://foo",
				},
			}
			f := []*messages.FinditResult{}
			s := "fake_step"
			Convey("empty", func() {
				So(Default(b, f, s), ShouldResemble, []*messages.RegressionRange(nil))
			})

			b.SourceStamp.Changes = []messages.Change{
				{
					Revision:   "deadbeef",
					Repository: "http://foo",
				},
			}
			Convey("change with no CommitPosition", func() {
				So(Default(b, f, s), ShouldResemble, []*messages.RegressionRange{
					{
						Repo:      "bar",
						URL:       "http://foo",
						Revisions: []string{"deadbeef"},
						RevisionsWithResults: []messages.RevisionWithFinditResult{
							{
								Revision:  "deadbeef",
								IsSuspect: false,
							},
						},
					},
				})
			})

			b.SourceStamp.Changes[0].Comments = "Cr-Commit-Position: branch/thing@{#1234}"
			finditResult := messages.FinditResult{
				StepName: "fake_step",
				SuspectedCLs: []messages.SuspectCL{
					{
						RepoName:         "bar",
						Revision:         "deadbee7",
						Confidence:       100,
						AnalysisApproach: "TRY_JOB",
					},
				},
			}
			f = append(f, &finditResult)
			Convey("change", func() {
				So(Default(b, f, s), ShouldResemble, []*messages.RegressionRange{
					{
						Repo:      "bar",
						URL:       "http://foo",
						Revisions: []string{"deadbeef"},
						Positions: []string{"branch/thing@{#1234}"},
						RevisionsWithResults: []messages.RevisionWithFinditResult{
							{
								Revision:  "deadbeef",
								IsSuspect: false,
							},
						},
					},
				})
			})

			b.SourceStamp.Changes = append(b.SourceStamp.Changes, messages.Change{
				Revision:   "deadbee5",
				Repository: "http://foo",
				Comments:   "Cr-Commit-Position: branch/thing@{#1235}",
			})
			b.SourceStamp.Changes = append(b.SourceStamp.Changes, messages.Change{
				Revision:   "deadbee6",
				Repository: "http://foo",
				Comments:   "Cr-Commit-Position: branch/thing@{#1236}",
			})
			b.SourceStamp.Changes = append(b.SourceStamp.Changes, messages.Change{
				Revision:   "deadbee7",
				Repository: "http://foo",
				Comments:   "Cr-Commit-Position: branch/thing@{#1237}",
			})

			// We only report the first and last commit position
			Convey("multiple changes", func() {
				So(Default(b, f, s), ShouldResemble, []*messages.RegressionRange{
					{
						Repo: "bar",
						URL:  "http://foo",
						Revisions: []string{
							"deadbeef",
							"deadbee7",
						},
						Positions: []string{
							"branch/thing@{#1234}",
							"branch/thing@{#1237}",
						},
						RevisionsWithResults: []messages.RevisionWithFinditResult{
							{
								Revision:         "deadbee7",
								IsSuspect:        true,
								Confidence:       100,
								AnalysisApproach: "TRY_JOB",
							},
							{
								Revision:  "deadbeef",
								IsSuspect: false,
							},
						},
					},
				})
			})

			URLToNameMapping["http://thing"] = "bestrepo"

			b.SourceStamp.Changes = append(b.SourceStamp.Changes, messages.Change{
				Revision:   "deadbeef",
				Repository: "http://thing",
				Comments:   "Cr-Commit-Position: branch/other_thing@{#2222}",
			})
			Convey("with other repo", func() {
				So(Default(b, f, s), ShouldResemble, []*messages.RegressionRange{
					{
						Repo: "bar",
						URL:  "http://foo",
						Revisions: []string{
							"deadbeef",
							"deadbee7",
						},
						Positions: []string{
							"branch/thing@{#1234}",
							"branch/thing@{#1237}",
						},
						RevisionsWithResults: []messages.RevisionWithFinditResult{
							{
								Revision:         "deadbee7",
								IsSuspect:        true,
								Confidence:       100,
								AnalysisApproach: "TRY_JOB",
							},
							{
								Revision:  "deadbeef",
								IsSuspect: false,
							},
						},
					},
					{
						Repo: "bestrepo",
						URL:  "http://thing",
						Revisions: []string{
							"deadbeef",
						},
						Positions: []string{
							"branch/other_thing@{#2222}",
						},
						RevisionsWithResults: []messages.RevisionWithFinditResult{
							{
								Revision:  "deadbeef",
								IsSuspect: false,
							},
						},
					},
				})
			})
		})
	})
}
