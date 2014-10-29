// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build butler_gcps butler_all

package main

import (
	"errors"
	"io/ioutil"
	"net/http"

	"infra/libs/lineconfig"
	"infra/logdog/core/butler/output"
	"infra/logdog/core/butler/output/gcps"
	gcpslib "infra/logdog/libs/gcps"
	"infra/logdog/types"

	"github.com/golang/glog"
	"golang.org/x/net/context"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/cloud"
	"google.golang.org/cloud/pubsub"
)

func init() {
	registerOutputFactory(new(gcpsOutputFactory))
}

// outputFactory for Google Cloud PubSub.
type gcpsOutputFactory struct {
	project     string // The project name (required).
	topic       string // The base topic name (required).
	partitions  int64  // The number of topic partitions to distribute against.
	createTopic bool   // Should the topic be created if it doesn't exist?

	authGce            string // If not zero, authenticate using GCE metadata server.
	authSdk            string // If not zero, authenticate using local SDK credentials.
	serviceAccountJson string // If not zero, load authentication from a service account JSON.
}

func (f *gcpsOutputFactory) GetOption(ocf *OutputConfigFlag) lineconfig.Option {
	o := lineconfig.NewFlagOption("gcps", "Output to a Google Cloud PubSub endpoint", func() error {
		ocf.Factory = f
		return nil
	})

	o.Flags.StringVar(&f.project, "project", "",
		"The Google Cloud Services project ID that owns the Cloud PubSub topic.")
	o.Flags.StringVar(&f.topic, "topic", "",
		"The base Google Cloud PubSub topic name.")
	o.Flags.Int64Var(&f.partitions, "partitions", 0,
		"Number of topic partitions to distribute between, baseed on session ID.")
	o.Flags.BoolVar(&f.createTopic, "create", false,
		"If the specified topic doesn't exist, create it.")

	o.Flags.StringVar(&f.authGce, "auth_gce", "",
		"Authenticate using the Google Compute Engine (GCE) metadata server. "+
			"Set to '-' for default account. Only valid on GCE systems.")
	o.Flags.StringVar(&f.authSdk, "auth_sdk", "",
		"Authenticate using an SDK account. Set to '-' to use the current `gcloud auth login`.")
	o.Flags.StringVar(&f.serviceAccountJson, "auth_sa_json", "",
		"Authenticate using a service account credentials stored at this path.")

	return o
}

// Implements outputFactory.CreateOutputProvider
func (f *gcpsOutputFactory) CreateOutputProvider(c *BaseConfig) (output.MessageOutputProvider, error) {
	// Make sure our configuration is minimially valid.
	if f.project == "" {
		return nil, errors.New("A project ID option must be supplied.")
	}
	if f.topic == "" {
		return nil, errors.New("A topic option must be supplied.")
	}

	sessionName := c.GetSessionName()
	topic := f.getTopic(sessionName)
	if err := topic.Validate(); err != nil {
		glog.Errorf("gcps: Invalid topic name [%s]: %s", topic, err)
		return nil, errors.New("Generated invalid topic name.")
	}

	// Create an authenticated context for communication with the PubSub endpoint.
	ctx, err := f.createContext()
	if err != nil {
		glog.Errorf("gcps: Failed to create authenticated context with GCPS endpoint: %s", err)
		return nil, errors.New("Failed to initialize GCPS authentication context.")
	}

	// Make sure our topic exists. This also exercises our context for correctness.
	if exists, err := pubsub.TopicExists(ctx, topic.String()); err != nil {
		glog.Errorf("gcps: Failed to test for output topic [%s]: %s", topic, err)
		return nil, errors.New("Invalid GCPS authentication configuration.")
	} else if !exists {
		glog.Infof("gcps: Output topic [%s] does not exist.", topic)
		if !f.createTopic {
			return nil, errors.New("GCPS output topic does not exist and not configured to create.")
		}

		// Attempt to create the topic.
		if err := pubsub.CreateTopic(ctx, topic.String()); err != nil {
			glog.Errorf("gcps: Failed to create topic [%s]: %s", topic, err)
			return nil, errors.New("GCPS output topic could not be created.")
		}
		glog.Infof("gcps: Successfully created topic [%s]!", topic)
	} else {
		glog.Infof("gcps: Successfully confirmed that output topic [%s] exists.", topic)
	}

	op := &gcps.OutputProvider{
		Topic:   topic,
		Session: sessionName,
		Context: ctx,
	}
	return op, nil
}

// Creates and authenticates a Context for usage with the PubSub library.
//
// Which context is configured is determined by command-line options.
func (f *gcpsOutputFactory) createContext() (context.Context, error) {
	type clientFunc func() (*http.Client, error)
	var cf []clientFunc

	if f.authGce != "" {
		cf = append(cf, f.createGceClient)
	}
	if f.authSdk != "" {
		cf = append(cf, f.createSdkClient)
	}
	if f.serviceAccountJson != "" {
		cf = append(cf, f.createServiceAccountClient)
	}

	// Make sure command-line configuration is sane.
	if len(cf) != 1 {
		return nil, errors.New("Exactly one context configuration must be defined.")
	}
	c, err := cf[0]()
	if err != nil {
		glog.Errorf("gcps: Failed to create authenticated HTTP client: %s", err)
		return nil, err
	}

	return cloud.NewContext(f.project, c), nil
}

// Returns an HTTP client authenticated using an OAuth2 token supplied by the Google Compute Engine
// token service.
func (f *gcpsOutputFactory) createGceClient() (*http.Client, error) {
	var account string
	if f.authGce != "-" {
		account = f.authGce
	}

	return &http.Client{
		Transport: &oauth2.Transport{
			Source: google.ComputeTokenSource(account),
		},
	}, nil
}

// Returns an HTTP client authenticated using an OAuth2 token supplied by the Google Compute Engine
// token service.
func (f *gcpsOutputFactory) createSdkClient() (*http.Client, error) {
	var account string
	if f.authSdk != "-" {
		account = f.authSdk
	}

	conf, err := google.NewSDKConfig(account)
	if err != nil {
		glog.Errorf("gcps: Failed to create SDK context for '%s': %s", account, err)
		return nil, errors.New("Failed to create SDK config instance.")
	}

	return conf.Client(oauth2.NoContext), nil
}

// Returns an HTTP client authenticated using an OAuth2 token supplied by the Google Compute Engine
// token service.
func (f *gcpsOutputFactory) createServiceAccountClient() (*http.Client, error) {
	data, err := ioutil.ReadFile(f.serviceAccountJson)
	if err != nil {
		glog.Errorf("gcps: Failed to read service account credentials JSON from [%s]: %s", f.serviceAccountJson, err)
		return nil, errors.New("Invalid 'auth_sa_json' parameter.")
	}

	conf, err := google.JWTConfigFromJSON(data, pubsub.ScopePubSub)
	if err != nil {
		glog.Errorf("gcps: Failed to create config from service account credentials JSON [%s]: %s", f.serviceAccountJson, err)
		return nil, errors.New("Failed to load 'auth_sa_json' config.")
	}
	return conf.Client(oauth2.NoContext), nil
}

// Constructs the topic name from the configured options.
func (f *gcpsOutputFactory) getTopic(s types.SessionName) gcpslib.Topic {
	// If no partition count is supplied, use the topic name directly.
	var p gcpslib.Partitioner
	if f.partitions == 0 {
		p = gcpslib.NamedPartitioner(f.topic)
	} else {
		// Use a bucket hash partitioner.
		p = &gcpslib.BucketHashPartitioner{
			Name:       f.topic,
			Selector:   string(s),
			Partitions: f.partitions,
		}
	}
	return p.GetTopic()
}
