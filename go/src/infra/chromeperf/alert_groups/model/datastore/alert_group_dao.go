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
	"time"

	"infra/chromeperf/alert_groups/model"

	"github.com/pkg/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

type AlertGroupDAO struct {
}

func datastoreAlertGroupToModel(src *AlertGroup) *model.AlertGroup {
	return &model.AlertGroup{
		ID:        DatastoreKey{src.ID},
		Anomalies: toModelKeys(src.Anomalies),
	}
}

func setToDatastoreAlertGroup(ctx context.Context, src *model.AlertGroup, dst *AlertGroup) (err error) {
	dst.Anomalies, err = toDatastoreKeys(ctx, "AlertGroup", src.Anomalies)
	// Golang datastore implementation doesn't support auto updated time fields.
	// We have to update it manually.
	dst.Updated = time.Now().UTC()
	return err
}

func (self AlertGroupDAO) datastoreGet(ctx context.Context, key model.Key) (*AlertGroup, error) {
	datastoreKey, err := toDatastoreKey(ctx, "AlertGroup", key)
	if err != nil {
		return nil, errors.Wrap(err, "Failed to convert key to the Datastore key.")
	}
	entity := &AlertGroup{ID: datastoreKey}
	if err := datastore.Get(ctx, entity); err != nil {
		return nil, errors.Wrap(err, "Failed to retreive object from Datastore.")
	}
	return entity, nil
}

func (self AlertGroupDAO) Get(ctx context.Context, key model.Key) (*model.AlertGroup, error) {
	entity, err := self.datastoreGet(ctx, key)
	if err != nil {
		return nil, err
	}
	return datastoreAlertGroupToModel(entity), nil
}

func (self AlertGroupDAO) Update(ctx context.Context, entity *model.AlertGroup) error {
	datastoreEntity, err := self.datastoreGet(ctx, entity.ID)
	if err != nil {
		return err
	}
	err = setToDatastoreAlertGroup(ctx, entity, datastoreEntity)
	if err != nil {
		return errors.Wrap(err, "Failed to convert changes in model to Datastore entity.")
	}
	if err := datastore.Put(ctx, datastoreEntity); err != nil {
		return errors.Wrap(err, "Failed to write object to Datastore.")
	}
	return nil
}

func (self AlertGroupDAO) Delete(ctx context.Context, entity *model.AlertGroup) error {
	key, err := toDatastoreKey(ctx, "AlertGroup", entity.ID)
	if err != nil {
		return errors.Wrap(err, "Failed to get Datastore key from the model.")
	}
	if err = datastore.Delete(ctx, key); err != nil {
		return errors.Wrap(err, "Failed to delete object from Datastore.")
	}
	return nil
}
