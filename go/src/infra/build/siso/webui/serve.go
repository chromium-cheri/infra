// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package webui implements siso webui.
package webui

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"text/template"

	"golang.org/x/exp/maps" // TODO(b/349287453): switch to go 1.23 maps

	"infra/build/siso/build"
)

//go:embed *.html *.css
var content embed.FS

const DefaultItemsPerPage = 100

type outdirInfo struct {
	buildMetrics []build.StepMetric
	stepMetrics  map[string]build.StepMetric
	ruleCounts   map[string]int
	actionCounts map[string]int
}

func loadOutdirInfo(outdirPath string) (*outdirInfo, error) {
	var err error
	metricsPath := path.Join(outdirPath, "siso_metrics.json")

	f, err := os.Open(metricsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read metrics: %w", err)
	}
	defer func() {
		if e := f.Close(); e != nil {
			err = fmt.Errorf("failed to close metrics: %w", err)
		}
	}()

	outdirInfo := &outdirInfo{
		buildMetrics: []build.StepMetric{},
		stepMetrics:  make(map[string]build.StepMetric),
		ruleCounts:   make(map[string]int),
		actionCounts: make(map[string]int),
	}

	d := json.NewDecoder(f)
	for {
		var m build.StepMetric
		err := d.Decode(&m)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse error in %s:%d: %w", metricsPath, d.InputOffset(), err)
		}
		if len(m.BuildID) > 0 {
			outdirInfo.buildMetrics = append(outdirInfo.buildMetrics, m)
		} else if len(m.StepID) > 0 {
			if _, ok := outdirInfo.stepMetrics[m.StepID]; ok {
				return nil, fmt.Errorf("duplicate step id found %s", m.StepID)
			}
			outdirInfo.stepMetrics[m.StepID] = m
		} else {
			return nil, fmt.Errorf("unexpected metric found %v", m)
		}
	}

	for _, metric := range outdirInfo.stepMetrics {
		if len(metric.Action) > 0 {
			outdirInfo.actionCounts[metric.Action]++
		}
	}
	for _, metric := range outdirInfo.stepMetrics {
		if len(metric.Rule) > 0 {
			outdirInfo.ruleCounts[metric.Rule]++
		}
	}

	return outdirInfo, err
}

func Serve(localDevelopment bool, port int, outdir string) int {
	// Prepare templates.
	// TODO(b/349287453): don't recompile templates every time if using embedded fs.
	fs := fs.FS(content)
	if localDevelopment {
		fs = os.DirFS("webui/")
	}

	// Read metrics.
	// TODO(b/349287453): support multiple outdirs.
	metrics, err := loadOutdirInfo(outdir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load outdir: %v", err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/steps/", http.StatusTemporaryRedirect)
	})

	http.HandleFunc("POST /steps/{id}/recall/", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles(
			"webui/base.html",
			"webui/_recall.html",
		)
		if err != nil {
			fmt.Fprintf(w, "failed to parse templates: %s\n", err)
			return
		}

		metric, ok := metrics.stepMetrics[r.PathValue("id")]
		if !ok {
			http.NotFound(w, r)
			return
		}

		err = tmpl.ExecuteTemplate(w, "base", map[string]string{
			"step_id":        metric.StepID,
			"digest":         metric.Digest,
			"project":        r.FormValue("project"),
			"reapi_instance": r.FormValue("reapi_instance"),
		})
		if err != nil {
			fmt.Fprintf(w, "failed to execute template: %s\n", err)
		}
	})

	http.HandleFunc("/steps/{id}/", func(w http.ResponseWriter, r *http.Request) {
		templates := []string{"base.html", "_step.html"}
		tmpl, err := template.ParseFS(fs, templates...)
		if err != nil {
			fmt.Fprintf(w, "failed to parse templates: %s\n", err)
			return
		}

		metric, ok := metrics.stepMetrics[r.PathValue("id")]
		if !ok {
			http.NotFound(w, r)
			return
		}

		var asMap map[string]any
		asJSON, err := json.Marshal(metric)
		if err != nil {
			// TODO(b/349287453): proper error handling.
			fmt.Fprintf(w, "failed to marshal metrics: %v\n", err)
		}
		err = json.Unmarshal(asJSON, &asMap)
		if err != nil {
			// TODO(b/349287453): proper error handling.
			fmt.Fprintf(w, "failed to unmarshal metrics: %v\n", err)
		}

		err = tmpl.ExecuteTemplate(w, "base", asMap)
		if err != nil {
			fmt.Fprintf(w, "failed to execute template: %v\n", err)
		}
	})

	http.HandleFunc("/steps/", func(w http.ResponseWriter, r *http.Request) {
		templates := []string{"base.html", "_steps.html"}
		tmpl, err := template.New("steps").Funcs(template.FuncMap{
			"currentURLHasParam": func(key string, value string) bool {
				q := r.URL.Query()
				if values, ok := q[key]; ok {
					return slices.Contains(values, value)
				}
				return false
			},
		}).ParseFS(fs, templates...)
		if err != nil {
			fmt.Fprintf(w, "failed to parse templates: %s\n", err)
			return
		}

		actionsWanted := r.URL.Query()["action"]
		rulesWanted := r.URL.Query()["rule"]
		outputSearch := r.URL.Query().Get("q")

		filteredSteps := maps.Values(metrics.stepMetrics)
		if len(actionsWanted) > 0 || len(rulesWanted) > 0 || len(outputSearch) > 0 {
			// Need to clone metrics otherwise deletes will propagate to the cached metrics.
			filteredSteps = slices.Clone(filteredSteps)
			filteredSteps = slices.DeleteFunc(filteredSteps, func(m build.StepMetric) bool {
				shouldDelete := false
				// Perform filtering only if filters are set for that field.
				if len(actionsWanted) > 0 {
					if !slices.Contains(actionsWanted, m.Action) {
						shouldDelete = true
					}
				}
				if len(rulesWanted) > 0 {
					if !slices.Contains(rulesWanted, m.Rule) {
						shouldDelete = true
					}
				}
				if len(outputSearch) > 0 {
					if !strings.Contains(m.Output, outputSearch) {
						shouldDelete = true
					}
				}
				return shouldDelete
			})
		}

		itemsLen := len(filteredSteps)
		itemsPerPage, err := strconv.Atoi(r.URL.Query().Get("items_per_page"))
		if err != nil {
			itemsPerPage = DefaultItemsPerPage
		}
		requestedPage, err := strconv.Atoi(r.URL.Query().Get("page"))
		if err != nil {
			requestedPage = 0
		}
		pageCount := len(filteredSteps) / itemsPerPage
		if len(filteredSteps)%itemsPerPage > 0 {
			pageCount++
		}

		pageFirst := 0
		pageLast := pageCount - 1
		pageIndex := max(0, min(requestedPage, pageLast))
		pageNext := min(pageIndex+1, pageLast)
		pagePrev := max(0, pageIndex-1)
		itemsFirst := pageIndex * itemsPerPage
		itemsLast := max(0, min(itemsFirst+itemsPerPage, itemsLen)-1)
		subset := filteredSteps[itemsFirst:itemsLast]

		data := map[string]any{
			"subset":        subset,
			"output_search": outputSearch,
			"page":          requestedPage,
			"page_index":    pageIndex,
			"page_first":    pageFirst,
			"page_next":     pageNext,
			"page_prev":     pagePrev,
			"page_last":     pageLast,
			"page_count":    pageCount,
			"items_first":   itemsFirst + 1,
			"items_last":    itemsLast + 1,
			"items_len":     len(filteredSteps),
			"action_counts": metrics.actionCounts,
			"rule_counts":   metrics.ruleCounts,
		}
		err = tmpl.ExecuteTemplate(w, "base", data)
		if err != nil {
			fmt.Fprintf(w, "failed to execute template: %s\n", err)
		}
	})

	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, fs, "style.css")
	})

	fmt.Printf("listening on http://localhost:%d/...\n", port)
	err = http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("server closed\n")
	} else if err != nil {
		fmt.Printf("error starting server: %s\n", err)
		return 1
	}
	return 0
}
