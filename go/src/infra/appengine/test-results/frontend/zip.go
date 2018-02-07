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

	transport, err := auth.GetRPCTransport(c, auth.AsSelf, auth.WithScopes(gs.ReadOnlyScopes...))
	if err != nil {
		return nil, err
	}

	cl, err := gs.NewProdClient(c, transport)
	if err != nil {
		return nil, err
	}

	cloudReader, err := cl.NewReader(gsPath, 0, -1)
	if err != nil {
		return nil, err
	}

	allBytes, err := ioutil.ReadAll(cloudReader)
	if err != nil {
		return nil, err
	}

	bytesReader := bytes.NewReader(allBytes)
	zr, err := zip.NewReader(bytesReader, int64(len(allBytes)))
	if err != nil {
		return nil, err
	}

	for _, f := range zr.File {
		if f.Name == filepath {
			freader, err := f.Open()
			if err != nil {
				return nil, err
			}

			return ioutil.ReadAll(freader)
		}
	}

	return nil, nil
}
