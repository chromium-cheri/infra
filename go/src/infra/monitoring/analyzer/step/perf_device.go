package step

import (
	"fmt"
	"strconv"
	"strings"

	"infra/monitoring/client"
	"infra/monitoring/messages"
)

const DeviceAffinityText = "Device Affinity: "

func getDeviceAffinity(step *messages.Step) (bool, int, error) {
	text := strings.TrimRight(strings.Join(step.Text, ""), "<br/>")
	text = strings.TrimSpace(text)
	if len(text) < len(DeviceAffinityText)+1 {
		return false, 0, nil
	}

	affinity := text[len(text)-len(DeviceAffinityText)-1:]
	if strings.HasPrefix(affinity, DeviceAffinityText) {
		num, err := strconv.Atoi(string(affinity[len(affinity)-1]))
		if err != nil {
			return false, 0, err
		}
		return true, num, nil
	}
	return false, 0, nil
}

type perfDeviceFailure struct {
	Builder string
	Devices []int
}

func (p *perfDeviceFailure) Signature() string {
	return fmt.Sprintf("%s/%s", p.Builder, p.devicesStr())
}

// devicesStr is a string representation of the device affinities which have
// failed.
func (p *perfDeviceFailure) devicesStr() string {
	devicesStr := make([]string, len(p.Devices))
	for i, device := range p.Devices {
		devicesStr[i] = strconv.Itoa(device)
	}

	return strings.Join(devicesStr, ", ")
}

func (p *perfDeviceFailure) Kind() string {
	return "perf-device"
}

func (p *perfDeviceFailure) Title(bses []*messages.BuildStep) string {
	if len(bses) == 1 {
		f := bses[0]
		return fmt.Sprintf("device affinity %s is broken on %s/%s", p.devicesStr(), f.Master.Name(), p.Builder)
	}

	return fmt.Sprintf("device affinity %s is broken, affecting %d tests", p.devicesStr(), len(bses))
}

// perfFailureAnalyzer looks for perf device failures.
func perfDeviceAnalyzer(reader client.Reader, failures []*messages.BuildStep) ([]messages.ReasonRaw, []error) {
	isStepFailure := make(map[string]bool)
	for _, failure := range failures {
		isStepFailure[failure.Step.Name] = true
	}

	isAffinityFailure := make(map[string]bool)
	seenAffinitySteps := make(map[int]int)
	seenAffinityFailures := make(map[int]int)

	for _, step := range failures[0].Build.Steps {
		recognized, num, err := getDeviceAffinity(&step)
		if err != nil {
			return nil, []error{err}
		}

		if !recognized {
			continue
		}

		isAffinityFailure[step.Name] = true
		seenAffinitySteps[num] += 1
		if isStepFailure[step.Name] {
			seenAffinityFailures[num] += 1
		}
	}

	results := make([]messages.ReasonRaw, len(failures))
	failure := &perfDeviceFailure{
		Builder: failures[0].Build.BuilderName,
		Devices: make([]int, 0),
	}

	for _, f := range failures {
		recognized, num, _ := getDeviceAffinity(f.Step)

		if recognized && seenAffinityFailures[num] == seenAffinitySteps[num] {
			if !contains(failure.Devices, num) {
				failure.Devices = append(failure.Devices, num)
			}
		}
	}

	if len(failure.Devices) > 0 {
		for i, f := range failures {
			if isAffinityFailure[f.Step.Name] {
				results[i] = failure
			}
		}
	}

	return results, nil
}

func contains(haystack []int, needle int) bool {
	for _, itm := range haystack {
		if itm == needle {
			return true
		}
	}

	return false
}
