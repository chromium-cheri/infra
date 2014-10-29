// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/golang/glog"
	"infra/logdog/butler/stream"
	"infra/logdog/types"
)

type HandshakeProtocol interface {
	LoadStreamConfig(r io.Reader) (*stream.Config, error)
}

// Magic number that identifies a frame header.
const HandshakeProtocolV1FrameHeaderMagic = "BTLR1\x1E"

// Frame protocol V1
type HandshakeProtocolV1 struct {
	Desc struct {
		Name        string                     // Stream name
		ContentType string                     `json:"content-type"` // Content type
		Timestamp   uint64                     // Timestamp (will use local time if omitted)
		Tee         HandshakeProtocolV1TeeType // Tee configuration

		// Arbitrary tags associated with the stream.
		Tags []struct {
			Key   string // The tag key.
			Value string `json:",omitempty"` // The tag value.
		}

		BufferSize uint `json:"buffer-size"` // Buffer size (will use stream default if omitted)
	}
}

// Configuration options for the 'Tee' parameter
type HandshakeProtocolV1TeeType string

const (
	// The maximum size of the header (1MB).
	maxHeaderSize = uint64(1 * 1024 * 1024)

	// Don't tee this stream
	spV1TeeNone HandshakeProtocolV1TeeType = ""
	// Tee this stream to STDOUT
	spV1TeeStdout HandshakeProtocolV1TeeType = "stdout"
	// Tee this stream to STDERR
	spV1TeeStderr HandshakeProtocolV1TeeType = "stderr"
)

var (
	// Error that occurs when a frame's magic number is invalid or unrecognized.
	InvalidFrameMagicError = errors.New("Unknown magic number / version constant in frame header")
)

// Reads header/magic bytes from the stream. Returns a protocol instance based on the content
// of the magic number. If the magic number is invalid, an error will be returned.
func getProtocolFromMagic(r io.Reader) (HandshakeProtocol, error) {
	// Read the frame header magic number (version)
	magicBuf := make([]byte, len(HandshakeProtocolV1FrameHeaderMagic))
	if n, err := io.ReadFull(r, magicBuf); (n != len(magicBuf)) || (err != nil) {
		return nil, fmt.Errorf("Failed to read frame header magic number: %s", err)
	}

	// Check the magic number/version
	magic := string(magicBuf)
	switch magic {
	case HandshakeProtocolV1FrameHeaderMagic:
		return new(HandshakeProtocolV1), nil

	default:
		glog.Errorf("Unrecognized frame header magic number: %#X", magic)
		return nil, InvalidFrameMagicError
	}
}

func (p *HandshakeProtocolV1) LoadStreamConfig(r io.Reader) (*stream.Config, error) {
	// Load the JSON into our descriptor field.
	if err := p.loadJsonFrame(r); err != nil {
		return nil, err
	}

	// Convert loaded description into a Stream config.
	glog.V(2).Infoln("Loaded configuration from:", p.Desc)
	return p.getStreamConfig()
}

func (p *HandshakeProtocolV1) loadJsonFrame(r io.Reader) error {
	// Create a single-byte buffered reader around r. bufio.Reader implements io.ByteReader, which
	// we use to read the header size.
	br := bufio.NewReaderSize(r, 1)

	// Read the data size as a variable-length encoded integer
	dataSize, err := binary.ReadUvarint(br)
	if err != nil {
		glog.Errorf("Failed to read frame size varint: %v", err)
		return err
	}
	if dataSize > maxHeaderSize {
		return fmt.Errorf("Header data size (%d) exceeds maximum header size (%d)", dataSize, maxHeaderSize)
	}

	// Decode 'data' as JSON. Use a LimitReader so we don't accidentally read (possibly forever)
	// past the descriptor block in the event of bad JSON data.
	glog.V(2).Infof("Decoding %v byte(s) of stream description data", dataSize)
	descReader := &countReader{
		R: io.LimitReader(br, int64(dataSize)),
	}

	// When tracing, buffer the JSON data locally so we can emit it via logging.
	if glog.V(2) {
		configData := make([]byte, dataSize)
		if _, err := io.ReadFull(descReader.R, configData); err != nil {
			glog.Errorf("Failed to buffer %v byte(s) of stream description data: %v", dataSize, err)
			return err
		}

		glog.Infof("Reading stream description from JSON: %s", string(configData))
		descReader.R = bytes.NewReader(configData)
	}

	// Decode into our protocol description structure. Note that extra fields
	// are ignored (no error) and missing fields retain their zero value.
	decoder := json.NewDecoder(descReader)
	err = decoder.Decode(&p.Desc)
	if err != nil {
		glog.Errorln("Failed to decode stream description data JSON:", err)
		return err
	}

	// Make sure that this consumed the full JSON size that was specified.
	//
	// We use a countReader because the 'json' library doesn't give us a way to know how many bytes
	// it consumed when it decoded.
	if descReader.Count != dataSize {
		return fmt.Errorf("Stream description block was not fully consumed (%d != %d)",
			descReader.Count, dataSize)
	}

	return nil
}

func (p *HandshakeProtocolV1) getStreamConfig() (*stream.Config, error) {
	// Resolve 'tee' constant
	var teeType stream.TeeType
	switch p.Desc.Tee {
	case spV1TeeNone:
		teeType = stream.TeeNone
	case spV1TeeStdout:
		teeType = stream.TeeStdout
	case spV1TeeStderr:
		teeType = stream.TeeStderr

	default:
		glog.Errorln("Invalid stream 'Tee' option:", p.Desc.Tee)
		return nil, MalformedConfigError
	}

	// Default content type to text, if not specified.
	contentType := types.ContentType(p.Desc.ContentType)
	if contentType == "" {
		contentType = types.ContentTypeText
	}

	// Convert our timestamp value to a 'time.Time'
	var timestamp time.Time
	if p.Desc.Timestamp != 0 {
		timestamp = time.Unix(int64(p.Desc.Timestamp), 0)
	}

	// Create a tag map, if tags are listed.
	var tags stream.TagMap
	if len(p.Desc.Tags) > 0 {
		tags = make(stream.TagMap)
		for _, tag := range p.Desc.Tags {
			tags[tag.Key] = tag.Value
		}
	}

	config := &stream.Config{
		Params: stream.Params{
			Name:        types.StreamName(p.Desc.Name),
			ContentType: contentType,
			Tags:        tags,
		},
		Timestamp:  timestamp,
		Tee:        teeType,
		BufferSize: p.Desc.BufferSize,
	}
	return config, nil
}
