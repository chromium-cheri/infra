// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"slices"
	"strconv"
)

const DefaultItemsPerPage = 100

var metricsPathFlag = flag.String("metrics", "", "path to siso_metrics.json")

func main() {
	flag.Parse()

	b, err := os.ReadFile(*metricsPathFlag)
	if err != nil {
		fmt.Printf("failed to read metrics: %s\n", err)
		os.Exit(1)
	}
	b = bytes.Replace(b, []byte("\n"), []byte(","), -1)
	b = append([]byte{'['}, b...)
	if b[len(b)-1] == ',' {
		b = b[:len(b)-1]
	}
	b = append(b, ']')
	var metrics []any
	err = json.Unmarshal(b, &metrics)
	if err != nil {
		fmt.Printf("failed to unmarshal metrics: %s\n", err)
		os.Exit(1)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/steps/", http.StatusTemporaryRedirect)
	})

	http.HandleFunc("/steps/{id}/", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles(
			"base.html",
			"_step.html",
		)
		if err != nil {
			fmt.Fprintf(w, "failed to parse templates: %s\n", err)
			return
		}

		// TODO: send 404 if missing
		step := slices.IndexFunc(metrics, func(m any) bool {
			if m, _ := m.(map[string]any); m != nil {
				if s, _ := m["step_id"].(string); s != "" {
					return s == r.PathValue("id")
				}
			}
			return false
		})

		tmpl.ExecuteTemplate(w, "base", metrics[step])
	})

	http.HandleFunc("/steps/", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles(
			"base.html",
			"_steps.html",
		)
		if err != nil {
			fmt.Fprintf(w, "failed to parse templates: %s\n", err)
			return
		}

		items_len := len(metrics)
		items_per_page, err := strconv.Atoi(r.URL.Query().Get("items_per_page"))
		if err != nil {
			items_per_page = DefaultItemsPerPage
		}
		requested_page, err := strconv.Atoi(r.URL.Query().Get("page"))
		if err != nil {
			requested_page = 0
		}
		page_count := len(metrics) / items_per_page
		if len(metrics)%items_per_page > 0 {
			page_count++
		}

		page_first := 0
		page_last := page_count - 1
		page_index := max(0, min(requested_page, page_last))
		page_next := min(page_index+1, page_last)
		page_prev := max(0, page_index-1)
		items_first := page_index * items_per_page
		items_last := min(items_first+items_per_page, items_len) - 1
		subset := metrics[items_first:items_last]

		data := map[string]any{
			"subset":      subset,
			"page_index":  page_index,
			"page_first":  page_first,
			"page_next":   page_next,
			"page_prev":   page_prev,
			"page_last":   page_last,
			"page_count":  page_count,
			"items_first": items_first + 1,
			"items_last":  items_last + 1,
			"items_len":   len(metrics),
		}
		tmpl.ExecuteTemplate(w, "base", data)
	})

	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "style.css")
	})

	fmt.Println("listening on http://localhost:8080/...")
	err = http.ListenAndServe(":8080", nil)
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("server closed\n")
	} else if err != nil {
		fmt.Printf("error starting server: %s\n", err)
		os.Exit(1)
	}
}
