package main

import (
	"context"
	"io/ioutil"
	"log"
	"net/http"
	"os"

	"cloud.google.com/go/bigquery"
	"infra/statsui/backend/client"
	"infra/statsui/backend/conf"
	"infra/statsui/backend/handler"
	"infra/statsui/backend/logger"
)

type server struct {
	log      *logger.Logger
	address  string
	handlers *handler.Handlers
}

func newServer(c *conf.Config) (*server, error) {
	ctx := context.Background()

	logFlags := log.Ldate | log.Ltime | log.Lshortfile | log.Lmsgprefix
	l := &logger.Logger{
		Logger: log.New(os.Stdout, "", logFlags),
	}
	if c.LogDebug {
		l.DebugLogger = log.New(os.Stdout, "DEBUG: ", logFlags)
	}
	bqClient, err := bigquery.NewClient(ctx, "chrome-trooper-analytics")
	if err != nil {
		return nil, err
	}
	return &server{
		log:     l,
		address: c.Address,
		handlers: &handler.Handlers{
			Log: l,
			DataSources: &client.DataSourcesClient{
				Log:    l,
				Client: bqClient,
				Config: c.DataSources,
			},
		},
	}, nil
}

func (s *server) start() error {
	mux := s.handlers.CreateServMux()
	s.log.Printf("Listening on %s\n", s.address)
	return http.ListenAndServe(s.address, mux)
}

func main() {
	yaml, err := ioutil.ReadFile("config.yaml")
	if err != nil {
		log.Fatal("Could not read config.yaml: ", err)
	}
	config, err := conf.LoadConfig(conf.DefaultConfig(), yaml)
	if err != nil {
		log.Fatal("Could not parse config.yaml: ", err)
	}
	port := os.Getenv("PORT")
	if port != "" {
		config.Address = ":" + port
	}
	svc, err := newServer(config)
	if err != nil {
		log.Fatal("Failed to create server: ", err)
	}
	err = svc.start()
	if err != nil {
		log.Fatal("Could not start server: ", err)
	}
}
