// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"go.chromium.org/luci/common/errors"
)

type SatlabConfig interface {
	// WriteConfig upserts a single key in namespace with value.
	WriteConfig(namespace string, key string, value interface{}) error

	// WriteAllConfigs completely replaces all configs in the namespace with
	// the information in values.
	WriteAllConfigs(namespace string, values interface{}) error

	// ReadConfig reads the single value in namespace for a given key into dest.
	ReadConfig(namespace string, key string, dest interface{}) error

	// ReadAllConfigs reads all configs in the specified namespace into dest.
	ReadAllConfigs(namespace string, dest interface{}) error
}

// FilesystemConfig uses a filesystem to store configs. `configRoot`
// establishes the root of the FS.
//
// Namespace then is the path from the root to the file where configs are
// stored, while a key is a top level JSON key in a file.
type FilesystemConfig struct {
	ConfigRoot string
}

// WriteAllConfigs completely replaces the context of `namespace` with configs
// specified by `cfgs`.
//
// Cfgs is automatically marshalled to proto, so while you can always use a map
// with string keys, structs are also valid targets. Note that SatlabConfigs
// primarily focus on flat configs in terms of functionality.
func (c *FilesystemConfig) WriteAllConfigs(namespace string, cfgs interface{}) error {
	path := fmt.Sprintf("%s/%s.json", c.ConfigRoot, namespace)

	err := os.MkdirAll(filepath.Dir(path), os.ModePerm)
	if err != nil {
		return errors.Annotate(err, "mkdir config path").Err()
	}

	// os.Create always creates OR truncates a file (giving us a blank slate).
	// This is convenient if we always want to conveniently override existing
	// configs.
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	jsonCfgs, err := json.Marshal(cfgs)
	if err != nil {
		return errors.Annotate(err, "marshal configs").Err()
	}
	_, err = f.Write(jsonCfgs)
	if err != nil {
		return err
	}

	return nil
}

// ReadAllConfigs reads all configs in a namespace and unmarshalls into dest.
//
// Setting `dest` as an `interface{}` will always be safe (https://go.dev/blog/json)
// but ideally you should have an idea of the shape of the configs and use a
// more specific type. Using a struct or `map[string]string` is another
// convenient solution.
func (c *FilesystemConfig) ReadAllConfigs(namespace string, dest interface{}) error {
	path := fmt.Sprintf("%s/%s.json", c.ConfigRoot, namespace)

	cfgFile, err := os.Open(path)
	if err != nil {
		return errors.Annotate(err, "err fetching cfgs").Err()
	}
	defer cfgFile.Close()

	cfgBytes, err := io.ReadAll(cfgFile)
	if err != nil {
		return err
	}

	err = json.Unmarshal(cfgBytes, dest)

	if err != nil {
		return errors.Annotate(err, "err unmarshalling configs to destination; check type of destination").Err()
	}

	return nil
}
