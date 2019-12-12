// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package hwid

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"

	//"cloud.google.com/go/storage"

	"go.chromium.org/chromiumos/infra/proto/go/manufacturing"
	"go.chromium.org/luci/common/errors"
	//"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/appengine/gaesecrets"
	"go.chromium.org/luci/server/secrets"
)

var (
	hwidKeyFile         = "hwid_key"
	hwidKey             = ""
	hwidServerURL       = "https://chromeos-hwid.appspot.com/api/chromeoshwid/v1/%s/%s/?key=%s"
	hwidServerSecretKey = "hwid"
)

func getHwidServertSecret(ctx context.Context) (string, error) {
	if secrets.Get(ctx) == nil {
		ctx = gaesecrets.Use(ctx, &gaesecrets.Config{
			NoAutogenerate: true,
		})
	}
	secret, err := secrets.GetSecret(ctx, hwidServerSecretKey)
	if err != nil {
		return "", err
	}
	return string(secret.Current), nil
}

// GetManufacturingConfig gets the manufacturing config data.
func GetManufacturingConfig(ctx context.Context, hwid string) (*manufacturing.Config, error) {
	var err error
	if hwidKey == "" {
		hwidKey, err = getHwidServertSecret(ctx)
		if err != nil {
			return nil, err
		}
	}
	api := "dutlabel"
	url := fmt.Sprintf(hwidServerURL, api, url.PathEscape(hwid), hwidKey)
	rsp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer rsp.Body.Close()

	body, err := ioutil.ReadAll(rsp.Body)
	if err != nil {
		return nil, err
	}
	if rsp.StatusCode != http.StatusOK {
		return nil, errors.Reason("HWID server responsonse was not OK: %s", body).Err()
	}

	var hwidData map[string][]interface{}
	if err := json.Unmarshal(body, &hwidData); err != nil {
		return nil, err
	}
	config := manufacturing.Config{
		ManufacturingId: &manufacturing.ConfigID{
			Value: hwid,
		},
	}
	for key, value := range hwidData {
		if key != "labels" {
			continue
		}
		for _, data := range value {
			label := data.(map[string]interface{})
			if label["name"].(string) == "phase" {
				if phase, in := manufacturing.Config_Phase_value["PHASE_"+label["value"].(string)]; in {
					config.DevicePhase = manufacturing.Config_Phase(phase)
				}
				break
			}
		}
	}
	return &config, nil
}
