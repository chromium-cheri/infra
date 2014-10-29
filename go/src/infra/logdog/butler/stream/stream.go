// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stream

import (
	"errors"
	"io"
	"os"

	"github.com/golang/glog"
	buttime "infra/libs/time"
	"infra/logdog/butler/processor"
	"infra/logdog/types"
)

type EncodingMetadata map[string]string

var ReadTimeoutError error = errors.New("Stream READ timeout")

const (
	// The size of the data channel buffer.
	dataBufferSize = 512
)

// An interface for a Stream.
type Stream interface {
	// Fetches the next set of messages from the stream. If the stream is finished, will
	// return nil.
	GetMessageSlice() MessageSlice
	// Closes the stream.
	Close()

	// Returns a copy of the Stream's configuration.
	GetParams() Params
	// Returns a copy of the Stream's stats.
	GetStats() Stats
}

// A Stream manages a single source of message information, bound to descriptive metadata. It
// continuously pulls information from that source and constructs logging messages from it according
// to its configuration. It concludes its operation when either the underlying source of information
// is finished (closed, empty) or it is forcefully terminated via 'Close'.
type readerStream struct {
	config Config // The Stream's configuration structure.

	rc               io.ReadCloser       // The Stream's underlying source of data.
	processor        processor.Processor // The Stream's message processor.
	closeC           chan struct{}       // Channel used to signal that the stream is closed.
	dataC            chan []byte         // Data channel, from reading goroutine to GetMessageSlice()
	finished         bool                // If True, the stream is finished processing.
	nextMessageIndex types.MessageIndex  // The Stream-relative index of the next generated Message.

	Clock buttime.Clock // The clock to use for message timestamp generation.

	stats Stats // Stream stats.
}

// The default stream buffer size. This is used if 'StreamConfig.bufferSize' is zero.
const DEFAULT_BUFFER_SIZE uint = 1024

func (s *readerStream) String() string {
	return string(s.config.Name)
}

// Creates a new Stream, wrapping an 'io.ReadCloser' data source. If the supplied Processor is
// nil, the MIME type in the configuration will be used to identify one.
func NewStream(rc io.ReadCloser, config *Config, proc processor.Processor) Stream {
	if proc == nil {
		var err error
		proc, err = processor.GetForMIMEType(config.ContentType)
		if err != nil {
			panic(err)
		}
	}

	if config.BufferSize == 0 {
		config.BufferSize = DEFAULT_BUFFER_SIZE
	}

	stream := readerStream{
		config:    *config,
		rc:        rc,
		processor: proc,
		closeC:    make(chan struct{}),
		dataC:     make(chan []byte, 1),
		Clock:     new(buttime.SystemClock),
	}

	// Read from our underlying Reader continuously, passing data to 'dataC'.
	go stream.readData()
	return &stream
}

// Implements 'Stream.GetParams'
func (s *readerStream) GetParams() Params {
	return s.config.Params
}

// Implements 'Stream.GetStats'
func (s *readerStream) GetStats() Stats {
	return s.stats
}

// Implements 'Stream.GetMessageSlice'
func (s *readerStream) GetMessageSlice() (messages MessageSlice) {
	if s.finished {
		glog.V(2).Infof("%s: Stream is finished.", s)
		return
	}

	// Read data from our data channel until we have formed a message.
ReadLoop:
	for {
		select {
		case data, ok := <-s.dataC:
			if !ok {
				glog.V(2).Infof("%s: Data channel has closed; stream is finished.", s)
				break ReadLoop
			}
			glog.V(2).Infof("%s: Read %d byte(s) of data", s, len(data))
			s.stats.Chunks += 1
			s.stats.Bytes += uint64(len(data))
			s.processor.Append(data)

			messages = s.processMessages(false)
			if messages != nil {
				return
			}
		case <-s.closeC:
			// The stream has been closed.
			break ReadLoop
		}
	}

	// Our data channel is closed; process any remaining data.
	glog.V(0).Infof("%s: Concluding stream operation", s)
	s.finished = true
	messages = s.processMessages(true)
	return
}

// Implements Stream.
func (s *readerStream) Close() {
	close(s.closeC)
}

// Continuously reads data from the underlying Reader.
func (s *readerStream) readData() {
	// Close our data channel, signalling that there will be no more data.
	defer close(s.dataC)
	// Close the underlying reader.
	defer func() {
		if err := s.rc.Close(); err != nil {
			glog.Warningf("%s: Error while closing reader: %s", s, err)
		}
	}()

	var reader io.Reader = s.rc
	switch s.config.Tee {
	case TeeStdout:
		reader = io.TeeReader(reader, os.Stdout)

	case TeeStderr:
		reader = io.TeeReader(reader, os.Stderr)
	}

	buffer := make([]byte, s.config.BufferSize)
	bufferUsed := make([]byte, s.config.BufferSize)

	for {
		glog.V(2).Infof("%s: Entering read cycle.", s)
		amount, err := reader.Read(buffer)
		if amount > 0 {
			// Send 'buffer'; rotate buffers, writing the next data block to 'bufferUsed'.
			// Since this channel is synchronous, we can guarentee no race conditions with two
			// buffers.
			//
			// This works because dataC is unbuffered.
			glog.V(2).Infof("%s: Read %d byte(s): %v", s, amount, buffer[:amount])
			s.dataC <- buffer[:amount]
			buffer, bufferUsed = bufferUsed, buffer
		}

		if err != nil {
			switch err {
			case ReadTimeoutError:
				glog.V(2).Infoln("%s: Encountered 'Read()' timeout; re-reading", s)

			case io.EOF:
				glog.V(0).Infof("%s: Encountered EOF during 'Read()': %v", s, err)
				return

			default:
				glog.V(0).Infof("%s: Encountered error during 'Read()': %v", s, err)
				return
			}
		}
	}
}

// Process all messages that our Processor currently has available. If terminal is true, then the
// Processor will be instructed to forward any partially-complete messages that it has available.
func (s *readerStream) processMessages(terminal bool) MessageSlice {
	var messages MessageSlice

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
	return messages
}

// Constructs a new Stream Message.
func (s *readerStream) createMessage(msg *processor.Message) *Message {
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
func (s *readerStream) getNextMessageIndex() (idx types.MessageIndex) {
	idx = s.nextMessageIndex
	s.nextMessageIndex++
	return
}
