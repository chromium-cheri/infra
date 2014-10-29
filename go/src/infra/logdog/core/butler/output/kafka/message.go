// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package kafka

import (
	"infra/logdog/core/butler/output"
	"infra/logdog/core/butler/stream"
	"infra/logdog/libs/kafka"
	"infra/logdog/types"

	"code.google.com/p/goprotobuf/proto"
	"github.com/Shopify/sarama"
)

func getKafkaMessage(topic kafka.Topic, session types.SessionName, params *stream.Params, messages []*stream.Message) (
	*sarama.MessageToSend, error) {
	// Aggregate all of our stream content into a LogUpdateMessage protobuf.
	logRecord := output.BuildLogRecord(string(session), params, messages)

	// Serialize the LogUpdateMessage.
	data, err := proto.Marshal(logRecord)
	if err != nil {
		return nil, err
	}

	// Construct a Kafka message.
	return &sarama.MessageToSend{
		Topic: string(topic),
		Key:   sarama.StringEncoder(params.Name), // Partitioning key, use stream name.
		Value: sarama.ByteEncoder(data),
	}, nil
}
