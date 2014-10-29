// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	"infra/logdog/butler/stream"
	"infra/logdog/types"
)

// Tests for getProtocolFromMagic
func TestGetProtocolFromMagic(t *testing.T) {
	Convey(`Given a Reader that will emit the V1 protocol header.`, t, func() {
		dr := bytes.NewReader([]byte(HandshakeProtocolV1FrameHeaderMagic))

		Convey(`Should return a V1 protocol object.`, func() {
			protocol, err := getProtocolFromMagic(dr)
			So(err, ShouldBeNil)
			So(protocol, ShouldHaveSameTypeAs, new(HandshakeProtocolV1))
		})
	})

	Convey(`Given a Reader with not enough data.`, t, func() {
		dr := bytes.NewReader([]byte{})

		Convey(`Should return an error.`, func() {
			_, err := getProtocolFromMagic(dr)
			So(err, ShouldNotBeNil)
		})
	})

	Convey(`Given a Reader with invalid protocol data.`, t, func() {
		dr := bytes.NewReader([]byte{0x55, 0xAA, 0x55, 0xAA, 0x55, 0xAA})

		Convey(`Should return an error.`, func() {
			_, err := getProtocolFromMagic(dr)
			So(err, ShouldNotBeNil)
		})
	})
}

// Creates a byte array containing valid handshake components.
func makeHandshake(size int, data string) []byte {
	frame := make([]byte, binary.MaxVarintLen64)
	frame = frame[:binary.PutUvarint(frame, uint64(size))]
	frame = append(frame, []byte(data)...)
	return frame
}

// Tests for HandshakeProtocolV1
func testHandshakeProtocolV1(t *testing.T, verbose bool) {
	// Set our 'glog' verbosity based on the 'verbose' flag.
	if verbose {
		flag.Set("v", "2")
		flag.Set("vmodule", "*=2")
	} else {
		flag.Set("v", "0")
		flag.Set("vmodule", "")
	}

	Convey(fmt.Sprintf(`A HandshakeProtocolV1 instance (verbose=%v)`, verbose), t, func() {
		p := new(HandshakeProtocolV1)

		Convey(`Loading a handshake frame starting with an invalid size varint value must fail.`, func() {
			// This exceeds the maximum 64-bit varint size (10 bytes) and never terminates (no MSB).
			err := p.loadJsonFrame(bytes.NewReader([]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}))
			So(err, ShouldNotBeNil)
		})

		Convey(`Loading a handshake frame larger than the maximum header size must fail.`, func() {
			So(p.loadJsonFrame(bytes.NewReader(makeHandshake(int(maxHeaderSize+1), ""))), ShouldNotBeNil)
		})

		Convey(`Loading an empty JSON object`, func() {
			data := `{}`
			So(p.loadJsonFrame(bytes.NewReader(makeHandshake(len(data), data))), ShouldBeNil)

			Convey(`Should produce an empty descriptor struct.`, func() {
				So(p.Desc, ShouldResemble, new(HandshakeProtocolV1).Desc)
			})

			Convey(`Should produce a valid stream configuration.`, func() {
				config, err := p.getStreamConfig()
				So(err, ShouldBeNil)
				So(config, ShouldResemble, &stream.Config{
					Params:    stream.Params{"", types.ContentTypeText, nil},
					Timestamp: time.Time{},
				})
			})
		})

		Convey(`Loading a fully-specified configuration`, func() {
			data := `{
				"name": "test", "tee": "stdout", "timestamp": 123456,
				"content-type": "text/plain; charset=UTF-8",
				"tags": [{"key": "foo", "value": "bar"}, {"key": "baz", "value": "qux"}],
				"buffer-size": 1024
			}`
			So(p.loadJsonFrame(bytes.NewReader(makeHandshake(len(data), data))), ShouldBeNil)

			Convey(`Should produce a specific configuration.`, func() {
				expectedConfig := &stream.Config{
					Params: stream.Params{
						Name:        "test",
						ContentType: types.ContentTypeText,
						Tags: map[string]string{
							"foo": "bar",
							"baz": "qux",
						},
					},
					Timestamp:  time.Unix(123456, 0),
					Tee:        stream.TeeStdout,
					BufferSize: 1024,
				}

				streamConfig, err := p.getStreamConfig()
				So(err, ShouldBeNil)
				So(streamConfig, ShouldResemble, expectedConfig)
			})
		})

		Convey(`Loading a (valid) JSON array should fail to load.`, func() {
			data := `["This is an array!"]`
			So(p.loadJsonFrame(bytes.NewReader(makeHandshake(len(data), data))), ShouldNotBeNil)
		})

		Convey(`Loading an empty JSON object with a larger-than-necessary header size should fail.`, func() {
			data := `{}`
			So(p.loadJsonFrame(bytes.NewReader(makeHandshake(len(data)+10, data))), ShouldNotBeNil)
		})

		Convey(`Loading an JSON with an erroneous config should fail.`, func() {
			data := `{}`
			So(p.loadJsonFrame(bytes.NewReader(makeHandshake(len(data)+10, data))), ShouldNotBeNil)
		})

		Convey(`Loading a correct JSON descriptor should succeed.`, func() {
			data := `{}`
			_, err := p.LoadStreamConfig(bytes.NewReader(makeHandshake(len(data), data)))
			So(err, ShouldBeNil)
		})

		Convey(`Loading an invalid JSON descriptor should fail.`, func() {
			data := `invalid`
			_, err := p.LoadStreamConfig(bytes.NewReader(makeHandshake(len(data), data)))
			So(err, ShouldNotBeNil)
		})
	})

	for idx, v := range []string{"", "stdout", "stderr", "clearly invalid"} {
		Convey(fmt.Sprintf(`A protocol with a tee type of: %s`, v), t, func() {
			p := new(HandshakeProtocolV1)
			p.Desc.Tee = HandshakeProtocolV1TeeType(v)

			_, err := p.getStreamConfig()
			if idx <= 2 {
				Convey(`Should successfully parse.`, func() {
					So(err, ShouldBeNil)
				})
			} else {
				Convey(`Should fail to parse.`, func() {
					So(err, ShouldNotBeNil)
				})
			}
		})
	}
}

func TestHandshakeProtocolV1(t *testing.T) {
	testHandshakeProtocolV1(t, false)
}

// As an optimization, we buffer data differently for verbose output. This creates a separate
// code path that we have to take if glog's verbose function is set.
func TestHandshakeProtocolV1Verbose(t *testing.T) {
	testHandshakeProtocolV1(t, true)
}
