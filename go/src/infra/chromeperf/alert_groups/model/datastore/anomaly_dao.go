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
	ctx context.Context
}

func datastoreAnomalyToModel(src *Anomaly) *model.Anomaly {
	return &model.Anomaly{
		ID:     model.Key(DatastoreKey{src.ID}),
		Groups: listToModelKeys(src.Groups),
	}
}

func setToDatastoreAnomaly(ctx context.Context, src *model.Anomaly, dst *Anomaly) (err error) {
	dst.Groups, err = listToDatastoreKeys(ctx, "Anomaly", src.Groups)
	return err
}

func (self *AnomalyDAO) datastoreGet(key model.Key) (*Anomaly, error) {
	datastoreKey, err := modelKeyToDatastoreKey(self.ctx, "Anomaly", key)
	if err != nil {
		return nil, errors.Wrap(err, "Failed to convert key to the Datastore key.")
	}
	entity := &Anomaly{ID: datastoreKey}
	if err := datastore.Get(self.ctx, entity); err != nil {
		return nil, errors.Wrap(err, "Failed to retreive object from Datastore.")
	}
	return entity, nil
}

func (self *AnomalyDAO) Get(key model.Key) (*model.Anomaly, error) {
	entity, err := self.datastoreGet(key)
	if err != nil {
		return nil, err
	}
	return datastoreAnomalyToModel(entity), nil
}

func (self *AnomalyDAO) Update(entity *model.Anomaly) error {
	datastoreEntity, err := self.datastoreGet(entity.ID)
	if err != nil {
		return err
	}
	err = setToDatastoreAnomaly(self.ctx, entity, datastoreEntity)
	if err != nil {
		return errors.Wrap(err, "Failed to convert changes in model to Datastore entity.")
	}
	if err := datastore.Put(self.ctx, datastoreEntity); err != nil {
		return errors.Wrap(err, "Failed to write object to Datastore.")
	}
	return nil
}
