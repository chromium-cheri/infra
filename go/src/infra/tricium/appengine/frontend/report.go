// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"net/http"

	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/templates"
)

// reportPageHandler renders the report page.
func reportPageHandler(ctx *router.Context) {
	c, w := ctx.Context, ctx.Writer
	templates.MustRender(c, w, "pages/report.html", map[string]interface{}{})
	w.WriteHeader(http.StatusOK)
}
