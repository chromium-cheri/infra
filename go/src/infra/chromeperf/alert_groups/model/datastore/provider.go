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

package datastore

import (
	"context"

	"infra/chromeperf/alert_groups/model"

	"cloud.google.com/go/datastore"
)

type DAOFactory struct {
	Client *datastore.Client
	Ctx    *context.Context
}

func (self *DAOFactory) GetAnomalyDAO() *AnomalyDAO {
	return &AnomalyDAO{Client: self.Client, Ctx: self.Ctx}
}

func (self *DAOFactory) GetAlertGroupDAO() *AlertGroupDAO {
	return &AlertGroupDAO{Client: self.Client, Ctx: self.Ctx}
}

type AnomalyDAO struct {
	Client *datastore.Client
	Ctx    *context.Context
}

func (self *AnomalyDAO) Get(name string) (*model.Anomaly, error) {
	entity := model.Anomaly{}
	if err := self.Client.Get(*self.Ctx, datastore.NameKey("Anomaly", name, nil), &entity); err != nil {
		return nil, err
	}
	return &entity, nil
}

func (self *AnomalyDAO) Update(entity *model.Anomaly) error {
	if _, err := self.Client.Put(*self.Ctx, entity.Id, entity); err != nil {
		return err
	}
	return nil
}

type AlertGroupDAO struct {
	Client *datastore.Client
	Ctx    *context.Context
}

func (self *AlertGroupDAO) Get(name string) (*model.AlertGroup, error) {
	entity := model.AlertGroup{}
	if err := self.Client.Get(*self.Ctx, datastore.NameKey("AlertGroup", name, nil), &entity); err != nil {
		return nil, err
	}
	return &entity, nil
}

func (self *AlertGroupDAO) Update(entity *model.AlertGroup) error {
	if _, err := self.Client.Put(*self.Ctx, entity.Id, entity); err != nil {
		return err
	}
	return nil
}

func (self *AlertGroupDAO) Delete(entity *model.AlertGroup) error {
	if err := self.Client.Delete(*self.Ctx, entity.Id); err != nil {
		return err
	}
	return nil
}
