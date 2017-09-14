// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	"fmt"
	"testing"
)

func TestDashboard(t *testing.T) {
	c := gaetesting.TestingContext()
	c = gologger.StdConfig.Use(c)

	w := httptest.NewRecorder()

	dashboard(&router.Context{Context: c, Writer: w, Request: makeGetRequest(), Params: makeParams("path", "/")})

}
