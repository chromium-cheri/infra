// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package null

import (
	"github.com/golang/glog"

	"infra/logdog/butler/output"
	"infra/logdog/butler/stream"
	"infra/logdog/libs/iotools"
	"infra/logdog/types"
)

type glogLogHex struct{}

func (glogLogHex) Infoln(a ...interface{}) {
	glog.Infoln(a...)
}

type NullOutputProvider struct {
	Session types.SessionName
}

type NullOutput struct {
	provider   *NullOutputProvider
	streamName types.StreamName
	stats      output.MessageOutputStats
}

// Implements output.MessageOutput
func (op *NullOutputProvider) NewOutput(params *stream.Params) (output.MessageOutput, error) {
	o := &NullOutput{
		provider:   op,
		streamName: params.Name,
	}
	return o, nil
}

// Implements output.MessageOutput
func (op *NullOutputProvider) CloseAll() {
	// Nothing to do.
}

func (o *NullOutput) String() string {
	return "NullOutput"
}

// Implements output.MessageOutput
func (o *NullOutput) SendMessages(messages stream.MessageSlice) {
	for _, msg := range messages {
		o.sendMessage(msg)
	}
}

// Implements output.MessageOutput
func (o *NullOutput) GetStats() output.MessageOutputStats {
	return o.stats
}

// Implements MessageOutput
func (o *NullOutput) Close() {
	// Nothing to do.
}

// Output an individual message.
func (o *NullOutput) sendMessage(msg *stream.Message) {
	glog.V(0).Infof("Received message #%d @[%v] from stream [%v:%v]:", msg.Index, msg.Timestamp,
		o.provider.Session, o.streamName)
	if len(msg.Lines) > 0 {
		glog.V(0).Infof("Message has %d line(s):", len(msg.Lines))
		for i, line := range msg.Lines {
			glog.V(0).Infof("[%v] %v", i, line)
		}
	}

	if len(msg.Data) > 0 {
		glog.V(0).Infof("Message has %d byte(s) of data:", len(msg.Data))
		if glog.V(0) {
			iotools.LogHex(msg.Data, glogLogHex{})
		}
	}
	o.stats.SentBytes += uint64(msg.EstimateBytes())
	o.stats.SentMessages += 1
}
