// Copyright 2017 The LUCI Authors.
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

package app

import (
	"net/http"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/templates"

	"infra/appengine/luci-migration/config"
	"infra/appengine/luci-migration/storage"
)

type builderUpdatesViewModel struct {
	BuilderID storage.BuilderID
	Updates   []*storage.BuilderChange
}

func handleBuilderUpdatesPage(c *router.Context) error {
	id, err := parseBuilderIDFromRequest(&c.Params)
	if err != nil {
		http.Error(c.Writer, err.Error(), http.StatusBadRequest)
		return nil
	}

	master := config.Get(c.Context).FindMaster(id.Master)
	if master == nil {
		return errors.Reason("master %q is not configured", id.Master).Err()
	}

	viewModel := &builderUpdatesViewModel{
		BuilderID: id,
		Updates:   make([]*storage.BuilderChange, 0, 100),
	}

	q := datastore.NewQuery(storage.BuilderChangeKind).
		Ancestor(datastore.KeyForObj(c.Context, &storage.Builder{ID: id})).
		Order("-When").
		Limit(100)
	if err := datastore.GetAll(c.Context, q, &viewModel.Updates); err != nil {
		return err
	}

	templates.MustRender(c.Context, c.Writer, "pages/builder_updates.html", templates.Args{"Model": viewModel})
	return nil
}
