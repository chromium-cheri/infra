// Package app sets up the AppEngine routing and handlers.
package app

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"

	"infra/appengine/rota-ng/backend/rota"
	"infra/appengine/rota-ng/backend/store"

	"github.com/kr/pretty"
	"go.chromium.org/luci/appengine/gaemiddleware/standard"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
)

const jsonFile = ".json"

const rootTemplateHTML = `
<html><body>
<form action="upload" method="POST" enctype="multipart/form-data">
Upload File: <input type="file" name="file" multiple ><br>
<input type="submit" name="submit" value="Submit">
</form></body></html>
`

func handleRoot(ctx *router.Context) {
	if err := ctx.Context.Err(); err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Fprint(ctx.Writer, rootTemplateHTML)
}

func handleUpload(ctx *router.Context) {
	if err := ctx.Context.Err(); err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		return
	}
	mr, err := ctx.Request.MultipartReader()
	if err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		return
	}

	ds := store.New()

	for {
		part, err := mr.NextPart()
		if err != nil {
			if err == io.EOF {
				break
			}
			http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
			return
		}
		var buf bytes.Buffer
		if !strings.HasSuffix(part.FileName(), jsonFile) {
			fmt.Fprintln(ctx.Writer, "File:", part.FileName(), "not a json file")
			logging.Errorf(ctx.Context, "File: %q not a json file", part.FileName())
			continue
		}
		if _, err := io.Copy(&buf, part); err != nil {
			fmt.Fprintln(ctx.Writer, "File:", part.FileName(), "failed to Copy:", err)
			logging.Errorf(ctx.Context, "File: %q containing: %q failed to Copy: %v", part.FileName(), buf, err)
			continue
		}
		rotaCfg, err := rota.BuildConfigurationFromJSON(buf.Bytes())
		if err != nil {
			logging.Errorf(ctx.Context, "File: %q failed to parse: %v", part.FileName(), err)
			http.Error(ctx.Writer, err.Error(), http.StatusBadRequest)
			return
		}
		if err := ds.StoreRota(ctx.Context, rotaCfg); err != nil {
			fmt.Fprintln(ctx.Writer, "File:", part.FileName(), "failed to store:", err)
			logging.Errorf(ctx.Context, "File: %q failed to store: %v", part.FileName(), err)
			continue
		}
	}
}

func handleList(ctx *router.Context) {
	ds := store.New()
	rotas, err := ds.FetchRota(ctx.Context, "")
	if err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(ctx.Writer, pretty.Sprint(rotas))
}

func init() {
	r := router.New()
	standard.InstallHandlers(r)
	middleware := standard.Base()

	rootRouter := router.New()
	rootRouter.GET("/", middleware, handleRoot)
	rootRouter.POST("/upload", middleware, handleUpload)
	rootRouter.GET("/list", middleware, handleList)

	http.DefaultServeMux.Handle("/_ah/", r)
	http.DefaultServeMux.Handle("/admin/", r)
	http.DefaultServeMux.Handle("/api/", r)
	http.DefaultServeMux.Handle("/auth/", r)
	http.DefaultServeMux.Handle("/internal/", r)

	http.DefaultServeMux.Handle("/", rootRouter)
}
