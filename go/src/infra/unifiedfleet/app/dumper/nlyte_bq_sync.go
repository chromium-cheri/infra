// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package dumper

import (
	"context"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/iterator"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

const (
	nlyteBusinessGroupName = "PEEPs Fleet Operations"
	nlyteQueryGetDUTs      = `SELECT
	Asset.AssetNumber
	GridReferenceRow AS DatacenterRow,
	GridReferenceColumn AS CatacenterRack,
	ChassisMountedAssetMap.RowPosition AS ChassisRow,
	ChassisMountedAssetMap.ColumnPosition AS ChassisColumn
FROM ` + "`nlyte-tng-prod.nlyte.dbo_Asset`" + ` AS Asset,
	` + "`nlyte-tng-prod.nlyte.dbo_BusinessGroup`" + ` AS BusinessGroup,
	` + "`nlyte-tng-prod.nlyte.dbo_BusinessGroupAssetMap`" + ` AS BusinessGroupAssetMap,
	` + "`nlyte-tng-prod.nlyte.dbo_ChassisMountedAssetMap`" + ` AS ChassisMountedAssetMap
WHERE
	Asset.AssetID = ChassisMountedAssetMap.MountedAssetID
	AND Asset.AssetID = BusinessGroupAssetMap.AssetID
	AND BusinessGroup.BusinessGroupID = BusinessGroupAssetMap.BusinessGroupID
	AND BusinessGroup.BusinessGroupName = @businessgroupname
	LIMIT 10`
)

func getNlyteBigQueryData(ctx context.Context) (err error) {
	defer func() {
		getNlyteBigQueryDataTick.Add(ctx, 1, err == nil)
	}()
	bqClient := get(ctx)
	q := bqClient.Query(nlyteQueryGetDUTs)
	q.Parameters = []bigquery.QueryParameter{
		{Name: "businessgroupname", Value: nlyteBusinessGroupName},
	}
	it, err := q.Read(ctx)
	if err != nil {
		err = errors.Annotate(err, "executing nlyte query").Err()
		return
	}
	for {
		var values []bigquery.Value
		err = it.Next(&values)
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			err = errors.Annotate(err, "reading nlyte query results").Err()
			return
		}
		logging.Infof(ctx, "Nlyte sync attempt got data: %s", values)
	}
	return
}
