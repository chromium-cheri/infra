// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjalog

import (
	crand "crypto/rand"
	_ "embed"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
	"sync"
	"time"

	goavro "github.com/linkedin/goavro/v2"
	"sigs.k8s.io/yaml"
)

//go:embed avro_schema.yaml
var yamlSchema []byte

var codecOnce sync.Once
var codec *goavro.Codec
var codecErr error

// AVROCodec returns codec used to write ninja log with AVRO format.
func AVROCodec() (*goavro.Codec, error) {
	codecOnce.Do(func() {
		jsonSchema, err := yaml.YAMLToJSON(yamlSchema)
		if err != nil {
			codecErr = fmt.Errorf("failed to convert %s: %w", yamlSchema, err)
			return
		}

		codec, err = goavro.NewCodec(string(jsonSchema))
		if err != nil {
			codecErr = fmt.Errorf("failed to create codec: %w", err)
			return
		}
	})

	return codec, codecErr
}

// This is overridden in test.
var timeNow = time.Now

// ToAVRO returns ninja log passed to AVRO codec.
func ToAVRO(info *NinjaLog) map[string]interface{} {
	weightedTime := WeightedTime(info.Steps)
	steps := Dedup(info.Steps)

	anl := map[string]interface{}{
		"targets":    info.Metadata.getTargets(),
		"build_id":   info.Metadata.BuildID,
		"os":         "UNKNOWN",
		"step_name":  info.Metadata.StepName,
		"jobs":       info.Metadata.Jobs,
		"cpu_core":   int(info.Metadata.CPUCore),
		"created_at": timeNow(),
	}

	if info.Metadata.BuildID == 0 {
		// Set random number if buildID is not set.
		// This is mainly for ninjalog from chromium developer.
		seed, _ := crand.Int(crand.Reader, big.NewInt(math.MaxInt64))
		anl["build_id"] = seed.Int64()
	}

	// Parse platform as it is returned from python's platform.system().
	switch platform := info.Metadata.Platform; {
	case platform == "Windows" || strings.Contains(platform, "CYGWIN"):
		anl["os"] = "WIN"
	case platform == "Linux":
		anl["os"] = "LINUX"
	case platform == "Darwin":
		anl["os"] = "MAC"
	}

	buildConfigs := make([]map[string]interface{}, 0, len(info.Metadata.BuildConfigs))
	for k, v := range info.Metadata.BuildConfigs {
		buildConfigs = append(buildConfigs, map[string]interface{}{
			"key":   k,
			"value": v,
		})
	}

	// Configuring order is matter for same key.
	sort.SliceStable(buildConfigs, func(i, j int) bool {
		return buildConfigs[i]["key"].(string) < buildConfigs[j]["key"].(string)
	})

	anl["build_configs"] = buildConfigs

	logEntries := make([]map[string]interface{}, 0, len(steps))

	for _, s := range steps {
		outputs := append(s.Outs, s.Out)
		sort.Strings(outputs)
		logEntries = append(logEntries, map[string]interface{}{
			"outputs":               outputs,
			"start_duration_sec":    s.Start.Seconds(),
			"end_duration_sec":      s.End.Seconds(),
			"weighted_duration_sec": weightedTime[s.Out].Seconds(),
		})
	}

	anl["log_entries"] = logEntries

	return anl
}
