// Copyright 2018 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package bugs

import (
	"infra/monorail"

	"golang.org/x/net/context"

	"go.chromium.org/luci/common/errors"

	"infra/appengine/luci-migration/storage"
)

// GetStatus gets the status of the bug associated with the given builder.
func GetStatus(c context.Context, client ClientFactory, builder *storage.Builder) (string, error) {
	req := &monorail.GetIssueRequest{
		Issue: &monorail.IssueRef{
			ProjectId: builder.IssueID.Project,
			IssueId:   int32(builder.IssueID.ID),
		},
	}

	issue, err := client(builder.IssueID.Hostname).GetIssue(c, req)
	if err != nil {
		return "", errors.Annotate(err, "GetIssue RPC failed").Err()
	}
	return issue.GetStatus(), nil
}
