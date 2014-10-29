// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package output

import (
	"sort"

	"infra/logdog/butler/stream"
	"infra/logdog/protocol"
	"infra/logdog/types"
)

// Converts a TagMap to an ordered array of tag records. Returns nil if there are no tags.
func tagMapToProto(tags stream.TagMap) []*protocol.LogRecord_Tag {
	if len(tags) == 0 {
		return nil
	}

	result := make([]*protocol.LogRecord_Tag, 0, len(tags))
	for key, value := range tags {
		k := key
		tag := protocol.LogRecord_Tag{
			Key: &k,
		}
		if value != "" {
			v := value
			tag.Value = &v
		}
		result = append(result, &tag)
	}
	sort.Sort(logRecordTagSlice(result))
	return result
}

func BuildLogRecord(session string, params *stream.Params, messages []*stream.Message) *protocol.LogRecord {
	streamName := string(params.Name)
	contentType := string(params.ContentType)

	entries := make([]*protocol.LogEntry, len(messages))
	terminal := false
	for idx, message := range messages {
		entries[idx] = BuildLogEntry(params.ContentType, message)
		if message.Terminal {
			terminal = true
		}
	}

	return &protocol.LogRecord{
		Session:     &session,
		Name:        &streamName,
		ContentType: &contentType,
		Entries:     entries,
		Tags:        tagMapToProto(params.Tags),
		Finished:    &terminal,
	}
}

// Returns a slice of LogEntry objects from messages in a messageList.
func BuildLogEntry(contentType types.ContentType, message *stream.Message) *protocol.LogEntry {
	timestamp := message.GetTimestampU64()
	index := uint64(message.Index)

	logEntry := protocol.LogEntry{
		Timestamp: &timestamp,
		Index:     &index,
	}

	// Populate the message based on the content type.
	switch contentType {
	case types.ContentTypeText:
		if message.Lines != nil {
			logEntry.Lines = message.Lines
		}

	case types.ContentTypeBinary:
		if message.Data != nil {
			logEntry.Data = message.Data
		}
	}

	return &logEntry
}

// logRecordTagSlice is a sortable slice of LogRecord_Tag pointers.
type logRecordTagSlice []*protocol.LogRecord_Tag

// Implements Interface.Len
func (s logRecordTagSlice) Len() int {
	return len(s)
}

// Implements Interface.Less
func (s logRecordTagSlice) Less(i, j int) bool {
	return *s[i].Key < *s[j].Key
}

// Implements Interface.Swap
func (s logRecordTagSlice) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}
