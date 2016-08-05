package step

import (
	"fmt"
	"net/url"

	"infra/monitoring/client"
	"infra/monitoring/messages"
)

type Failure struct {
	Master *messages.MasterLocation
	Build  messages.Build
	Step   messages.Step
}

// URL returns a url to builder step failure page.
func (f Failure) URL() *url.URL {
	return client.StepURL(f.Master, f.Build.BuilderName, f.Step.Name, f.Build.Number)
}

// This array MUST be kept in sorted order of "importance". The last analyzer which
// returns a reason for the step failure will be used for the final reason.
// If this is breaking, feel free to re-write; this should be sufficient for now.
var analyzers = []Analyzer{
	&basicAnalyzer{},
	&compileFailureAnalyzer{},
	&testFailureAnalyzer{},
}

// Analyzer reasons about a StepFailure and produces a set of reasons for the
// failure.  It also indicates whether or not it recognizes the StepFailure.
type Analyzer interface {
	analyzeAll(reader client.Reader, f []Failure) ([]messages.ReasonRaw, error)
	analyze(reader client.Reader, f Failure) (messages.ReasonRaw, error)
	ModifyAlert(alert *messages.Alert, f Failure)
}

type ReasonFinder func(Reader client.Reader, failures []Failure) ([]messages.ReasonRaw, []Analyzer, error)

func ReasonsForFailures(Reader client.Reader, failures []Failure) ([]messages.ReasonRaw, []Analyzer, error) {
	reasons := make([]messages.ReasonRaw, len(failures))
	analyzers := make([]Analyzer, len(failures))

	for _, fa := range analyzers {
		results, err := fa.analyzeAll(Reader, failures)
		if err != nil {
			return nil, nil, err
		}

		for i, result := range results {
			if result != nil {
				reasons[i] = result
				analyzers[i] = fa
			}
		}
	}

	for i, failure := range failures {
		if reasons[i] != nil {
			continue
		}

		for _, fa := range analyzers {
			res, err := fa.analyze(Reader, failure)
			if err != nil {
				return nil, nil, err
			}
			if res != nil {
				reasons[i] = res
				analyzers[i] = fa
			}
		}
	}

	return reasons, analyzers, nil
}

type basicFailure struct {
	Name string   `json:"name"`
	URL  *url.URL `json:"url"`
}

func (b *basicFailure) Signature() string {
	return b.Name

}

func (b *basicFailure) Kind() string {
	return "basic"
}

type basicAnalyzer struct{}

func (b *basicAnalyzer) analyze(reader client.Reader, f Failure) (messages.ReasonRaw, error) {
	return &basicFailure{
		Name: f.Step.Name,
		URL:  f.URL(),
	}, nil
}

func (b *basicAnalyzer) analyzeAll(reader client.Reader, failures []Failure) ([]messages.ReasonRaw, error) {
	return nil, nil
}

func (b *basicAnalyzer) ModifyAlert(alert *messages.Alert, f Failure) {
	alert.Title = fmt.Sprintf("%s failing on %s/%s", f.Step.Name, f.Master.Name(), f.Build.BuilderName)
	alert.Type = messages.AlertBuildFailure
}
