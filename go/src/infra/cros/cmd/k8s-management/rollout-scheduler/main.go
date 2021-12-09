// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command rollout-scheduler is an http server which responds if the date
// queried is blocked to roll out applications to our lab K8s clusters.
// The URI format is '/is_blocked?date=2006-01-02'. The parameter 'date' is
// optional and will be the current date if it is skipped.
// The response will be 'true' if the date queried is blocked to roll out
// applications. Otherwise, the response will be 'false'.
package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/jdxcode/netrc"
	"gopkg.in/yaml.v2"
)

func main() {
	if err := innerMain(); err != nil {
		log.Fatalf("rollout-scheduler: %s", err)
	}
	log.Printf("Done")
}

func innerMain() error {
	var (
		port         = flag.Int("port", 80, "Port to listen on")
		netrcPath    = flag.String("netrc", "", "Path to .netrc file used to access the Gerrit server")
		scheduleYaml = flag.String("schedule-yaml-url", "", "URL to the roll out schedule yaml file")
	)
	flag.Parse()

	s, err := newSchedule(*netrcPath, *scheduleYaml)
	if err != nil {
		return err
	}
	http.HandleFunc("/is_blocked", func(w http.ResponseWriter, req *http.Request) {
		q := req.URL.Query()
		if ts := q.Get("date"); ts != "" {
			t, err := time.ParseInLocation("2006-01-02", ts, s.timeZone)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, "Unable to parse parameter 'date': %s\n", err)
				return
			}
			fmt.Fprintf(w, "%v", s.isBlocked(t))
			return
		}
		fmt.Fprintf(w, "%v", s.isBlocked(time.Now()))
	})
	log.Printf("Starting the http server")
	return http.ListenAndServe(fmt.Sprintf(":%d", *port), nil)
}

// newSchedule creates a new instance of schedule.
func newSchedule(netrcPath, scheduleYaml string) (*schedule, error) {
	var nr *netrc.Netrc
	if netrcPath == "" {
		log.Printf("No netrc specified, continue without authorization against the source server")
	} else {
		var err error
		nr, err = netrc.Parse(netrcPath)
		if err != nil {
			return nil, fmt.Errorf("parse netrc %q: %s", netrcPath, err)
		}
	}
	tz, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		return nil, fmt.Errorf("new schedule: %s", err)
	}
	return &schedule{
		downloader:  &netrcClient{nr},
		scheduleURL: scheduleYaml,
		timeZone:    tz,
	}, nil
}

// blockWindow defines a time window which are blocked to roll out.
// It is used for YAML unmarshal purpose only.
type blockWindow struct {
	StartDate        string `yaml:"start_date"`
	InclusiveEndDate string `yaml:"inclusive_end_date"`
}

// parsedBlockWindows defines a time window which are blocked to roll out.
type parsedBlockWindows struct {
	startTime time.Time
	endTime   time.Time
}

// schedule is the roll out schedule.
type schedule struct {
	downloader   downloader
	scheduleURL  string
	timeZone     *time.Location
	expireMu     sync.Mutex
	expire       time.Time
	blockWindows []parsedBlockWindows
}

// isBlocked returns a boolean value to indicate if the input time is blocked to
// roll out.
func (s *schedule) isBlocked(t time.Time) bool {
	if err := s.refreshIfExpired(); err != nil {
		log.Printf("Result may be stale due to schedule refresh error: %s", err)
	}
	for _, p := range s.blockWindows {
		if t.After(p.startTime) && t.Before(p.endTime) {
			return true
		}
	}
	return false
}

// refreshIfExpired refreshes the schedule from the source of truth if it's
// expired.
func (s *schedule) refreshIfExpired() error {
	s.expireMu.Lock()
	defer s.expireMu.Unlock()
	now := time.Now()
	if now.Before(s.expire) {
		return nil
	}
	log.Printf("Schedule Expired, will refresh now")
	if err := s.refresh(); err != nil {
		return fmt.Errorf("refresh if expired: %s", err)
	}
	log.Printf("Schedule refreshed")
	s.expire = now.Add(24 * time.Hour)
	return nil
}

// refresh refreshes the schedule from the source of truth.
func (s *schedule) refresh() error {
	content, err := s.downloader.download(s.scheduleURL)
	if err != nil {
		return fmt.Errorf("refresh schedule: %s", err)
	}
	var rawWindows []blockWindow
	if err := yaml.Unmarshal([]byte(content), &rawWindows); err != nil {
		return fmt.Errorf("refresh schedule: %s", err)
	}

	var blockWindows []parsedBlockWindows
	for _, p := range rawWindows {
		log.Printf("%v", s.timeZone)
		start, err := time.ParseInLocation("2006-01-02", p.StartDate, s.timeZone)
		if err != nil {
			return fmt.Errorf("refresh schedule: %s", err)
		}
		end, err := time.ParseInLocation("2006-01-02", p.InclusiveEndDate, s.timeZone)
		if err != nil {
			return fmt.Errorf("refresh schedule: %s", err)
		}
		blockWindows = append(blockWindows, parsedBlockWindows{
			startTime: start,
			// The end date is inclusive, so the end time is the 23:59:59 of
			// that day.
			endTime: end.Add(24 * time.Hour),
		})
	}
	s.blockWindows = blockWindows
	return nil
}

// downloader is the interface for a client which can download a text file from
// a server.
type downloader interface {
	// download downloads a file specified by url and returns it's content.
	download(url string) (content string, err error)
}

// netrcClient is a http client which can download files from a HTTP server
// using netrc auth.
type netrcClient struct {
	nr *netrc.Netrc
}

// download implements the download method of downloader interface.
func (n *netrcClient) download(strURL string) (string, error) {
	u, err := url.Parse(strURL)
	if err != nil {
		return "", fmt.Errorf("download %q: %s", strURL, err)
	}
	q := u.Query()
	q.Set("format", "TEXT")
	u.RawQuery = q.Encode()

	log.Printf("Downloading %q", strURL)
	c := http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return "", fmt.Errorf("download %q: %s", u, err)
	}
	n.setAuth(req, u.Hostname())

	resp, err := c.Do(req)
	if err != nil {
		return "", fmt.Errorf("download from %q: %s", u, err)
	}
	body, err := io.ReadAll(resp.Body)
	defer resp.Body.Close()
	if resp.StatusCode > 299 {
		return "", fmt.Errorf("download %q: status code %d", u, resp.StatusCode)
	}
	if err != nil {
		return "", fmt.Errorf("download %q: %s", u, err)
	}
	content, err := base64.StdEncoding.DecodeString(string(body))
	if err != nil {
		return "", fmt.Errorf("download %q: %s", u, err)
	}
	return string(content), nil
}

// setAuth set basic auth to the request.
func (n *netrcClient) setAuth(req *http.Request, hostname string) {
	if n.nr == nil {
		log.Printf("No netrc specified, continue access %q without authorization", hostname)
		return
	}
	m := n.nr.Machine(hostname)
	if m != nil {
		req.SetBasicAuth(m.Get("login"), m.Get("password"))
	} else {
		log.Printf("Machine %q not found in netrc, continue without authorization", hostname)
	}
}
