package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"time"

	"github.com/golang/glog"
	"github.com/google/goterm/term"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	calendar "google.golang.org/api/calendar/v3"
)

const (
	testCal   = "chromium.org_n2ktpmo0gjftn9v64rufcrl4kc@group.calendar.google.com"
	tokenFile = "/usr/local/google/home/olakar/token.json"
)

func client(ctx context.Context, config *oauth2.Config) (*http.Client, error) {
	tok, err := tokenFromFile(ctx, config, tokenFile)
	if err == nil {
		return config.Client(ctx, tok), nil
	}
	glog.Warningf("reading cached token failed: %v", err)
	if tok, err = tokenFromWeb(ctx, config); err != nil {
		return nil, err
	}
	if err := saveToken(tokenFile, tok); err != nil {
		return nil, err
	}
	return config.Client(ctx, tok), nil
}

func tokenFromWeb(ctx context.Context, config *oauth2.Config) (*oauth2.Token, error) {
	authURL := config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	fmt.Print(term.Bluef("Go to the following link %q and type the code in here: ", authURL))
	var authCode string
	if _, err := fmt.Scan(&authCode); err != nil {
		return nil, err
	}
	return config.Exchange(oauth2.NoContext, authCode)
}

func tokenFromFile(ctx context.Context, config *oauth2.Config, file string) (*oauth2.Token, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := f.Close(); err != nil {
			glog.Errorf("f.Close() failed: %v", err)
		}
	}()
	var tok oauth2.Token
	if err := json.NewDecoder(f).Decode(&tok); err != nil {
		return nil, err
	}
	return &tok, nil
}

func saveToken(path string, token *oauth2.Token) error {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer func() {
		if err := f.Close(); err != nil {
			glog.Errorf("f.Close() failed: %v", err)
		}
	}()
	return json.NewEncoder(f).Encode(token)
}

func AddEvent(ctx context.Context, title string, start time.Time, end time.Duration) error {
	buf, err := ioutil.ReadFile("/usr/local/google/home/olakar/client_secret.json")
	if err != nil {
		return err
	}
	config, err := google.ConfigFromJSON(buf, calendar.CalendarScope)
	if err != nil {
		return err
	}
	clt, err := client(ctx, config)
	if err != nil {
		return err
	}
	srv, err := calendar.New(clt)
	if err != nil {
		return err
	}
	event, err := srv.Events.Insert(testCal, &calendar.Event{
		Summary:     title,
		Description: "Bla .... bla ... ",
		Start: &calendar.EventDateTime{
			DateTime: start.Format(time.RFC3339),
		},
		End: &calendar.EventDateTime{
			DateTime: start.Add(end).Format(time.RFC3339),
		},
	}).Do()
	if event != nil {
		return err
	}

	return nil
}

func ListEvents(ctx context.Context) error {
	buf, err := ioutil.ReadFile("/usr/local/google/home/olakar/client_secret.json")
	if err != nil {
		return err
	}
	config, err := google.ConfigFromJSON(buf, calendar.CalendarScope)
	if err != nil {
		return err
	}
	clt, err := client(ctx, config)
	if err != nil {
		return err
	}
	srv, err := calendar.New(clt)
	if err != nil {
		return err
	}
	t := time.Now().Format(time.RFC3339)
	events, err := srv.Events.List(testCal).ShowDeleted(false).SingleEvents(true).TimeMin(t).MaxResults(10).OrderBy("startTime").Do()
	if err != nil {
		return err
	}
	fmt.Println(events)
	return nil
}
