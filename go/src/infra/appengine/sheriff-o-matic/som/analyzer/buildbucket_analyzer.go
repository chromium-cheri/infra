package analyzer

import (
	"fmt"
	"infra/monitoring/messages"

	bbpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/data/stringset"
	"go.chromium.org/luci/common/logging"
	"golang.org/x/net/context"
)

func stepSet(s []*bbpb.Step) stringset.Set {
	steps := stringset.New(0)
	for _, step := range s {
		steps.Add(step.Name)
	}

	return steps
}

// BuildBucketAlerts returns alertable build failures generated from the given buildbucket builder.
// Old BuilderAlerts ran at the granularity of Master. This OTOH is on the grain of Builder.
// So it should return just a single set of failures currently happening on this particular builder.
// Failures that occur over some range of builds will be merged into a single failure.
// Intra-builder alerts will have to be merged in a separate step after calling this.
// Invariants:
// - If the latest build succeeded, the list returned is empty.
// - Only step failures that exist in the latest build may be grouped into a range of
//   failures across builds.  Put another way: only step failures that occurred in the
//   latest build will appear anywhere in the alerts returned.
// - [TODO: diagram of some kind for the above]
func (a *Analyzer) BuildBucketAlerts(ctx context.Context, project, bucket, builder string) ([]messages.BuildFailure, error) {
	recentBuilds, err := a.BuildBucket.LatestBuilds(ctx, project, bucket, builder)
	if err != nil {
		return nil, err
	}
	if len(recentBuilds) == 0 {
		return nil, fmt.Errorf("no recent builds from %q %q %q", project, bucket, builder)
	}

	// Assumed: recentBuilds are sorted most recent first.  TODO: Verify this is true.

	// First get all of the failures that have been occurring so far. This may be an empty
	// list if there are no failures in the most recent build.
	latestBuild := recentBuilds[0]
	latestStepFailures := stepSet(alertableStepFailures(latestBuild))

	// buildsByFailingStep contains one key for each failing step in latestBuild.
	// values are slices of Build records representing continuous build runs of that failure,
	// starting at latestBuild and ending at the build where the failure first appeared.
	buildsByFailingStep := map[string][]*bbpb.Build{}

	// Now scan through earilier builds looking for the first instances of each step failure identified.
	// Note that runs of step failures may begin at different times.
	for _, build := range recentBuilds {
		stepFailures := stepSet(alertableStepFailures(build))
		// Now do some set calculations:
		// - step failures that exist in latestStepFailures but not in stepFailures:
		//   The previously examined build is where that step failure started. Stop looking
		//   for this step failure in subsequent iterations.
		// - step failures that exist in latestStepFailures and also in stepFailures:
		//   Include this build in the run of builders for each of these failures.
		terminatingFailures := latestStepFailures.Difference(stepFailures)

		// Remove terminatingFailures from latestStepFailures.  We don't want to keep
		// looking for them in subsequent iterations of this loop.
		latestStepFailures = latestStepFailures.Difference(terminatingFailures)

		continuingFailures := latestStepFailures.Intersect(stepFailures)

		for stepFailure := range continuingFailures {
			// Append this build to the runs of builds failing on stepFailure.
			if _, ok := buildsByFailingStep[stepFailure]; !ok {
				buildsByFailingStep[stepFailure] = []*bbpb.Build{}
			}
			buildsByFailingStep[stepFailure] = append(buildsByFailingStep[stepFailure], build)
		}

		if len(stepFailures) == 0 {
			break // We can stop now that we've hit a build with no alertable failures.
		}
	}

	// Now merge contiguous ranges of failures on this builder into alerts.
	ret := []messages.BuildFailure{}

	for stepName, builds := range buildsByFailingStep {
		firstFailure, latestFailure := builds[len(builds)-1].Number, builds[0].Number
		ret = append(ret, messages.BuildFailure{
			StepAtFault: &messages.BuildStep{
				Step: &messages.Step{
					Name: stepName,
				},
			},
			Builders: []messages.AlertedBuilder{
				{
					Name:          builder, // TODO: add more buildbucket specifics to the AlertedBuilder type.
					FirstFailure:  int64(firstFailure),
					LatestFailure: int64(latestFailure),
					// Commit positions etc...
				},
			},
		})

		logging.Debugf(ctx, "should merge %d failures into an alert for step: %q", len(builds), stepName)
	}

	return ret, err
}

// Create one alert for each type of step failure.
// Failures at this point are expected to have build ranges merged so that there's
// only one failure value per {builder, step} tuple.
func mergeStepFailuresAcrossBuilders(failures []messages.BuildFailure) []messages.Alert {
	ret := []messages.Alert{}

	builderFailuresByStep := map[string][]messages.BuildFailure{}

	// Ranges per builder have already been merged at this point.

	for _, failure := range failures {
		if _, ok := builderFailuresByStep[failure.StepAtFault.Step.Name]; !ok {
			builderFailuresByStep[failure.StepAtFault.Step.Name] = []messages.BuildFailure{}
		}
		builderFailuresByStep[failure.StepAtFault.Step.Name] = append(
			builderFailuresByStep[failure.StepAtFault.Step.Name],
			failure)
	}

	for stepName, stepFailures := range builderFailuresByStep {
		mergedFailure := messages.BuildFailure{
			StepAtFault: &messages.BuildStep{
				Step: &messages.Step{
					Name: stepName,
				},
			},
		}
		for _, failure := range stepFailures {
			// TODO: assert failure.Builders len is 1 here? It *should* be.
			mergedFailure.Builders = append(mergedFailure.Builders, failure.Builders...)
		}
		ret = append(ret, messages.Alert{
			Title:     fmt.Sprintf("%q failing on %d builders", stepName, len(stepFailures)),
			Extension: mergedFailure,
		})
	}

	return ret
}

func alertableStepFailures(build *bbpb.Build) []*bbpb.Step {
	ret := []*bbpb.Step{}
	for _, buildStep := range build.Steps {
		if buildStep.Status != bbpb.Status_SUCCESS {
			ret = append(ret, buildStep)
		}
	}
	return ret
}
