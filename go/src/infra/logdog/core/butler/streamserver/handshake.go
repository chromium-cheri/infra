// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"time"

	"github.com/golang/glog"
	"infra/logdog/core/butler/stream"
	"infra/logdog/types"
)

type HandshakeProtocol interface {
	LoadStreamConfig(*bufio.Reader) (*stream.Config, error)
}

// Magic number that identifies a frame header.
const HandshakeProtocolV1FrameHeaderMagic = "BTLR1\x1E"

// Frame protocol V1
type HandshakeProtocolV1 struct{}

// Configuration options for the 'Tee' parameter
type HandshakeProtocolV1TeeType string

const (
	// Don't tee this stream
	spV1TeeNone HandshakeProtocolV1TeeType = ""
	// Tee this stream to STDOUT
	spV1TeeStdout HandshakeProtocolV1TeeType = "stdout"
	// Tee this stream to STDERR
	spV1TeeStderr HandshakeProtocolV1TeeType = "stderr"
)

// JSON-translatable configuration option
type HandshakeProtocolV1Description struct {
	Name        string                     // Stream name
	ContentType string                     `json:"content-type"` // Content type
	Timestamp   uint64                     // Timestamp (will use local time if omitted)
	Tee         HandshakeProtocolV1TeeType // Tee configuration

	// Arbitrary tags associated with the stream.
	Tags []struct {
		Key   string // The tag key.
		Value string `json:",omitempty"` // The tag value.
	}

	BufferSize uint // Buffer size (will use stream default if omitted)
}

func (*HandshakeProtocolV1) LoadStreamConfig(br *bufio.Reader) (*stream.Config, error) {
	// Read the data size as a variable-length encoded integer
	dataSize, err := binary.ReadUvarint(br)
	if err != nil {
		glog.Errorf("Failed to read data size 'varint': %v", err)
		return nil, err
	}

	// Decode 'data' as JSON
	glog.V(2).Infof("Decoding %v byte(s) of stream description data", dataSize)
	var streamDescriptionReader io.Reader
	streamDescriptionReader = io.LimitReader(br, int64(dataSize))

	// When tracing, buffer the JSON data locally so we can emit it via logging
	if glog.V(2) {
		configData := make([]byte, dataSize)
		bufReader := bufio.NewReader(streamDescriptionReader)

		if _, err := io.ReadFull(bufio.NewReader(bufReader), configData); err != nil {
			glog.Errorf("(TRACE) Failed to buffer %v byte(s) of stream description data: %v", dataSize, err)
			return nil, err
		}

		glog.Infoln("Reading stream description from JSON:", configData)
		streamDescriptionReader = bytes.NewReader(configData)
	}

	// Decode into our protocol description structure. Note that extra fields
	// are ignored (no error) and missing fields retain their zero value.
	var streamDescription HandshakeProtocolV1Description
	decoder := json.NewDecoder(streamDescriptionReader)
	err = decoder.Decode(&streamDescription)
	if err != nil {
		glog.Errorln("Failed to decode stream description data JSON:", err)
		return nil, err
	}

	// Make sure there are no more bytes...
	_, err = bufio.NewReader(streamDescriptionReader).ReadByte()
	if err != io.EOF {
		glog.Errorln("Stream description data is smaller than declared size")
		return nil, err
	}

	// Convert V1 'streamDescription' into a StreamConfig
	glog.V(2).Infoln("Loaded configuration from:", streamDescription)
	config, err := streamDescription.Config()
	if err != nil {
		glog.Errorf("Failed to load stream configuration from %v: %v", streamDescription, err)
		return nil, err
	}

	return config, nil
}

func (self *HandshakeProtocolV1Description) Config() (*stream.Config, error) {
	// Resolve 'tee' constant
	var teeType stream.TeeType
	switch self.Tee {
	case spV1TeeNone:
		teeType = stream.TeeNone
	case spV1TeeStdout:
		teeType = stream.TeeStdout
	case spV1TeeStderr:
		teeType = stream.TeeStderr

	default:
		glog.Errorln("Invalid stream 'Tee' option:", self.Tee)
		return nil, MalformedConfigError
	}

	// Convert our timestamp value to a 'time.Time'
	var timestamp time.Time
	if self.Timestamp != 0 {
		timestamp = time.Unix(int64(self.Timestamp), 0)
	}

	// Create a tag map, if tags are listed.
	var tags stream.TagMap
	if len(self.Tags) > 0 {
		tags = make(stream.TagMap)
		for _, tag := range self.Tags {
			tags[tag.Key] = tag.Value
		}
	}

	config := &stream.Config{
		Params: stream.Params{
			Name:        types.StreamName(self.Name),
			ContentType: types.ContentType(self.ContentType),
			Tags:        tags,
		},
		Timestamp:  timestamp,
		Tee:        teeType,
		BufferSize: self.BufferSize,
	}
	return config, nil
}
