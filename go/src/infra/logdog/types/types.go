// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package types

// A stream session ID.
type SessionName string

// A stream name.
type StreamName string

// The stream message index.
type MessageIndex uint64

// A MIME-style content type.
type ContentType string

const (
	// Stream content type for text streams
	ContentTypeText   ContentType = "text/plain; charset=UTF-8"
	ContentTypeBinary ContentType = "application/octet-stream"
)

//
// SessionName
//

// Implements flag.String
func (s *SessionName) String() string {
	return string(*s)
}

// Implements flag.Value
func (s *SessionName) Set(value string) error {
	*s = SessionName(value)
	return nil
}

//
// StreamName
//

// Implements flag.String
func (s *StreamName) String() string {
	return string(*s)
}

// Implements flag.Value
func (s *StreamName) Set(value string) error {
	*s = StreamName(value)
	return nil
}
