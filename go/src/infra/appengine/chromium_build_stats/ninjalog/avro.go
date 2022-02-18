// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjalog

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"

	goavro "github.com/linkedin/goavro/v2"
	"gopkg.in/yaml.v2"
)

//go:embed avro_schema.yaml
var yamlSchema []byte

var codecOnce sync.Once
var codec *goavro.Codec
var codecErr error

// AVROCodec returns codec used to write ninja log with AVRO format.
func AVROCodec() (*goavro.Codec, error) {
	codecOnce.Do(func() {
		schema := make(map[string]interface{})
		if err := yaml.Unmarshal(yamlSchema, &schema); err != nil {
			codecErr = fmt.Errorf("failed to unmarshal %s: %w", yamlSchema, err)
			return
		}

		jsonSchema, err := json.Marshal(schema)
		if err != nil {
			codecErr = fmt.Errorf("failed to marshal schema: %w", err)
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
