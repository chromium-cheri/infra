// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build butler_kafka butler_all

package main

import (
	"infra/libs/lineconfig"
	buttime "infra/libs/time"
	"infra/logdog/core/butler/output"
	"infra/logdog/core/butler/output/kafka"
	kafka_types "infra/logdog/libs/kafka"

	"github.com/Shopify/sarama"
	"github.com/golang/glog"
)

// Register the conditional option.
func init() {
	registerOutputFactory(new(kafkaOutputFactory))
}

// 'outputFactory' for the Butler proxy output.
type kafkaOutputFactory struct {
	Brokers        kafka_types.BrokerSlice
	NoAck          bool
	Topic          string
	FlushCount     uint
	FlushFrequency buttime.Duration
	FlushByteCount uint
}

func (f *kafkaOutputFactory) GetOption(ocf *OutputConfigFlag) lineconfig.Option {
	o := lineconfig.NewFlagOption("kafka", "Output to a Kafka endpoint", func() error {
		ocf.Factory = f
		return nil
	})

	o.Flags.Var(&f.Brokers, "broker",
		"Specifies a Kafka broker (addr:port). Can be specified multiple times.")
	o.Flags.StringVar(&f.Topic, "topic", string(kafka_types.DefaultTopic), "The Kafka topic to use.")
	o.Flags.BoolVar(&f.NoAck, "no_ack", false, "Specifies that the logging client shouldn't wait for server ACKs.")
	o.Flags.UintVar(&f.FlushCount, "flush_count", 0, "The minimum number of messages to enqueue before flushing.")
	o.Flags.Var(&f.FlushFrequency, "flush_frequency", "The minimum amount of time to wait before flushing.")
	o.Flags.UintVar(&f.FlushByteCount, "flush_bytes", 0,
		"The minimum amount of message bytes to accumulate before flushing.")

	return o
}

// Implements 'outputFactory.CreateOutput'
func (f *kafkaOutputFactory) CreateOutputProvider(c *BaseConfig) (output.MessageOutputProvider, error) {
	if err := f.Brokers.Validate(); err != nil {
		return nil, err
	}

	var outputProvider kafka.OutputProvider

	// Configure the Producer configuration.
	outputProvider.Topic = kafka_types.Topic(f.Topic)
	outputProvider.ProducerConfig = sarama.NewProducerConfig()
	outputProvider.ProducerConfig.AckSuccesses = !f.NoAck
	outputProvider.ProducerConfig.Compression = sarama.CompressionGZIP
	if f.FlushCount != 0 {
		outputProvider.ProducerConfig.FlushMsgCount = int(f.FlushCount)
	}
	if !f.FlushFrequency.IsZero() {
		outputProvider.ProducerConfig.FlushFrequency = f.FlushFrequency.Duration()
	}
	if f.FlushByteCount != 0 {
		outputProvider.ProducerConfig.FlushByteCount = int(f.FlushByteCount)
	}

	glog.V(2).Infof("Using Kafka client config (%+v), producer config (%+v)",
		outputProvider.ClientConfig, outputProvider.ProducerConfig)

	if err := outputProvider.Connect(f.Brokers.ToStringSlice()); err != nil {
		glog.Fatalf("Failed to create Kafka output provider: %s", err)
		return nil, err
	}

	return &outputProvider, nil
}
