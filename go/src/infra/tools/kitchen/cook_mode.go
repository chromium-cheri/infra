// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"unicode/utf8"

	"github.com/luci/luci-go/common/flag/flagenum"
	"github.com/luci/luci-go/common/system/environ"
	"github.com/luci/luci-go/swarming/tasktemplate"
)

type cookModeFlag struct {
	cookMode
}

var (
	cookSwarming = cookModeFlag{swarmingCookMode{}}
	cookBuildBot = cookModeFlag{buildBotCookMode{}}

	cookModeFlagEnum = flagenum.Enum{
		"swarming": cookSwarming,
		"buildbot": cookBuildBot,
	}
)

// String implements flag.Value.
func (m *cookModeFlag) String() string {
	return cookModeFlagEnum.FlagString(*m)
}

// Set implements flag.Value.
func (m *cookModeFlag) Set(v string) error {
	return cookModeFlagEnum.FlagSet(m, v)
}

const (
	// PropertyBotID must be added by cookMode.addProperties.
	PropertyBotID = "bot_id"

	// logDogViewerURLTag is a special LogDog tag that is recognized by the LogDog
	// viewer as a link to the log stream's build page.
	logDogViewerURLTag = "logdog.viewer_url"
)

// cookMode integrates environment-specific behaviors into Kitchen's "cook"
// command.
type cookMode interface {
	fillTemplateParams(env environ.Env, params *tasktemplate.Params) error
	needsIOKeepAlive() bool
	alwaysForwardAnnotations() bool

	// addProperties adds builtin properties. Must add PropertyBotID.
	addProperties(props map[string]interface{}, env environ.Env) error

	shouldEmitLogDogLinks() bool
	addLogDogGlobalTags(tags map[string]string, props map[string]interface{}, env environ.Env) error
	onlyLogDog() bool
}

type swarmingCookMode struct{}

func (m swarmingCookMode) readSwarmingEnv(env environ.Env) (botID, runID string, err error) {
	var ok bool
	botID, ok = env.Get("SWARMING_BOT_ID")
	if !ok {
		err = inputError("no Swarming bot ID in $SWARMING_BOT_ID")
		return
	}

	if runID, ok = env.Get("SWARMING_TASK_ID"); !ok {
		err = inputError("no Swarming run ID in $SWARMING_TASK_ID")
		return
	}
	return
}

func (m swarmingCookMode) fillTemplateParams(env environ.Env, params *tasktemplate.Params) error {
	_, runID, err := m.readSwarmingEnv(env)
	if err != nil {
		return err
	}
	params.SwarmingRunID = runID
	return nil
}

func (m swarmingCookMode) needsIOKeepAlive() bool         { return false }
func (m swarmingCookMode) alwaysForwardAnnotations() bool { return false }

func (m swarmingCookMode) addProperties(props map[string]interface{}, env environ.Env) error {
	botID, runID, err := m.readSwarmingEnv(env)
	if err != nil {
		return err
	}
	props[PropertyBotID] = botID
	props["swarming_run_id"] = runID
	return nil
}
func (m swarmingCookMode) shouldEmitLogDogLinks() bool { return false }
func (m swarmingCookMode) onlyLogDog() bool            { return true }
func (m swarmingCookMode) addLogDogGlobalTags(tags map[string]string, props map[string]interface{},
	env environ.Env) error {

	// SWARMING_SERVER is the full URL: https://example.com
	// We want just the hostname.
	var host, runID string
	if v, ok := env.Get("SWARMING_SERVER"); ok {
		if u, err := url.Parse(v); err == nil && u.Host != "" {
			host = u.Host
			tags["swarming.host"] = host
		}
	}
	if v, ok := env.Get("SWARMING_TASK_ID"); ok {
		runID = v
		tags["swarming.run_id"] = v
	}
	if v, ok := env.Get("SWARMING_BOT_ID"); ok {
		tags[PropertyBotID] = v
	}

	miloHost := ""
	switch host {
	case "chromium-swarm.appspot.com":
		miloHost = "luci-milo.appspot.com"

	case "chromium-swarm-dev.appspot.com":
		miloHost = "luci-milo-dev.appspot.com"
	}
	if miloHost != "" && runID != "" {
		tags[logDogViewerURLTag] = fmt.Sprintf("https://%s/swarming/task/%s", miloHost, swarmingTaskIDFromRunID(runID))
	}

	return nil
}

type buildBotCookMode struct{}

func (m buildBotCookMode) fillTemplateParams(env environ.Env, params *tasktemplate.Params) error {
	return nil
}

func (m buildBotCookMode) needsIOKeepAlive() bool         { return true }
func (m buildBotCookMode) alwaysForwardAnnotations() bool { return true }

func (m buildBotCookMode) addProperties(props map[string]interface{}, env environ.Env) error {
	botID, ok := env.Get("BUILDBOT_SLAVENAME")
	if !ok {
		return inputError("no slave name in $BUILDBOT_SLAVENAME")
	}
	props[PropertyBotID] = botID
	return nil
}

func (m buildBotCookMode) onlyLogDog() bool            { return false }
func (m buildBotCookMode) shouldEmitLogDogLinks() bool { return true }
func (m buildBotCookMode) addLogDogGlobalTags(tags map[string]string, props map[string]interface{},
	env environ.Env) error {

	var (
		masterName, builderName string
		buildNumber             int64
	)

	if v, ok := props["mastername"].(string); ok && v != "" {
		masterName = v
		tags["buildbot.master"] = masterName
	}
	if v, ok := props["buildername"].(string); ok && v != "" {
		builderName = v
		tags["buildbot.builder"] = builderName
	}
	if v, ok := props["buildnumber"].(json.Number); ok && v != "" {
		buildNumber, _ = v.Int64()
		tags["buildbot.buildnumber"] = v.String()
	}

	if v, ok := props["slavename"].(string); ok && v != "" {
		tags[PropertyBotID] = v
	}

	if masterName != "" && builderName != "" {
		tags[logDogViewerURLTag] = fmt.Sprintf("https://luci-milo.appspot.com/buildbot/%s/%s/%d",
			masterName, builderName, buildNumber)
	}

	return nil
}

// swarmingTaskIDFromRunID returns the Swarming Task ID given a Swarming Run ID.
//
// The Task ID is the ID for the overall task. Each individual run gets a run
// ID, which is a permutation of the Task ID. The last character of the Task ID
// is a "0", which is then OR'd with a run number to form the Run ID. We revert
// this to a Task ID by replacing the last character with a 0 again.
func swarmingTaskIDFromRunID(v string) string {
	r, size := utf8.DecodeLastRuneInString(v)
	if r == utf8.RuneError {
		return v
	}
	return v[:len(v)-size] + "0"
}
