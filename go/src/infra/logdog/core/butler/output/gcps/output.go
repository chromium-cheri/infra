// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gcps

import (
	"fmt"
	"runtime/debug"
	"sync"

	"infra/logdog/core/butler/output"
	"infra/logdog/core/butler/stream"
	"infra/logdog/libs/gcps"
	"infra/logdog/types"

	"code.google.com/p/goprotobuf/proto"
	"github.com/golang/glog"
	"golang.org/x/net/context"
	"google.golang.org/cloud/pubsub"
)

const (
	// The default size of the PubSub message channel.
	defaultMessageBufferSize = 16
)

// Butler MessageOutput provider that sends messages into Google Cloud PubSub as protocool buffer
// blobs.
type OutputProvider struct {
	Topic             gcps.Topic        // The Google Cloud PubSub topic name.
	Session           types.SessionName // The session name; will be used for topic naming.
	Context           context.Context   // Context used to public messages.
	MessageBufferSize int               // The size of the message buffer. If zero, a default size will be used.

	initOnce sync.Once
	reqC     chan *publishRequest // Channel for publish requests.
}

type publishRequest struct {
	pubsub.Message

	// If not nil, an error response will be written here on completion. There must be capacity for
	// at least one message on this channel.
	errorC chan<- error
}

func (op *OutputProvider) init() {
	op.initOnce.Do(func() {
		messageBufferSize := op.MessageBufferSize
		if messageBufferSize <= 0 {
			messageBufferSize = defaultMessageBufferSize
		}
		op.reqC = make(chan *publishRequest, messageBufferSize)

		// Run our process loop.
		go op.process()
	})
}

// Main processing loop. Reads message slices from reqC and publishes them to our Topic.
func (op *OutputProvider) process() {
	for req := range op.reqC {
		op.handleRequest(req)
	}
	glog.V(1).Infof("%s: Record channel closed.", op)
}

// Handles an individual publish request.
func (op *OutputProvider) handleRequest(req *publishRequest) {
	// Make sure we write a response over the error channel.
	var err error
	defer func() {
		if r := recover(); r != nil {
			glog.Errorf("%s: Panic during message publishing: %s\n%s", op, r, debug.Stack())
			if err == nil {
				err = fmt.Errorf("%s: Caught panic during publishing.", op)
			}
		}

		if req.errorC != nil {
			req.errorC <- err
		}
	}()

	// Publish our message.The error will be written back to the supplied errorC in the deferred.
	var messageIds []string
	messageIds, err = pubsub.Publish(op.Context, op.Topic.String(), &req.Message)
	if err != nil {
		glog.Errorf("%s: Failed to send PubSub message: %s", op, err)
	} else {
		glog.V(2).Infof("%s: Published message IDs: %s", op, messageIds)
	}
}

// Returns a label map for a given set of stream parameters.
func (op *OutputProvider) getLabelMap(params *stream.Params) map[string]string {
	// Construct a label map out of our stream parameters.
	labels := make(map[string]string)
	labels[gcps.LabelSessionName] = string(op.Session)
	labels[gcps.LabelStreamName] = string(params.Name)
	labels[gcps.LabelContentType] = string(params.ContentType)
	return labels
}

func (op *OutputProvider) NewOutput(params *stream.Params) (output.MessageOutput, error) {
	op.init()

	return &outputInstance{
		session: string(op.Session),
		params:  *params,
		reqC:    op.reqC,
		errorC:  make(chan error, 1),
		labels:  op.getLabelMap(params),
	}, nil
}

// Implements output.MessageOutputProvider.CloseAll
func (op *OutputProvider) CloseAll() {
	op.init()
	close(op.reqC)
}

func (op *OutputProvider) String() string {
	return fmt.Sprintf("google_cloud_pubsub.OutputProvider(%s=>%s)", op.Session, op.Topic)
}

// Configured Cloud PubSub Butler Output implementation.
type outputInstance struct {
	session string                 // The session name.
	params  stream.Params          // The stream parameters.
	reqC    chan<- *publishRequest // Channel for internal message forwarding.
	errorC  chan error             // Buffered channel for publish error responses.
	labels  map[string]string
	stats   output.MessageOutputStats // Collected stats.
}

func (o *outputInstance) String() string {
	return fmt.Sprintf("GCPS[%s]", o.params.Name)
}

// Implements output.MessageOutput
func (o *outputInstance) SendMessages(msg []*stream.Message) error {
	record := output.BuildLogRecord(o.session, &o.params, msg)

	// Marshal our log message.
	data, err := proto.Marshal(record)
	if err != nil {
		glog.Errorf("%s: Failed to marshal record: %s", o, err)
		o.stats.DiscardedMessages += uint64(len(msg))
		o.stats.Errors += 1
		return err
	}

	// Construct our PubSub message.
	req := publishRequest{
		Message: pubsub.Message{
			Data:   data,
			Labels: o.labels,
		},
		errorC: o.errorC,
	}
	o.reqC <- &req

	// Read our response.
	err = <-o.errorC
	if err != nil {
		o.stats.DiscardedMessages += uint64(len(msg))
		o.stats.Errors += 1
	} else {
		o.stats.SentBytes += uint64(len(data))
		o.stats.SentMessages += uint64(len(msg))
	}

	// Supply data for transmission.
	return nil
}

// Implements output.MessageOutput
func (o *outputInstance) GetStats() output.MessageOutputStats {
	return o.stats
}

// Implements output.MessageOutput
func (o *outputInstance) Close() {
	close(o.errorC)
}
