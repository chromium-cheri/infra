// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package registration

import (
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/server/auth/realms"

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
	IndexFields: map[string]pbstore.IndexFunc[*ufspb.Asset]{
		"zone": pbstore.InFn(func(msg *ufspb.Asset) string {
			return msg.GetLocation().GetZone().String()
		}),
		"rack": pbstore.InFn(func(msg *ufspb.Asset) string {
			return msg.GetLocation().GetRack()
		}),
		"model": pbstore.InFn(func(msg *ufspb.Asset) string {
			return msg.GetModel()
		}),
		"build_target": pbstore.InFn(func(msg *ufspb.Asset) string {
			return msg.GetInfo().GetBuildTarget()
		}),
		"type": pbstore.InFn(func(msg *ufspb.Asset) string {
			return msg.GetType().String()
		}),
		"phase": pbstore.InFn(func(msg *ufspb.Asset) string {
			return msg.GetInfo().GetPhase()
		}),
		"tags": pbstore.InFn(func(msg *ufspb.Asset) []string {
			return msg.GetTags()
		}),
		"realm": pbstore.InFn(func(msg *ufspb.Asset) string {
			return util.ToUFSRealm(msg.GetLocation().GetZone().String())
		}),
	},
	Permissions: map[pbstore.PermissionType][]realms.Permission{
		pbstore.ReadPermission:   {util.RegistrationsGet},
		pbstore.FilterPermission: {util.RegistrationsList},
		pbstore.CreatePermission: {util.RegistrationsCreate},
		pbstore.UpdatePermission: {util.RegistrationsUpdate},
		pbstore.DeletePermission: {util.RegistrationsDelete},
	},
	MigrationOptions: pbstore.MigrationOptions{
		FilterIgnoreReadPermission: true,
	},
})
