// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package types

// A stream session ID.
type SessionId string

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
// SessionId
//

// Implements flag.String
func (s *SessionId) String() string {
	return string(*s)
}

// Implements flag.Value
func (s *SessionId) Set(value string) error {
	*s = SessionId(value)
	return nil
}
