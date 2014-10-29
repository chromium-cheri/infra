// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package kafka

import (
	"fmt"
	"os"
	"sync"

	"infra/logdog/butler/output"
	"infra/logdog/butler/stream"
	"infra/logdog/libs/kafka"
	"infra/logdog/types"

	"github.com/Shopify/sarama"
	"github.com/golang/glog"
)

// The key used to identify a producerOutput.
type producerOutputKey uint64

// Butler MessageOutput provider that forwards messages to `kafka` via the `sarama` library.
type OutputProvider struct {
	Session        types.SessionName
	ClientConfig   *sarama.ClientConfig
	ProducerConfig *sarama.ProducerConfig // The producer configuration to use for instantiated producers.
	Topic          kafka.Topic            // The Kafka topic to publish log messages to.

	clientId      string         // Retained client ID used with the Kafka client.
	client        *sarama.Client // The Kafka Client to use for all topic publishing.
	nextOutputKey producerOutputKey
	outputs       map[producerOutputKey]*producerOutput // A map of stream names to active outputs. Must hold lock to use.
	outputsMutex  sync.Mutex                            // Mutex to lock around the outputs map.
}

// Construct a Kafka Client ID string. This is used by Kafka to trace client calls.
// We construct the ID using the hostname.
func getClientId() string {
	clientId := "logdog-butler"

	if hostname, err := os.Hostname(); err != nil {
		clientId = fmt.Sprintf("%s[%s]", clientId, hostname)
	}
	return clientId
}

// Creates a new OutputProvider for Kafka cluster. This method performs the initial connection prior to
// returning, so basic connectivity issues will result in an error.
func (op *OutputProvider) Connect(brokers []string) error {
	// Validate
	clientId := getClientId()

	glog.V(0).Infof("Creating Kafka client ID=[%s] with brokers: %v", clientId, brokers)
	client, err := sarama.NewClient(clientId, brokers, op.ClientConfig)
	if err != nil {
		glog.Errorf("Failed to create Kafka client: %s", err)
		return err
	}

	op.clientId = clientId
	op.client = client
	return nil
}

// Registers an uninitialized producerOutput with a unique key.
func (op *OutputProvider) registerOutput(o *producerOutput) {
	op.outputsMutex.Lock()
	defer op.outputsMutex.Unlock()

	// Initialize the outputs map if necessary.
	if op.outputs == nil {
		op.outputs = make(map[producerOutputKey]*producerOutput)
	}

	o.key = op.nextOutputKey
	op.nextOutputKey += 1
	op.outputs[o.key] = o
}

// Registers an uninitialized producerOutput with a unique key.
func (op *OutputProvider) unregisterOutput(o *producerOutput) {
	op.outputsMutex.Lock()
	defer op.outputsMutex.Unlock()
	delete(op.outputs, o.key)
}

// Implements output.MessageOutputProvider.NewOutput
func (op *OutputProvider) NewOutput(params *stream.Params) (output.MessageOutput, error) {
	if op.client == nil {
		panic("Provider must be Connected before it can be used.")
	}

	// Construct a new Kafka producer.
	producer, err := sarama.NewProducer(op.client, op.ProducerConfig)
	if err != nil {
		return nil, err
	}

	// Identify and validate the topic.
	topic := op.Topic
	if topic == "" {
		topic = kafka.DefaultTopic
	}
	if err := topic.Validate(); err != nil {
		return nil, err
	}

	// Copy the ProducerConfig in its current state (or nil, if nil).
	var producerConfig *sarama.ProducerConfig
	if op.ProducerConfig != nil {
		configCopy := *op.ProducerConfig
		producerConfig = &configCopy
	}

	o := &producerOutput{
		op:             op,
		producer:       producer,
		producerConfig: producerConfig,
		params:         *params,
	}

	// Register the Output.
	op.registerOutput(o)
	return o, nil
}

// Closes all registered outputs.
func (op *OutputProvider) dequeueAllOutputs() []*producerOutput {
	op.outputsMutex.Lock()
	defer op.outputsMutex.Unlock()

	outputList := make([]*producerOutput, len(op.outputs))
	if op.outputs != nil {
		for _, output := range op.outputs {
			outputList = append(outputList, output)
		}
	}
	op.outputs = nil
	return outputList
}

// Implements output.MessageOutputProvider.CloseAll
func (op *OutputProvider) CloseAll() {
	glog.V(1).Infof("%s: Received CloseAll(); closing producers...", op)
	for _, output := range op.dequeueAllOutputs() {
		// Close the output. Don't bother unregistering, as we've already cleared the
		// output map.
		output.closeOutput(false)
	}
	glog.V(1).Infof("%s: All producers closed.", op)

	// Close Kafka client.
	if err := op.client.Close(); err != nil {
		glog.Warningf("%s: Error when closing Kafka client: %s", op, err)
	}
	glog.V(1).Infof("%s: Output is closed.", op)
}

func (op *OutputProvider) String() string {
	return fmt.Sprintf("Kafka[%s/%s]", op.Topic, op.clientId)
}

// An output.Output implementation bound to a Kafka Producer.
type producerOutput struct {
	op             *OutputProvider   // The managing OutputProvider.
	key            producerOutputKey // This producer's key in the op outputs map.
	producer       *sarama.Producer  // The backing Kafka Producer instance.
	producerConfig *sarama.ProducerConfig

	params stream.Params             // Stream parameters.
	stats  output.MessageOutputStats // Collected message output statistics.
}

func (o *producerOutput) String() string {
	return fmt.Sprintf("%s/%s", o.op.clientId, o.params.Name)
}

// Implements output.MessageOutput
func (o *producerOutput) SendMessages(msg stream.MessageSlice) {
	kafkaMessage, err := getKafkaMessage(o.op.Topic, o.op.Session, &o.params, msg)
	if err != nil {
		glog.Errorf("%s: Failed to create Kafka message: %s", o, err)
		o.stats.Errors += 1
		return
	}

	// Send the message. If configured, wait for ACK.
	o.producer.Input() <- kafkaMessage
	if o.producerConfig.AckSuccesses {
		glog.V(2).Infof("%s: Waiting for message ACK...", o)
		select {
		case msg := <-o.producer.Successes():
			glog.V(2).Infof("%s: Received message ACK (offset=%d, partition=%d)",
				o, msg.Offset(), msg.Partition())
			o.stats.SentBytes += uint64(msg.Value.Length()) + uint64(msg.Key.Length())
			o.stats.SentMessages += 1

		case perr := <-o.producer.Errors():
			glog.Errorf("%s: Received message ERROR: %s", o, perr.Err)
			o.stats.Errors += 1
		}
	}
}

// Implements output.MessageOutput
func (o *producerOutput) GetStats() output.MessageOutputStats {
	return o.stats
}

// Implements output.MessageOutput
func (o *producerOutput) Close() {
	o.closeOutput(true)
}

// If unregister is false, don't bother unregistering the output (optimization for CloseAll shutdown).
func (o *producerOutput) closeOutput(unregister bool) {
	// Close our Producer.
	if err := o.producer.Close(); err != nil {
		glog.Warningf("%s: Error while closing Kafka producer: %s", o, err)
	}
	if unregister {
		o.op.unregisterOutput(o)
	}
}
