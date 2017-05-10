// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package migration

import (
	"bytes"
	"fmt"
	"infra/monorail"
	"net/url"
	"strings"
	"text/template"
	"unicode"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/common/errors"
)

const (
	monorailProject         = "chromium"
	signatureIssueLabelProd = "Via-Luci-Migration"
	signatureIssueLabelDev  = "Via-Luci-Migration-Dev"
	issueStatusUntriaged    = "Untriaged"
)

var builderBugDescriptionTmpl = template.Must(
	template.New("").
		Funcs(template.FuncMap{
			"pathEscape": func(s string) string {
				// cannot use url.PathEscape because AppEngine is no Go 1.6
				u := url.URL{Path: s}
				return u.EscapedPath()
			},
		}).
		Parse(strings.TrimSpace(`
Migrate builder {{.ID}} to LUCI.

Buildbot: {{.BuildbotURL}}
LUCI: https://ci.chromium.org/buildbucket/{{.LUCIBuildbucketBucket|pathEscape}}/{{.LUCIBuildbucketBuilder|pathEscape}}

I will be posting updates on changes of the migration status.
For the latest status, see
https://luci-migration.appspot.com/masters/{{.ID.Master|pathEscape}}/builders/{{.ID.Builder|pathEscape}}
`)))

// createBuilderBug creates a Monorail issue to migrate the builder to LUCI.
func createBuilderBug(c context.Context, client monorail.MonorailClient, builder *builder) (issueID int, err error) {
	descBuf := &bytes.Buffer{}
	if err := builderBugDescriptionTmpl.Execute(descBuf, builder); err != nil {
		return 0, errors.Annotate(err).Reason("could not execute description template").Err()
	}

	// excludes invalid chars from a label, like Monorail server does.
	excludeInvalid := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsDigit(r) || unicode.IsLetter(r) || r == '.' || r == '_' {
				return r
			}
			return -1
		}, s)
	}

	sig := signatureIssueLabelProd
	if isDevInstance(c) {
		sig = signatureIssueLabelDev
	}
	res, err := client.InsertIssue(c, &monorail.InsertIssueRequest{
		ProjectId: monorailProject,
		Issue: &monorail.Issue{
			Status:      issueStatusUntriaged,
			Summary:     fmt.Sprintf("Migrate %s to LUCI", builder.ID.Builder),
			Description: descBuf.String(),
			Labels: []string{
				sig,
				"Master-" + excludeInvalid(builder.ID.Master),
				"Builder-" + excludeInvalid(builder.ID.Builder),
			},
		},
	})
	if err != nil {
		return 0, errors.Annotate(err).Reason("RPC failed").Err()
	}

	return int(res.Issue.Id), nil
}
