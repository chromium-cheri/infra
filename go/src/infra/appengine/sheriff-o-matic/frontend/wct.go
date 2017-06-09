// This is a lightweight WCT runner that only cares about chrome.
// It does require chromedriver to be installed on the build machine.
// Execute thusly:
// xvfb-run go run wct.go

package main

import (
	"encoding/json"
	"flag"
	"net/http"
	"os"
	"time"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/logging/gologger"

	"github.com/fedesog/webdriver"
)

var (
	chromedriverBin = flag.String("chromedriver", "", "location of chromedriver binary. Install from https://sites.google.com/a/chromium.org/chromedriver/downloads")
)

// ResultRequest is sent from the client at the end of an individual test run.
type ResultRequest struct {
	// File is the name of the test heml file.
	File string `json:"file"`
	// Suite is the name of the test suite within the file.
	Suite string `json:"suite"`
	// Test is the name of the test within the suite.
	Test string `json:"test"`
	// State is the result of the test run.
	State string `json:"state"`
}

// DoneRequest is sent from the client at the end of all test runs.
type DoneRequest struct {
	// Passes is the number of individual tests that passed.
	Passes int `json:"passes"`
	// Failures is the number of individual tests that failed.
	Failures int `json:"faiures"`
}

func main() {
	ctx := context.Background()
	ctx = gologger.StdConfig.Use(ctx)
	logging.SetLevel(ctx, logging.Debug)

	chromeDriver := webdriver.NewChromeDriver(*chromedriverBin)
	err := chromeDriver.Start()
	if err != nil {
		logging.Errorf(ctx, "starting chromedriver: %v", err)
		os.Exit(-1)
	}

	desired := webdriver.Capabilities{"Platform": "Linux"}
	session, err := chromeDriver.NewSession(desired, desired)
	if err != nil {
		logging.Errorf(ctx, "starting chromedriver session: %v", err)
		os.Exit(-1)
	}

	http.HandleFunc("/result", func(w http.ResponseWriter, r *http.Request) {
		req := &ResultRequest{}
		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			logging.Infof(ctx, "error decoding result: %v", err)
			return
		}

		if req.State != "passed" {
			logging.Errorf(ctx, "%s#%s (%s): %s\n", req.File, req.Suite, req.Test, req.State)
		} else {
			logging.Infof(ctx, "%s#%s (%s): %s\n", req.File, req.Suite, req.Test, req.State)
		}
		w.Write([]byte("ok"))
	})

	http.HandleFunc("/done", func(w http.ResponseWriter, r *http.Request) {
		req := &DoneRequest{}
		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			logging.Errorf(ctx, "error decoding result: %v", err)
			return
		}

		session.Delete()
		chromeDriver.Stop()

		if req.Failures > 0 {
			logging.Errorf(ctx, "Done: %d Passes, %d Failures", req.Passes, req.Failures)
			os.Exit(-1)
		}

		logging.Infof(ctx, "Done: %d Passes, %d Failures", req.Passes, req.Failures)
		os.Exit(0)
	})

	fs := http.FileServer(http.Dir("./"))
	http.Handle("/", fs)

	go func() {
		// TODO: make this a flag, or let the OS pick one at random.
		http.ListenAndServe(":2000", nil)
	}()

	// Wait for server to start.
	time.Sleep(1 * time.Second)

	testURL := "http://localhost:2000/test/"
	err = session.Url(testURL)
	if err != nil {
		logging.Errorf(ctx, "opening url for session: %v", err)
	}

	time.Sleep(6000 * time.Second)
}
