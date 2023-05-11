// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dumper

import (
	"context"
	"fmt"

	ufspb "infra/unifiedfleet/api/v1/models"
	chromeosLab "infra/unifiedfleet/api/v1/models/chromeos/lab"
	"infra/unifiedfleet/app/model/inventory"
	"infra/unifiedfleet/app/util"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"
	"google.golang.org/api/iterator"
)

const (
	DlmBqCbxQuery = `
	SELECT skuId
	FROM cros-device-lifecycle-manager.prod.device_skus
	WHERE hwXComplianceVersion != 0
	LIMIT 10
	`
	DlmBqFingerprintQuery = ""
	DlmBqTouchscreenQuery = ""
)

type DeviceSku struct {
	SkuId int
}

// SyncDutInfoFromDlmBq fetches certain asset data from DLM BQ table.
func SyncDutInfoFromDlmBq(ctx context.Context) error {
	if err := datastore.RunInTransaction(ctx, syncDutInfoFromDlmBqCbx, nil); err != nil {
		return errors.Annotate(err, "Failed to sync DLM BQ for Cbx").Err()
	}
	return nil
}

func syncDutInfoFromDlmBqCbx(ctx context.Context) error {
	ctx, err := util.SetupDatastoreNamespace(ctx, util.OSNamespace)
	if err != nil {
		return errors.Annotate(err, "failed to set namespace").Err()
	}

	skus, err := syncDutInfoFromDlmBqQueryBq(ctx, DlmBqCbxQuery)
	fmt.Printf("echoyang-syncDLM-cbx: %v || %v\n", skus, err)
	if err != nil {
		return err
	}

	cfgs := make([]*ufspb.MachineLSE, len(skus))
	for i := range skus {
		cfgs[i].Lse = &ufspb.MachineLSE_ChromeosMachineLse{
			ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
				ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
					DeviceLse: &ufspb.ChromeOSDeviceLSE{
						Device: &ufspb.ChromeOSDeviceLSE_Dut{
							Dut: &chromeosLab.DeviceUnderTest{
								Cbx: true,
							},
						},
					},
				},
			},
		}
	}

	_, err = inventory.BatchUpdateMachineLSEs(ctx, cfgs)
	if err != nil {
		return errors.Annotate(err, "Failed to update ").Err()
	}
	logging.Debugf(ctx, "Successfully updated DUT info to UFS datastore")
	return nil
}

func syncDutInfoFromDlmBqQueryBq(ctx context.Context, query string) ([]int, error) {
	bqClient := get(ctx)
	q := bqClient.Query(query)
	it, err := q.Read(ctx)
	fmt.Printf("echoyang-syncDLM q.Read(): %v\n", err)
	if err != nil {
		return nil, err
	}

	skus := make([]int, 0)
	for {
		var deviceSku DeviceSku
		err = it.Next(&deviceSku)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		skus = append(skus, deviceSku.SkuId)
	}
	return skus, nil
}
