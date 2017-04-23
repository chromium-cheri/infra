// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"encoding/json"
	"strings"

	swarming "github.com/luci/luci-go/common/api/swarming/swarming/v1"
	"github.com/luci/luci-go/common/flag/stringmapflag"
)

const recipePropertiesJSON = "$RECIPE_PROPERTIES_JSON"

type SwarmingTaskProperties struct {
	// Dimensions describe the type of machine that this task should run on.
	Dimensions []*swarming.SwarmingRpcsStringPair `json:"dimensions"`

	// These paramters adjust how long various phases of the task may run for.
	ExecutionTimeoutSecs int64 `json:"execution_timeout_secs"`
	GracePeriodSecs      int64 `json:"grace_period_secs"`
	IoTimeoutSecs        int64 `json:"io_timeout_secs"`

	// These describe the data (files) input that the task will have available
	// when it runs.
	CipdInput *swarming.SwarmingRpcsCipdInput    `json:"cipd_input"`
	InputsRef *swarming.SwarmingRpcsFilesRef     `json:"inputs_ref"`
	Caches    []*swarming.SwarmingRpcsCacheEntry `json:"caches"`

	// These describe the command to run.
	Env         []*swarming.SwarmingRpcsStringPair `json:"env"`
	Command     []string                           `json:"command"`
	SecretBytes string                             `json:"secret_bytes"`

	// This indicates that the task's result should be cached and that subsequent
	// issuances of the exact same inputs will not re-execute the task.
	Idempotent bool `json:"idempotent"`
}

type NewTaskRequest struct {
	Name     string `json:"name"`
	Priority int64  `json:"priority,string"`

	ParentTaskID string `json:"parent_task_id"`

	User                string `json:"user"`
	ServiceAccountToken string `json:"service_account_token"`

	Tags []string `json:"tags"`

	ExpirationSecs int64 `json:"expiration_secs,string"`

	Properties *SwarmingTaskProperties `json:"properties"`
}

// JobDefinition defines a 'try-recipe' job. It's like a normal Swarming
// NewTaskRequest, but with some recipe-specific extras.
//
// In particular, the RecipeIsolatedHash will be combined with the task's
// isolated (if any), by uploading a new isolated which 'includes' both.
//
// Additionally, RecipeProperties will replace any args in the swarming task's
// command which are the string $RECIPE_PROPERTIES_JSON.
type JobDefinition struct {
	RecipeIsolatedHash string `json:"recipe_isolated_hash"`

	RecipeProperties map[string]interface{} `json:"recipe_properties"`

	// TODO(iannucci):
	// this should really be a swarming.SwarmingRpcsNewTaskRequest, but the way
	// that buildbucket sends it is incompatible with the go endpoints generated
	// struct. Hooray...  *rollseyes*.
	SwarmingTask *NewTaskRequest `json:"swarming_task"`
}

func JobDefinitionFromNewTaskRequest(r *NewTaskRequest) (*JobDefinition, error) {
	ret := &JobDefinition{SwarmingTask: r}

	for i, arg := range r.Properties.Command {
		if arg == "-properties" {
			raw := r.Properties.Command[i+1]
			r.Properties.Command[i+1] = recipePropertiesJSON
			ret.RecipeProperties = map[string]interface{}{}
			if err := json.NewDecoder(strings.NewReader(raw)).Decode(&ret.RecipeProperties); err != nil {
				return nil, err
			}
			break
		}
	}

	return ret, nil
}

func delEntry(dims *[]*swarming.SwarmingRpcsStringPair, key string) {
	for i, d := range *dims {
		if d.Key == key {
			(*dims)[i] = (*dims)[len(*dims)-1]
			(*dims)[len(*dims)-1] = nil
			(*dims) = (*dims)[:len(*dims)-1]
			return
		}
	}
}

func setEntry(dims *[]*swarming.SwarmingRpcsStringPair, key, value string) {
	for _, d := range *dims {
		if d.Key == key {
			d.Value = value
			return
		}
	}

	*dims = append(*dims, &swarming.SwarmingRpcsStringPair{Key: key, Value: value})
}

func dupPairSlice(slc []*swarming.SwarmingRpcsStringPair) []*swarming.SwarmingRpcsStringPair {
	ret := make([]*swarming.SwarmingRpcsStringPair, len(slc))
	copy(ret, slc)
	return ret
}

func updateMap(updates stringmapflag.Value, slc *[]*swarming.SwarmingRpcsStringPair) {
	*slc = dupPairSlice(*slc)
	for key, value := range updates {
		if value == "" {
			delEntry(slc, key)
		} else {
			setEntry(slc, key, value)
		}
	}
}

func (jd *JobDefinition) Edit(dims, props, env stringmapflag.Value, recipe string) (*JobDefinition, error) {
	if len(dims) == 0 && len(props) == 0 && len(env) == 0 && recipe == "" {
		return jd, nil
	}

	ret := *jd
	ret.SwarmingTask = &(*jd.SwarmingTask)

	if recipe != "" {
		ret.RecipeIsolatedHash = recipe
	}

	if len(dims) > 0 || len(env) > 0 {
		ret.SwarmingTask.Properties = &(*jd.SwarmingTask.Properties)
		if len(dims) > 0 {
			updateMap(dims, &ret.SwarmingTask.Properties.Dimensions)
		}
		if len(env) > 0 {
			updateMap(env, &ret.SwarmingTask.Properties.Env)
		}
	}

	if len(props) > 0 {
		ret.RecipeProperties = make(map[string]interface{}, len(jd.RecipeProperties))
		for k, v := range jd.RecipeProperties {
			ret.RecipeProperties[k] = v
		}
		for k, v := range props {
			if v == "" {
				delete(ret.RecipeProperties, k)
			} else {
				var obj interface{}
				if err := json.NewDecoder(strings.NewReader(v)).Decode(&obj); err != nil {
					return nil, err
				}
				ret.RecipeProperties[k] = obj
			}
		}
	}

	return &ret, nil
}
