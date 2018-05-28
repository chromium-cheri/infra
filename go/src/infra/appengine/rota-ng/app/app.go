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

	"go.chromium.org/luci/appengine/gaemiddleware/standard"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/templates"
)

const jsonFile = ".json"

func handleIndex(ctx *router.Context) {
	templates.MustRender(ctx.Context, ctx.Writer, "pages/index.html", templates.Args{})
}

func handleUpload(ctx *router.Context) {
	if err := ctx.Context.Err(); err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		return
	}
	if ctx.Request.Method == "GET" {
		templates.MustRender(ctx.Context, ctx.Writer, "pages/upload.html", templates.Args{})
		return
	}
	mr, err := ctx.Request.MultipartReader()
	if err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		logging.Errorf(ctx.Context, "ctx.RequestMultipartReader failed: %v", err)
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
			fmt.Fprintln(ctx.Writer, "File:", part.FileName(), "not a json file</br>")
			logging.Errorf(ctx.Context, "File: %q not a json file", part.FileName())
			continue
		}
		if _, err := io.Copy(&buf, part); err != nil {
			fmt.Fprintln(ctx.Writer, "File:", part.FileName(), "failed to Copy:", err, "</br>")
			logging.Errorf(ctx.Context, "File: %q containing: %q failed to Copy: %v", part.FileName(), buf, err)
			continue
		}
		rotaCfg, err := rota.BuildConfigurationFromJSON(buf.Bytes())
		if err != nil {
			logging.Errorf(ctx.Context, "File: %q failed to parse: %v", part.FileName(), err, "</br>")
			http.Error(ctx.Writer, err.Error(), http.StatusBadRequest)
			return
		}
		if err := ds.StoreRota(ctx.Context, rotaCfg); err != nil {
			fmt.Fprintln(ctx.Writer, "File:", part.FileName(), "failed to store:", err, "</br>")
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
	for _, r := range rotas {
		fmt.Fprintln(ctx.Writer, r.Config.Name+"</br>")
	}
}

func init() {
	r := router.New()
	standard.InstallHandlers(r)
	middleware := standard.Base()

	tmw := middleware.Extend(templates.WithTemplates(&templates.Bundle{
		Loader: templates.FileSystemLoader("templates"),
	}))

	r.GET("/", tmw, handleIndex)
	r.GET("/upload", tmw, handleUpload)
	r.POST("/upload", middleware, handleUpload)
	r.GET("/list", middleware, handleList)

	http.DefaultServeMux.Handle("/", r)
}
