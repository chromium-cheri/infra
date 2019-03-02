package step

import (
	"fmt"
	"strings"
	"net/url"

	"infra/appengine/sheriff-o-matic/som/client"

	"golang.org/x/net/context"

	"go.chromium.org/luci/common/logging"

	bbpb "go.chromium.org/luci/buildbucket/proto"
	"infra/monitoring/messages"
)

// DefaultBuildBucketStepAnalyzers returns a set of default step analyzers.
func DefaultBuildBucketStepAnalyzers(testResults client.TestResults) BuildBucketStepAnalyzers {
	return []BuildBucketStepAnalyzer{
		&testResultBuildBucketAnalyzer{testResultsClient: testResults},
		&basicBuildBucketAnalyzer{},
	}
}

// BuildBucketStepAnalyzer reasons about a BuildStep and produces a set of reasons for the
// failure.  Each item in the returned array, if not nil, is the most
// informative reason that we know for the given step.
// If the analyzer returns errors, the reasons provided by it are only
// considered invalid for the build steps which the analyzer had errors
// processing.
type BuildBucketStepAnalyzer interface {
	Analyze(ctx context.Context, failure *bbpb.Step, build *bbpb.Build) ([]messages.ReasonRaw, error)
}

// BuildBucketStepAnalyzers is an ordered list of StepAnalyzers.
type BuildBucketStepAnalyzers []BuildBucketStepAnalyzer

// ReasonsForFailure is the default reason finder for package step.
func (analyzers BuildBucketStepAnalyzers) ReasonsForFailure(ctx context.Context, failure *bbpb.Step, build *bbpb.Build) []messages.ReasonRaw {
	reasons := []messages.ReasonRaw{}

	for _, fa := range analyzers {
		res, errs := fa.Analyze(ctx, failure, build)
		if errs != nil {
			logging.Errorf(ctx, "Got errors while analyzing with %v: %s", fa, errs)
		}

		if res != nil {
			reasons = append(reasons, res...)
		}
	}

	return reasons
}

type basicBuildBucketFailure struct {
	Name string `json:"name"`
}

func (b *basicBuildBucketFailure) Signature() string {
	return b.Name
}

func (b *basicBuildBucketFailure) Kind() string {
	return "basic"
}

func (b *basicBuildBucketFailure) Severity() messages.Severity {
	return messages.NoSeverity
}

func (b *basicBuildBucketFailure) Title(bses []*messages.BuildStep) string {
	return fmt.Sprintf("%s failing", b.Name)
}

type basicBuildBucketAnalyzer struct{}

func (b *basicBuildBucketAnalyzer) Analyze(ctx context.Context, f *bbpb.Step, build *bbpb.Build) ([]messages.ReasonRaw, error) {
	results := []messages.ReasonRaw{}

	results = append(results, &basicBuildBucketFailure{
			Name: f.Name,
	})

	return results, nil
}

type testResultBuildBucketFailure struct {
	StepName string `json:"step_name"`
	TestName string `json:"test_name"`
}

func (b *testResultBuildBucketFailure) Signature() string {
	return b.StepName+":"+b.TestName
}

const testFailureKind = "test failure"

func (b *testResultBuildBucketFailure) Kind() string {
	return testFailureKind
}

func (b *testResultBuildBucketFailure) Severity() messages.Severity {
	return messages.NoSeverity
}

func (b *testResultBuildBucketFailure) Title(bses []*messages.BuildStep) string {
	return fmt.Sprintf("%s failing in step %s", b.TestName, b.StepName)
}

type testResultBuildBucketAnalyzer struct{
	testResultsClient client.TestResults
}

func (b *testResultBuildBucketAnalyzer) Analyze(ctx context.Context, f *bbpb.Step, build *bbpb.Build) ([]messages.ReasonRaw, error) {
	results := []messages.ReasonRaw{}
	s := strings.Split(f.Name, " ")
	logging.Debugf(ctx, "checking %s for tests", f.Name)
	// Some test steps have names like "webkit_tests iOS(dbug)" so we look at the first
		// term before the space, if there is one.
		// This isn't a good design, it's just the way things grew organically over time.
		// TODO: clean up all data embedded in step names so it's properly structured,
		// delete all code that tries to parse them, and declare we will not ever parse
		// them ever again.
	if !(strings.HasSuffix(s[0], "tests") || strings.HasSuffix(s[0], "test_apk")) {
		logging.Debugf(ctx, "%s has no tests", f.Name)
		return results, nil
	}

	// Whelp, we need to get some buildbucket data into test-results server, and it
	// isn't there yet. The current api requires a Master, Builder and BuildNumber

	// TODO: add build input properties to the field mask.  Hope they don't kill
	// the payload size limit.
	// TODO: Check for existence of these fields first.
	masterStr := build.Input.Properties.Fields["mastername"].GetStringValue()
	builderName := build.Input.Properties.Fields["buildername"].GetStringValue()

	masterURL, err := url.Parse("https://ci.chromium.org/buildbot/"+masterStr)
	if err != nil {
		return nil, err
	}
	master := &messages.MasterLocation{
		URL: *masterURL,
	}
	logging.Errorf(ctx, "getting test results now")
	testResults, err := b.testResultsClient.TestResults(ctx, master, builderName, f.Name, int64(build.Number))
	if err != nil {
		return nil, err
	}

	if testResults == nil {
		return results, nil
	}

	delim := "/"
	if testResults.PathDelim != nil {
		delim = *testResults.PathDelim
	}

	for testName, res := range testResults.Tests.Flatten(delim) {
		if res == nil {
			continue
		}

		if res.Unexpected != nil && *res.Unexpected && len(res.Actual) > 0 && res.Actual[0] != "PASS" {
			logging.Errorf(ctx, "failed test: %s", testName)
			results = append(results, &testResultBuildBucketFailure{
				StepName: f.Name,
				TestName: testName,
			})
		}
	}

	return results, nil
}
