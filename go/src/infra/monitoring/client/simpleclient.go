package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/luci/luci-go/common/logging"
	"golang.org/x/net/context"
)

type simpleClient struct {
	Host   string
	Client *http.Client
}

func (sc *simpleClient) attemptReq(ctx context.Context, r *http.Request, v interface{}) (bool, int, int64, error) {
	r.Header.Set("User-Agent", "Go-http-client/1.1 infra/monitoring/client")
	client, err := getAsSelfOAuthClient(ctx)
	if err != nil {
		return false, 0, 0, err
	}

	resp, err := client.Do(r)
	if err != nil {
		logging.Errorf(ctx, "error: %q, possibly retrying.", err.Error())
		return false, 0, 0, err
	}
	defer resp.Body.Close()
	status := resp.StatusCode
	if status != http.StatusOK {
		return false, status, 0, fmt.Errorf("Bad response code: %v", status)
	}

	if err = json.NewDecoder(resp.Body).Decode(v); err != nil {
		logging.Errorf(ctx, "Error decoding response: %v", err)
		return false, status, 0, err
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	expected := "application/json"
	if !strings.HasPrefix(ct, expected) {
		err = fmt.Errorf("unexpected Content-Type, expected \"%s\", got \"%s\": %s", expected, ct, r.URL)
		return false, status, 0, err
	}

	return true, status, resp.ContentLength, err
}

func (sc *simpleClient) attemptJSONGet(ctx context.Context, url string, v interface{}) (bool, int, int64, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		logging.Errorf(ctx, "error while creating request: %q, possibly retrying.", err.Error())
		return false, 0, 0, err
	}

	return sc.attemptReq(ctx, req, v)
}

// getJSON does a simple HTTP GET on a getJSON endpoint.
//
// Returns the status code and the error, if any.
func (sc *simpleClient) getJSON(ctx context.Context, url string, v interface{}) (status int, err error) {
	attempts := 0
	for {
		if attempts > 0 {
			logging.Infof(ctx, "Fetching json (attempt %d of %d): %s", attempts, maxRetries, url)
		}
		done, status, _, err := sc.attemptJSONGet(ctx, url, v)
		if done {
			break
		}
		if err != nil {
			logging.Errorf(ctx, "Error attempting fetch: %v", err)
		}

		attempts++
		if attempts > maxRetries {
			return 0, fmt.Errorf("error fetching %s, max retries exceeded", url)
		}

		if status >= 400 && status < 500 {
			return 0, fmt.Errorf("HTTP status %d, not retrying: %s", status, url)
		}

		time.Sleep(time.Duration(math.Pow(2, float64(attempts))) * time.Second)
	}

	return status, err
}

// postJSON does a simple HTTP POST on a endpoint, with retries and backoff.
//
// Returns the status code and the error, if any.
func (sc *simpleClient) postJSON(ctx context.Context, url string, data []byte, v interface{}) (status int, err error) {
	req, err := http.NewRequest("POST", url, bytes.NewReader(data))
	req.Header.Set("User-Agent", "Go-http-client/1.1 alerts_dispatcher")
	req.Header.Set("Content-Type", "application/json")
	if err != nil {
		return 0, err
	}

	attempts := 0
	for {
		if attempts > 0 {
			logging.Infof(ctx, "POSTing json (attempt %d of %d): %s", attempts, maxRetries, url)
		}
		done, status, _, err := sc.attemptReq(ctx, req, v)
		if done {
			break
		}
		if err != nil {
			logging.Errorf(ctx, "Error attempting fetch: %v", err)
		}

		attempts++
		if attempts > maxRetries {
			return 0, fmt.Errorf("error fetching %s, max retries exceeded", url)
		}

		if status >= 400 && status < 500 {
			return 0, fmt.Errorf("HTTP status %d, not retrying: %s", status, url)
		}

		time.Sleep(time.Duration(math.Pow(2, float64(attempts))) * time.Second)
	}

	return status, err
}
