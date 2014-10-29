// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stream

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/golang/glog"
	"infra/logdog/core/butler/processor"
	"infra/logdog/types"
	"infra/libs/signalChannel"
	buttime "infra/libs/time"
)

type EncodingMetadata map[string]string

var ReadTimeoutError error = errors.New("Stream READ timeout")

// An interface for a Stream.
type Stream interface {
	// Main execution loop; blocks until the Stream is 'Close()'d.
	Run(rcv MessageReceiver, stopC signalChannel.SignalChannel) error

	// Returns a copy of the Stream's configuration.
	GetParams() Params
	// Returns a copy of the Stream's stats.
	GetStats() Stats
}

// A Stream manages a single source of message information, bound to descriptive metadata. It
// continuously pulls information from that source and constructs logging messages from it according
// to its configuration. It concludes its operation when either the underlying source of information
// is finished (closed, empty) or it is forcefully terminated via 'Close'.
type streamObject struct {
	config Config // The Stream's configuration structure.

	rc               io.ReadCloser               // The Stream's underlying source of data.
	stopC            signalChannel.SignalChannel // A channel used to signal to 'Run()' that the Stream should terminate.
	processor        processor.Processor         // The Stream's message processor.
	nextMessageIndex types.MessageIndex         // The Stream-relative index of the next generated Message.

	Clock buttime.Clock // The clock to use for message timestamp generation.

	stats Stats // Stream stats.
}

// The default stream buffer size. This is used if 'StreamConfig.bufferSize' is zero.
const DEFAULT_BUFFER_SIZE uint = 1024

func (s *streamObject) String() string {
	return string(s.config.Name)
}

// Creates a new Stream, wrapping an 'io.ReadCloser' data source. If the supplied Processor is
// nil, the MIME type in the configuration will be used to identify one.
func NewStream(rc io.ReadCloser, config *Config, proc processor.Processor) Stream {
	if config.BufferSize == 0 {
		config.BufferSize = DEFAULT_BUFFER_SIZE
	}

	// Automatically infer processor from 'ContentType'
	if proc == nil {
		proc = processor.GetForMIMEType(config.ContentType)
		if proc == nil {
			panic(fmt.Sprintf("Unable to identify processor for Content-Type [%v]", config.ContentType))
		}
	}

	stream := streamObject{
		config:    *config,
		rc:        rc,
		processor: proc,
		Clock:     new(buttime.SystemClock),
	}

	return &stream
}

// Implements 'Stream.GetParams'
func (s *streamObject) GetParams() Params {
	return s.config.Params
}

// Implements 'Stream.GetStats'
func (s *streamObject) GetStats() Stats {
	return s.stats
}

// Implements 'Stream.Run'
func (s *streamObject) Run(rcv MessageReceiver, stopC signalChannel.SignalChannel) error {
	rc := s.rc
	var reader io.Reader = rc
	switch s.config.Tee {
	case TeeStdout:
		reader = io.TeeReader(reader, os.Stdout)

	case TeeStderr:
		reader = io.TeeReader(reader, os.Stderr)
	}

	// Poll the reader continuously. We do this in a separate goroutine since 'Read()' may
	// block even if the stream is Closed, and there's no decisive way to ensure that this
	// goroutine ever terminates.
	//
	// Fortunately, we only really care when we're doing a soft shutdown.
	dataC := make(chan []byte)
	go func() {
		// Close our data channel, signalling to 'Run()' that we're finished.
		defer close(dataC)

		buffer := make([]byte, s.config.BufferSize)
		bufferUsed := make([]byte, s.config.BufferSize)

	ReadLoop:
		for {
			amount, err := reader.Read(buffer)
			if amount > 0 {
				// Send 'buffer'; rotate buffers, writing the next data block to 'bufferUsed'.
				// Since this channel is synchronous, we can guarentee no race conditions with two
				// buffers.
				dataC <- buffer[:amount]
				buffer, bufferUsed = bufferUsed, buffer
			}

			if err != nil {
				switch err {
				case ReadTimeoutError:
					glog.V(2).Infoln("%s: Encountered 'Read()' timeout; re-reading", s)

				case io.EOF:
					glog.V(0).Infof("%s: Encountered EOF during 'Read()': %v", s, err)
					break ReadLoop

				default:
					glog.V(0).Infof("%s: Encountered error during 'Read()': %v", s, err)
					break ReadLoop
				}
			}
		}
	}()

MainStreamLoop:
	for {
		select {
		case data, ok := <-dataC:
			// A new data chunk has arrived.
			if !ok {
				glog.V(1).Infof("%s: Stream has completed", s)
				break MainStreamLoop
			}

			s.stats.Chunks += 1
			s.stats.Bytes += uint64(len(data))
			s.processor.Append(data)

			// Empty any remaining Processor data
			s.processMessages(rcv, false)

		case <-stopC:
			// The stream has been signalled to close via 'Close()'.
			glog.V(0).Infof("%s: Received stream close signal.", s)
			rc.Close()
			break MainStreamLoop
		}
	}

	// Empty any remaining Processor data
	s.processMessages(rcv, true)

	glog.V(0).Infof("%s: Concluding stream operation", s)
	return nil
}

// Process all messages that our Processor currently has available. If terminal is true, then the
// Processor will be instructed to forward any partially-complete messages that it has available.
func (s *streamObject) processMessages(rcv MessageReceiver, terminal bool) {
	var messages []*Message

	// Read the next message.
	for {
		procMessage := s.processor.Process(terminal)
		if procMessage == nil {
			break
		}
		messages = append(messages, s.createMessage(procMessage))
	}

	// Mark the last message as terminal if we're terminal.
	if terminal {
		if len(messages) == 0 {
			// Add an empty message so we can mark it.
			messages = append(messages, s.createMessage(nil))
		}
		messages[len(messages)-1].Terminal = true
	}

	// Send messages, if any were identified.
	if len(messages) > 0 {
		glog.V(2).Infof("%s: Sending %d messages: %s", s, len(messages), messages)
		rcv.SendMessages(messages)
		s.stats.Messages += uint64(len(messages))
	}
}

// Constructs a new Stream Message.
func (s *streamObject) createMessage(msg *processor.Message) *Message {
	// Create a Stream message.
	message := Message{
		Timestamp: s.config.Timestamp,
		Index:     s.getNextMessageIndex(),
	}

	if msg != nil {
		message.Message = *msg
	}

	// Use the local time, if an overriding one hasn't been supplied in the config.
	if message.Timestamp.IsZero() {
		message.FillTime(s.Clock)
	}

	return &message
}

// Retrieves the next message index, incrementing our internal position
func (s *streamObject) getNextMessageIndex() (idx types.MessageIndex) {
	idx = s.nextMessageIndex
	s.nextMessageIndex++
	return
}
