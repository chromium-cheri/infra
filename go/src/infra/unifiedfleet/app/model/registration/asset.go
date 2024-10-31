// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package registration

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/golang/protobuf/ptypes"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/server/auth"

	ufspb "infra/unifiedfleet/api/v1/models"
	"infra/unifiedfleet/app/config"
	ufsds "infra/unifiedfleet/app/model/datastore"
	"infra/unifiedfleet/app/util"
)

// AssetKind is a datastore entity identifier for Asset
const AssetKind string = "Asset"

// AssetEntity is a datastore entity that tracks Assets
type AssetEntity struct {
	Extra datastore.PropertyMap `gae:",extra"`
	Asset *ufspb.Asset          `gae:",legacy"`
}

func emptyAssetEntity(name string) *AssetEntity {
	return &AssetEntity{Asset: &ufspb.Asset{Name: name}}
}

var _ datastore.PropertyLoadSaver = (*AssetEntity)(nil)
var _ datastore.MetaGetterSetter = (*AssetEntity)(nil)

func (a *AssetEntity) GetMeta(key string) (any, bool) {
	switch key {
	case "id":
		return a.Asset.GetName(), true
	case "kind":
		return AssetKind, true
	}
	return nil, false
}

func (a *AssetEntity) GetAllMeta() datastore.PropertyMap {
	return datastore.PropertyMap{
		"$id":   datastore.MkPropertyNI(a.Asset.GetName()),
		"$kind": datastore.MkPropertyNI(AssetKind),
	}
}

func (a *AssetEntity) SetMeta(key string, val any) bool {
	switch key {
	case "id":
		if a.Asset == nil {
			a.Asset = &ufspb.Asset{}
		}
		switch x := val.(type) {
		case string:
			a.Asset.Name = x
		case int:
			a.Asset.Name = strconv.Itoa(x)
		default:
			return false
		}
		return true
	}
	return false
}

func (a *AssetEntity) Load(pm datastore.PropertyMap) error {
	return datastore.GetPLS(a).Load(pm)
}

func (a *AssetEntity) GetRealm() string {
	return util.ToUFSRealm(a.Asset.GetLocation().GetZone().String())
}

func (a *AssetEntity) Save(withMeta bool) (datastore.PropertyMap, error) {
	if a.Asset.GetName() == "" {
		return nil, errors.Reason("Empty Asset ID").Err()
	}

	ret, err := datastore.GetPLS(a).Save(withMeta)
	if err != nil {
		return nil, err
	}

	ret["zone"] = datastore.MkProperty(a.Asset.GetLocation().GetZone().String())
	ret["type"] = datastore.MkProperty(a.Asset.GetType().String())
	ret["model"] = datastore.MkProperty(a.Asset.GetModel())
	ret["rack"] = datastore.MkProperty(a.Asset.GetLocation().GetRack())
	ret["build_target"] = datastore.MkProperty(a.Asset.GetInfo().GetBuildTarget())
	ret["phase"] = datastore.MkProperty(a.Asset.GetInfo().GetPhase())
	rawTags := a.Asset.GetTags()
	tags := make(datastore.PropertySlice, len(rawTags))
	for i, t := range rawTags {
		tags[i] = datastore.MkProperty(t)
	}
	ret["tags"] = tags
	ret["realm"] = datastore.MkProperty(a.GetRealm())

	return ret, nil
}

func getAssetEntity(ctx context.Context, name string) (*AssetEntity, error) {
	a := emptyAssetEntity(name)
	err := datastore.Get(ctx, a)
	if err != nil {
		return nil, err
	}
	return a, nil
}

// GetAsset returns asset corresponding to the name.
func GetAsset(ctx context.Context, name string) (*ufspb.Asset, error) {
	a, err := getAssetEntity(ctx, name)
	if err != nil {
		return nil, err
	}
	return a.Asset, nil
}

// AssetExists returns asset corresponding to the name.
func AssetExists(ctx context.Context, name string) (bool, error) {
	exists, err := datastore.Exists(ctx, emptyAssetEntity(name))
	if err != nil {
		return false, err
	}
	return exists.All(), nil
}

// GetAssetACL routes the request to either the ACLed or
// unACLed method depending on the rollout status.
func GetAssetACL(ctx context.Context, id string) (*ufspb.Asset, error) {
	cutoff := config.Get(ctx).GetExperimentalAPI().GetGetAssetACL()
	// If cutoff is set attempt to divert the traffic to new API
	if cutoff != 0 {
		// Roll the dice to determine which one to use
		roll := rand.Uint32() % 100
		cutoff := cutoff % 100
		if roll <= cutoff {
			logging.Infof(ctx, "GetAsset --- Running in experimental API")
			return getAssetACL(ctx, id)
		}
	}

	return GetAsset(ctx, id)
}

// getAssetACL returns a machine for the given ID after verifying the user
// has permission.
func getAssetACL(ctx context.Context, id string) (*ufspb.Asset, error) {
	a := emptyAssetEntity(id)
	err := datastore.Get(ctx, a)
	if err != nil {
		return nil, err
	}

	if err := ufsds.CheckPermInRealm(ctx, util.RegistrationsGet, a.GetRealm()); err != nil {
		return nil, err
	}

	return a.Asset, err
}

// GetAllAssets returns all assets currently in the datastore.
func GetAllAssets(ctx context.Context) ([]*ufspb.Asset, error) {
	var ret []*ufspb.Asset
	q := datastore.NewQuery(AssetKind)
	err := datastore.Run(ctx, q, func(ent *AssetEntity) {
		ret = append(ret, ent.Asset)
	})
	if err != nil {
		return nil, err
	}
	return ret, nil
}

// DeleteAsset deletes the asset corresponding to id from datastore.
func DeleteAsset(ctx context.Context, id string) error {
	a := emptyAssetEntity(id)
	return datastore.RunInTransaction(ctx, func(c context.Context) error {
		exist, err := datastore.Exists(ctx, a)
		if err != nil {
			return err
		}
		if !exist.All() {
			errorMsg := fmt.Sprintf("Entity not found %+v", a)
			return status.Errorf(codes.NotFound, errorMsg)
		}
		return datastore.Delete(ctx, a)
	}, nil)
}

// CreateAsset creates an asset record in the datastore using the given asset proto.
func CreateAsset(ctx context.Context, asset *ufspb.Asset) (*ufspb.Asset, error) {
	if asset == nil || asset.Name == "" || asset.Type == ufspb.AssetType_UNDEFINED || asset.Location == nil {
		return nil, errors.Reason("Invalid Asset [Asset is empty or one or more required fields are missing]").Err()
	}
	asset.UpdateTime = ptypes.TimestampNow()
	if err := datastore.RunInTransaction(ctx, func(c context.Context) error {
		a := &AssetEntity{Asset: asset}
		exist, err := datastore.Exists(ctx, a)
		if err != nil {
			return err
		}
		if exist.All() {
			return status.Errorf(codes.AlreadyExists, ufsds.AlreadyExists)
		}
		return datastore.Put(ctx, a)
	}, nil); err != nil {
		return nil, err
	}
	return asset, nil
}

// UpdateAsset updates the asset to the given asset proto.
func UpdateAsset(ctx context.Context, asset *ufspb.Asset) (*ufspb.Asset, error) {
	asset.UpdateTime = ptypes.TimestampNow()
	if err := datastore.RunInTransaction(ctx, func(c context.Context) error {
		a := &AssetEntity{Asset: asset}
		exist, err := datastore.Exists(ctx, a)
		if err != nil {
			return err
		}
		if !exist.All() {
			return status.Errorf(codes.NotFound, fmt.Sprintf("Entity not found %+v", a))
		}
		return datastore.Put(ctx, a)
	}, nil); err != nil {
		return nil, err
	}
	return asset, nil
}

// ListAssets lists the assets
// Does a query over asset entities. Returns pageSize number of entities and a
// non-nil cursor if there are more results. pageSize must be positive
func ListAssets(ctx context.Context, pageSize int32, pageToken string, filterMap map[string][]interface{}, keysOnly bool) (res []*ufspb.Asset, nextPageToken string, err error) {
	q, err := ufsds.ListQuery(ctx, AssetKind, pageSize, pageToken, filterMap, keysOnly)
	if err != nil {
		return nil, "", err
	}

	var nextCur datastore.Cursor
	err = datastore.Run(ctx, q, func(ent *AssetEntity, cb datastore.CursorCB) error {
		res = append(res, ent.Asset)
		if len(res) >= int(pageSize) {
			if nextCur, err = cb(); err != nil {
				return err
			}
			return datastore.Stop
		}
		return nil
	})
	if err != nil {
		logging.Errorf(ctx, "Failed to list assets %s", err)
		return nil, "", status.Errorf(codes.Internal, ufsds.InternalError)
	}
	if nextCur != nil {
		nextPageToken = nextCur.String()
	}
	return
}

// ListAssetsACL lists the assets that are visible to the user.
// Does a query over asset entities. Returns pageSize number of entities and a
// non-nil cursor if there are more results. pageSize must be positive.
func ListAssetsACL(ctx context.Context, pageSize int32, pageToken string, filterMap map[string][]interface{}, keysOnly bool) (res []*ufspb.Asset, nextPageToken string, err error) {
	err = validateListAssetFilters(filterMap)
	if err != nil {
		return nil, "", errors.Annotate(err, "ListAssetsACL --- cannot validate query").Err()
	}
	userRealms, err := auth.QueryRealms(ctx, util.RegistrationsList, "", nil)
	if err != nil {
		return nil, "", err
	}

	q, err := ufsds.ListQuery(ctx, AssetKind, pageSize, "", filterMap, keysOnly)
	if err != nil {
		return nil, "", err
	}

	// Create a list of queries each checking for a realm assignment
	queries := ufsds.AssignRealms(q, userRealms)

	// Apply page token if necessary
	if pageToken != "" {
		queries, err = datastore.ApplyCursorString(ctx, queries, pageToken)
	}

	var nextCur datastore.Cursor
	err = datastore.RunMulti(ctx, queries, func(ent *AssetEntity, cb datastore.CursorCB) error {
		res = append(res, ent.Asset)
		if len(res) >= int(pageSize) {
			if nextCur, err = cb(); err != nil {
				return err
			}
			return datastore.Stop
		}
		return nil
	})
	if err != nil {
		logging.Errorf(ctx, "Failed to list assets %s", err)
		return nil, "", status.Errorf(codes.Internal, ufsds.InternalError)
	}
	if nextCur != nil {
		nextPageToken = nextCur.String()
	}
	logging.Debugf(ctx, "ListAssetsACL --- filtering for %v", userRealms)
	return
}

// BatchUpdateAssets updates the assets to the datastore
func BatchUpdateAssets(ctx context.Context, assets []*ufspb.Asset) ([]*ufspb.Asset, error) {
	ents := make([]*AssetEntity, len(assets))
	updateTime := ptypes.TimestampNow()
	for i, asset := range assets {
		if asset != nil {
			asset.UpdateTime = updateTime
			ents[i] = &AssetEntity{Asset: asset}
		}
	}
	err := datastore.Put(ctx, ents)
	if err != nil {
		return nil, err
	}
	return assets, nil
}

// QueryAssetByPropertyName queries Asset Entity in the datastore
// If keysOnly is true, then only key field is populated in returned assets
func QueryAssetByPropertyName(ctx context.Context, propertyName, id string, keysOnly bool) ([]*ufspb.Asset, error) {
	q := datastore.NewQuery(AssetKind).Eq(propertyName, id).KeysOnly(keysOnly).FirestoreMode(true)
	var assets []*ufspb.Asset
	if err := datastore.Run(ctx, q, func(ent *AssetEntity) {
		assets = append(assets, ent.Asset)
	}); err != nil {
		logging.Errorf(ctx, "Failed to query from datastore: %s", err)
		return nil, status.Errorf(codes.Internal, ufsds.InternalError)
	}
	if len(assets) == 0 {
		logging.Debugf(ctx, "No assets found for the query: %s", id)
		return nil, nil
	}
	return assets, nil
}

// GetAssetIndexedFieldName returns the index name
func GetAssetIndexedFieldName(input string) (string, error) {
	var field string
	input = strings.TrimSpace(input)
	switch strings.ToLower(input) {
	case util.ZoneFilterName:
		field = "zone"
	case util.RackFilterName:
		field = "rack"
	case util.ModelFilterName:
		field = "model"
	case util.BoardFilterName:
		field = "build_target"
	case util.AssetTypeFilterName:
		field = "type"
	case util.PhaseFilterName:
		field = "phase"
	case util.TagFilterName:
		field = "tags"
	default:
		return "", status.Errorf(codes.InvalidArgument, "Invalid field name %s - field name for asset are zone/rack/model/buildtarget(board)/assettype/phase/tags", input)
	}
	return field, nil
}

// validateListAssetFilters validates that the given filter map is valid
func validateListAssetFilters(filterMap map[string][]interface{}) error {
	for field := range filterMap {
		switch field {
		case "zone":
		case "rack":
		case "model":
		case "build_target":
		case "type":
		case "phase":
		case "tags":
			continue
		default:
			return errors.Reason("Cannot filter on %s", field).Err()
		}
	}
	return nil
}
