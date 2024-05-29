// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cron

import (
	"bytes"
	"time"
)

// TTL is the time before a config expires.
const TTL = time.Hour

// LastSeenInfo is a simple cache to avoid unnecessary cron runs.
type LastSeenInfo struct {
	Digest []byte
	Exp    time.Time
}

func (l *LastSeenInfo) WasSeen(digest []byte) bool {
	return bytes.Equal(l.Digest, digest)
}

func (l *LastSeenInfo) MarkAsSeen(digest []byte) {
	l.Digest = digest
	l.Exp = time.Now().Add(TTL)
}

func (l *LastSeenInfo) IsExpired() bool {
	return time.Now().After(l.Exp)
}
