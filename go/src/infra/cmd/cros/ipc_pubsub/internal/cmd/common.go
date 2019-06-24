// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"flag"

	"cloud.google.com/go/pubsub"
	"github.com/maruel/subcommands"
	"google.golang.org/api/option"
)

type baseRun struct {
	subcommands.CommandRunBase
	topic     string
	project   string
	credsFile string
}

func (c *baseRun) registerCommonFlags(fs *flag.FlagSet) {
	fs.StringVar(&c.topic, "topic", "", "Pubsub topic to use")
	fs.StringVar(&c.project, "project", "", "Pubsub project to use")
}

func getOrCreateTopic(ctx context.Context, c *pubsub.Client, topic string) (*pubsub.Topic, error) {
	t := c.Topic(topic)
	ok, err := t.Exists(ctx)
	if err != nil {
		return nil, err
	}
	if ok {
		return t, nil
	}

	t, err = c.CreateTopic(ctx, topic)
	if err != nil {
		return nil, err
	}
	return t, nil
}

// CreateClient creates a client in the project
func CreateClient(ctx context.Context, proj string, opts ...option.ClientOption) (*pubsub.Client, error) {
	client, err := pubsub.NewClient(ctx, proj, opts...)
	if err != nil {
		return nil, err
	}
	return client, nil
}

func bytesMapToList(m map[string][]byte) [][]byte {
	l := make([][]byte, 0, len(m))
	for _, v := range m {
		l = append(l, v)
	}
	return l
}
