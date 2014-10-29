// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build butler_fluentd butler_all

package main

import (
	//"github.com/golang/glog"
	"infra/logdog/core/butler/output"
	"infra/logdog/core/butler/output/fluentd"
	"infra/libs/lineconfig"
)

// Register the conditional option.
func init() {
	registerOutputFactory(new(fluentdOutputFactory))
}

// 'outputFactory' for the Butler proxy output.
type fluentdOutputFactory struct {
	Host string
	Port int
}

func (f *fluentdOutputFactory) GetOption(ocf *OutputConfigFlag) lineconfig.Option {
	o := lineconfig.NewFlagOption("fluentd", "Output to a `fluentd' endpoint", func() error {
		ocf.Factory = f
		return nil
	})

	o.Flags.StringVar(&f.Host, "host", "", "Specifies the `fluentd' host. Empty defaults to `localhost'.")
	o.Flags.IntVar(&f.Port, "port", 0, "Specifies the `fluentd' port.")
	return o
}

// Implements 'outputFactory.CreateOutput'
func (f *fluentdOutputFactory) CreateOutputProvider(c *BaseConfig) (output.MessageOutputProvider, error) {
	outputProvider := &fluentd.OutputProvider{
		SessionId:  c.GetSessionId(),
		FluentPort: f.Port,
		FluentHost: f.Host,
	}
	return outputProvider, nil
}
