package handler

import (
	"errors"
	"net/http"
	"strings"

	"infra/statsui/backend/client"
	"infra/statsui/backend/model"
)

type MetricsResponse struct {
	Sections map[string][]*model.Metric `json:"sections"`
}

const metricsPrefix = "/api/metrics/"

func (h *Handlers) metrics(req *http.Request) (interface{}, error) {
	dataSource := strings.TrimPrefix(req.URL.Path, metricsPrefix)
	if err := validateParams(req.URL.Query(), map[string][]validator{
		"period": {vNotEmpty, vPeriod},
		"date":   {vNotEmpty, vDates},
		"metric": {vNotEmpty},
	}); err != nil {
		return nil, err
	}
	period := model.Period(req.URL.Query()["period"][0])
	dates := req.URL.Query()["date"]
	metrics := req.URL.Query()["metric"]
	h.Log.Debugf("Get Metrics %v for dates %v", metrics, dates)
	groups, err := h.DataSources.GetMetrics(req.Context(), dataSource, period, dates, metrics)
	if err != nil {
		if errors.Is(err, client.DataSourceNotFound) {
			return nil, NotFoundError
		} else if errors.Is(err, client.PeriodNotAvailable) {
			return nil, ValidationError{error: err.Error()}
		}
		return nil, err
	}
	return MetricsResponse{Sections: groups}, nil
}
