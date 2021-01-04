// Copyright 2020 The LUCI Authors.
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

package frontend

import (
	"net/http"
	"strings"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/templates"

	"infra/appengine/arquebus/app/backend"
	"infra/appengine/arquebus/app/util"
)

func issueHistoryPage(c *router.Context) {
	aIDs := []string{}
	for _, v := range c.Request.URL.Query()["assigners"] {
		if v == "" {
			continue
		}
		aIDs = append(aIDs, strings.Split(v, ",")...)
	}
	if len(aIDs) == 0 {
		util.ErrStatus(c, http.StatusBadRequest, "Missing param `assigners`")
		return
	}

	for _, aID := range aIDs {
		switch _, err := backend.GetAssigner(c.Context, aID); err {
		case nil:
		case datastore.ErrNoSuchEntity:
			e := http.StatusNotFound
			util.ErrStatus(c, e, "Assigner(%q) was not found", aID)
			return
		default:
			logging.Errorf(c.Context, "%s", err)
			e := http.StatusInternalServerError
			util.ErrStatus(c, e, "Failed to load Assigner (%q)", aID)
			return
		}
	}
	templates.MustRender(
		c.Context,
		c.Writer,
		"pages/issue_history.html",
		map[string]interface{}{
			"Assigners": aIDs,
		},
	)
}
