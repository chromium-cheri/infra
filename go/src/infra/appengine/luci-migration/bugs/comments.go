// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bugs

import (
	"bytes"
	"infra/monorail"
	"net/http"
	"net/url"
	"strings"
	"text/template"

	"golang.org/x/net/context"

	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/common/errors"

	"infra/appengine/luci-migration/storage"
)

var statusChangedTmpl = template.Must(template.New("").
	Funcs(template.FuncMap{
		"pathEscape": func(s string) string {
			// cannot use url.PathEscape because AppEngine is on Go 1.6
			u := url.URL{Path: s}
			return u.EscapedPath()
		},
	}).
	Parse(strings.TrimSpace(`
Status changed to "{.Builder.Migration.Status}}"
Current correctness: "{.Builder.Migration.Correctness | percent}}"
Current speed: "{.Builder.Migration.Speed | percent}}"
For the latest status, see https://{{.Hostname}}/masters/{{.Builder.ID.Master|pathEscape}}/builders/{{.Builder.ID.Builder|pathEscape}}
`)))

func PostComment(c context.Context, httpClient *http.Client, builder *storage.Builder) error {
	tmplArgs := map[string]interface{}{
		"Builder":  builder,
		"Hostname": info.DefaultVersionHostname(c),
	}
	contentBuf := &bytes.Buffer{}
	if err := statusChangedTmpl.Execute(contentBuf, tmplArgs); err != nil {
		return errors.Annotate(err, "could not execute comment template").Err()
	}

	label := ""
	switch builder.Migration.Status {
	case storage.StatusLUCIWAI:
		label = "MigrationStatus-WAI"
	case storage.StatusLUCINotWAI, storage.StatusInsufficientData:
		label = "-MigrationStatus-WAI"
	}

	req := &monorail.InsertCommentRequest{
		Issue: &monorail.IssueRef{
			ProjectId: builder.IssueID.Project,
			IssueId:   int32(builder.IssueID.ID),
		},
		Comment: &monorail.InsertCommentRequest_Comment{
			Content: contentBuf.String(),
			Updates: &monorail.Update{
				Labels: []string{label},
			},
		},
	}

	_, err := NewClient(httpClient, builder.IssueID.Hostname).InsertComment(c, req)
	if err != nil {
		return errors.Annotate(err, "InsertComment RPC failed").Err()
	}
	return nil

}
