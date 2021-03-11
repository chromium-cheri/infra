package client

import (
	"context"
	"errors"
	"math/big"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/civil"
	"google.golang.org/api/iterator"
	"infra/statsui/backend/conf"
	"infra/statsui/backend/logger"
	"infra/statsui/backend/model"
)

type DataSourcesClient struct {
	Log    *logger.Logger
	Client *bigquery.Client

	Config map[string]conf.DataSourceConfig
}

var DataSourceNotFound = errors.New("data source not found")
var PeriodNotAvailable = errors.New("period not available")

func bqToDateArray(dates []string) ([]civil.Date, error) {
	ret := make([]civil.Date, 0, len(dates))
	for _, date := range dates {
		d, err := civil.ParseDate(date)
		if err != nil {
			return nil, err
		}
		ret = append(ret, d)
	}
	return ret, nil
}

func (c *DataSourcesClient) GetMetrics(ctx context.Context, dataSource string, period model.Period, dates []string, metrics []string) (map[string][]*model.Metric, error) {
	if _, exists := c.Config[dataSource]; !exists {
		return nil, DataSourceNotFound
	}
	if _, exists := c.Config[dataSource].Queries[period]; !exists {
		return nil, PeriodNotAvailable
	}
	type LabelValue struct {
		Label string
		Value *big.Rat
	}
	type Row struct {
		Date      civil.Date
		Section   string
		Metric    string
		Value     *big.Rat
		Aggregate []LabelValue
	}
	q := c.Client.Query(c.Config[dataSource].Queries[period])
	bqDates, err := bqToDateArray(dates)
	if err != nil {
		return nil, err
	}
	q.Parameters = []bigquery.QueryParameter{
		{Name: "dates", Value: bqDates},
		{Name: "metrics", Value: metrics},
	}
	it, err := q.Read(ctx)
	if err != nil {
		return nil, err
	}
	data := make(map[string]map[string]*model.Metric)
	for {
		var row Row
		err := it.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		section, ok := data[row.Section]
		if !ok {
			section = make(map[string]*model.Metric)
			data[row.Section] = section
		}
		metric, ok := section[row.Metric]
		if !ok {
			metric = &model.Metric{
				Name:     row.Metric,
				Data:     make(model.DataSet),
				Sections: make(map[string]model.DataSet),
			}
			section[metric.Name] = metric
		}
		if row.Aggregate != nil {
			for _, val := range row.Aggregate {
				data, ok := metric.Sections[val.Label]
				if !ok {
					data = make(model.DataSet)
					metric.Sections[val.Label] = data
				}
				f32, _ := val.Value.Float32()
				data[row.Date.String()] = f32
			}
		} else if row.Value != nil {
			f32, _ := row.Value.Float32()
			metric.Data[row.Date.String()] = f32
		}
	}

	ret := make(map[string][]*model.Metric)
	for sectionName, m := range data {
		for _, metric := range m {
			ret[sectionName] = append(ret[sectionName], metric)
		}
	}

	return ret, nil
}
