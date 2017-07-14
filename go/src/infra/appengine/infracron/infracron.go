// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package infracron

import (
	"net/http"
	"strings"

	"golang.org/x/net/context"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/dataflow/v1b3"
	"google.golang.org/api/googleapi"
	"google.golang.org/appengine"
	"google.golang.org/appengine/log"
)

const dataflowEventsTemplatesPath = "gs://dataflow-chrome-infra-events/templates"
const eventsProject = "chrome-infra-events"

func init() {
	http.HandleFunc("/dataflow/cq_attempts", cqAttempts)
}

func executeDataflowTemplate(ctx context.Context, project string, cjftr *dataflow.CreateJobFromTemplateRequest) int {
	ts := google.AppEngineTokenSource(ctx, dataflow.CloudPlatformScope)
	c := oauth2.NewClient(ctx, ts)

	svc, err := dataflow.New(c)
	if err != nil {
		log.Errorf(ctx, err.Error())
		return http.StatusInternalServerError
	}

	// "_" are not allowed in JobNames
	cjftr.JobName = strings.Replace(cjftr.JobName, "_", "-", -1)

	resp, err := svc.Projects.Templates.Create(project, cjftr).Context(ctx).Do()
	if err != nil {
		log.Errorf(ctx, err.Error())
		return err.(*googleapi.Error).Code
	}
	return resp.ServerResponse.HTTPStatusCode
}

func cqAttempts(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	templateName := "cq_attempts"
	cjftr := dataflow.CreateJobFromTemplateRequest{
		JobName: templateName,
		GcsPath: dataflowEventsTemplatesPath + "/" + templateName,
	}
	w.WriteHeader(executeDataflowTemplate(ctx, eventsProject, &cjftr))
}
