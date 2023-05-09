package common

import (
	"encoding/json"
	// "fmt"
	"os"
	"sort"

	swarm_v1 "go.chromium.org/luci/common/api/swarming/swarming/v1"
)

const (
	MaxLimit = 1000
)

// Arrays can't be constants.
var Dims = []string{
	"pool:ChromeOSSkylab",
}


// LabSteakDUT is a struct which filters out the essential fields from
// swarm_v1.SwarmingRpcsBotInfo. Fields before Dimensions are pulled from the
// dimensions key/value array and stored for ease of access.
type LabSteakDUT struct {
	DutName     string                                 `json:"dut_name,omitempty"`
	DutId       string                                 `json:"dut_id,omitempty"`
	Board       string                                 `json:"board,omitempty"`
	Model       string                                 `json:"model,omitempty"`
	State       string                                 `json:"state,omitempty"`
	Dimensions  []*swarm_v1.SwarmingRpcsStringListPair `json:"dimensions,omitempty"`
	FirstSeenTs string                                 `json:"first_seen_ts,omitempty"`
	LastSeenTs  string                                 `json:"last_seen_ts,omitempty"`
}

func IngestStoredLabsteak(path string) (map[string]LabSteakDUT, error){
	ingestedDUTS := make(map[string]LabSteakDUT)

	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	dutList := []LabSteakDUT{}
	err = json.Unmarshal(file, &dutList)
	if err != nil {
		return nil, err
	}

	for _, dut := range dutList {
		ingestedDUTS[dut.DutName] = dut
	}

	return ingestedDUTS, nil
}

// writeToFile writes theLabSteak into a JSON file.
func WriteToFile(dutList map[string]LabSteakDUT, path string) error {
	// golang doesn't provide a values() so form a list of the values.
	duts := []LabSteakDUT{}

	// For deterministic results, sort the keys before building the array.
	keys := []string{}
	for key, _ := range dutList {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	

	for _, key := range keys {
		duts = append(duts, dutList[key])
	}

	// Marshal the DUTs!
	jsonString, err := json.Marshal(duts)
	if err != nil {
		return err
	}

	// Write the array to a a file.
	err = os.WriteFile(path, jsonString, os.ModePerm)
	if err != nil {
		return err
	}

	return nil
}
