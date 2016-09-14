package analyzer

import (
	"fmt"

	"infra/monitoring/messages"
)

/*

Use these helpers like so:

b := newBuilderFaker("some builder")
b.build(buildNum).revisionCP("refs/heads/master@{123}")
b.build(buildNum).step("stepname").result(0)
b.build(buildNum).step("other stepname").result(0)
b.build(buildNum).revisionCP("refs/heads/master@{456}")
b.build(buildNum+1).step("stepname").result(0)
b.build(buildNum+1).step("other stepname").result(2)

Or by chaining them together inline. The fakers contain references to their
parent fakers if you need to back out of the chain from step to build to
builder.

After construction, b.Builds contains a map[string]*messages.Build that you
can use in either alert contents or in analyzer input for testing.
*/

type builderFaker struct {
	MasterName, BuilderName string
	Builds                  map[string]*messages.Build
}

func newBuilderFaker(masterName, builderName string) *builderFaker {
	return &builderFaker{masterName, builderName, map[string]*messages.Build{}}
}

func (f *builderFaker) build(buildNum int) *buildFaker {
	ret := &buildFaker{}
	path := fmt.Sprintf("%s/%s/%d", f.MasterName, f.BuilderName, buildNum)
	b, ok := f.Builds[path]
	if !ok {
		b = &messages.Build{Number: int64(buildNum)}
		f.Builds[path] = b
	}
	b.BuilderName = f.BuilderName
	ret.BuilderFaker = f
	ret.Build = b
	return ret
}

type buildFaker struct {
	Build        *messages.Build
	BuilderFaker *builderFaker
}

func (f *buildFaker) times(time ...int) *buildFaker {
	for _, t := range time {
		f.Build.Times = append(f.Build.Times, messages.EpochTime(t))
	}
	return f
}

func (f *buildFaker) includeChanges(positions ...string) *buildFaker {
	for _, pos := range positions {
		change := messages.Change{}
		change.Comments = fmt.Sprintf("some change comment\n\nCr-Commit-Position: %s\n\n", pos)
		f.Build.SourceStamp.Changes = append(f.Build.SourceStamp.Changes, change)
	}
	return f
}

func (f *buildFaker) gotRevision(ref string) *buildFaker {
	f.Build.Properties = [][]interface{}{
		{"got_revision_cp", ref},
	}
	return f
}

func (f *buildFaker) step(stepName string) *stepFaker {
	for _, step := range f.Build.Steps {
		if step.Name == stepName {
			return &stepFaker{&step, f, f.BuilderFaker}
		}
	}
	newStep := messages.Step{Name: stepName, IsFinished: true, Results: []interface{}{}}
	f.Build.Steps = append(f.Build.Steps, newStep)
	return &stepFaker{&newStep, f, f.BuilderFaker}
}

type stepFaker struct {
	Step         *messages.Step
	BuildFaker   *buildFaker
	BuilderFaker *builderFaker
}

func (f *stepFaker) results(result ...int) *stepFaker {
	for _, res := range result {
		f.Step.Results = append(f.Step.Results, float64(res))
	}
	// Fugly. In hindsight messages.Builder and friends should have used
	// pointers for member structs.
	for i, s := range f.BuildFaker.Build.Steps {
		if s.Name == f.Step.Name {
			f.BuildFaker.Build.Steps[i] = *f.Step
		}
	}
	return f
}

func (f *stepFaker) times(time ...int) *stepFaker {
	for _, t := range time {
		f.Step.Times = append(f.Step.Times, messages.EpochTime(t))
	}
	// Fugly. In hindsight messages.Builder and friends should have used
	// pointers for member structs.
	for i, s := range f.BuildFaker.Build.Steps {
		if s.Name == f.Step.Name {
			f.BuildFaker.Build.Steps[i] = *f.Step
		}
	}
	return f
}
