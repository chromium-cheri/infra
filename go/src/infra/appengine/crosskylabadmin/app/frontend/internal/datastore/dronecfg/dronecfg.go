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

// Package dronecfg implements datastore access for storing drone
// configs.
package dronecfg

import (
	"context"
	"sort"
	"time"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/data/stringset"
	"go.chromium.org/luci/common/errors"
)

type configSet struct {
	_kind   string `gae:"$kind,droneConfigSet"`
	ID      string `gae:"$id"`
	Updated time.Time
}

// Entity is a drone config datastore entity.
type Entity struct {
	_kind     string         `gae:"$kind,droneConfig"`
	Hostname  string         `gae:"$id"`
	ConfigSet *datastore.Key `gae:"$parent"`
	DUTs      []DUT          `gae:",noindex"`
}

// DUT describes a DUT for the purposes of a drone config.
type DUT struct {
	ID       string
	Hostname string
}

// latestSetID is the configSet ID used for the latest config set.
const latestSetID = "latest"

func modifyDUTs(self []DUT, operator func(stringset.Set, stringset.Set) stringset.Set, other []DUT) []DUT {
	dutMap := map[string]DUT{}
	for _, d := range append(self, other...) {
		dutMap[d.ID] = d
	}
	getIds := func(duts []DUT) []string {
		var result []string

		for _, d := range duts {
			result = append(result, d.ID)
		}
		return result
	}
	resultIds := operator(stringset.NewFromSlice(getIds(self)...), stringset.NewFromSlice(getIds(other)...)).ToSlice()
	sort.Strings(resultIds)

	var result []DUT
	for _, id := range resultIds {
		result = append(result, dutMap[id])
	}
	return result
}

// MergeDUTs merge the drone config with the newly added DUTs and/or DUTs to be
// removed.
func MergeDUTs(ctx context.Context, dronesToAddDut []Entity, dronesToRemoveDut []Entity) error {
	err := datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		// Get lastest config set first.
		s := configSet{ID: latestSetID}
		if err := datastore.Get(ctx, &s); err != nil && !datastore.IsErrNoSuchEntity(err) {
			return errors.Annotate(err, "get drone config set").Err()
		}
		s.Updated = time.Now().UTC()
		if err := datastore.Put(ctx, &s); err != nil {
			return errors.Annotate(err, "update drone config set").Err()
		}

		cfgSetKey := datastore.KeyForObj(ctx, &s)

		// Make a drone list and a name map.
		dronesMap := map[string]*Entity{}
		var drones []*Entity
		for _, d := range append(dronesToAddDut, dronesToRemoveDut...) {
			if _, ok := dronesMap[d.Hostname]; !ok {
				e := &Entity{
					Hostname:  d.Hostname,
					ConfigSet: cfgSetKey,
				}
				dronesMap[d.Hostname] = e
				drones = append(drones, e)
			}
		}

		if err := datastore.Get(ctx, drones); err != nil && !datastore.IsErrNoSuchEntity(err) {
			return err
		}
		for _, d := range dronesToAddDut {
			dronesMap[d.Hostname].DUTs = modifyDUTs(dronesMap[d.Hostname].DUTs, stringset.Set.Union, d.DUTs)
		}
		for _, d := range dronesToRemoveDut {
			dronesMap[d.Hostname].DUTs = modifyDUTs(dronesMap[d.Hostname].DUTs, stringset.Set.Difference, d.DUTs)
		}
		// Keep drones with 0 DUTs in datastore.
		if err := datastore.Put(ctx, drones); err != nil {
			return err
		}
		return nil
	}, nil)
	if err != nil {
		return errors.Annotate(err, "amend drone configs").Err()
	}
	return nil
}

// Update updates drone configs in datastore.  This update happens
// atomically, as the entire set of drone configs should be consistent
// so a DUT doesn't get assigned to two drones.  The ConfigSet field
// on the entities passed in may be modified.
func Update(ctx context.Context, entities []Entity) error {
	err := datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		s := configSet{
			ID:      latestSetID,
			Updated: time.Now().UTC(),
		}
		if err := datastore.Put(ctx, &s); err != nil {
			return err
		}
		k := datastore.KeyForObj(ctx, &s)
		for i := range entities {
			entities[i].ConfigSet = k
		}
		return datastore.Put(ctx, entities)
	}, nil)
	if err != nil {
		return errors.Annotate(err, "update drone configs").Err()
	}
	return nil
}

// Get gets a drone config from datastore by hostname.
func Get(ctx context.Context, hostname string) (Entity, error) {
	e := Entity{
		Hostname:  hostname,
		ConfigSet: datastore.NewKey(ctx, "droneConfigSet", latestSetID, 0, nil),
	}
	if err := datastore.Get(ctx, &e); err != nil {
		return e, errors.Annotate(err, "get drone config").Err()
	}
	return e, nil
}
