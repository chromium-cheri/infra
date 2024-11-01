// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package registration

import (
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"

	ufspb "infra/unifiedfleet/api/v1/models"
	"infra/unifiedfleet/app/model/pbstore"
	"infra/unifiedfleet/app/util"
)

var Asset = pbstore.MustNew(pbstore.Options[*ufspb.Asset, string]{
	GetID: func(msg *ufspb.Asset) string {
		return msg.GetName()
	},
	SetID: func(msg *ufspb.Asset, id string) {
		msg.Name = id
	},
	Validate: func(msg *ufspb.Asset) error {
		if msg == nil || msg.Name == "" || msg.Type == ufspb.AssetType_UNDEFINED || msg.Location == nil {
			return errors.Reason("Invalid Asset [Asset is empty or one or more required fields are missing]").Err()
		}
		return nil
	},
	IndexFields: map[string]func(msg *ufspb.Asset) datastore.PropertyData{
		"zone": func(msg *ufspb.Asset) datastore.PropertyData {
			return datastore.MkProperty(msg.GetLocation().GetZone().String())
		},
		"rack": func(msg *ufspb.Asset) datastore.PropertyData {
			return datastore.MkProperty(msg.GetLocation().GetRack())
		},
		"model": func(msg *ufspb.Asset) datastore.PropertyData {
			return datastore.MkProperty(msg.GetModel())
		},
		"build_target": func(msg *ufspb.Asset) datastore.PropertyData {
			return datastore.MkProperty(msg.GetInfo().GetBuildTarget())
		},
		"type": func(msg *ufspb.Asset) datastore.PropertyData {
			return datastore.MkProperty(msg.GetType().String())
		},
		"phase": func(msg *ufspb.Asset) datastore.PropertyData {
			return datastore.MkProperty(msg.GetInfo().GetPhase())
		},
		"tags": func(msg *ufspb.Asset) datastore.PropertyData {
			rawTags := msg.GetTags()
			tags := make(datastore.PropertySlice, len(rawTags))
			for i, t := range rawTags {
				tags[i] = datastore.MkProperty(t)
			}
			return tags
		},
		"realm": func(msg *ufspb.Asset) datastore.PropertyData {
			return datastore.MkProperty(util.ToUFSRealm(msg.GetLocation().GetZone().String()))
		},
	},
	Permissions: &pbstore.Permissions{
		Get:    util.RegistrationsGet,
		Filter: util.RegistrationsList,
		Create: util.RegistrationsCreate,
		Update: util.RegistrationsUpdate,
		Delete: util.RegistrationsDelete,
	},
})

var AssetNoPerms = Asset.DropPermissions()
