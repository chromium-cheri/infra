// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package dumper

import (
	"context"
	"fmt"
	ufspb "infra/unifiedfleet/api/v1/models"
	"strconv"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/iterator"
	"google.golang.org/protobuf/proto"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/sync/parallel"
	"go.chromium.org/luci/gae/service/datastore"
)

const (
	nlyteQueryGetMountedDuts = `WITH
Assets AS (
	SELECT
	AssetID, Tag, AssetName, CabinetAssetID, GridReferenceRow AS Row, GridReferenceColumn AS Rack
	FROM ` + "`nlyte-tng-prod.nlyte.dbo_Asset`" + `
	WHERE MaterialID = 25144  -- DUT STD
	  AND RecordStatus = 2  -- Active
),
Cabinets AS (
	SELECT DISTINCT CabinetAssetID FROM Assets
),
CabinetShelves AS (
	SELECT
	ChassisAsset.AssetID,
	RANK()
		OVER (PARTITION BY UMounting.CabinetAssetID ORDER BY UMounting.CabinetUNumber ASC)
		AS ShelfIndex
	FROM Cabinets
	INNER JOIN ` + "`nlyte-tng-prod.nlyte.dbo_vwUMounting`" + ` AS UMounting
	USING (CabinetAssetID)
	INNER JOIN ` + "`nlyte-tng-prod.nlyte.dbo_Asset`" + ` AS ChassisAsset
	USING (UMountingID)
	WHERE ChassisAsset.MaterialID = 26095  -- Enconnex W-Shelf
)
SELECT
Assets.AssetID,
Assets.Tag,
Assets.AssetName,
FORMAT('%02d', SAFE_CAST(Assets.Row AS INT)) AS Row,
FORMAT('%02d-%02d', SAFE_CAST(Assets.Row AS INT), SAFE_CAST(Assets.Rack AS INT)) AS Rack,
(CabinetShelves.ShelfIndex * 2) - MOD(ChassisMountedAssetMap.ColumnPosition, 4) AS Host,
CustomFieldModelBoard.DataValueString AS ModelBoard,
CustomFieldZone.DataValueString AS Zone
FROM Assets
INNER JOIN ` + "`nlyte-tng-prod.nlyte.dbo_ChassisMountedAssetMap`" + ` AS ChassisMountedAssetMap
ON Assets.AssetID = ChassisMountedAssetMap.MountedAssetID
LEFT JOIN CabinetShelves
ON
	ChassisMountedAssetMap.ChassisAssetID = CabinetShelves.AssetID
LEFT JOIN ` + "`nlyte-tng-prod.nlyte.dbo_vwAssetCustomField`" + ` AS CustomFieldModelBoard
ON
	Assets.AssetID = CustomFieldModelBoard.AssetID
	AND CustomFieldModelBoard.DataLabel = 'Model and Board'
LEFT JOIN ` + "`nlyte-tng-prod.nlyte.dbo_vwAssetCustomField`" + ` AS CustomFieldZone
ON
	ChassisMountedAssetMap.ChassisAssetID = CustomFieldZone.AssetID
	AND CustomFieldZone.DataLabel = 'Zone'`
)

type assetResult struct {
	ID               int
	Tag              string
	Row, Rack        string
	Host             int
	ModelBoard, Zone bigquery.NullString
}

func processNlyteRow(ctx context.Context, row assetResult) error {
	return datastore.RunInTransaction(ctx, func(c context.Context) (err error) {
		defer func() {
			err = errors.Annotate(err, "processNlyteRow(%d, %q)", row.ID, row.Tag).Err()
		}()

		pm := datastore.PropertyMap{
			"__key__": datastore.MkProperty(datastore.MakeKey(ctx, "Asset", row.Tag)),
		}

		err = datastore.Get(ctx, pm)
		switch err {
		case nil:
			asset := &ufspb.Asset{}
			// TODO: this could panic if Asset is not a property of type []byte - we
			// are assuming that it is.
			if err = proto.Unmarshal(pm["Asset"].Slice()[0].Value().([]byte), asset); err != nil {
				// TODO: this means that the Asset field was not a proto, which is
				// strange.
				return errors.Annotate(err, "could not decode Asset field").Err()
			}

			asset.Name = "nlyte-" + row.Tag
			if asset.Location == nil {
				asset.Location = &ufspb.Location{}
			}
			asset.Location.Row = row.Row
			asset.Location.Rack = row.Rack
			asset.Location.Position = strconv.Itoa(row.Host)
			// TODO: This will not update the similar fields in AssetEntity
			// - AssetEntity is not version-sync'd with the dumper code.
			//
			// It also seems that ufs uses some custom constructions for managing
			// protos in the datastore instead of using PropertyLoadSaver to generate
			// the additional entity fields from the single (proto) source of truth.

			newBytes, err := proto.Marshal(asset)
			if err != nil {
				// TODO: this means that the Asset cannot be marshaled, which is
				// strange.
				return errors.Annotate(err, "could not decode Asset field").Err()
			}
			pm["Asset"] = datastore.MkPropertyNI(newBytes)
			pm["__key__"] = datastore.MkProperty(datastore.MakeKey(ctx, "Asset", asset.Name))
			return errors.Annotate(datastore.Put(ctx, pm), "putting Asset").Err()

		case datastore.ErrNoSuchEntity:
			// TODO: something - the logic for the construction of AssetEntity is not
			// available here in dumper in a version-locked way. We would need a way
			// to actually construct it properly.

		default:
			return err
		}

		return nil
	}, nil)
}

func fetchNlyteBigQueryData(ctx context.Context) (err error) {
	logging.Debugf(ctx, "Entering Nlyte Sync")
	defer logging.Debugf(ctx, "Exiting Nlyte sync")
	defer fetchNlyteBigQueryDataTick.Add(ctx, 1, err == nil)
	client, err := bigquery.NewClient(ctx, "nlyte-tng-prod")
	if err != nil {
		return fmt.Errorf("bigquery.NewClient: %w", err)
	}
	defer client.Close()

	// Location must match that of the dataset(s) referenced in the query.
	client.Location = "US"
	q := client.Query(nlyteQueryGetMountedDuts)
	it, err := q.Read(ctx)
	if err != nil {
		err = errors.Annotate(err, "executing nlyte query").Err()
		return
	}

	errs := parallel.WorkPool(16, func(c chan<- func() error) {
		for {
			var row assetResult
			err = it.Next(&row)
			if errors.Is(err, iterator.Done) {
				err = nil
				break
			}
			if err != nil {
				err = errors.Annotate(err, "reading nlyte query results").Err()
				return
			}
			logging.Infof(ctx, "Nlyte sync attempt got data: %+v", row)
			c <- func() error {
				return processNlyteRow(ctx, row)
			}
		}

	})
	return
}
