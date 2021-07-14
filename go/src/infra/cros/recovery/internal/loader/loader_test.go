package loader

import (
	"context"
	"encoding/json"
	// "fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"infra/cros/recovery/internal/proto"
)

var testCases = []struct {
	name string
	got  string
	exp  *proto.Configuration
}{
	{
		"simple",
		`{
			"plans": {
				"plan1": {},
				"plan2": {
					"allow_fail": true
				}
			}
		}`,
		&proto.Configuration{
			Plans: map[string]*proto.Plan{
				"plan1": {
					AllowFail:       false,
					CriticalActions: nil,
					Actions:         nil,
				},
				"plan2": {
					AllowFail:       true,
					CriticalActions: nil,
					Actions:         nil,
				},
			},
		},
	},
	{
		"full",
		`{
			"plans":{
				"full": {
					"critical_actions": [
					  "a1-full"
					],
					"actions": {
						"a1-full": {
							"exec_name": "a1",
							"allow_fail_after_recovery": true,
							"run_control": 2,
							"conditions": ["c1", "c2"],
							"dependencies": ["d1"],
							"recovery_actions":["r2"]
						},
						"d1": {
							"exec_name": "d1-exec",
							"dependencies": ["d2"],
							"recovery_actions":["r1"]
						},
						"d2": {
							"exec_name": "d2-exec",
							"allow_fail_after_recovery": true,
							"exec_extra_args":[]
						},
						"r2": {
							"exec_name": "r2-exec",
							"exec_timeout_seconds": 1000,
							"dependencies": ["d2"],
							"run_control":1
						}
					},
					"allow_fail": true
				}
			}
		}`,
		&proto.Configuration{
			Plans: map[string]*proto.Plan{
				"full": {
					AllowFail: true,
					CriticalActions: []string{
						"a1-full",
					},
					Actions: map[string]*proto.Action{
						"a1-full": {
							ExecName:               "a1",
							Conditions:             []string{"c1", "c2"},
							Dependencies:           []string{"d1"},
							ExecTimeoutSeconds:     0,
							ExecExtraArgs:          []string{},
							RecoveryActions:        []string{"r2"},
							AllowFailAfterRecovery: true,
							RunControl:             proto.RunControl_RUN_ONCE,
						},
						"d1": {
							ExecName:               "d1-exec",
							Conditions:             []string{},
							Dependencies:           []string{"d2"},
							ExecTimeoutSeconds:     0,
							ExecExtraArgs:          []string{},
							RecoveryActions:        []string{"r1"},
							AllowFailAfterRecovery: false,
							RunControl:             proto.RunControl_RERUN_AFTER_RECOVERY,
						},
						"d2": {
							ExecName:               "d2-exec",
							Conditions:             []string{},
							Dependencies:           []string{},
							ExecTimeoutSeconds:     0,
							ExecExtraArgs:          []string{},
							RecoveryActions:        []string{},
							AllowFailAfterRecovery: true,
							RunControl:             proto.RunControl_RERUN_AFTER_RECOVERY,
						},
						"r1": {
							ExecName:               "r1",
							Conditions:             []string{},
							Dependencies:           []string{},
							ExecTimeoutSeconds:     0,
							ExecExtraArgs:          []string{},
							RecoveryActions:        []string{},
							AllowFailAfterRecovery: false,
							RunControl:             proto.RunControl_RERUN_AFTER_RECOVERY,
						},
						"r2": {
							ExecName:               "r2-exec",
							Conditions:             []string{},
							Dependencies:           []string{"d2"},
							ExecTimeoutSeconds:     1000,
							ExecExtraArgs:          []string{},
							RecoveryActions:        []string{},
							AllowFailAfterRecovery: false,
							RunControl:             proto.RunControl_ALWAYS_RUN,
						},
						"c1": {
							ExecName:               "c1",
							Conditions:             []string{},
							Dependencies:           []string{},
							ExecTimeoutSeconds:     0,
							ExecExtraArgs:          []string{},
							RecoveryActions:        []string{},
							AllowFailAfterRecovery: false,
							RunControl:             proto.RunControl_RERUN_AFTER_RECOVERY,
						},
						"c2": {
							ExecName:               "c2",
							Conditions:             []string{},
							Dependencies:           []string{},
							ExecTimeoutSeconds:     0,
							ExecExtraArgs:          []string{},
							RecoveryActions:        []string{},
							AllowFailAfterRecovery: false,
							RunControl:             proto.RunControl_RERUN_AFTER_RECOVERY,
						},
					},
				},
			},
		},
	},
}

func TestLoadPlans2(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, c := range testCases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			cr := strings.NewReader(c.got)
			config, err := Load(ctx, cr)
			if err != nil {
				t.Errorf("unmarshal fail: %s", err)
			}
			loadedJson, _ := json.MarshalIndent(config, "", "\t")
			expectedJson, _ := json.MarshalIndent(c.exp, "", "\t")
			if diff := cmp.Diff(string(loadedJson), string(expectedJson)); diff != "" {
				t.Errorf("Receive diff: %v \ngot:\n %s", diff, loadedJson)
			}
		})
	}
}
