// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package migration

import (
	"fmt"
	"strings"

	"github.com/luci/gae/service/datastore"
)

type builder struct {
	Kind                   string    `gae:"$kind,Builder"`
	ID                     builderID `gae:"$id"`
	SchedulingType         schedulingType
	Public                 bool
	IssueID                int
	LUCIBuildbucketBucket  string
	LUCIBuildbucketBuilder string
	OS                     os
}

type builderID struct {
	Master  string // without "master." prefix
	Builder string
}

func (b *builderID) String() string {
	return b.Master + ":" + b.Builder
}

func (b *builderID) ToProperty() (datastore.Property, error) {
	return datastore.MkProperty(b.String()), nil
}

func (b *builderID) FromProperty(p datastore.Property) error {
	if p.Type() != datastore.PTString {
		return fmt.Errorf("not a string")
	}
	parts := strings.SplitN(p.Value().(string), ":", 2)
	if len(parts) != 2 {
		return fmt.Errorf("no colon")
	}

	b.Master = parts[0]
	b.Builder = parts[1]
	return nil
}

type schedulingType int

const (
	tryScheduling schedulingType = iota
	continuousScheduling
)
