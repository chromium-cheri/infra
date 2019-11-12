// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package stableversion provides functions to store stableversion info in datastore
package stableversion

import (
	"context"
	"fmt"
	"strings"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
)

const (
	crosStableVersionKind     = "crosStableVersion"
	faftStableversionKind     = "faftStableVersion"
	firmwareStableVersionKind = "firmwareStableVersion"
)

type crosStableVersionEntity struct {
	_kind string `gae:"$kind,crosStableVersion"`
	ID    string `gae:"$id"`
	Cros  string
}

type faftStableVersionEntity struct {
	_kind string `gae:"$kind,faftStableVersion"`
	ID    string `gae:"$id"`
	Faft  string
}

type firmwareStableVersionEntity struct {
	_kind    string `gae:"$kind,firmwareStableVersion"`
	ID       string `gae:"$id"`
	Firmware string
}

const separator = ";"

// MakeStableVersionEntity -- create a stableversion entity to save in datastore from a
// map of properties
func MakeStableVersionEntity(properties map[string]string) (interface{}, error) {
	kind := properties["kind"]
	switch kind {
	case "cros":
		buildTarget := properties["buildTarget"]
		model := properties["model"]
		version := properties["version"]
		if model != "" {
			return nil, fmt.Errorf("MakeStableVersionEntity: model must be \"\"")
		}
		if buildTarget == "" {
			return nil, fmt.Errorf("MakeStableVersionEntity: buildTarget cannot be \"\"")
		}
		if version == "" {
			return nil, fmt.Errorf("MakeStableVersionEntity: version cannot be \"\"")
		}
		return &crosStableVersionEntity{ID: buildTarget, Cros: version}, nil
	case "firmware":
		buildTarget := properties["buildTarget"]
		model := properties["model"]
		version := properties["version"]
		if model == "" {
			return nil, fmt.Errorf("MakeStableVersionEntity: model cannot be \"\"")
		}
		if buildTarget == "" {
			return nil, fmt.Errorf("MakeStableVersionEntity: buildTarget cannot be \"\"")
		}
		if version == "" {
			return nil, fmt.Errorf("MakeStableVersionEntity: version cannot be \"\"")
		}
		key, err := JoinBuildTargetModel(buildTarget, model)
		if err != nil {
			return nil, errors.Annotate(err, "key for firmware sv").Err()
		}
		return &firmwareStableVersionEntity{ID: key, Firmware: version}, nil
	case "faft":
		buildTarget := properties["buildTarget"]
		model := properties["model"]
		version := properties["version"]
		if model == "" {
			return nil, fmt.Errorf("MakeStableVersionEntity: model cannot be \"\"")
		}
		if buildTarget == "" {
			return nil, fmt.Errorf("MakeStableVersionEntity: buildTarget cannot be \"\"")
		}
		if version == "" {
			return nil, fmt.Errorf("MakeStableVersionEntity: version cannot be \"\"")
		}
		key, err := JoinBuildTargetModel(buildTarget, model)
		if err != nil {
			return nil, errors.Annotate(err, "key for faft sv").Err()
		}
		return &faftStableVersionEntity{ID: key, Faft: version}, nil
	}
	return nil, fmt.Errorf("MakeStableVersionEntity: unrecognized kind (%s)", kind)
}

// JoinBuildTargetModel -- join a buildTarget string and a model string to produce a combined key
func JoinBuildTargetModel(buildTarget string, model string) (string, error) {
	if err := ValidateJoinBuildTargetModel(buildTarget, model); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%s%s", buildTarget, separator, model), nil
}

// ValidateJoinBuildTargetModel -- checks that a buildTarget and model are valid
func ValidateJoinBuildTargetModel(buildTarget string, model string) error {
	if buildTarget == "" {
		return fmt.Errorf("ValidateJoinBuildTargetModel: buildTarget cannot be \"\"")
	}
	if model == "" {
		return fmt.Errorf("ValidateJoinBuildTargetModel: model cannot be \"\"")
	}
	if strings.Contains(buildTarget, separator) {
		return fmt.Errorf("ValidateJoinBuildTargetModel: buildTarget cannot contain separator")
	}
	if strings.Contains(model, separator) {
		return fmt.Errorf("ValidateJoinBuildTargetModel: model cannot contain separator")
	}
	return nil
}

// SplitJoinedKey takes a key and splits it into a buildTarget and a model
func SplitJoinedKey(key string) (string, string, error) {
	if key == "" {
		return "", "", fmt.Errorf("SplitJoinedKey: key cannot be empty")
	}
	out := strings.Split(key, separator)
	switch len(out) {
	case 0:
		return "", "", fmt.Errorf("SplitJoinedKey: cannot contain zero sections after split")
	case 1:
		return "", "", fmt.Errorf("SplitJoinedKey: key must contain separator")
	case 2:
		if out[0] == "" {
			return "", "", fmt.Errorf("SplitJoinedKey: buildTarget cannot be \"\"")
		}
		if out[1] == "" {
			return "", "", fmt.Errorf("SplitJoinedKey: model cannot be \"\"")
		}
		return out[0], out[1], nil
	}
	return "", "", fmt.Errorf("SplitJoinedKey: key must contain exactly one instance of separator, not (%d)", len(out))
}

// GetCrosStableVersion gets a stable version for ChromeOS from datastore
func GetCrosStableVersion(ctx context.Context, buildTarget string) (string, error) {
	if buildTarget == "" {
		return "", fmt.Errorf("GetCrosStableVersion: buildTarget cannot be empty")
	}
	entity := &crosStableVersionEntity{ID: buildTarget}
	if err := datastore.Get(ctx, entity); err != nil {
		return "", errors.Annotate(err, "GetCrosStableVersion").Err()
	}
	return entity.Cros, nil
}

// PutCrosStableVersion is a convenience wrapper around PutManyCrosStableVersion
func PutCrosStableVersion(ctx context.Context, buildTarget string, cros string) error {
	return PutManyCrosStableVersion(ctx, map[string]string{buildTarget: cros})
}

// PutManyCrosStableVersion writes many stable versions for ChromeOS to datastore
func PutManyCrosStableVersion(ctx context.Context, crosOfBuildTarget map[string]string) error {
	if err := ValidatePutManyCrosStableVersion(crosOfBuildTarget); err != nil {
		return err
	}
	var entities []interface{}
	for buildTarget, cros := range crosOfBuildTarget {
		entities = append(entities, &crosStableVersionEntity{ID: buildTarget, Cros: cros})
	}
	if err := datastore.Put(ctx, entities...); err != nil {
		return errors.Annotate(err, "PutManyCrosStableVersion").Err()
	}
	return nil
}

// ValidatePutManyCrosStableVersion validates a map from buildTarget to cros stable version
// NOTE: if multiple keys map to "", the specific error message is non-deterministic
func ValidatePutManyCrosStableVersion(crosOfBuildTarget map[string]string) error {
	if len(crosOfBuildTarget) == 0 {
		return fmt.Errorf("ValidateCrosStableVersion: crosOfBuildTarget cannot be empty")
	}
	if _, ok := crosOfBuildTarget[""]; ok {
		return fmt.Errorf("ValidateCrosStableVersion: crosOfBuildTarget cannot contain \"\" as key")
	}
	for k, v := range crosOfBuildTarget {
		if v == "" {
			return fmt.Errorf("ValidateCrosStableVersion: crosOfBuildTarget cannot contain \"\" as value for key (%s)", k)
		}
	}
	return nil
}

// GetFirmwareStableVersion takes a buildtarget and a model and produces a firmware stable version from datastore
func GetFirmwareStableVersion(ctx context.Context, buildTarget string, model string) (string, error) {
	key, err := JoinBuildTargetModel(buildTarget, model)
	if err != nil {
		return "", errors.Annotate(err, "GetFirmwareStableVersion").Err()
	}
	entity := &firmwareStableVersionEntity{ID: key}
	if err := datastore.Get(ctx, entity); err != nil {
		return "", errors.Annotate(err, "GetFirmwareStableVersion").Err()
	}
	return entity.Firmware, nil
}

// PutFirmwareStableVersion is a convenience wrapper around PutManyFirmwareStableVersion
func PutFirmwareStableVersion(ctx context.Context, buildTarget string, model string, firmware string) error {
	key, err := JoinBuildTargetModel(buildTarget, model)
	if err != nil {
		return err
	}
	return PutManyFirmwareStableVersion(ctx, map[string]string{key: firmware})
}

// PutManyFirmwareStableVersion takes a map from build_target+model keys to firmware versions and persists it to datastore
func PutManyFirmwareStableVersion(ctx context.Context, firmwareOfJoinedKey map[string]string) error {
	if err := ValidatePutManyFirmwareStableVersion(firmwareOfJoinedKey); err != nil {
		return err
	}
	var entities []interface{}
	for key, firmware := range firmwareOfJoinedKey {
		entities = append(entities, &firmwareStableVersionEntity{ID: key, Firmware: firmware})
	}
	if err := datastore.Put(ctx, entities...); err != nil {
		return errors.Annotate(err, "PutManyFirmwareStableVersion").Err()
	}
	return nil
}

// ValidatePutManyFirmwareStableVersion -- checks that a map from buildTarget+model keys to stable_versions is well-formed
func ValidatePutManyFirmwareStableVersion(firmwareOfJoinedKey map[string]string) error {
	if len(firmwareOfJoinedKey) == 0 {
		return fmt.Errorf("PutManyFirmwareStableVersion: firmwareOfJoinedKey cannot be empty")
	}
	if _, ok := firmwareOfJoinedKey[""]; ok {
		return fmt.Errorf("PutManyFirmwareStableVersion: firmwareOfJoinedKey cannot contain \"\" as key")
	}
	for k, v := range firmwareOfJoinedKey {
		if _, _, err := SplitJoinedKey(k); err != nil {
			return errors.Annotate(err, "PutManyFirmwareStableVersion").Err()
		}
		if v == "" {
			return fmt.Errorf("PutManyFirwmareStableVersion: crosOfBuildTarget cannot contain \"\" as value for key (%s)", k)
		}
	}
	return nil
}

// GetFaftStableVersion takes a model and a buildtarget and produces a faft stable version from datastore
func GetFaftStableVersion(ctx context.Context, buildTarget string, model string) (string, error) {
	key, err := JoinBuildTargetModel(buildTarget, model)
	if err != nil {
		return "", errors.Annotate(err, "GetFaftStableVersion").Err()
	}
	entity := &faftStableVersionEntity{ID: key}
	if err := datastore.Get(ctx, entity); err != nil {
		return "", errors.Annotate(err, "GetFaftStableVersion").Err()
	}
	return entity.Faft, nil
}

// PutFaftStableVersion is a convenience wrapper around PutManyFaftStableVersion
func PutFaftStableVersion(ctx context.Context, buildTarget string, model string, faft string) error {
	key, err := JoinBuildTargetModel(buildTarget, model)
	if err != nil {
		return err
	}
	return PutManyFaftStableVersion(ctx, map[string]string{key: faft})
}

// PutManyFaftStableVersion takes a model, buildtarget, and faft stableversion and persists it to datastore
func PutManyFaftStableVersion(ctx context.Context, faftOfJoinedKey map[string]string) error {
	if err := ValidatePutManyFirmwareStableVersion(faftOfJoinedKey); err != nil {
		return err
	}
	var entities []interface{}
	for key, faft := range faftOfJoinedKey {
		entities = append(entities, &faftStableVersionEntity{ID: key, Faft: faft})
	}
	if err := datastore.Put(ctx, entities...); err != nil {
		return errors.Annotate(err, "PutManyFirmwareStableVersion").Err()
	}
	return nil
}

// ValidatePutManyFaftStableVersion validates a map from buildTarget to cros stable version
// NOTE: if multiple keys map to "", the specific error message is non-deterministic
func ValidatePutManyFaftStableVersion(faftOfJoinedKey map[string]string) error {
	if len(faftOfJoinedKey) == 0 {
		return fmt.Errorf("PutManyFaftStableVersion: faftOfJoinedKey cannot be empty")
	}
	if _, ok := faftOfJoinedKey[""]; ok {
		return fmt.Errorf("PutManyFaftStableVersion: faftOfJoinedKey cannot contain \"\" as key")
	}
	for k, v := range faftOfJoinedKey {
		if _, _, err := SplitJoinedKey(k); err != nil {
			return errors.Annotate(err, "PutManyFaftStableVersion").Err()
		}
		if v == "" {
			return fmt.Errorf("PutManyFaftStableVersion: faftOfJoinedKey cannot contain \"\" as value for key (%s)", k)
		}
	}
	return nil
}

// PutStableVersion write one of any stable version
func PutStableVersion(ctx context.Context, kind string, buildTarget string, model string, version string) error {
	if kind == "" {
		return fmt.Errorf("PutStableVersion: kind cannot be \"\"")
	}
	if buildTarget == "" {
		return fmt.Errorf("PutStableVersion: buildTarget cannot be \"\"")
	}
	switch kind {
	case "cros":
		if model == "" {
			return PutCrosStableVersion(ctx, buildTarget, version)
		}
		return fmt.Errorf("PutStableVersion: model must be \"\" for cros version")
	case "faft":
		return PutFaftStableVersion(ctx, buildTarget, model, version)
	case "firmware":
		return PutFirmwareStableVersion(ctx, buildTarget, model, version)
	}
	return fmt.Errorf("PutStableVersion: unrecognized kind %s", kind)
}

// PutManyStableVersion writes many stable versions in a map keyed by the kind of stableversion
// entity to datastore
func PutManyStableVersion(ctx context.Context, entities map[string][]interface{}) error {
	if err := ValidatePutManyStableVersion(entities); err != nil {
		return err
	}
	merr := errors.NewMultiError()
	if err := datastore.Put(ctx, entities["cros"]...); err != nil {
		merr = append(merr, errors.Annotate(err, "PutManyStableVersion (1/3)").Err())
	}
	if err := datastore.Put(ctx, entities["faft"]...); err != nil {
		merr = append(merr, errors.Annotate(err, "PutManyStableVersion (2/3)").Err())
	}
	if err := datastore.Put(ctx, entities["firwmare"]...); err != nil {
		merr = append(merr, errors.Annotate(err, "PutManyStableVersion (3/3)").Err())
	}
	if len(merr) != 0 {
		return merr
	}
	return nil
}

// ValidatePutManyStableVersion -- check that a map mapping strings to lists of entities
// has the right keys and the right types of entities
func ValidatePutManyStableVersion(entities map[string][]interface{}) error {
	var ok bool
	if len(entities) == 0 {
		return fmt.Errorf("ValidatePutManyStableVersions: entities cannot be empty")
	}
	_, ok = entities["cros"]
	if !ok {
		return fmt.Errorf("ValidatePutManyStableVersions: \"cros\" key must be provided")
	}
	for _, item := range entities["cros"] {
		if _, ok := item.(*crosStableVersionEntity); !ok {
			return fmt.Errorf("ValidatePutManyStableVersions: \"cros\" key must be of type *crosStableVersionEntity")
		}
	}
	_, ok = entities["faft"]
	if !ok {
		return fmt.Errorf("ValidatePutManyStableVersions: \"faft\" key must be provided")
	}
	for _, item := range entities["faft"] {
		if _, ok := item.(*faftStableVersionEntity); !ok {
			return fmt.Errorf("ValidatePutManyStableVersions: \"faft\" key must be of type *faftStableVersionEntity")
		}
	}
	_, ok = entities["firmware"]
	if !ok {
		return fmt.Errorf("ValidatePutManyStableVersions: \"firmware\" key must be provided")
	}
	for _, item := range entities["firmware"] {
		if _, ok := item.(*firmwareStableVersionEntity); !ok {
			return fmt.Errorf("ValidatePutManyStableVersions: \"firmware\" key must be of type *firmwareStableVersionEntity")
		}
	}
	return nil
}
