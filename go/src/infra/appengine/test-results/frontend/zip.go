package frontend

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io/ioutil"
	"strings"

	"golang.org/x/net/context"

	"go.chromium.org/gae/service/memcache"
	"go.chromium.org/luci/common/gcloud/gs"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/router"
)

// getZipHandler handles a request to get a file from a zip archive.
func getZipHandler(ctx *router.Context) {
	c, w, r, p := ctx.Context, ctx.Writer, ctx.Request, ctx.Params

	filepath := strings.Trim(p.ByName("filepath"), "/")

	contents, err := getZipFile(c, p.ByName("builder"), p.ByName("buildnum"), filepath)
	if err != nil {
		panic(err)
	}

	if contents == nil {
		w.Write([]byte(fmt.Sprintf("%s not found", r.URL.Path)))
		w.WriteHeader(404)
		return
	}

	w.Write(contents)
	w.WriteHeader(200)
}

// getZipFile retrieves a file from a layout test archive for a build number from a builder.
func getZipFile(c context.Context, builder, buildNum, filepath string) ([]byte, error) {
	gsPath := gs.Path(fmt.Sprintf("gs://chromium-layout-test-archives/%s/%s/layout-test-results.zip", builder, buildNum))
	memcacheKey := fmt.Sprintf("%s/%s", string(gsPath), filepath)
	itm := memcache.NewItem(c, memcacheKey)

	memErr := memcache.Get(c, itm)
	if memErr != memcache.ErrCacheMiss && memErr != nil {
		return nil, memErr
	}
	if memErr == memcache.ErrCacheMiss {
		logging.Warningf(c, "cache miss %s", memcacheKey)
		transport, err := auth.GetRPCTransport(c, auth.AsSelf, auth.WithScopes(gs.ReadOnlyScopes...))
		if err != nil {
			return nil, err
		}

		cl, err := gs.NewProdClient(c, transport)
		if err != nil {
			return nil, err
		}

		rc, err := cl.NewReader(gsPath, 0, -1)
		if err != nil {
			return nil, err
		}

		ab, err := ioutil.ReadAll(rc)
		if err != nil {
			return nil, err
		}

		RA := bytes.NewReader(ab)
		zr, err := zip.NewReader(RA, int64(len(ab)))
		if err != nil {
			return nil, err
		}

		for _, f := range zr.File {
			if f.Name == filepath {
				freader, err := f.Open()
				if err != nil {
					return nil, err
				}

				contents, err := ioutil.ReadAll(freader)
				if err != nil {
					return nil, err
				}
				itm.SetValue(contents)
				// Memcache item size limit is 1 MB.
				// See https://cloud.google.com/appengine/docs/standard/python/memcache/#limits
				if len(contents) < 1000000 {
					err = memcache.Set(c, itm)
					if err != nil {
						return nil, err
					}
				}
			}
		}
	}

	return itm.Value(), nil
}
