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

package inventory

import (
	"context"
	"infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/libs/skylab/inventory"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
)

type DUTEntity struct {
	_kind string `gae:"$kind,cachedInventoryDut`

	ID       string `gae:"$id"`
	Hostname string
	Model    string
	// Specs is serialized inventory.CommonDeviceSpecs for this DUT.
	Specs []byte `gae:",noindex"`
}

func UpdateDUTs(ctx context.Context, duts []*inventory.DeviceUnderTest) error {
	es, err := toDutEntities(duts)
	if err != nil {
		return errors.Annotate(err, "insert duts").Err()
	}
	if len(es) == 0 {
		return nil
	}

	if err := datastore.Put(ctx, es); err != nil {
		return errors.Annotate(err, "insert duts").Err()
	}
	return deleteRemoved(ctx, duts)
}

func GetDUTEntities(ctx context.Context, sel *fleet.DutSelector) ([]*DUTEntity, error) {
	q := datastore.NewQuery(cachedInventoryDutKind)
	if sel != nil {
		if sel.Id != "" {
			q = q.Eq("ID", sel.Id)
		}
		if sel.Hostname != "" {
			q = q.Eq("Hostname", sel.Hostname)
		}
		if sel.Model != "" {
			q = q.Eq("Model", sel.Model)
		}
	}

	var es []*DUTEntity
	err := datastore.GetAll(ctx, q, &es)
	if err != nil {
		return nil, errors.Annotate(err, "get duts with selector %#v", sel).Err()
	}
	return es, nil
}

func toDutEntities(duts []*inventory.DeviceUnderTest) ([]*DUTEntity, error) {
	es := make([]*DUTEntity, 0, len(duts))
	for _, d := range duts {
		c := d.GetCommon()
		id := c.GetId()
		if id == "" {
			return nil, errors.Reason("empty id for DUT with hostname %s", c.GetHostname()).Err()
		}
		specs, err := proto.Marshal(c)
		if err != nil {
			return nil, err
		}
		es = append(es, &DUTEntity{
			ID:       c.GetId(),
			Hostname: c.GetHostname(),
			Model:    c.GetLabels().GetModel(),
			Specs:    specs,
		})
	}
	return es, nil
}

func deleteRemoved(ctx context.Context, duts []*inventory.DeviceUnderTest) error {
	var known map[string]bool
	for _, d := range duts {
		known[d.GetCommon().GetId()] = true
	}

	es, err := GetDUTEntities(ctx, nil)
	if err != nil {
		return errors.Annotate(err, "delete removed").Err()
	}

	var rs []*DUTEntity
	for _, e := range es {
		if !known[e.ID] {
			rs = append(rs, e)
		}
	}
	return datastore.Delete(ctx, rs)
}

const cachedInventoryDutKind = "cachedInventoryDut"
