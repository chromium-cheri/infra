package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"infra/statsui/backend/client"
	"infra/statsui/backend/logger"
	"infra/statsui/backend/model"
)

type Handlers struct {
	Log         *logger.Logger
	DataSources *client.DataSourcesClient
}

type ErrorResponse struct {
	Error string `json:"error"`
}

var NotFoundError = errors.New("data source not found")

type ValidationError struct {
	error string
}

func (e ValidationError) Error() string {
	return e.error
}

func (h *Handlers) CreateServMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		if strings.HasPrefix(req.URL.Path, metricsPrefix) {
			h.json(h.metrics)(w, req)
			return
		}
		http.NotFound(w, req)
	})

	return mux
}

type validator func(string, []string) error

var vNotEmpty validator = func(name string, values []string) error {
	if len(values) == 0 {
		return ValidationError{error: fmt.Sprintf("%s cannot be empty", name)}
	}
	return nil
}

var vDatesRegex = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
var vDates validator = func(name string, values []string) error {
	for _, val := range values {
		if !vDatesRegex.Match([]byte(val)) {
			return ValidationError{error: fmt.Sprintf("%s value '%s' must be in YYYY-MM-DD format", name, val)}
		}
	}
	return nil
}

var vPeriod validator = func(name string, values []string) error {
	for _, val := range values {
		if !(val == string(model.Day) || val == model.Week) {
			return ValidationError{error: fmt.Sprintf("%s value '%s' must be 'day' or 'week'", name, val)}
		}
	}
	return nil
}

func validateParams(params map[string][]string, validators map[string][]validator) error {
	for name, list := range validators {
		for _, v := range list {
			if err := v(name, params[name]); err != nil {
				return err
			}
		}
	}
	return nil
}

func (h *Handlers) json(handler func(req *http.Request) (interface{}, error)) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, req *http.Request) {
		logPrefix := fmt.Sprintf("\"%s %s\"", req.Method, req.URL.EscapedPath())
		w.Header().Set("Content-Type", "application/json")
		obj, err := handler(req)
		if err != nil {
			if err == NotFoundError {
				h.Log.Printf("%s 404: %v", logPrefix, err)
				http.NotFound(w, req)
				return
			} else if _, ok := err.(ValidationError); ok {
				h.Log.Printf("%s 400: query(%s) %v", logPrefix, req.URL.RawQuery, err)
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(&ErrorResponse{Error: err.Error()})
				return
			}
			h.Log.Printf("%s 500: %v", logPrefix, err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(&ErrorResponse{Error: err.Error()})
		} else {
			encErr := json.NewEncoder(w).Encode(obj)
			if encErr != nil {
				w.WriteHeader(http.StatusInternalServerError)
				h.Log.Printf("%s 500: encoder error: %v", logPrefix, encErr)
			} else {
				h.Log.Printf("%s 200", logPrefix)
			}
		}
	}
}
