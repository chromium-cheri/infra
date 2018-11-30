// Copyright 2018 The LUCI Authors.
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
	"fmt"
	"infra/appengine/crosskylabadmin/app/config"
	"infra/libs/skylab/inventory"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/proto/gerrit"
	"golang.org/x/net/context"
)

func commitInventory(ctx context.Context, client gerrit.GerritClient, lab *inventory.Lab) (string, error) {
	changeID := ""
	defer func() {
		if changeID != "" {
			abandonChange(ctx, changeID)
		}
	}()

	inventoryConfig := config.Get(ctx).Inventory

	ci, err := client.CreateChange(ctx, &gerrit.CreateChangeRequest{
		Project: inventoryConfig.Project,
		Branch:  inventoryConfig.Branch,
		Subject: "balance pool from XXX[insert self reference here]",
	})
	if err != nil {
		return "", errors.Annotate(err, "commit inventory changes").Err()
	}
	changeID = ci.ChangeId

	if _, err = client.ChangeEditFileContent(ctx, &gerrit.ChangeEditFileContentRequest{
		ChangeId: changeID,
		FilePath: inventoryConfig.DataPath,
		Content:  []byte{},
	}); err != nil {
		return changeURL(inventoryConfig.GerritHost, changeID), errors.Annotate(err, "commit inventory changes").Err()
	}
	if _, err = client.ChangeEditPublish(ctx, &gerrit.ChangeEditPublishRequest{
		ChangeId: changeID,
	}); err != nil {
		return changeURL(inventoryConfig.GerritHost, changeID), errors.Annotate(err, "commit inventory changes").Err()
	}

	// TODO submit.
	return changeURL(inventoryConfig.GerritHost, changeID), nil
}

func changeURL(host, id string) string {
	return fmt.Sprintf("%s/q/%s", host, id)

}

func abandonChange(ctx context.Context, changeID string) {
}
