// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjalog

import (
	_ "embed"
	"encoding/json"
	"fmt"

	goavro "github.com/linkedin/goavro/v2"
	"gopkg.in/yaml.v2"
)

//go:embed avro_schema.yaml
var yamlSchema string

// AVROCodec returns codec used to write ninja log with AVRO format.
func AVROCodec() (*goavro.Codec, error) {
	schema := make(map[string]interface{})
	if err := yaml.Unmarshal([]byte(yamlSchema), &schema); err != nil {
		return nil, fmt.Errorf("failed to unmarshal %s: %w", yamlSchema, err)
	}

	jsonSchema, err := json.Marshal(schema)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal schema: %w", err)
	}

	return goavro.NewCodec(string(jsonSchema))
}
