// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bugs

import (
	"fmt"
	"strings"

	mpb "infra/monorailv2/api/v3/api_proto"

	"infra/appengine/weetbix/internal/clustering"
)

const (
	FailureReasonTemplate = `This bug is for all test failures where the primary error message is similar to the following (ignoring numbers and hexadecimal values):
%s

This bug has been automatically filed by Weetbix in response to a cluster of test failures.`

	TestNameTemplate = `This bug is for all test failures with the test name: %s

This bug has been automatically filed by Weetbix in response to a cluster of test failures.`
)

// IssueGenerator generates bugs for failure clusters.
type IssueGenerator struct {
	// reporter is the email address of the user that will be listed as the
	// issue reporter in monorail. This is usually the GAE service account.
	reporter string
}

// NewIssueGenerator initialises a new IssueGenerator.
func NewIssueGenerator(reporter string) *IssueGenerator {
	return &IssueGenerator{
		reporter: reporter,
	}
}

// PrepareNew prepares a new bug based on the given cluster.
func (i *IssueGenerator) PrepareNew(cluster *clustering.Cluster) *mpb.MakeIssueRequest {
	title := cluster.ClusterID
	if cluster.ExampleFailureReason.Valid {
		title = cluster.ExampleFailureReason.StringVal
	}
	return &mpb.MakeIssueRequest{
		// Analysis clusters are currently hardcoded to one project: chromium. We also have
		// no configuration mapping LUCI projects to the monorail projects.
		Parent: "chromium",
		Issue: &mpb.Issue{
			Summary:  fmt.Sprintf("Tests are failing: %v", sanitiseTitle(title, 150)),
			Reporter: i.reporter,
			State:    mpb.IssueContentState_ACTIVE,
			Status:   &mpb.Issue_StatusValue{Status: "Untriaged"},
			Labels: []*mpb.Issue_LabelValue{{
				Label: "Restrict-View-Google",
			}, {
				Label: "Weetbix-Managed",
			}},
		},
		Description: bugDescription(cluster),
		NotifyType:  mpb.NotifyType_NO_NOTIFICATION,
	}
}

// bugDescription returns the description that should be used when creating
// a new bug for the given cluster.
func bugDescription(cluster *clustering.Cluster) string {
	if cluster.ExampleFailureReason.Valid {
		// We should escape the failure reason in future, if monorail is extended to support markdown.
		return fmt.Sprintf(FailureReasonTemplate, cluster.ExampleFailureReason.String())
	} else {
		return fmt.Sprintf(TestNameTemplate, cluster.ClusterID)
	}
}

// sanitiseTitle removes tabs and line breaks from input, replacing them with spaces,
// and truncates the output to the given number of runes.
func sanitiseTitle(input string, maxLength int) string {
	whiteSpaceBefore := false
	count := 0
	var b strings.Builder
	for _, r := range input {
		if r == '\n' || r == '\t' {
			// Tab and line-break are treated as spaces.
			r = ' '
		}
		if r == ' ' && whiteSpaceBefore {
			// Skip duplicate spaces.
			continue
		}
		whiteSpaceBefore = (r == ' ')
		if count >= maxLength-3 {
			b.WriteString("...")
			break
		}
		b.WriteRune(r)
		count++
	}
	return b.String()
}
