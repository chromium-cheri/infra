package step

import (
	"fmt"
	"sort"
	"strings"

	"golang.org/x/net/context"

	"infra/monitoring/messages"
)

var idPrefixes = []string{
	"Device Affinity: ", // Emitted by android recipes.
	"Bot id: ",          // Emitted by perf tests.
}

// Gets the Bot ID of a step. This is the bot this step ran on,
// if the bot was specified by the test.
// TODO(martiniss): Use more structured data.
func getBotID(step *messages.Step) (bool, string, error) {
	text := strings.Replace(strings.TrimSpace(strings.Join(step.Text, "")), "<br/>", "", -1)

	for _, prefix := range idPrefixes {
		if len(text) < len(prefix) {
			continue
		}

		if !strings.Contains(text, prefix) {
			continue
		}

		affinity := text[len(prefix)+strings.Index(text, prefix):]
		return true, strings.TrimSpace(string(affinity)), nil
	}
	return false, "", nil
}

type botFailure struct {
	Builder string
	Bots    []string
}

func (p *botFailure) Signature() string {
	return fmt.Sprintf("%s/%s", p.Builder, p.devicesStr())
}

// devicesStr is a string representation of the device affinities which have
// failed.
func (p *botFailure) devicesStr() string {
	sort.Strings(p.Bots)

	return strings.Join(p.Bots, ", ")
}

func (p *botFailure) Kind() string {
	return "bot"
}

func (p *botFailure) Severity() messages.Severity {
	return messages.InfraFailure
}

func (p *botFailure) Title(bses []*messages.BuildStep) string {
	f := bses[0]
	return fmt.Sprintf("bot affinity %s is broken on %s/%s, affecting %d tests", p.devicesStr(), f.Master.Name(), p.Builder, len(bses))
}

// botAnalyzer looks for failures where it look like the bot which ran the
// tests has infrastructure issues. It does this by looking for annotations on
// the step which was run, and by only analyzing steps which were infrastructure
// failures.
func botAnalyzer(ctx context.Context, failures []*messages.BuildStep) ([]messages.ReasonRaw, []error) {
	if len(failures) == 0 {
		return []messages.ReasonRaw{}, nil
	}

	isStepFailure := make(map[string]bool)
	for _, failure := range failures {
		ok, err := failure.Step.IsOK()
		if err != nil {
			continue
		}

		if !ok {
			isStepFailure[failure.Step.Name] = true
		}
	}

	isAffinityFailure := make(map[string]bool)
	deviceWithPassingTests := map[string]bool{}

	for _, step := range failures[0].Build.Steps {
		recognized, ID, err := getBotID(&step)
		if err != nil {
			return nil, []error{err}
		}

		if !recognized {
			continue
		}

		isAffinityFailure[step.Name] = true
		if !isStepFailure[step.Name] {
			deviceWithPassingTests[ID] = true
		}
	}

	results := make([]messages.ReasonRaw, len(failures))
	botHasFailure := map[string]bool{}

	devFailure := &botFailure{
		Builder: failures[0].Build.BuilderName,
		Bots:    []string{},
	}

	for i, f := range failures {
		if f.Step.Name == "Host Info" {
			results[i] = devFailure
			continue
		}

		recognized, ID, _ := getBotID(f.Step)

		if recognized && !deviceWithPassingTests[ID] {
			botHasFailure[ID] = true
			// devFailure.Devices might not be fully populated yet, but because of the
			// magic of pointers, this still works.
			results[i] = devFailure
		}
	}

	for bot, present := range botHasFailure {
		if present {
			devFailure.Bots = append(devFailure.Bots, bot)
		}
	}

	return results, nil
}
