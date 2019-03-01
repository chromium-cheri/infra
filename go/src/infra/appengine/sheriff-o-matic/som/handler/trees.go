// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package handler

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/context"

	"infra/appengine/sheriff-o-matic/som/model"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/appengine/gaeauth/server/gaesigner"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
)

// GetTrees retrieves all trees from the DataStore.
func GetTrees(c context.Context) ([]byte, error) {
	q := datastore.NewQuery("Tree")
	trees := []*model.Tree{}
	err := datastore.GetAll(c, q, &trees)
	if err != nil {
		return nil, err
	}
	bytes, err := json.Marshal(trees)
	if err != nil {
		return nil, err
	}
	return bytes, nil
}

// GetTreeLogoHandler returns a signed URL to an image asset hosted on GCS.
func GetTreeLogoHandler(ctx *router.Context) {
	c, w := ctx.Context, ctx.Writer

	sa, err := info.ServiceAccount(c)
	if err != nil {
		logging.Errorf(c, "failed to get service account: %v", err)
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		return
	}

	getTreeLogo(ctx, sa, gaesigner.Signer{})
}

type signer interface {
	SignBytes(c context.Context, b []byte) (string, []byte, error)
}

func getTreeLogo(ctx *router.Context, sa string, sign signer) {
	c, w, r, p := ctx.Context, ctx.Writer, ctx.Request, ctx.Params
	tree := p.ByName("tree")
	resource := fmt.Sprintf("/%s.appspot.com/logos/%s.png", info.AppID(c), tree)
	expStr := fmt.Sprintf("%d", time.Now().Add(10*time.Minute).Unix())
	sl := []string{
		"GET",
		"", // Optional MD5, which we don't have.
		"", // Content type, ommitted because it breaks the signature.
		expStr,
		resource,
	}
	unsigned := strings.Join(sl, "\n")
	_, b, err := sign.SignBytes(c, []byte(unsigned))
	if err != nil {
		logging.Errorf(c, "failed to sign bytes: %v", err)
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		return
	}
	sig := base64.StdEncoding.EncodeToString(b)
	params := url.Values{
		"GoogleAccessId": {sa},
		"Expires":        {expStr},
		"Signature":      {sig},
	}

	signedURL := fmt.Sprintf("https://storage.googleapis.com%s?%s", resource, params.Encode())
	http.Redirect(w, r, signedURL, http.StatusFound)
}

// TODO: Replace this hard-coded list with a config file of some sort.
func getTrees() map[string]*model.BuildBucketTree {
	/*
	   	Current chromium gatekeeper_trees.json entry:
	   	"chromium": {
	           "build-db": "waterfall_build_db.json",
	           "masters": {
	               "https://build.chromium.org/p/chromium": ["*"],
	               "https://build.chromium.org/p/chromium.chromiumos": ["*"],
	               "https://build.chromium.org/p/chromium.gpu": ["*"],
	               "https://build.chromium.org/p/chromium.linux": ["*"],
	               "https://build.chromium.org/p/chromium.mac": ["*"],
	               "https://build.chromium.org/p/chromium.memory": ["*"],
	               "https://build.chromium.org/p/chromium.webkit": ["*"],
	               "https://build.chromium.org/p/chromium.win": ["*"]
	           },
	           "open-tree": true,
	           "password-file": "/creds/gatekeeper/chromium_status_password",
	           "revision-properties": "got_revision_cp",
	           "set-status": true,
	           "status-url": "https://chromium-status.appspot.com",
	           "track-revisions": true
	   		},

	   		and this json blob should cover builders from all of those masters.
	*/
	const treeJSON = `
{
  "trees": [
    {
      "tree_name": "chromium",
      "tree_builders": [
        {
          "project": "chromium",
          "bucket": "ci",
          "builders": [
						"android-dbg",
          	"android-rel",
          	"linux-dbg",
          	"linux-rel",
            "mac-dbg",
						"mac-rel",
						"win-dbg",
						"win-rel",
						"win32-rel",
						"WebKit Win10",
						"Win 7 Tests x64 (1)",
						"Win Builder",
						"Win Builder (dbg)",
						"Win x64 Builder",
						"Win x64 Builder (dbg)",
						"Win10 Tests x64",
						"Win10 Tests x64 (dbg)",
						"Win7 (32) Tests",
						"Win7 Tests (1)",
						"Win7 Tests (dbg)(1)",
						"Windows deterministic",
						"Mac Builder",
						"Mac10.10 Tests",
						"Mac10.11 Tests",
						"Mac10.12 Tests",
						"Mac10.13 Tests",
						"Mac Builder (dbg)",
						"Mac10.13 Tests (dbg)",
						"ios-device",
						"ios-simulator",
						"ios-simulator-full-configs",
						"ios-device-xcode-clang",
						"ios-simulator-xcode-clang",
				 		"ios-uirefresh-simulator",
				 		"ios-webview",
				 		"ios-slimnav",
						"WebKit Mac10.13 (retina)",
						"Linux Builder",
						"Linux Tests",
						"linux-gcc-rel",
						"linux-xenial-rel",
						"linux-jumbo-rel",
						"Linux Builder (dbg)(32)",
						"Linux Builder (dbg)",
						"Linux Tests (dbg)(1)(32)",
						"Linux Tests (dbg)(1)",
						"Deterministic Linux (dbg)",
						"Deterministic Linux",
						"Leak Detection Linux",
						"Cast Linux",
						"Cast Audio Linux",
						"fuchsia-arm64-cast",
						"fuchsia-x64-cast",
						"Fuchsia ARM64",
						"Fuchsia x64",
						"linux-ozone-rel",
						"Linux ChromiumOS Full",
						"linux-chromeos-rel",
						"linux-chromeos-dbg",
						"chromeos-amd64-generic-cfi-thin-lto-rel",
						"chromeos-amd64-generic-rel",
						"chromeos-daisy-rel",
						"chromeos-kevin-rel",
						"chromeos-amd64-generic-google-rel",
						"Google Chrome ChromeOS",
						"Google Chrome Win",
						"Google Chrome Linux x64",
						"Google Chrome Mac",
						"win-asan",
						"Mac ASan 64 Builder",
						"Mac ASan 64 Tests (1)",
						"Linux TSan Builder",
						"Linux TSan Tests",
						"Linux ASan LSan Builder",
						"Linux ASan LSan Tests (1)",
						"Linux ASan Tests (sandboxed)", 
						"Linux MSan Builder",
						"Linux MSan Tests",
						"Linux CFI",
						"WebKit Linux Trusty ASan",
						"WebKit Linux Trusty MSan",
						"WebKit Linux Trusty Leak",
						"Linux Chromium OS ASan LSan Builder",
						"Linux Chromium OS ASan LSan Tests (1)",
						"Linux ChromiumOS MSan Builder",
						"Linux ChromiumOS MSan Tests",
						"Android CFI",
						"GPU Win Builder",
						"GPU Win Builder (dbg)",
						"Win10 Debug (NVIDIA)",
						"Win10 Release (NVIDIA)",
						"GPU Mac Builder",
						"GPU Mac Builder (dbg)",
						"Mac Debug (Intel)",
						"Mac Release (Intel)",
						"Mac Retina Debug (AMD)",
						"Mac Retina Release (AMD)",
						"GPU Linux Builder",
						"GPU Linux Builder (dbg)",
						"Linux Debug (NVIDIA)",
						"Linux Release (NVIDIA)",
						"Android Release (Nexus 5X)"
					]
        }
      ]
    }
  ]
}
`
	cfg := &struct {
		Trees []*model.BuildBucketTree `json:"trees"`
	}{}
	err := json.Unmarshal([]byte(treeJSON), cfg)
	if err != nil {
		panic(err.Error())
	}
	fmt.Printf("cfg: %+v\n\n\n", cfg)
	ret := map[string]*model.BuildBucketTree{}
	for _, tcfg := range cfg.Trees {
		ret[tcfg.TreeName] = tcfg
	}
	return ret
}
