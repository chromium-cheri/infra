package span

import (
	"context"

	"cloud.google.com/go/spanner"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/server/span"
)

const bugsTableName = "Bugs"

const (
	projectColumnName           = "Project"
	bugColumnName               = "Bug"
	associatedClusterColumnName = "AssociatedClusterId"
)

// Bug represents a bug tracked by Weetbix.
type Bug struct {
	// The LUCI Project for which this bug is being tracked.
	Project string
	// Bug is the identifier of the bug. For monorail, the scheme is
	// monorail/{monorail_project}/{numeric_id}.
	Bug string
	// AssociatedClusterID is the identifier of the associated failure cluster.
	AssociatedClusterID string
}

// ReadBugs reads all Weetbix managed bugs from the table.
func ReadBugs(ctx context.Context) ([]*Bug, error) {
	columns := []string{
		projectColumnName, bugColumnName, associatedClusterColumnName,
	}
	it := span.Read(ctx, bugsTableName, spanner.AllKeys(), columns)
	var bugs []*Bug
	err := it.Do(func(r *spanner.Row) error {
		var project, bugName, associatedClusterID string
		if err := r.Columns(&project, &bugName, &associatedClusterID); err != nil {
			return errors.Annotate(err, "read bug row").Err()
		}
		bug := &Bug{
			Project:             project,
			Bug:                 bugName,
			AssociatedClusterID: associatedClusterID,
		}
		bugs = append(bugs, bug)
		return nil
	})
	if err != nil {
		return nil, errors.Annotate(err, "query all bugs").Err()
	}
	return bugs, nil
}
