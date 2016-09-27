package pubsubalerts

import (
	"fmt"
	"log"
	"net/url"

	"infra/monitoring/messages"
)

const (
	// Step result values.
	resOK           = float64(1)
	resInfraFailure = float64(4)
)

// Stored alert data.
type StoredAlert struct {
	Key             string
	Signature       string
	Status          string
	FailingBuilders map[string]bool
	OkBuilders      map[string]bool
	Builds          []*messages.Build
}

type AlertStore interface {
	ActiveAlertForSignature(sig string) *StoredAlert
	ActiveAlertsForBuilder(builderName string) []*StoredAlert
	NewAlert(step *messages.BuildStep) *StoredAlert
	StoreAlert(sig string, alert *StoredAlert)
}

// The same signature can appear in failures on multiple builders.
// Examples would include: a single failing step name, multiple failing step
// names concatenated in lexical order, single failing step concatenated
// with mutltiple failing test names concatenated in lexical order.
func alertSignature(failingStep *messages.Step) string {
	// TODO:
	// - include test names, canonicalized if it's a test.
	// - include multiple failing steps (probably have to change the signature
	//   of this func to do that.

	return fmt.Sprintf("%s", failingStep.Name)
}

// Creates a new StoredAlert for a given BuildStep.
func (s *inMemAlertStore) NewAlert(step *messages.BuildStep) *StoredAlert {
	return &StoredAlert{
		Key:             s.newID(),
		Signature:       alertSignature(step.Step),
		Status:          "active",
		FailingBuilders: map[string]bool{step.Build.BuilderName: true},
		OkBuilders:      map[string]bool{},
		Builds:          []*messages.Build{step.Build},
	}
}

// Returns alertable failing build steps for a given build.
func stepFailures(b *messages.Build) []*messages.BuildStep {
	ret := []*messages.BuildStep{}

	for _, s := range b.Steps {
		if !s.IsFinished || len(s.Results) == 0 {
			continue
		}
		// Because Results in the json data is a homogeneous array, the unmarshaler
		// doesn't have any type information to assert about it. We have to do
		// some ugly runtime type assertion ourselves.
		if r, ok := s.Results[0].(float64); ok {
			if r <= resOK {
				// This 0/1 check seems to be a convention or heuristic. A 0 or 1
				// result is apparently "ok", accoring to the original python code.
				continue
			}
		} else {
			log.Printf("Couldn't unmarshal first step result into a float64: %v", s.Results[0])
		}

		// We have a failure of some kind, so queue it up to check later.

		// Done so below reference doesn't point to the last element in this loop
		s := s
		masterUrl, err := url.Parse(b.Master)
		// TODO: handle err
		if err != nil {
			log.Printf("error parsing master url: %v", err)
		}
		ret = append(ret, &messages.BuildStep{
			Master: &messages.MasterLocation{*masterUrl},
			Build:  b,
			Step:   &s,
		})
	}

	return ret
}

type BuildHandler struct {
	Store AlertStore
}

func (b *BuildHandler) HandleBuild(build *messages.Build) error {
	if build == nil {
		return fmt.Errorf("build parameter was nil")
	}

	failures := stepFailures(build)

	if len(failures) > 0 {
		// Either create a new alert or attach this failure to an existing alert
		// that matches this signature.
		fmt.Printf("%d failures:\n", len(failures))
		// TODO: Get/filter reasons for the failure.
		for _, failure := range failures {
			sig := alertSignature(failure.Step)

			if alert := b.Store.ActiveAlertForSignature(sig); alert != nil {
				fmt.Printf("Adding %s to %s\n", failure.Build.BuilderName, sig)
				alert.FailingBuilders[failure.Build.BuilderName] = true
				alert.Builds = append(alert.Builds, failure.Build)
				alert.Status = "active"
			} else {
				fmt.Printf("Creating a new alert for %s on %s\n", failure.Build.BuilderName, sig)
				alert := b.Store.NewAlert(failure)
				b.Store.StoreAlert(sig, alert)
			}
		}
	} else {
		// The build was a success.
		// Clear out alerts that no longer apply.
		for _, alert := range b.Store.ActiveAlertsForBuilder(build.BuilderName) {
			fmt.Printf("Clearing %s from %s\n", build.BuilderName, alert.Signature)
			delete(alert.FailingBuilders, build.BuilderName)
			alert.OkBuilders[build.BuilderName] = true
			if len(alert.FailingBuilders) == 0 {
				alert.Status = "remission"
				fmt.Printf("Deactivating alert: %s\n", alert.Signature)
			}
			b.Store.StoreAlert(alert.Signature, alert)
		}
	}
	return nil
}
