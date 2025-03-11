// package fetcher
package fetcher

import (
	"context"
	"fmt"

	"cloud.google.com/go/bigquery"
	"go.chromium.org/infra/fleet_pipeline/internal/pipelinedata"
	"google.golang.org/api/iterator"
)

// Fetcher defines an interface for fetching PipelineTable data.
type Fetcher interface {
	Fetch(context.Context) (*pipelinedata.Table, error)
}

type Bigquery struct {
	ProjectID string
	Query     string
}

func NewBigquery(projectID, query string) *Bigquery {
	return &Bigquery{
		ProjectID: projectID,
		Query:     query,
	}
}

func (f *Bigquery) Fetch(ctx context.Context) (*pipelinedata.Table, error) {
	client, err := bigquery.NewClient(ctx, f.ProjectID)

	if err != nil {
		return nil, fmt.Errorf("bigquery fetcher (%v): %w", f, err)
	}
	defer client.Close()

	query := client.Query(f.Query)
	it, err := query.Read(ctx)
	if err != nil {
		return nil, fmt.Errorf("bigquery fetcher (%v): %w", f, err)
	}

	schema := it.Schema
	columns := make([]string, len(schema))
	for i, field := range schema {
		columns[i] = field.Name
	}

	table := pipelinedata.NewTable(columns)

	for {
		var row map[string]bigquery.Value
		err := it.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("bigquery fetcher (%v): %w", f, err)
		}

		convertedRow := make(map[string]interface{})
		for col, val := range row {
			convertedRow[col] = val
		}

		if err := table.AddRow(convertedRow); err != nil {
			return nil, fmt.Errorf("bigquery fetcher (%v): %w", f, err)
		}
	}

	return table, nil
}
