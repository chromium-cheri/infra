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
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
)

const (
	stableVersionKind = "stableVersion"
)

type stableVersionsEntity struct {
	_kind    string `gae:"$kind,stableVersion"`
	ID       string `gae:"$id"`
	Cros     string
	Firmware string
	Faft     string
}

// StableVersionsRecord is a record of strings that might be absent
// describing the stable versions associated with a model and build target
type StableVersionsRecord struct {
	Cros     *string
	Firmware *string
	Faft     *string
}

// MakeModelBuildTargetKey creates a partially validated ModelBuildTargetKey
func MakeModelBuildTargetKey(model string, buildTarget string) (*ModelBuildTargetKey, error) {
	if model == "" {
		return nil, fmt.Errorf("MakeModelBuildTargetKey: model cannot be empty")
	}
	if buildTarget == "" {
		return nil, fmt.Errorf("MakeModelBuildTargetKey: build target cannot be empty")
	}
	return &ModelBuildTargetKey{model: model, buildTarget: buildTarget}, nil
}

// MakeModelFallbackKey produces a key that is the default key for a particular model
func MakeModelFallbackKey(model string) (*ModelBuildTargetKey, error) {
	if model == "" {
		return nil, fmt.Errorf("MakeModelFallbackKey: model cannot be empty")
	}
	return &ModelBuildTargetKey{model: model}, nil
}

// GetStableVersionsRecord extracts a record describing the stable versions associated with
// a model and possibly a build target from datastore
func GetStableVersionsRecord(ctx context.Context, key *ModelBuildTargetKey) (*StableVersionsRecord, error) {
	if key == nil {
		return nil, fmt.Errorf("GetStableVersionsRecord: key cannot be nil")
	}
	serializedKey := key.toString()
	entity := &stableVersionsEntity{ID: serializedKey}
	if err := datastore.Get(ctx, entity); err != nil {
		return nil, errors.Annotate(err, "GetStableVersionsRecord").Err()
	}
	return &StableVersionsRecord{
		Cros:     &entity.Cros,
		Firmware: &entity.Firmware,
		Faft:     &entity.Faft,
	}, nil
}

// PutStableVersionsRecord updates the datastore entry associated with a model and possibly a build target
// TODO(gregorynisbet): put this in a transaction
func PutStableVersionsRecord(ctx context.Context, key *ModelBuildTargetKey, value *StableVersionsRecord) error {
	if key == nil {
		return fmt.Errorf("PutStableVersionsRecord: key cannot be nil")
	}
	if value == nil {
		return fmt.Errorf("PutStableVersionsRecord: value cannot be nil")
	}
	serializedKey := key.toString()
	entity := &stableVersionsEntity{ID: serializedKey}
	errClass, err := singleDatastoreGet(ctx, entity)
	switch errClass {
	case datastoreNoErr:
		break
	case datastoreNoSuchEntity:
		break
	case datastoreOtherError:
		return err
	}
	// mutate the entity according to the non-nil fields of value, then write it back
	if value.Cros != nil {
		entity.Cros = *value.Cros
	}
	if value.Faft != nil {
		entity.Faft = *value.Faft
	}
	if value.Firmware != nil {
		entity.Firmware = *value.Firmware
	}
	if err := datastore.Put(ctx, entity); err != nil {
		return errors.Annotate(err, "PutStableVersionsRecord (2/2)").Err()
	}
	return nil
}

// ModelBuildTargetKey is a key that's specific to the model and build target
// this is the most specific form of key and will be tried first
type ModelBuildTargetKey struct {
	// if the model is "", the struct is semantically ill-formed
	model string
	// if the buildTarget is "", then the key refers to the per-model default
	buildTarget string
}

func (m *ModelBuildTargetKey) toString() string {
	return fmt.Sprintf("%s;%s", m.model, m.buildTarget)
}

const (
	datastoreNoErr        int32 = iota
	datastoreNoSuchEntity int32 = iota
	datastoreOtherError   int32 = iota
)

// singleDatastoreGet wraps datastore.Get
// when datastore.Get is called with a single destination, it will return
// datastore.ErrNoSuchEntity reliably when no such entity exists.
// if there are multiple destinations, Get will return a multierror
// This wrapper function has a second (read "first")
// "pseudo-error" return value that classifies
// The error object returned by the raw datastore.Get according to whether it is an error
// and whether that error is datastore.ErrNoSuchEntity.
func singleDatastoreGet(ctx context.Context, dst *stableVersionsEntity) (int32, error) {
	err := datastore.Get(ctx, dst)
	if err != nil {
		if err == datastore.ErrNoSuchEntity {
			return datastoreNoSuchEntity, err
		}
		return datastoreOtherError, err
	}
	return datastoreNoErr, nil
}
