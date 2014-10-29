// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package output

import (
	"fmt"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	"infra/logdog/butler/processor"
	"infra/logdog/butler/stream"
	"infra/logdog/protocol"
	"infra/logdog/types"
)

var (
	timeNow = time.Unix(1420070400, 0).UTC()
)

func shouldHaveTags(actual interface{}, expected ...interface{}) string {
	tags := actual.([]*protocol.LogRecord_Tag)
	for _, t := range tags {
		if len(expected) < 2 {
			break
		}
		var k, v string
		k, v, expected = expected[0].(string), expected[1].(string), expected[2:]

		if t.GetKey() != k || t.GetValue() != v {
			return fmt.Sprintf("Mismatched key/value pair: Expected: key=%v, value=%v. Got key=%v, value=%v",
				k, v, t.GetKey(), t.GetValue())
		}

		if t.GetValue() != v {
			return fmt.Sprintf("Mismatched values. Expected: %v, Got %v", k, t.GetKey())
		}
	}

	if len(expected) != 0 {
		return fmt.Sprintf("Unconsumed key/value pairs: %v", expected)
	}
	return ""
}

func TestProtoTagMapping(t *testing.T) {
	Convey(`An empty set of tags maps to an empty tag map.`, t, func() {
		So(tagMapToProto(nil), ShouldBeNil)
	})

	Convey(`Tags map successfully.`, t, func() {
		tags := tagMapToProto(stream.TagMap{
			"foo": "bar",
			"baz": "",
		})
		So(tags, shouldHaveTags, "baz", "", "foo", "bar")
	})
}

func TestBuildLogRecord(t *testing.T) {
	Convey(`When building a log record.`, t, func() {
		for _, ct := range []types.ContentType{
			types.ContentTypeText,
			types.ContentTypeBinary,
		} {
			ct := ct
			Convey(fmt.Sprintf(`For content type [%s]`, ct), func() {
				lr := BuildLogRecord("Session", &stream.Params{
					Name:        "StreamName",
					ContentType: ct,
					Tags:        nil,
				}, []*stream.Message{
					&stream.Message{
						Message: processor.Message{
							Lines: []string{"Text", "Message"},
						},
						Timestamp: timeNow,
						Index:     123,
						Terminal:  false,
					},
					&stream.Message{
						Message: processor.Message{
							Data: []byte{0x55, 0xAA},
						},
						Timestamp: timeNow.Add(1 * time.Second),
						Index:     124,
						Terminal:  true,
					},
				})

				So(lr.Session, ShouldNotBeNil)
				So(*lr.Session, ShouldEqual, "Session")

				So(lr.Name, ShouldNotBeNil)
				So(*lr.Name, ShouldEqual, "StreamName")

				So(lr.ContentType, ShouldNotBeNil)
				So(*lr.ContentType, ShouldEqual, string(ct))

				So(lr.Finished, ShouldNotBeNil)
				So(*lr.Finished, ShouldBeTrue)

				So(len(lr.Entries), ShouldEqual, 2)

				// Text message.
				So(lr.Entries[0].Timestamp, ShouldNotBeNil)
				So(lr.Entries[0].Index, ShouldNotBeNil)
				So(lr.Entries[0].Data, ShouldBeNil)
				switch ct {
				case types.ContentTypeText:
					So(lr.Entries[0].Lines, ShouldResemble, []string{"Text", "Message"})

				case types.ContentTypeBinary:
					So(lr.Entries[0].Lines, ShouldBeNil)
				}

				// Data message.
				So(lr.Entries[1].Timestamp, ShouldNotBeNil)
				So(lr.Entries[1].Index, ShouldNotBeNil)
				So(lr.Entries[1].Lines, ShouldBeNil)
				switch ct {
				case types.ContentTypeText:
					So(lr.Entries[1].Data, ShouldBeNil)

				case types.ContentTypeBinary:
					So(lr.Entries[1].Data, ShouldResemble, []byte{0x55, 0xAA})
				}
			})
		}
	})
}
