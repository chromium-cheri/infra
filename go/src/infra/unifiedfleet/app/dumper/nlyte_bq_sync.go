// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package dumper

import (
	"context"
	"fmt"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/iterator"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

const (
	nlyteQueryGetMountedDUTs = `SELECT
	Asset.AssetID,
	Asset.Tag,
	FORMAT('%02d', SAFE_CAST(Asset.GridReferenceRow AS INT)) AS Row,
	FORMAT(
		'%02d-%02d',
		SAFE_CAST(Asset.GridReferenceRow AS INT),
		SAFE_CAST(Asset.GridReferenceColumn AS INT)) AS Rack,
	RANK()
		OVER (PARTITION BY UMounting.CabinetAssetID ORDER BY UMounting.CabinetUNumber ASC)
		+ DIV(ChassisMountedAssetMap.ColumnPosition, 4) AS Host,
	CF_modelboard.DataValueString AS ModelBoard,
	CF_zone.DataValueString AS Zone
FROM
	` + "`nlyte-tng-prod.nlyte.dbo_Asset`" + `AS Asset
INNER JOIN ` + "`nlyte-tng-prod.nlyte.dbo_ChassisMountedAssetMap`" + ` AS ChassisMountedAssetMap
	ON Asset.AssetID = ChassisMountedAssetMap.MountedAssetID
INNER JOIN ` + "`nlyte-tng-prod.nlyte.dbo_Asset`" + ` AS ChassisAsset
	ON ChassisMountedAssetMap.ChassisAssetID = ChassisAsset.AssetID
INNER JOIN ` + "`nlyte-tng-prod.nlyte.dbo_vwUMounting`" + ` AS UMounting
	ON ChassisAsset.UMountingID = UMounting.UMountingID
LEFT JOIN ` + "`nlyte-tng-prod.nlyte.dbo_vwAssetCustomField`" + ` AS CF_modelboard
	ON Asset.AssetID = CF_modelboard.AssetID AND CF_modelboard.DataLabel = 'Model And Board'
LEFT JOIN ` + "`nlyte-tng-prod.nlyte.dbo_vwAssetCustomField`" + ` AS CF_zone
	ON ChassisMountedAssetMap.ChassisAssetID = CF_zone.AssetID AND CF_zone.DataLabel = 'Zone'
WHERE
	Asset.MaterialID = 25144`
)

type assetResult struct {
	ID               int
	Tag              string
	Row, Rack        string
	Host             int
	ModelBoard, Zone string
}

func getNlyteBigQueryData(ctx context.Context) (err error) {
	logging.Debugf(ctx, "Entering Nlyte Sync")
	defer logging.Debugf(ctx, "Exiting Nlyte sync")
	defer getNlyteBigQueryDataTick.Add(ctx, 1, err == nil)
	client, err := bigquery.NewClient(ctx, "nlyte-tng-prod")
	if err != nil {
		return fmt.Errorf("bigquery.NewClient: %v", err)
	}
	defer client.Close()

	// Location must match that of the dataset(s) referenced in the query.
	client.Location = "US"
	q := client.Query(nlyteQueryGetMountedDUTs)
	it, err := q.Read(ctx)
	if err != nil {
		err = errors.Annotate(err, "executing nlyte query").Err()
		return
	}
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
	}
	return
}
