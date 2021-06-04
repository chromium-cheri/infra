// Copyright 2021 The Chromium Authors.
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

package datastore_dao

import (
	"context"

	"infra/chromeperf/alert_groups/model"

	"github.com/pkg/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

type AnomalyDAO struct {
}

func datastoreAnomalyToModel(src *Anomaly) *model.Anomaly {
	return &model.Anomaly{
		ID:     DatastoreKey{src.ID},
		Groups: toModelKeys(src.Groups),
	}
}

func setToDatastoreAnomaly(ctx context.Context, src *model.Anomaly, dst *Anomaly) (err error) {
	dst.Groups, err = toDatastoreKeys(ctx, "Anomaly", src.Groups)
	return err
}

func (self AnomalyDAO) datastoreGet(ctx context.Context, key model.Key) (*Anomaly, error) {
	datastoreKey, err := toDatastoreKey(ctx, "Anomaly", key)
	if err != nil {
		return nil, errors.Wrap(err, "Failed to convert key to the Datastore key.")
	}
	entity := &Anomaly{ID: datastoreKey}
	if err := datastore.Get(ctx, entity); err != nil {
		return nil, errors.Wrap(err, "Failed to retreive object from Datastore.")
	}
	return entity, nil
}

func (self AnomalyDAO) Get(ctx context.Context, key model.Key) (*model.Anomaly, error) {
	entity, err := self.datastoreGet(ctx, key)
	if err != nil {
		return nil, err
	}
	return datastoreAnomalyToModel(entity), nil
}

func (self AnomalyDAO) Update(ctx context.Context, entity *model.Anomaly) error {
	datastoreEntity, err := self.datastoreGet(ctx, entity.ID)
	if err != nil {
		return err
	}
	err = setToDatastoreAnomaly(ctx, entity, datastoreEntity)
	if err != nil {
		return errors.Wrap(err, "Failed to convert changes in model to Datastore entity.")
	}
	if err := datastore.Put(ctx, datastoreEntity); err != nil {
		return errors.Wrap(err, "Failed to write object to Datastore.")
	}
	return nil
}
