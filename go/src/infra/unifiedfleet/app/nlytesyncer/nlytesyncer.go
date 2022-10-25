package nlytesyncer

import (
	"context"
	"fmt"
	"time"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

// TODO: move it to configs because it is expected to be configured on env level.
// TODO: kill switch flag in config for cron or functionality as we do not want to enable it on prod, only on dev for now.
const (
	nlyteAPIBaseURL  = "https://nlyte-dev.corp.google.com/nlyte"
	nlyteURLTemplate = nlyteAPIBaseURL + "/integration/api/odata"
)

// fetchAssets fetches asset entries with filters specified in p
func fetchAssets(ctx context.Context, p *NlyteQueryParams) (*OData, error) {
	if url_template, err := requestUrlTemplateByTarget(ctx, "Asset"); err != nil {
		err := errors.Annotate(err, "Error getting url template from requestUrlTemplateByTarget.").Err()
		logging.Errorf(ctx, err.Error())
		return nil, err
	} else {
		url := fmt.Sprintf(url_template, p.ToQuery())
		if assets, err := fetchByUrl(ctx, url); err != nil {
			err := errors.Annotate(err, "Error getting assets from fetchByUrl.").Err()
			logging.Errorf(ctx, err.Error())
			return nil, err
		} else {
			return assets, err
		}
	}
}

// fetchLastUpdatedTime fetch the last updated time of the given asset
func fetchLastUpdatedTime(ctx context.Context, asset *Asset) (*time.Time, error) {
	if url_template, err := requestUrlTemplateByTarget(ctx, "LastUpdatedTime"); err != nil {
		err := errors.Annotate(err, "Error getting url template from requestUrlTemplateByTarget.").Err()
		logging.Errorf(ctx, err.Error())
		return nil, err
	} else {
		url := fmt.Sprintf(url_template, asset.GetAssetId(), asset.GetAssetType())
		if auditLogInfo, err := fetchByUrl(ctx, url); err != nil {
			err := errors.Annotate(err, "Error getting AuditLogInfo from fetchByUrl.").Err()
			logging.Errorf(ctx, err.Error())
			return nil, err
		} else {
			if auditLogInfo.GetCount() != 0 {
				for _, RecordEntry := range auditLogInfo.GetRecords() {
					for field, value := range RecordEntry.GetFieldValueMap() {
						if field == "RecordModified" {
							lastUpdatedTime := time.Time{}
							if err := lastUpdatedTime.GobDecode(value.GetValue()); err != nil {
								err := errors.Annotate(err, "Error getting LastUpdatedTime from auditLogInfo.").Err()
								logging.Errorf(ctx, err.Error())
								return nil, err
							} else {
								return &lastUpdatedTime, nil
							}
						}
					}
				}
			}

			return nil, nil
		}
	}
}
