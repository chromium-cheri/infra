// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package algo

import (
	"infra/appengine/rotang"
	"time"
)

// PillboxGen implement a rota Generator scheduling members to shifts more
// fairly than Fair.
type PillboxGen struct {
}

var _ rotang.RotaGenerator = &PillboxGen{}

// NewPillboxGen returns an instance of the PillboxGen generator.
func NewPillboxGen() *PillboxGen {
	return &PillboxGen{}
}

// TZConsider indicates if the generator considered the TimeZones of members.
func (r *PillboxGen) TZConsider() bool {
	return false
}

// Generate generates shifts while trying to equalize the ratio of sheriffing
// days to working days among all members.
func (r *PillboxGen) Generate(sc *rotang.Configuration, start time.Time, previous []rotang.ShiftEntry, members []rotang.Member, shiftsToSchedule int) ([]rotang.ShiftEntry, error) {
	return MakeShifts(sc, start, HandleShiftMembers(sc, members), shiftsToSchedule), nil
}

// Name returns the name of this Generator.
func (r *PillboxGen) Name() string {
	return "Pillbox"
}
