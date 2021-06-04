package query

import (
	"context"
	"text/template"

	"cloud.google.com/go/bigquery"
	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/crosgrep/internal/swarming/utils"
)

type Normalizer interface {
	Normalize() error
}

type Query interface {
	SetClient(client *bigquery.Client)
	Copy() Query
	Bind(ctx context.Context, params Normalizer) error
	Iterator(ctx context.Context) (*bigquery.RowIterator, error)
}

type queryMaker = func(client *bigquery.Client) Query

type TemplateQuery struct {
	bqClient          *bigquery.Client
	template          *template.Template
	instantiatedQuery string
}

func (q *TemplateQuery) SetClient(client *bigquery.Client) {
	q.bqClient = client
}

func (q *TemplateQuery) Copy() Query {
	return &TemplateQuery{
		bqClient:          q.bqClient,
		template:          q.template,
		instantiatedQuery: q.instantiatedQuery,
	}
}

func (q *TemplateQuery) Bind(ctx context.Context, params Normalizer) error {
	if err := params.Normalize(); err != nil {
		return err
	}
	sql, err := utils.TemplateToString(q.template, params)
	if err != nil {
		return err
	}
	q.instantiatedQuery = sql
	return nil
}

func (q *TemplateQuery) Iterator(ctx context.Context) (*bigquery.RowIterator, error) {
	query := q.bqClient.Query(q.instantiatedQuery)
	it, err := query.Read(ctx)
	return it, errors.Annotate(err, "get iterator").Err()
}

func NewQueryMaker(name string, body string) queryMaker {
	baseQuery := &TemplateQuery{
		bqClient:          nil,
		template:          template.Must(template.New(name).Parse(utils.TmplPreamble + body)),
		instantiatedQuery: "",
	}
	return func(client *bigquery.Client) Query {
		newQuery := baseQuery.Copy()
		newQuery.SetClient(client)
		return newQuery
	}
}
